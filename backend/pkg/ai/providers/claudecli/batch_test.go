package claudecli

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"nas-go/api/pkg/ai"
)

type fakeTaskRun struct {
	submitted map[string]json.RawMessage
	ended     bool
}

func (taskRun *fakeTaskRun) MCPConfigJSON() string               { return `{"mcpServers":{}}` }
func (taskRun *fakeTaskRun) Results() map[string]json.RawMessage { return taskRun.submitted }
func (taskRun *fakeTaskRun) End()                                { taskRun.ended = true }

type fakeTaskRunStarter struct {
	runs      []*fakeTaskRun
	taskSets  [][]TaskSpec
	functions []string
	ttls      []time.Duration
	startErr  error
}

func (starter *fakeTaskRunStarter) StartTaskRun(function string, tasks []TaskSpec, ttl time.Duration) (TaskRun, error) {
	if starter.startErr != nil {
		return nil, starter.startErr
	}
	taskRun := &fakeTaskRun{submitted: map[string]json.RawMessage{}}
	starter.runs = append(starter.runs, taskRun)
	starter.taskSets = append(starter.taskSets, tasks)
	starter.functions = append(starter.functions, function)
	starter.ttls = append(starter.ttls, ttl)
	return taskRun, nil
}

type submittingExecutor struct {
	starter   *fakeTaskRunStarter
	inputs    []RunInput
	skippedID string
	failOnRun int
	failure   error
	output    RunOutput
}

func (executor *submittingExecutor) Run(_ context.Context, input RunInput) (RunOutput, error) {
	runIndex := len(executor.inputs)
	executor.inputs = append(executor.inputs, input)
	if executor.failure != nil && runIndex+1 == executor.failOnRun {
		return RunOutput{}, executor.failure
	}
	taskRun := executor.starter.runs[runIndex]
	for position := range executor.starter.taskSets[runIndex] {
		taskID := strconv.Itoa(position)
		if taskID == executor.skippedID {
			continue
		}
		taskRun.submitted[taskID] = json.RawMessage(`{"answer":` + taskID + `}`)
	}
	return executor.output, nil
}

func newBatchProvider(batchSize int, executor *submittingExecutor, starter *fakeTaskRunStarter) *Provider {
	executor.starter = starter
	clock := time.Now()
	return New(
		Config{BatchSize: batchSize, Timeout: 5 * time.Minute, AllowedFunctions: []string{ai.FunctionMusicArtistClusters}},
		WithExecutor(executor),
		WithClock(func() time.Time { return clock }),
		WithTaskRunStarter(starter),
	)
}

func clusterRequests(requestCount int) []ai.Request {
	requests := make([]ai.Request, requestCount)
	for position := range requests {
		requests[position] = ai.Request{Function: ai.FunctionMusicArtistClusters, SystemPrompt: "rules", Prompt: "artists " + strconv.Itoa(position)}
	}
	return requests
}

func TestCompleteBatchSplitsInChunksOfBatchSize(t *testing.T) {
	starter := &fakeTaskRunStarter{}
	executor := &submittingExecutor{output: RunOutput{Model: "m", InputTokens: 100, OutputTokens: 51}}
	provider := newBatchProvider(25, executor, starter)

	results := provider.CompleteBatch(context.Background(), clusterRequests(30))

	if len(executor.inputs) != 2 || len(starter.taskSets[0]) != 25 || len(starter.taskSets[1]) != 5 {
		t.Fatalf("runs = %d, chunk sizes = %d/%d", len(executor.inputs), len(starter.taskSets[0]), len(starter.taskSets[1]))
	}
	for _, input := range executor.inputs {
		if input.AllowedMCPServer != "kuranas" || input.PersistSession || input.MCPConfigJSON == "" {
			t.Fatalf("input = %+v", input)
		}
		if !strings.Contains(input.SystemPrompt, "get_task") || !strings.Contains(input.SystemPrompt, "submit_result") {
			t.Fatalf("system prompt is not the batch prompt: %q", input.SystemPrompt)
		}
	}
	if starter.functions[0] != ai.FunctionMusicArtistClusters || starter.ttls[0] != 6*time.Minute {
		t.Fatalf("function = %q ttl = %v", starter.functions[0], starter.ttls[0])
	}
	if starter.taskSets[0][3].Instructions != "rules" || starter.taskSets[0][3].Input != "artists 3" {
		t.Fatalf("task = %+v", starter.taskSets[0][3])
	}
	if results[27].Err != nil || results[27].Response.Content != `{"answer":2}` || results[27].Response.Provider != "claude_cli" || results[27].Response.Model != "m" {
		t.Fatalf("result 27 = %+v", results[27])
	}
	if results[0].Response.TokensUsed.TotalTokens != 151/25 || results[27].Response.TokensUsed.TotalTokens != 151/5 {
		t.Fatalf("tokens = %+v / %+v", results[0].Response.TokensUsed, results[27].Response.TokensUsed)
	}
	for _, taskRun := range starter.runs {
		if !taskRun.ended {
			t.Fatal("End must always be called")
		}
	}
}

func TestCompleteBatchMarksTaskWithoutResult(t *testing.T) {
	starter := &fakeTaskRunStarter{}
	provider := newBatchProvider(25, &submittingExecutor{skippedID: "1"}, starter)

	results := provider.CompleteBatch(context.Background(), clusterRequests(3))

	if !errors.Is(results[1].Err, ErrTaskNotSubmitted) || results[0].Err != nil || results[2].Err != nil {
		t.Fatalf("results = %+v", results)
	}
}

