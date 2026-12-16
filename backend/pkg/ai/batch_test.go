package ai

import (
	"context"
	"errors"
	"testing"
	"time"
)

type capableProvider struct {
	name          string
	acceptedFuncs map[string]bool
	failPrompts   map[string]error
	streamCalls   int
	completeCalls int
	batchCalls    [][]string
	supportsBatch bool
}

func (provider *capableProvider) Name() string { return provider.name }

func (provider *capableProvider) AcceptsFunction(function string) bool {
	return provider.acceptedFuncs == nil || provider.acceptedFuncs[function]
}

func (provider *capableProvider) Complete(_ context.Context, req Request) (Response, error) {
	provider.completeCalls++
	if err := provider.failPrompts[req.Prompt]; err != nil {
		return Response{}, err
	}
	return Response{Content: provider.name + ":" + req.Prompt, Provider: provider.name}, nil
}

func (provider *capableProvider) CompleteStream(_ context.Context, req Request, onChunk StreamFunc) (Response, error) {
	provider.streamCalls++
	return Response{Content: provider.name}, onChunk(provider.name)
}

type batchCapableProvider struct{ capableProvider }

func (provider *batchCapableProvider) CompleteBatch(ctx context.Context, requests []Request) []BatchResult {
	prompts := make([]string, len(requests))
	results := make([]BatchResult, len(requests))
	for index, req := range requests {
		prompts[index] = req.Prompt
		results[index].Response, results[index].Err = provider.capableProvider.Complete(ctx, req)
	}
	provider.batchCalls = append(provider.batchCalls, prompts)
	return results
}

func batchRequests(prompts ...string) []Request {
	requests := make([]Request, len(prompts))
	for index, prompt := range prompts {
		requests[index] = Request{TaskType: TaskSimple, Function: FunctionEmailSummary, Prompt: prompt}
	}
	return requests
}

func serviceWithChain(providers ...Provider) *Service {
	router := NewRouter()
	router.RegisterChain(TaskSimple, providers...)
	return NewService(router).(*Service)
}

func TestExecuteSkipsProviderRejectingFunction(t *testing.T) {
	rejecting := &capableProvider{name: "rejecting", acceptedFuncs: map[string]bool{"other": true}}
	accepting := &capableProvider{name: "accepting"}
	service := serviceWithChain(rejecting, accepting)

	resp, err := service.Execute(context.Background(), batchRequests("a")[0])
	if err != nil || resp.Provider != "accepting" || rejecting.completeCalls != 0 {
		t.Fatalf("unexpected: %v %v calls=%d", resp, err, rejecting.completeCalls)
	}
}

func TestExecuteNoProviderAcceptsFunction(t *testing.T) {
	rejecting := &capableProvider{name: "rejecting", acceptedFuncs: map[string]bool{"other": true}}
	_, err := serviceWithChain(rejecting).Execute(context.Background(), batchRequests("a")[0])
	if !errors.Is(err, ErrNoProviderForFunction) {
		t.Fatalf("got %v", err)
	}
}

func TestExecuteStreamUsesFirstAcceptingProvider(t *testing.T) {
	rejecting := &capableProvider{name: "rejecting", acceptedFuncs: map[string]bool{"other": true}}
	accepting := &capableProvider{name: "accepting"}
	service := serviceWithChain(rejecting, accepting)

	_, err := service.ExecuteStream(context.Background(), batchRequests("a")[0], func(string) error { return nil })
	if err != nil || rejecting.streamCalls != 0 || accepting.streamCalls != 1 {
		t.Fatalf("err=%v rejecting=%d accepting=%d", err, rejecting.streamCalls, accepting.streamCalls)
	}
}

func TestExecuteBatchSingleCallForBatchProvider(t *testing.T) {
	provider := &batchCapableProvider{capableProvider{name: "batch"}}
	results := serviceWithChain(provider).ExecuteBatch(context.Background(), batchRequests("a", "b", "c"))

	if len(provider.batchCalls) != 1 || len(provider.batchCalls[0]) != 3 {
		t.Fatalf("batch calls: %v", provider.batchCalls)
	}
	if len(results) != 3 || results[2].Response.Content != "batch:c" {
		t.Fatalf("results: %v", results)
	}
}

func TestExecuteBatchOneByOneForPlainProvider(t *testing.T) {
	provider := &capableProvider{name: "plain"}
	results := serviceWithChain(provider).ExecuteBatch(context.Background(), batchRequests("a", "b"))

	if provider.completeCalls != 2 || results[1].Response.Content != "plain:b" {
		t.Fatalf("calls=%d results=%v", provider.completeCalls, results)
	}
}

