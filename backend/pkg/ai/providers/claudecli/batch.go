package claudecli

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/ai/prompts"
)

const taskRunGracePeriod = time.Minute

// CompleteBatch serves the requests, which must share one function, in chunks
// of BatchSize: each chunk is one CLI execution that fetches and answers the
// tasks through MCP. Without a TaskRunStarter it falls back to one request at a time.
func (provider *Provider) CompleteBatch(ctx context.Context, requests []ai.Request) []ai.BatchResult {
	results := make([]ai.BatchResult, len(requests))
	for chunkStart := 0; chunkStart < len(requests); chunkStart += provider.batchSize {
		chunkEnd := min(chunkStart+provider.batchSize, len(requests))
		copy(results[chunkStart:chunkEnd], provider.completeChunk(ctx, requests[chunkStart:chunkEnd]))
	}
	return results
}

func (provider *Provider) completeChunk(ctx context.Context, chunk []ai.Request) []ai.BatchResult {
	if provider.taskRuns == nil {
		return provider.completeOneByOne(ctx, chunk)
	}
	if blockedUntil, isBlocked := provider.UnavailableUntil(); isBlocked {
		return failedChunk(len(chunk), &QuotaError{Until: blockedUntil})
	}
	taskRun, err := provider.taskRuns.StartTaskRun(chunk[0].Function, taskSpecsOf(chunk), provider.timeout+taskRunGracePeriod)
	if err != nil {
		return failedChunk(len(chunk), err)
	}
	defer taskRun.End()

	startedAt := provider.now()
	taskIDs := taskIDsOf(len(chunk))
	output, err := provider.executor.Run(ctx, RunInput{
		Prompt:           prompts.ClaudeCLIBatchUserPrompt(taskIDs),
		SystemPrompt:     prompts.ClaudeCLIBatchSystemPrompt(taskIDs),
		MCPConfigJSON:    taskRun.MCPConfigJSON(),
		AllowedMCPServer: MCPServerName,
	})
	missingResultErr := ErrTaskNotSubmitted
	if err != nil {
		provider.rememberQuota(err)
		missingResultErr = err
	}
	return provider.chunkResults(taskRun.Results(), taskIDs, output, provider.now().Sub(startedAt), missingResultErr)
}

func (provider *Provider) completeOneByOne(ctx context.Context, chunk []ai.Request) []ai.BatchResult {
	results := make([]ai.BatchResult, len(chunk))
	for position, request := range chunk {
		response, err := provider.execute(ctx, request, nil)
		results[position] = ai.BatchResult{Response: response, Err: err}
	}
	return results
}

func (provider *Provider) chunkResults(submitted map[string]json.RawMessage, taskIDs []string, output RunOutput, duration time.Duration, missingResultErr error) []ai.BatchResult {
	taskCount := len(taskIDs)
	sharedUsage := ai.TokenUsage{
		PromptTokens:     output.InputTokens / taskCount,
		CompletionTokens: output.OutputTokens / taskCount,
		TotalTokens:      (output.InputTokens + output.OutputTokens) / taskCount,
	}
	results := make([]ai.BatchResult, taskCount)
	for position, taskID := range taskIDs {
		submittedJSON, wasSubmitted := submitted[taskID]
		if !wasSubmitted {
			results[position] = ai.BatchResult{Err: missingResultErr}
			continue
		}
		results[position] = ai.BatchResult{Response: ai.Response{
			Content:    string(submittedJSON),
			Model:      output.Model,
			Provider:   providerName,
			TokensUsed: sharedUsage,
			Duration:   duration,
		}}
	}
	return results
}

func (provider *Provider) completeAsBatchOfOne(ctx context.Context, request ai.Request) (ai.Response, error) {
	outcome := provider.CompleteBatch(ctx, []ai.Request{request})[0]
	return outcome.Response, outcome.Err
}

func taskSpecsOf(chunk []ai.Request) []TaskSpec {
	tasks := make([]TaskSpec, len(chunk))
	for position, request := range chunk {
		tasks[position] = TaskSpec{Instructions: request.SystemPrompt, Input: request.Prompt, Images: request.Images}
	}
	return tasks
}

func taskIDsOf(taskCount int) []string {
	taskIDs := make([]string, taskCount)
	for position := range taskIDs {
		taskIDs[position] = strconv.Itoa(position)
	}
	return taskIDs
}

func failedChunk(chunkSize int, err error) []ai.BatchResult {
	results := make([]ai.BatchResult, chunkSize)
	for position := range results {
		results[position] = ai.BatchResult{Err: err}
	}
	return results
}
