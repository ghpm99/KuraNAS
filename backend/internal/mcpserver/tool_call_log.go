package mcpserver

import (
	"context"

	"nas-go/api/pkg/applog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const toolCallsMethod = "tools/call"

func toolCallLogger(contextName string) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, request mcp.Request) (mcp.Result, error) {
			callResult, err := next(ctx, method, request)
			if method == toolCallsMethod {
				logToolCall(contextName, request, callResult, err)
			}
			return callResult, err
		}
	}
}

func logToolCall(contextName string, request mcp.Request, callResult mcp.Result, err error) {
	applog.Info("mcp tool call",
		"context", contextName,
		"tool", toolNameOf(request),
		"outcome", toolCallOutcome(callResult, err),
	)
}

func toolNameOf(request mcp.Request) string {
	params, isCallParams := request.GetParams().(*mcp.CallToolParamsRaw)
	if !isCallParams {
		return ""
	}
	return params.Name
}

func toolCallOutcome(callResult mcp.Result, err error) string {
	if err != nil {
		return "refused"
	}
	toolResult, isToolResult := callResult.(*mcp.CallToolResult)
	if isToolResult && toolResult.IsError {
		return "refused"
	}
	return "accepted"
}
