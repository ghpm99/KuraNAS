package ai

import (
	"context"
	"fmt"

	"nas-go/api/pkg/applog"
)

// ExecuteBatch serves a list of requests sharing task type and function. Each
// provider of the route (primary, then fallbacks) receives only the requests
// that have not succeeded yet, as one CompleteBatch call when it supports
// batching or as individual Complete calls otherwise. The result has the same
// length and order as requests.
func (s *Service) ExecuteBatch(ctx context.Context, requests []Request) []BatchResult {
	results := make([]BatchResult, len(requests))
	if len(requests) == 0 {
		return results
	}
	if !haveSameTaskAndFunction(requests) {
		return failedBatch(len(requests), ErrMixedBatch)
	}

	pendingIndexes := make([]int, 0, len(requests))
	for index, req := range requests {
		if req.Prompt == "" {
			results[index].Err = ErrEmptyPrompt
			continue
		}
		pendingIndexes = append(pendingIndexes, index)
	}
	if len(pendingIndexes) == 0 {
		return results
	}

	route, err := s.router.Resolve(requests[0].TaskType)
	if err != nil {
		return failedPending(results, pendingIndexes, err)
	}

	providers := providersAccepting(route, functionOf(requests[0]))
	if len(providers) == 0 {
		return failedPending(results, pendingIndexes, ErrNoProviderForFunction)
	}

	taskType := string(requests[0].TaskType)
	for position, provider := range providers {
		pendingRequests := make([]Request, len(pendingIndexes))
		for slot, index := range pendingIndexes {
			pendingRequests[slot] = requests[index]
		}

		providerResults := completeBatchWith(ctx, provider, pendingRequests)

		stillPending := make([]int, 0, len(pendingIndexes))
		for slot, index := range pendingIndexes {
			outcome := providerResults[slot]
			if outcome.Err == nil {
				results[index] = outcome
				continue
			}
			results[index] = BatchResult{Err: wrapProviderFailure(provider, position, outcome.Err)}
			stillPending = append(stillPending, index)
		}

		applog.Info("ai batch processed",
			"task", taskType, "provider", provider.Name(),
			"requests", len(pendingIndexes), "failed", len(stillPending))

		pendingIndexes = stillPending
		if len(pendingIndexes) == 0 {
			return results
		}
	}

	applog.Error("ai batch failed on all providers",
		"task", taskType, "failed", len(pendingIndexes))
	return results
}

func wrapProviderFailure(provider Provider, position int, err error) error {
	if position == 0 {
		return err
	}
	return fmt.Errorf("fallback provider %s failed: %w", provider.Name(), err)
}

func completeBatchWith(ctx context.Context, provider Provider, requests []Request) []BatchResult {
	if batcher, ok := provider.(BatchProvider); ok {
		return completeBatchChecked(ctx, batcher, requests)
	}
	return completeOneByOne(ctx, provider, requests)
}

func completeBatchChecked(ctx context.Context, batcher BatchProvider, requests []Request) []BatchResult {
	batchResults := batcher.CompleteBatch(ctx, requests)
	if len(batchResults) != len(requests) {
		return failedBatch(len(requests), ErrBatchSizeMismatch)
	}
	return batchResults
}

func completeOneByOne(ctx context.Context, provider Provider, requests []Request) []BatchResult {
	results := make([]BatchResult, len(requests))
	for index, req := range requests {
		results[index].Response, results[index].Err = provider.Complete(ctx, req)
	}
	return results
}

func haveSameTaskAndFunction(requests []Request) bool {
	first := requests[0]
	for _, req := range requests[1:] {
		if req.TaskType != first.TaskType || functionOf(req) != functionOf(first) {
			return false
		}
	}
	return true
}

func failedBatch(size int, err error) []BatchResult {
	results := make([]BatchResult, size)
	for index := range results {
		results[index].Err = err
	}
	return results
}

func failedPending(results []BatchResult, pendingIndexes []int, err error) []BatchResult {
	for _, index := range pendingIndexes {
		results[index].Err = err
	}
	return results
}