func TestExecuteBatchPartialFailureFallsBackOnlyFailed(t *testing.T) {
	primary := &batchCapableProvider{capableProvider{name: "primary", failPrompts: map[string]error{"b": errors.New("boom")}}}
	fallback := &batchCapableProvider{capableProvider{name: "fallback"}}
	results := serviceWithChain(primary, fallback).ExecuteBatch(context.Background(), batchRequests("a", "b", "c"))

	if len(fallback.batchCalls) != 1 || len(fallback.batchCalls[0]) != 1 || fallback.batchCalls[0][0] != "b" {
		t.Fatalf("fallback calls: %v", fallback.batchCalls)
	}
	if results[0].Response.Content != "primary:a" || results[1].Response.Content != "fallback:b" || results[2].Response.Content != "primary:c" {
		t.Fatalf("results: %v", results)
	}
}

func TestExecuteBatchKeepsLastErrorWrapped(t *testing.T) {
	boom := errors.New("boom")
	primary := &capableProvider{name: "primary", failPrompts: map[string]error{"a": boom}}
	fallback := &capableProvider{name: "fallback", failPrompts: map[string]error{"a": boom}}
	results := serviceWithChain(primary, fallback).ExecuteBatch(context.Background(), batchRequests("a"))

	if !errors.Is(results[0].Err, boom) || results[0].Err.Error() != "fallback provider fallback failed: boom" {
		t.Fatalf("err: %v", results[0].Err)
	}
}

func TestExecuteBatchEmptyPromptIsIndividual(t *testing.T) {
	provider := &batchCapableProvider{capableProvider{name: "batch"}}
	results := serviceWithChain(provider).ExecuteBatch(context.Background(), batchRequests("a", "", "c"))

	if !errors.Is(results[1].Err, ErrEmptyPrompt) || results[0].Err != nil || results[2].Err != nil {
		t.Fatalf("results: %v", results)
	}
	if len(provider.batchCalls[0]) != 2 {
		t.Fatalf("sent: %v", provider.batchCalls)
	}
}

func TestExecuteBatchEmptyList(t *testing.T) {
	if results := serviceWithChain(&capableProvider{name: "p"}).ExecuteBatch(context.Background(), nil); len(results) != 0 {
		t.Fatalf("results: %v", results)
	}
}

func TestExecuteBatchMixedFails(t *testing.T) {
	requests := batchRequests("a", "b")
	requests[1].Function = FunctionImageClassification
	results := serviceWithChain(&capableProvider{name: "p"}).ExecuteBatch(context.Background(), requests)

	for _, outcome := range results {
		if !errors.Is(outcome.Err, ErrMixedBatch) {
			t.Fatalf("results: %v", results)
		}
	}
}

func TestExecuteBatchNoProviderAcceptsFunction(t *testing.T) {
	rejecting := &capableProvider{name: "rejecting", acceptedFuncs: map[string]bool{"other": true}}
	results := serviceWithChain(rejecting).ExecuteBatch(context.Background(), batchRequests("a", "b"))

	for _, outcome := range results {
		if !errors.Is(outcome.Err, ErrNoProviderForFunction) {
			t.Fatalf("results: %v", results)
		}
	}
}

type batchServiceStub struct {
	batchSizes []int
}

func (stub *batchServiceStub) Execute(context.Context, Request) (Response, error) {
	return Response{}, nil
}

func (stub *batchServiceStub) ExecuteBatch(_ context.Context, requests []Request) []BatchResult {
	stub.batchSizes = append(stub.batchSizes, len(requests))
	return make([]BatchResult, len(requests))
}

type plainServiceStub struct{ calls int }

func (stub *plainServiceStub) Execute(_ context.Context, req Request) (Response, error) {
	stub.calls++
	return Response{Content: req.Prompt}, nil
}

func TestManagerExecuteBatchDelegates(t *testing.T) {
	stub := &batchServiceStub{}
	results := NewManager(stub).ExecuteBatch(context.Background(), batchRequests("a", "b"))
	if len(results) != 2 || len(stub.batchSizes) != 1 || stub.batchSizes[0] != 2 {
		t.Fatalf("sizes: %v", stub.batchSizes)
	}
}

func TestManagerExecuteBatchWithoutBatchServiceRunsOneByOne(t *testing.T) {
	stub := &plainServiceStub{}
	results := NewManager(stub).ExecuteBatch(context.Background(), batchRequests("a", "b"))
	if stub.calls != 2 || results[1].Response.Content != "b" {
		t.Fatalf("calls=%d results=%v", stub.calls, results)
	}
}

func TestManagerExecuteBatchWithoutService(t *testing.T) {
	for _, outcome := range NewManager(nil).ExecuteBatch(context.Background(), batchRequests("a")) {
		if !errors.Is(outcome.Err, ErrServiceUnavailable) {
			t.Fatalf("err: %v", outcome.Err)
		}
	}
}

