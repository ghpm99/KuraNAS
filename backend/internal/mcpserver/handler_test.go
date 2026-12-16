package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"nas-go/api/pkg/applog"

	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type pingInput struct{}

type submitInput struct {
	Key   string `json:"key"`
	Score int    `json:"score"`
}

type testToolset struct{ name string }

func (toolset testToolset) ContextName() string { return toolset.name }

func (toolset testToolset) Register(server *mcp.Server, run *Run) {
	mcp.AddTool(server, &mcp.Tool{Name: toolset.name + "_ping"}, func(context.Context, *mcp.CallToolRequest, pingInput) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "pong"}}}, nil, nil
	})
	mcp.AddTool(server, &mcp.Tool{Name: toolset.name + "_submit"}, func(_ context.Context, _ *mcp.CallToolRequest, input submitInput) (*mcp.CallToolResult, any, error) {
		if input.Score < 1 || input.Score > 5 {
			return nil, nil, errors.New("score must be between 1 and 5")
		}
		encodedScore, _ := json.Marshal(input.Score)
		if err := run.Submit(input.Key, encodedScore); err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "saved"}}}, nil, nil
	})
}

type mcpTestEnvironment struct {
	registry *Registry
	clock    *fakeClock
	router   *gin.Engine
	enabled  bool
}

func newMCPTestEnvironment(t *testing.T) *mcpTestEnvironment {
	t.Helper()
	gin.SetMode(gin.TestMode)
	registry, clock := newTestRegistry()
	environment := &mcpTestEnvironment{registry: registry, clock: clock, enabled: true}
	handler := NewHandler(registry, NewToolsetCatalog(testToolset{name: "a"}, testToolset{name: "b"}), func() bool { return environment.enabled })
	environment.router = gin.New()
	handler.RegisterRoutes(environment.router)
	return environment
}

func (environment *mcpTestEnvironment) post(remoteAddr string, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, RoutePath, strings.NewReader(`{}`))
	request.RemoteAddr = remoteAddr
	for name, headerValue := range headers {
		request.Header.Set(name, headerValue)
	}
	recorder := httptest.NewRecorder()
	environment.router.ServeHTTP(recorder, request)
	return recorder
}

func TestHandlerRefusesBeforeReachingTheSDK(t *testing.T) {
	environment := newMCPTestEnvironment(t)
	endedRun, endRun := environment.registry.Start("a", nil, nil, time.Minute)
	endRun()
	expiredRun, _ := environment.registry.Start("a", nil, nil, time.Second)
	environment.clock.current = environment.clock.current.Add(time.Minute)
	noToolsetRun, _ := environment.registry.Start("unknown", nil, nil, time.Hour)
	activeRun, _ := environment.registry.Start("a", nil, nil, time.Hour)
	validHeader := map[string]string{RunHeaderName: activeRun.ID()}
	validHeader = map[string]string{RunHeaderName: activeRun.ID()}

	forwardedHeader := map[string]string{RunHeaderName: activeRun.ID(), "X-Forwarded-For": "127.0.0.1", "X-Real-IP": "127.0.0.1"}

	scenarios := []struct {
		name       string
		remoteAddr string
		headers    map[string]string
		disabled   bool
		wantStatus int
	}{
		{"external origin", "192.168.1.20:5555", validHeader, false, http.StatusForbidden},
		{"external origin forging forwarded for", "203.0.113.9:5555", forwardedHeader, false, http.StatusForbidden},
		{"provider disabled", "127.0.0.1:5555", validHeader, true, http.StatusServiceUnavailable},
		{"missing header", "127.0.0.1:5555", nil, false, http.StatusNotFound},
		{"unknown run", "127.0.0.1:5555", map[string]string{RunHeaderName: "nope"}, false, http.StatusNotFound},
		{"ended run", "[::1]:5555", map[string]string{RunHeaderName: endedRun.ID()}, false, http.StatusNotFound},
		{"expired run", "127.0.0.1:5555", map[string]string{RunHeaderName: expiredRun.ID()}, false, http.StatusNotFound},
		{"context without toolset", "127.0.0.1:5555", map[string]string{RunHeaderName: noToolsetRun.ID()}, false, http.StatusNotFound},
	}
	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			environment.enabled = !scenario.disabled
			recorder := environment.post(scenario.remoteAddr, scenario.headers)
			if recorder.Code != scenario.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", recorder.Code, scenario.wantStatus, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), `"error"`) {
				t.Fatalf("body = %s, want an error payload", recorder.Body.String())
			}
		})
	}
}

