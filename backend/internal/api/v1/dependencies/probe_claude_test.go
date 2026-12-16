package dependencies

import (
	"context"
	"errors"
	"testing"

	"nas-go/api/pkg/ai/providers/claudecli"
)

func TestClaudeProbeInstalledWithVersionAndSettings(t *testing.T) {
	var receivedSettings ClaudeSettings
	probe := NewClaudeProbeWith(
		func() ClaudeSettings { return ClaudeSettings{BinaryPath: "/opt/claude", ConfigDir: "/cfg"} },
		func(_ context.Context, settings ClaudeSettings) (string, error) {
			receivedSettings = settings
			return "2.1.0 (Claude Code)", nil
		},
	)

	detection := probe.Detect(context.Background())

	if !detection.IsInstalled || detection.Version != "2.1.0 (Claude Code)" {
		t.Fatalf("unexpected detection %+v", detection)
	}
	if receivedSettings.BinaryPath != "/opt/claude" || receivedSettings.ConfigDir != "/cfg" {
		t.Fatalf("settings not forwarded: %+v", receivedSettings)
	}
	if probe.Name() != NameClaude || NameClaude != "claude" {
		t.Fatalf("unexpected name %q", probe.Name())
	}
}

func TestClaudeProbeNotInstalledIsNotAnError(t *testing.T) {
	probe := NewClaudeProbeWith(
		func() ClaudeSettings { return ClaudeSettings{} },
		func(context.Context, ClaudeSettings) (string, error) { return "", claudecli.ErrBinaryNotFound },
	)

	detection := probe.Detect(context.Background())

	if detection.IsInstalled || detection.IsInconclusive {
		t.Fatalf("unexpected detection %+v", detection)
	}
}

func TestClaudeProbeFailureIsNotInstalled(t *testing.T) {
	probe := NewClaudeProbeWith(
		func() ClaudeSettings { return ClaudeSettings{} },
		func(context.Context, ClaudeSettings) (string, error) { return "", errors.New("boom") },
	)

	if detection := probe.Detect(context.Background()); detection.IsInstalled {
		t.Fatalf("unexpected detection %+v", detection)
	}
}

func TestClaudeProbeCancelledContextIsInconclusive(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	probe := NewClaudeProbeWith(
		func() ClaudeSettings { return ClaudeSettings{} },
		func(context.Context, ClaudeSettings) (string, error) { return "", errors.New("killed") },
	)

	if detection := probe.Detect(ctx); !detection.IsInconclusive {
		t.Fatalf("expected inconclusive, got %+v", detection)
	}
}