func TestWrappersPreserveOptionalCapabilities(t *testing.T) {
	inner := &batchCapableProvider{capableProvider{name: "x", acceptedFuncs: map[string]bool{FunctionEmailSummary: true}}}
	wrapped := WithUsageRecording(WithRetry(inner, 2, time.Millisecond), &recorderStub{})

	filter, isFilter := wrapped.(FunctionFilter)
	if !isFilter || !filter.AcceptsFunction(FunctionEmailSummary) || filter.AcceptsFunction("other") {
		t.Fatalf("filter not preserved")
	}
	if _, isBatch := wrapped.(BatchProvider); !isBatch {
		t.Fatalf("batch not preserved")
	}
}

func TestWrapperAcceptsAllWhenInnerHasNoFilter(t *testing.T) {
	wrapped := WithRetry(&providerMock{name: "p"}, 1, time.Millisecond)
	if !wrapped.(FunctionFilter).AcceptsFunction("anything") {
		t.Fatalf("expected accept all")
	}
}

type flakyBatchProvider struct {
	attempts [][]string
}

func (provider *flakyBatchProvider) Name() string { return "flaky" }

func (provider *flakyBatchProvider) Complete(context.Context, Request) (Response, error) {
	return Response{}, nil
}

func (provider *flakyBatchProvider) CompleteBatch(_ context.Context, requests []Request) []BatchResult {
	prompts := make([]string, len(requests))
	results := make([]BatchResult, len(requests))
	for index, req := range requests {
		prompts[index] = req.Prompt
		switch req.Prompt {
		case "timeout":
			results[index].Err = ErrProviderTimeout
		case "fatal":
			results[index].Err = ErrProviderAuth
		default:
			results[index].Response = Response{Content: req.Prompt}
		}
	}
	provider.attempts = append(provider.attempts, prompts)
	return results
}

func TestRetryBatchRepeatsOnlyRetryableRequests(t *testing.T) {
	inner := &flakyBatchProvider{}
	wrapped := WithRetry(inner, 2, time.Millisecond).(BatchProvider)

	results := wrapped.CompleteBatch(context.Background(), batchRequests("ok", "timeout", "fatal"))

	if len(inner.attempts) != 3 || len(inner.attempts[1]) != 1 || inner.attempts[1][0] != "timeout" {
		t.Fatalf("attempts: %v", inner.attempts)
	}
	if results[0].Err != nil || !errors.Is(results[1].Err, ErrAllAttemptsFailed) || !errors.Is(results[2].Err, ErrProviderAuth) {
		t.Fatalf("results: %v", results)
	}
}

func TestUsageBatchRecordsOneEntryPerRequest(t *testing.T) {
	recorder := &recorderStub{}
	wrapped := WithUsageRecording(&flakyBatchProvider{}, recorder).(BatchProvider)

	wrapped.CompleteBatch(context.Background(), batchRequests("ok", "fatal"))

	if len(recorder.records) != 2 || !recorder.records[0].Succeeded || recorder.records[1].Succeeded {
		t.Fatalf("records: %v", recorder.records)
	}
}

func TestUsageBatchWithoutInnerBatchRecordsEachComplete(t *testing.T) {
	recorder := &recorderStub{}
	wrapped := WithUsageRecording(&providerStub{}, recorder).(BatchProvider)

	wrapped.CompleteBatch(context.Background(), batchRequests("a", "b", "c"))

	if len(recorder.records) != 3 {
		t.Fatalf("records: %v", recorder.records)
	}
}

type shortBatchProvider struct{ capableProvider }

func (provider *shortBatchProvider) CompleteBatch(context.Context, []Request) []BatchResult {
	return []BatchResult{{Response: Response{Content: "only one"}}}
}

func TestExecuteBatchProviderReturningWrongSizeFailsWithoutPanicAndFallsBack(t *testing.T) {
	broken := &shortBatchProvider{capableProvider{name: "broken"}}
	fallback := &capableProvider{name: "fallback"}

	results := serviceWithChain(broken, fallback).ExecuteBatch(context.Background(), batchRequests("a", "b"))

	if len(results) != 2 || results[0].Response.Content != "fallback:a" || results[1].Response.Content != "fallback:b" {
		t.Fatalf("results: %v", results)
	}
}

func TestWrappersShieldAgainstWrongSizeBatch(t *testing.T) {
	broken := &shortBatchProvider{capableProvider{name: "broken"}}
	wrapped := WithUsageRecording(WithRetry(broken, 1, time.Millisecond), &recorderStub{}).(BatchProvider)

	results := wrapped.CompleteBatch(context.Background(), batchRequests("a", "b"))

	if len(results) != 2 || !errors.Is(results[0].Err, ErrBatchSizeMismatch) || !errors.Is(results[1].Err, ErrBatchSizeMismatch) {
		t.Fatalf("results: %v", results)
	}
}
