package mcpserver

import (
	"context"
	"errors"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const assistantChatFunction = "assistant_chat"

func startAssistantSession(t *testing.T, searchFile FileSearchFunc) *mcp.ClientSession {
	t.Helper()
	gin.SetMode(gin.TestMode)
	registry, _ := newTestRegistry()
	catalog := NewToolsetCatalog(
		NewAssistantToolset(assistantChatFunction, searchFile),
		NewTaskToolset(clustersFunction, requireClusters),
	)
	router := gin.New()
	NewHandler(registry, catalog, func() bool { return true }).RegisterRoutes(router)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	taskRun, err := NewTaskRunStarter(registry, server.URL).StartTaskRun(assistantChatFunction, nil, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(taskRun.End)
	return connectToRun(t, server.URL, extractRunID(t, taskRun.MCPConfigJSON()))
}

func TestAssistantToolsetExposesOnlySearchFiles(t *testing.T) {
	session := startAssistantSession(t, func(context.Context, string) (string, error) { return "", nil })

	if got := listToolNames(t, session); !slices.Equal(got, []string{"search_files"}) {
		t.Fatalf("tools = %v", got)
	}
	for _, taskTool := range []string{"get_task", "submit_result"} {
		callResult, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: taskTool, Arguments: map[string]any{"id": "0"}})
		if err == nil && (callResult == nil || !callResult.IsError) {
			t.Fatalf("%s must not exist in the assistant context", taskTool)
		}
	}
}

func TestSearchFilesCallsInjectedSearchWithTrimmedQuery(t *testing.T) {
	var receivedQuery string
	session := startAssistantSession(t, func(_ context.Context, query string) (string, error) {
		receivedQuery = query
		return "- Arquivo: ferias.jpg", nil
	})

	callResult := callTool(t, session, "search_files", map[string]any{"query": "  ferias  "})

	if callResult.IsError || textOf(callResult) != "- Arquivo: ferias.jpg" {
		t.Fatalf("result = %+v", callResult)
	}
	if receivedQuery != "ferias" {
		t.Fatalf("query = %q", receivedQuery)
	}
}

func TestSearchFilesRefusesEmptyQueryWithoutSearching(t *testing.T) {
	wasSearched := false
	session := startAssistantSession(t, func(context.Context, string) (string, error) {
		wasSearched = true
		return "", nil
	})

	callResult := callTool(t, session, "search_files", map[string]any{"query": "   "})

	if !callResult.IsError || wasSearched {
		t.Fatalf("result = %+v searched = %v", callResult, wasSearched)
	}
}

func TestSearchFilesReportsSearchFailureAsToolError(t *testing.T) {
	session := startAssistantSession(t, func(context.Context, string) (string, error) { return "", errors.New("db down") })

	callResult := callTool(t, session, "search_files", map[string]any{"query": "x"})

	if !callResult.IsError || textOf(callResult) == "db down" {
		t.Fatalf("result = %+v", callResult)
	}
}
