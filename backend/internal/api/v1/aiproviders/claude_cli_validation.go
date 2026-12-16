package aiproviders

import (
	"errors"
	"slices"

	"nas-go/api/pkg/ai"
)

const (
	DefaultClaudeCLIBinaryPath     = "claude"
	DefaultClaudeCLIBatchSize      = 25
	DefaultClaudeCLITimeoutSeconds = 600

	minClaudeCLIBatchSize      = 1
	maxClaudeCLIBatchSize      = 100
	minClaudeCLITimeoutSeconds = 30
	maxClaudeCLITimeoutSeconds = 3600
)

var (
	ErrClaudeCLIInvalidBatchSize = errors.New("claude_cli batch size out of range")
	ErrClaudeCLIInvalidTimeout   = errors.New("claude_cli timeout out of range")
	ErrClaudeCLIInvalidFunction  = errors.New("claude_cli function not allowed")
)

var claudeCLIEligibleFunctions = []string{
	ai.FunctionImageClassification,
	ai.FunctionMusicArtistClusters,
	ai.FunctionSearchExpansion,
	ai.FunctionAssistantChat,
	ai.FunctionAssistantAgent,
	ai.FunctionAnalyticsInsights,
}

func defaultClaudeCLIFunctions() []string {
	return []string{
		ai.FunctionImageClassification,
		ai.FunctionMusicArtistClusters,
		ai.FunctionAssistantChat,
		ai.FunctionAssistantAgent,
	}
}

func validateClaudeCLIParams(params ProviderParams) error {
	if params.BatchSize != 0 && (params.BatchSize < minClaudeCLIBatchSize || params.BatchSize > maxClaudeCLIBatchSize) {
		return ErrClaudeCLIInvalidBatchSize
	}
	if params.TimeoutSeconds != 0 && (params.TimeoutSeconds < minClaudeCLITimeoutSeconds || params.TimeoutSeconds > maxClaudeCLITimeoutSeconds) {
		return ErrClaudeCLIInvalidTimeout
	}
	for _, function := range params.AllowedFunctions {
		if !slices.Contains(claudeCLIEligibleFunctions, function) {
			return ErrClaudeCLIInvalidFunction
		}
	}
	return nil
}