func TestCompleteBatchQuotaErrorBlocksFollowingChunks(t *testing.T) {
	starter := &fakeTaskRunStarter{}
	quotaError := &QuotaError{Until: time.Now().Add(time.Hour)}
	executor := &submittingExecutor{failure: quotaError, failOnRun: 1}
	provider := newBatchProvider(2, executor, starter)

	results := provider.CompleteBatch(context.Background(), clusterRequests(4))

	if len(executor.inputs) != 1 {
		t.Fatalf("cli runs = %d, want 1", len(executor.inputs))
	}
	for position, outcome := range results {
		if !errors.Is(outcome.Err, ai.ErrProviderRateLimit) {
			t.Fatalf("result %d err = %v", position, outcome.Err)
		}
	}
	if !starter.runs[0].ended {
		t.Fatal("End must be called when the CLI fails")
	}
}

func TestCompleteBatchRunFailureFailsOnlyThatChunk(t *testing.T) {
	starter := &fakeTaskRunStarter{}
	executor := &submittingExecutor{failure: ErrRunFailed, failOnRun: 1}
	provider := newBatchProvider(2, executor, starter)

	results := provider.CompleteBatch(context.Background(), clusterRequests(3))

	if !errors.Is(results[0].Err, ErrRunFailed) || !errors.Is(results[1].Err, ErrRunFailed) || results[2].Err != nil {
		t.Fatalf("results = %+v", results)
	}
}

func TestCompleteBatchReportsStartFailure(t *testing.T) {
	startFailure := errors.New("registry down")
	starter := &fakeTaskRunStarter{startErr: startFailure}
	executor := &submittingExecutor{}
	provider := newBatchProvider(25, executor, starter)

	results := provider.CompleteBatch(context.Background(), clusterRequests(2))

	if !errors.Is(results[0].Err, startFailure) || len(executor.inputs) != 0 {
		t.Fatalf("results = %+v runs = %d", results, len(executor.inputs))
	}
}

func TestCompleteBatchWithoutStarterRunsOneByOne(t *testing.T) {
	clock := time.Now()
	executor := &fakeExecutor{output: RunOutput{FinalText: "plain"}}
	provider := newTestProvider(executor, &clock)
	requests := []ai.Request{{Prompt: "a"}, {Prompt: "b", Images: []string{"abc"}}}

	results := provider.CompleteBatch(context.Background(), requests)

	if results[0].Response.Content != "plain" || !errors.Is(results[1].Err, ErrImagesNeedMCP) || executor.calls != 1 {
		t.Fatalf("results = %+v calls = %d", results, executor.calls)
	}
}

func TestCompleteWithImagesAndStarterRunsABatchOfOne(t *testing.T) {
	starter := &fakeTaskRunStarter{}
	executor := &submittingExecutor{}
	provider := newBatchProvider(25, executor, starter)

	response, err := provider.Complete(context.Background(), ai.Request{Function: ai.FunctionMusicArtistClusters, Prompt: "p", Images: []string{"abc"}})

	if err != nil || response.Content != `{"answer":0}` {
		t.Fatalf("response = %+v err = %v", response, err)
	}
	if len(starter.taskSets) != 1 || !slices.Equal(starter.taskSets[0][0].Images, []string{"abc"}) {
		t.Fatalf("task sets = %+v", starter.taskSets)
	}
}

func TestCompleteWithoutImagesStaysAPlainRun(t *testing.T) {
	starter := &fakeTaskRunStarter{}
	clock := time.Now()
	executor := &fakeExecutor{output: RunOutput{FinalText: "plain"}}
	provider := New(Config{}, WithExecutor(executor), WithClock(func() time.Time { return clock }), WithTaskRunStarter(starter))

	response, err := provider.Complete(context.Background(), ai.Request{Prompt: "p"})

	if err != nil || response.Content != "plain" || len(starter.runs) != 0 {
		t.Fatalf("response = %+v err = %v starts = %d", response, err, len(starter.runs))
	}
}

type partiallySubmittingFailingExecutor struct {
	starter *fakeTaskRunStarter
	failure error
}

func (executor *partiallySubmittingFailingExecutor) Run(context.Context, RunInput) (RunOutput, error) {
	executor.starter.runs[0].submitted["0"] = json.RawMessage(`{"answer":0}`)
	return RunOutput{}, executor.failure
}

func TestCompleteBatchKeepsAcceptedResultsWhenTheRunFailsMidway(t *testing.T) {
	starter := &fakeTaskRunStarter{}
	executor := &partiallySubmittingFailingExecutor{starter: starter, failure: ai.ErrProviderTimeout}
	provider := New(
		Config{BatchSize: 25, Timeout: time.Minute, AllowedFunctions: []string{ai.FunctionMusicArtistClusters}},
		WithExecutor(executor),
		WithTaskRunStarter(starter),
	)

	results := provider.CompleteBatch(context.Background(), clusterRequests(2))

	if results[0].Err != nil || results[0].Response.Content != `{"answer":0}` {
		t.Fatalf("accepted result must survive the failed run: %+v", results[0])
	}
	if !errors.Is(results[1].Err, ai.ErrProviderTimeout) {
		t.Fatalf("missing result must carry the run error: %v", results[1].Err)
	}
	if !starter.runs[0].ended {
		t.Fatal("task run must end")
	}
}
