package ai

import (
	"context"
	"errors"
	"time"

	"nas-go/api/pkg/applog"
)

const (
	FunctionImageClassification = "image_classification"
	FunctionMusicArtistClusters = "music_artist_clusters"
	FunctionSearchExpansion     = "search_expansion"
	FunctionAssistantChat       = "assistant_chat"
	FunctionAssistantAgent      = "assistant_agent"
	FunctionEmailClassification = "email_classification"
	FunctionEmailSummary        = "email_summary"
	FunctionAnalyticsInsights   = "analytics_insights"
	FunctionUnspecified         = "unspecified"
)

// UsageRecord is one provider call as persisted for usage accounting. Token
// counts are nil when the provider did not report them.
type UsageRecord struct {
	Provider     string
	Function     string
	Succeeded    bool
	InputTokens  *int
	OutputTokens *int
	Latency      time.Duration
}

// UsageRecorder persists one UsageRecord. Implementations may fail; callers
// of the recording provider never see that failure.
type UsageRecorder interface {
	RecordUsage(ctx context.Context, record UsageRecord) error
}

type usageRecordingProvider struct {
	inner    Provider
	recorder UsageRecorder
}

// WithUsageRecording wraps a provider so every Complete and CompleteStream
// call is recorded with its provider, function, outcome, tokens and latency.
// A recording failure is logged and never fails the call. A nil recorder
// returns the provider unwrapped.
func WithUsageRecording(inner Provider, recorder UsageRecorder) Provider {
	if recorder == nil {
		return inner
	}
	return &usageRecordingProvider{inner: inner, recorder: recorder}
}

func (p *usageRecordingProvider) Name() string { return p.inner.Name() }

func (p *usageRecordingProvider) Complete(ctx context.Context, req Request) (Response, error) {
	started := time.Now()
	resp, err := p.inner.Complete(ctx, req)
	p.record(ctx, req, resp, err, time.Since(started))
	return resp, err
}

func (p *usageRecordingProvider) AcceptsFunction(function string) bool {
	return providerAcceptsFunction(p.inner, function)
}

// CompleteBatch records one usage entry per request, all carrying the latency
// of the whole batch. When the wrapped provider cannot batch, each request goes
// through Complete and is recorded individually.
func (p *usageRecordingProvider) CompleteBatch(ctx context.Context, requests []Request) []BatchResult {
	batcher, ok := p.inner.(BatchProvider)
	if !ok {
		return completeOneByOne(ctx, p, requests)
	}

	started := time.Now()
	results := completeBatchChecked(ctx, batcher, requests)
	latency := time.Since(started)
	for index, req := range requests {
		p.record(ctx, req, results[index].Response, results[index].Err, latency)
	}
	return results
}

func (p *usageRecordingProvider) CompleteStream(ctx context.Context, req Request, onChunk StreamFunc) (Response, error) {
	streamer, ok := p.inner.(StreamingProvider)
	if !ok {
		return Response{}, ErrStreamingUnsupported
	}
	started := time.Now()
	resp, err := streamer.CompleteStream(ctx, req, onChunk)
	if errors.Is(err, ErrStreamingUnsupported) {
		return resp, err
	}
	p.record(ctx, req, resp, err, time.Since(started))
	return resp, err
}

func (p *usageRecordingProvider) record(ctx context.Context, req Request, resp Response, callErr error, latency time.Duration) {
	record := UsageRecord{
		Provider:     p.inner.Name(),
		Function:     functionOf(req),
		Succeeded:    callErr == nil,
		InputTokens:  reportedTokens(resp.TokensUsed.PromptTokens),
		OutputTokens: reportedTokens(resp.TokensUsed.CompletionTokens),
		Latency:      latency,
	}
	if err := p.recorder.RecordUsage(context.WithoutCancel(ctx), record); err != nil {
		applog.Warn("ai usage recording failed",
			"provider", record.Provider, "function", record.Function, "error", err.Error())
	}
}

func functionOf(req Request) string {
	if req.Function == "" {
		return FunctionUnspecified
	}
	return req.Function
}

func reportedTokens(count int) *int {
	if count <= 0 {
		return nil
	}
	return &count
}

// Unwrap returns the provider wrapped by the usage recording.
func (p *usageRecordingProvider) Unwrap() Provider { return p.inner }