type runHeaderTransport struct{ runID string }

func (transport runHeaderTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())
	request.Header.Set(RunHeaderName, transport.runID)
	return http.DefaultTransport.RoundTrip(request)
}

func connectToRun(t *testing.T, serverURL string, runID string) *mcp.ClientSession {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint:   serverURL + RoutePath,
		HTTPClient: &http.Client{Transport: runHeaderTransport{runID: runID}},
	}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func listToolNames(t *testing.T, session *mcp.ClientSession) []string {
	t.Helper()
	var toolNames []string
	for tool, err := range session.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatalf("list tools: %v", err)
		}
		toolNames = append(toolNames, tool.Name)
	}
	slices.Sort(toolNames)
	return toolNames
}

func TestMCPFlowExposesOnlyTheContextToolsetAndCollectsResults(t *testing.T) {
	forensicLog := &bytes.Buffer{}
	applog.Setup(applog.Options{Writer: forensicLog})
	t.Cleanup(func() { applog.Setup(applog.Options{}) })

	environment := newMCPTestEnvironment(t)
	ginLog := &bytes.Buffer{}
	environment.router = gin.New()
	environment.router.Use(gin.LoggerWithWriter(ginLog))
	NewHandler(environment.registry, NewToolsetCatalog(testToolset{name: "a"}, testToolset{name: "b"}), func() bool { return true }).RegisterRoutes(environment.router)
	server := httptest.NewServer(environment.router)
	defer server.Close()

	run, endRun := environment.registry.Start("a", []string{"item-1"}, nil, time.Hour)
	session := connectToRun(t, server.URL, run.ID())

	if got := listToolNames(t, session); !slices.Equal(got, []string{"a_ping", "a_submit"}) {
		t.Fatalf("tools = %v, want only the toolset a tools", got)
	}

	foreignCall, foreignErr := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "b_ping"})
	if foreignErr == nil && !foreignCall.IsError {
		t.Fatal("calling a tool of another toolset must fail")
	}

	invalidCall, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "a_submit", Arguments: map[string]any{"key": "item-1", "score": 9}})
	if err != nil {
		t.Fatalf("invalid submit: %v", err)
	}
	if !invalidCall.IsError || !strings.Contains(textOf(invalidCall), "score must be between 1 and 5") {
		t.Fatalf("invalid submit result = %+v", invalidCall)
	}
	if len(run.Results()) != 0 {
		t.Fatalf("invalid value must not be stored: %v", run.Results())
	}

	outsideCall, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "a_submit", Arguments: map[string]any{"key": "other", "score": 3}})
	if err != nil || !outsideCall.IsError {
		t.Fatalf("key outside the batch must be refused: %+v %v", outsideCall, err)
	}

	validCall, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "a_submit", Arguments: map[string]any{"key": "item-1", "score": 4}})
	if err != nil || validCall.IsError {
		t.Fatalf("valid submit failed: %+v %v", validCall, err)
	}
	if got := string(run.Results()["item-1"]); got != "4" {
		t.Fatalf("results = %v", run.Results())
	}

	endRun()
	for logName, logOutput := range map[string]string{"applog": forensicLog.String(), "gin": ginLog.String()} {
		if strings.Contains(logOutput, run.ID()) {
			t.Fatalf("%s output leaked the run id: %s", logName, logOutput)
		}
	}
	for _, expected := range []string{"mcp run ended", "mcp tool call", "a_submit", "refused", "accepted"} {
		if !strings.Contains(forensicLog.String(), expected) {
			t.Fatalf("applog missing %q: %s", expected, forensicLog.String())
		}
	}
	if strings.Contains(forensicLog.String(), "item-1") {
		t.Fatalf("applog leaked tool arguments: %s", forensicLog.String())
	}
}

func textOf(callResult *mcp.CallToolResult) string {
	var text strings.Builder
	for _, content := range callResult.Content {
		if textContent, isText := content.(*mcp.TextContent); isText {
			text.WriteString(textContent.Text)
		}
	}
	return text.String()
}
