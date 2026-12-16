package ai

import "context"

// Provider abstracts a single AI model/provider integration.
// Each implementation encapsulates the HTTP communication,
// request/response mapping, and authentication for one provider.
type Provider interface {
	Complete(ctx context.Context, req Request) (Response, error)
	Name() string
}

// ServiceInterface is the main entry point for AI operations.
// Other services in the application depend on this interface,
// never on concrete providers.
type ServiceInterface interface {
	Execute(ctx context.Context, req Request) (Response, error)
}

// StreamFunc receives incremental content chunks as the model produces them.
// Returning an error aborts the generation.
type StreamFunc func(chunk string) error

// StreamingProvider is the optional capability a Provider exposes when it can
// emit content incrementally. Providers that do not implement it are driven via
// Complete and their output is delivered as a single chunk.
type StreamingProvider interface {
	CompleteStream(ctx context.Context, req Request, onChunk StreamFunc) (Response, error)
}

// StreamingServiceInterface is the optional streaming capability of a service.
// The Manager and the default Service both implement it; consumers type-assert
// to it and fall back to Execute when it is absent.
type StreamingServiceInterface interface {
	ServiceInterface
	ExecuteStream(ctx context.Context, req Request, onChunk StreamFunc) (Response, error)
}

// BatchResult is the outcome of one request inside a batch.
type BatchResult struct {
	Response Response
	Err      error
}

// BatchProvider is the optional capability of a provider that serves a list of
// requests of the same function at once. The returned slice has the same length
// and order as requests.
type BatchProvider interface {
	CompleteBatch(ctx context.Context, requests []Request) []BatchResult
}

// FunctionFilter is the optional capability of a provider that serves only some
// functions (Request.Function). A provider without it accepts every function.
type FunctionFilter interface {
	AcceptsFunction(function string) bool
}

// BatchServiceInterface is the optional batch capability of a service.
type BatchServiceInterface interface {
	ServiceInterface
	ExecuteBatch(ctx context.Context, requests []Request) []BatchResult
}
