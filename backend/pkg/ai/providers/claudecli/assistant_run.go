package claudecli

import (
	"context"
	"errors"

	"nas-go/api/pkg/ai"
)

func isAssistantFunction(function string) bool {
	return function == ai.FunctionAssistantChat || function == ai.FunctionAssistantAgent
}

func (provider *Provider) runAssistant(ctx context.Context, req ai.Request, onChunk ai.StreamFunc) (RunOutput, error) {
	input := RunInput{
		Prompt:         req.Prompt,
		SystemPrompt:   req.SystemPrompt,
		PersistSession: true,
		OnText:         onChunk,
	}
	if provider.taskRuns != nil {
		taskRun, err := provider.taskRuns.StartTaskRun(req.Function, nil, provider.timeout+taskRunGracePeriod)
		if err != nil {
			return RunOutput{}, err
		}
		defer taskRun.End()
		input.MCPConfigJSON = taskRun.MCPConfigJSON()
		input.AllowedMCPServer = MCPServerName
	}
	if req.SessionID == "" {
		return provider.executor.Run(ctx, input)
	}
	return provider.runResumingSession(ctx, req, input)
}

func (provider *Provider) runResumingSession(ctx context.Context, req ai.Request, input RunInput) (RunOutput, error) {
	resumedInput := input
	resumedInput.ResumeSessionID = req.SessionID
	if req.LatestMessage != "" {
		resumedInput.Prompt = req.LatestMessage
	}
	output, err := provider.executor.Run(ctx, resumedInput)
	if !errors.Is(err, ErrRunFailed) {
		return output, err
	}
	return provider.executor.Run(ctx, input)
}
