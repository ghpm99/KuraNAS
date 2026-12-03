package ai

import (
	"context"
	"errors"
	"testing"
	"time"
)

type recorderStub struct {
	records []UsageRecord
	err     error
}

func (stub *recorderStub) RecordUsage(_ context.Context, record UsageRecord) error {
	stub.records = append(stub.records, record)
	return stub.err
}

type providerStub struct {
	response Response
	err      error
	delay    time.Duration
}

func (stub *providerStub) Name() string { return "stub" }

func (stub *providerStub) Complete(_ context.Context, _ Request) (Response, error) {
	time.Sleep(stub.delay)
	return stub.response, stub.err
}

func TestUsageRecordingProviderRecordsSuccess(t *testing.T) {
	recorder := &recorderStub{}
	provider := WithUsageRecording(&providerStub{
		response: Response{TokensUsed: TokenUsage{PromptTokens: 10, CompletionTokens: 4, TotalTokens: 14}},
		delay:    5 * time.Millisecond,
	}, recorder)

	if _, err := provider.Complete(context.Background(), Request{Function: FunctionEmailSummary}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(recorder.records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(recorder.records))
	}
	record := recorder.records[0]
	if record.Provider != "stub" || record.Function != FunctionEmailSummary || !record.Succeeded {
		t.Fatalf("unexpected record %+v", record)
	}
	if record.InputTokens == nil || *record.InputTokens != 10 || record.OutputTokens == nil || *record.OutputTokens != 4 {
		t.Fatalf("unexpected tokens %+v", record)
	}
	if record.Latency < 5*time.Millisecond {
		t.Fatalf("expected latency >= 5ms, got %s", record.Latency)
	}
}

func TestUsageRecordingProviderRecordsFailureWithoutTokens(t *testing.T) {
	recorder := &recorderStub{}
	callErr := errors.New("provider down")
	provider := WithUsageRecording(&providerStub{err: callErr}, recorder)

	_, err := provider.Complete(context.Background(), Request{})
	if !errors.Is(err, callErr) {
		t.Fatalf("expected provider error, got %v", err)
	}

	record := recorder.records[0]
	if record.Succeeded || record.InputTokens != nil || record.OutputTokens != nil {
		t.Fatalf("unexpected record %+v", record)
	}
	if record.Function != FunctionUnspecified {
		t.Fatalf("expected unspecified function, got %q", record.Function)
	}
}

func TestUsageRecordingProviderSwallowsRecorderError(t *testing.T) {
	recorder := &recorderStub{err: errors.New("db down")}
	provider := WithUsageRecording(&providerStub{response: Response{Content: "ok"}}, recorder)

	resp, err := provider.Complete(context.Background(), Request{})
	if err != nil || resp.Content != "ok" {
		t.Fatalf("recording failure must not affect the call, got %+v, %v", resp, err)
	}
}

func TestWithUsageRecordingNilRecorderReturnsInner(t *testing.T) {
	inner := &providerStub{}
	if WithUsageRecording(inner, nil) != Provider(inner) {
		t.Fatalf("expected inner provider unchanged")
	}
}

func TestUsageRecordingProviderStreamUnsupportedIsNotRecorded(t *testing.T) {
	recorder := &recorderStub{}
	provider := WithUsageRecording(&providerStub{}, recorder).(StreamingProvider)

	_, err := provider.CompleteStream(context.Background(), Request{}, func(string) error { return nil })
	if !errors.Is(err, ErrStreamingUnsupported) {
		t.Fatalf("expected streaming unsupported, got %v", err)
	}
	if len(recorder.records) != 0 {
		t.Fatalf("expected no record, got %d", len(recorder.records))
	}
}
