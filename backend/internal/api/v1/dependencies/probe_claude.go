package dependencies

import (
	"context"
	"errors"
	"time"

	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/ai/providers/claudecli"
)

type ClaudeSettings struct {
	BinaryPath string
	ConfigDir  string
}

type ClaudeSettingsReader func() ClaudeSettings

type ClaudeVersionReader func(ctx context.Context, settings ClaudeSettings) (string, error)

type ClaudeProbe struct {
	readSettings ClaudeSettingsReader
	readVersion  ClaudeVersionReader
}

func NewClaudeProbe(readSettings ClaudeSettingsReader) *ClaudeProbe {
	return NewClaudeProbeWith(readSettings, readClaudeVersion)
}

func NewClaudeProbeWith(readSettings ClaudeSettingsReader, readVersion ClaudeVersionReader) *ClaudeProbe {
	return &ClaudeProbe{readSettings: readSettings, readVersion: readVersion}
}

func (probe *ClaudeProbe) Name() string {
	return NameClaude
}

func (probe *ClaudeProbe) Detect(ctx context.Context) Detection {
	version, err := probe.readVersion(ctx, probe.readSettings())
	if err == nil {
		return Detection{IsInstalled: true, Version: version}
	}
	isTimeout := errors.Is(err, ai.ErrProviderTimeout) || ctx.Err() != nil
	return Detection{IsInconclusive: isTimeout}
}

func readClaudeVersion(ctx context.Context, settings ClaudeSettings) (string, error) {
	runner := claudecli.NewRunner(claudecli.Config{BinaryPath: settings.BinaryPath, ConfigDir: settings.ConfigDir}, time.Now)
	return runner.Version(ctx)
}
