package mcpserver

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const searchFilesToolName = "search_files"

// FileSearchFunc searches the NAS and returns the matches as text for the model.
type FileSearchFunc func(ctx context.Context, query string) (string, error)

// AssistantToolset serves the read-only tools of one assistant context.
type AssistantToolset struct {
	function   string
	searchFile FileSearchFunc
}

func NewAssistantToolset(function string, searchFile FileSearchFunc) *AssistantToolset {
	return &AssistantToolset{function: function, searchFile: searchFile}
}

func (toolset *AssistantToolset) ContextName() string { return toolset.function }

type searchFilesInput struct {
	Query string `json:"query" jsonschema:"search term, such as a file name or subject"`
}

func (toolset *AssistantToolset) Register(server *mcp.Server, _ *Run) {
	mcp.AddTool(server, &mcp.Tool{Name: searchFilesToolName, Description: "Search files, folders, music, videos and images stored on the NAS by a search term."},
		func(ctx context.Context, _ *mcp.CallToolRequest, input searchFilesInput) (*mcp.CallToolResult, any, error) {
			return toolset.searchFiles(ctx, input.Query), nil, nil
		})
}

func (toolset *AssistantToolset) searchFiles(ctx context.Context, query string) *mcp.CallToolResult {
	trimmedQuery := strings.TrimSpace(query)
	if trimmedQuery == "" {
		return errorResult("query must not be empty")
	}
	matches, err := toolset.searchFile(ctx, trimmedQuery)
	if err != nil {
		return errorResult("search failed")
	}
	return textResult(matches)
}
