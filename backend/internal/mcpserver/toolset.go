package mcpserver

import "github.com/modelcontextprotocol/go-sdk/mcp"

// Toolset registers, on an MCP server, only the tools of one AI context,
// bound to the run that authorized the connection.
type Toolset interface {
	ContextName() string
	Register(server *mcp.Server, run *Run)
}

// ToolsetCatalog maps a context name to its toolset.
type ToolsetCatalog map[string]Toolset

func NewToolsetCatalog(toolsets ...Toolset) ToolsetCatalog {
	catalog := make(ToolsetCatalog, len(toolsets))
	for _, toolset := range toolsets {
		catalog[toolset.ContextName()] = toolset
	}
	return catalog
}

func (catalog ToolsetCatalog) For(contextName string) (Toolset, bool) {
	toolset, exists := catalog[contextName]
	return toolset, exists
}
