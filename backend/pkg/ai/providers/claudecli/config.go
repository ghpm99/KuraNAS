package claudecli

import "time"

const (
	defaultBinaryPath = "claude"
	defaultTimeout    = 10 * time.Minute
	providerName      = "claude_cli"
)

// Config holds the settings of the Claude Code CLI provider.
type Config struct {
	BinaryPath       string
	ConfigDir        string
	Model            string
	Timeout          time.Duration
	AllowedFunctions []string
}

func (config Config) withDefaults() Config {
	if config.BinaryPath == "" {
		config.BinaryPath = defaultBinaryPath
	}
	if config.Timeout <= 0 {
		config.Timeout = defaultTimeout
	}
	return config
}
