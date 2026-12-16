package mcpserver

import (
	"encoding/json"
	"testing"
)

func TestCLIConfigJSONPointsAtEndpointWithRunHeader(t *testing.T) {
	configJSON, err := CLIConfigJSON("", "run-secret")
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		MCPServers map[string]struct {
			Type    string            `json:"type"`
			URL     string            `json:"url"`
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(configJSON), &parsed); err != nil {
		t.Fatal(err)
	}
	server, exists := parsed.MCPServers["kuranas"]
	if !exists || ServerName != "kuranas" {
		t.Fatalf("server entry missing: %s", configJSON)
	}
	if server.Type != "http" || server.URL != "http://127.0.0.1:8000/api/v1/mcp" {
		t.Fatalf("server = %+v", server)
	}
	if server.Headers["X-KuraNAS-MCP-Run"] != "run-secret" {
		t.Fatalf("headers = %+v", server.Headers)
	}
}
