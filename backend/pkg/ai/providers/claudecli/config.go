package claudecli

import "time"

const (
	defaultBinaryPath = "claude"
	defaultTimeout    = 10 * time.Minute
	providerName      = "claude_cli"
	defaultBatchSize  = 25
)

// Config holds the settings of the Claude Code CLI provider.
type Config struct {
	BinaryPath       string
	ConfigDir        string
	Model            string
	Timeout          time.Duration
	BatchSize        int
	AllowedFunctions []string
}

func (config Config) withDefaults() Config {
	if config.BinaryPath == "" {
		config.BinaryPath = defaultBinaryPath
	}
	if config.Timeout <= 0 {
		config.Timeout = defaultTimeout
	}
	if config.BatchSize <= 0 {
		config.BatchSize = defaultBatchSize
	}
	return config
}
