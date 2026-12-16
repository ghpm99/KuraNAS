package mcpserver

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"nas-go/api/pkg/ai/providers/claudecli"

	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const clustersFunction = "music_artist_clusters"

func requireClusters(result json.RawMessage) error {
	var parsed struct {
		Clusters []any `json:"clusters"`
	}
	if err := json.Unmarshal(result, &parsed); err != nil || parsed.Clusters == nil {
		return errors.New("expected an object with a clusters array")
	}
	return nil
}

type taskEnvironment struct {
	registry *Registry
	server   *httptest.Server
	starter  *TaskRunStarter
}

func newTaskEnvironment(t *testing.T) *taskEnvironment {
	t.Helper()
	gin.SetMode(gin.TestMode)
	registry, _ := newTestRegistry()
	catalog := NewToolsetCatalog(NewTaskToolset(clustersFunction, requireClusters))
	router := gin.New()
	NewHandler(registry, catalog, func() bool { return true }).RegisterRoutes(router)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	return &taskEnvironment{registry: registry, server: server, starter: NewTaskRunStarter(registry, server.URL)}
}

func (environment *taskEnvironment) startRun(t *testing.T, tasks []claudecli.TaskSpec) (claudecli.TaskRun, *mcp.ClientSession) {
	t.Helper()
	taskRun, err := environment.starter.StartTaskRun(clustersFunction, tasks, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(taskRun.End)
	return taskRun, connectToRun(t, environment.server.URL, extractRunID(t, taskRun.MCPConfigJSON()))
}

func callTool(t *testing.T, session *mcp.ClientSession, name string, arguments map[string]any) *mcp.CallToolResult {
	t.Helper()
	callResult, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return callResult
}

func TestTaskToolsetExposesGenericTools(t *testing.T) {
	environment := newTaskEnvironment(t)
	_, session := environment.startRun(t, []claudecli.TaskSpec{{Instructions: "do", Input: "in"}})

	if got := listToolNames(t, session); !slices.Equal(got, []string{"get_task", "list_tasks", "submit_result"}) {
		t.Fatalf("tools = %v", got)
	}
}

func TestGetTaskReturnsFencedFilteredInputAndImages(t *testing.T) {
	environment := newTaskEnvironment(t)
	pngBytes := []byte{0x89, 'P', 'N', 'G'}
	_, session := environment.startRun(t, []claudecli.TaskSpec{{
		Instructions: "cluster the artists",
		Input:        "Ar​tist‮ One\x07\nline two\ttab",
		Images:       []string{base64.StdEncoding.EncodeToString(pngBytes)},
	}})

	callResult := callTool(t, session, "get_task", map[string]any{"id": "0"})
	if callResult.IsError {
		t.Fatalf("get_task failed: %s", textOf(callResult))
	}
	text := textOf(callResult)
	if !strings.Contains(text, "cluster the artists") || !strings.Contains(text, "Artist One\nline two\ttab") {
		t.Fatalf("text = %q", text)
	}
	for _, forbidden := range []string{"​", "‮", "\x07"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("text kept %q", forbidden)
		}
	}
	nonceMatch := regexp.MustCompile(`<<<INPUT-([0-9a-f]{16})>>>[\s\S]*<<<END-INPUT-([0-9a-f]{16})>>>`).FindStringSubmatch(text)
	if nonceMatch == nil || nonceMatch[1] != nonceMatch[2] {
		t.Fatalf("input is not fenced with a matching nonce: %q", text)
	}
	imageContent, isImage := callResult.Content[len(callResult.Content)-1].(*mcp.ImageContent)
	if !isImage || !slices.Equal(imageContent.Data, pngBytes) || imageContent.MIMEType != "image/png" {
		t.Fatalf("last content = %+v", callResult.Content)
	}
}

func TestGetTaskNonceDiffersBetweenRuns(t *testing.T) {
	environment := newTaskEnvironment(t)
	tasks := []claudecli.TaskSpec{{Input: "x"}}
	_, firstSession := environment.startRun(t, tasks)
	_, secondSession := environment.startRun(t, tasks)

	if textOf(callTool(t, firstSession, "get_task", map[string]any{"id": "0"})) == textOf(callTool(t, secondSession, "get_task", map[string]any{"id": "0"})) {
		t.Fatal("each run must fence its input with its own nonce")
	}
}

