package mcpserver

import (
	"nas-go/api/pkg/ai/providers/claudecli"

	"encoding/json"
	"fmt"
	"strings"
)

const (
	ServerName       = claudecli.MCPServerName
	RunHeaderName    = "X-KuraNAS-MCP-Run"
	RoutePath        = "/api/v1/mcp"
	DefaultBaseURL   = "http://127.0.0.1:8000"
	httpServerType   = "http"
	mcpServersConfig = "mcpServers"
)

// CLIConfigJSON builds the --mcp-config document that points the Claude Code
// CLI at the KuraNAS MCP endpoint, carrying the run identifier in a header.
func CLIConfigJSON(baseURL string, runID string) (string, error) {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	serverEntry := map[string]any{
		"type":    httpServerType,
		"url":     strings.TrimRight(baseURL, "/") + RoutePath,
		"headers": map[string]string{RunHeaderName: runID},
	}
	encodedConfig, err := json.Marshal(map[string]any{
		mcpServersConfig: map[string]any{ServerName: serverEntry},
	})
	if err != nil {
		return "", fmt.Errorf("encode mcp config: %w", err)
	}
	return string(encodedConfig), nil
}