func TestGetTaskRefusesIdOutsideTheBatch(t *testing.T) {
	environment := newTaskEnvironment(t)
	_, session := environment.startRun(t, []claudecli.TaskSpec{{Input: "x"}})

	for _, taskID := range []string{"1", "-1", "00", "abc"} {
		if callResult := callTool(t, session, "get_task", map[string]any{"id": taskID}); !callResult.IsError {
			t.Fatalf("id %q must be refused", taskID)
		}
	}
}

func TestSubmitResultValidatesStoresAndShrinksPendingList(t *testing.T) {
	environment := newTaskEnvironment(t)
	taskRun, session := environment.startRun(t, []claudecli.TaskSpec{{Input: "a"}, {Input: "b"}})

	invalid := callTool(t, session, "submit_result", map[string]any{"id": "0", "result": map[string]any{"nope": 1}})
	if !invalid.IsError || !strings.Contains(textOf(invalid), "expected an object with a clusters array") {
		t.Fatalf("invalid submit = %+v", invalid)
	}
	if len(taskRun.Results()) != 0 {
		t.Fatalf("invalid result stored: %v", taskRun.Results())
	}
	if pending := textOf(callTool(t, session, "list_tasks", nil)); pending != "0, 1" {
		t.Fatalf("pending = %q", pending)
	}

	valid := callTool(t, session, "submit_result", map[string]any{"id": "0", "result": map[string]any{"clusters": []any{}}})
	if valid.IsError || textOf(valid) != "accepted" {
		t.Fatalf("valid submit = %+v", valid)
	}
	if got := string(taskRun.Results()["0"]); got != `{"clusters":[]}` {
		t.Fatalf("stored = %q", got)
	}
	if pending := textOf(callTool(t, session, "list_tasks", nil)); pending != "1" {
		t.Fatalf("pending = %q", pending)
	}
}

func TestSubmitResultNormalizesJSONString(t *testing.T) {
	environment := newTaskEnvironment(t)
	taskRun, session := environment.startRun(t, []claudecli.TaskSpec{{Input: "a"}})

	callResult := callTool(t, session, "submit_result", map[string]any{"id": "0", "result": `{"clusters":[{"name":"Rock"}]}`})
	if callResult.IsError {
		t.Fatalf("submit failed: %s", textOf(callResult))
	}
	if got := string(taskRun.Results()["0"]); got != `{"clusters":[{"name":"Rock"}]}` {
		t.Fatalf("stored = %q", got)
	}
}

func TestSubmitResultRefusesIdOutsideTheBatch(t *testing.T) {
	environment := newTaskEnvironment(t)
	taskRun, session := environment.startRun(t, []claudecli.TaskSpec{{Input: "a"}})

	callResult := callTool(t, session, "submit_result", map[string]any{"id": "5", "result": map[string]any{"clusters": []any{}}})
	if !callResult.IsError || len(taskRun.Results()) != 0 {
		t.Fatalf("outside id must be refused: %+v", callResult)
	}
}

func TestRunCannotReadTasksOfAnotherRun(t *testing.T) {
	environment := newTaskEnvironment(t)
	_, otherSession := environment.startRun(t, []claudecli.TaskSpec{{Input: "secret of other run"}, {Input: "second"}})
	_, session := environment.startRun(t, []claudecli.TaskSpec{{Input: "mine"}})

	callResult := callTool(t, session, "get_task", map[string]any{"id": "1"})
	if !callResult.IsError || strings.Contains(textOf(callResult), "secret of other run") {
		t.Fatalf("a run must not reach the tasks of another run: %+v", callResult)
	}
	if !strings.Contains(textOf(callTool(t, otherSession, "get_task", map[string]any{"id": "0"})), "secret of other run") {
		t.Fatal("the other run must still read its own task")
	}
}

func TestTaskRunEndStopsAcceptingSubmissions(t *testing.T) {
	environment := newTaskEnvironment(t)
	taskRun, _ := environment.startRun(t, []claudecli.TaskSpec{{Input: "a"}})
	taskRun.End()

	if _, isActive := environment.registry.Lookup(extractRunID(t, taskRun.MCPConfigJSON())); isActive {
		t.Fatal("run must be gone after End")
	}
}

func extractRunID(t *testing.T, mcpConfigJSON string) string {
	t.Helper()
	var config struct {
		MCPServers map[string]struct {
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(mcpConfigJSON), &config); err != nil {
		t.Fatal(err)
	}
	return config.MCPServers[ServerName].Headers[RunHeaderName]
}
