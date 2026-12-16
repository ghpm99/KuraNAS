package claudecli

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestRunnerVersionReturnsFirstLine(t *testing.T) {
	harness := newHelperHarness(t, Config{}, helperScenario{jsonLines: "  2.1.0 (Claude Code)  \nsecond line\n"})

	version, err := harness.runner.Version(context.Background())

	if err != nil {
		t.Fatal(err)
	}
	if version != "2.1.0 (Claude Code)" {
		t.Fatalf("unexpected version %q", version)
	}
	if record := harness.record(t); !slices.Equal(record.Arguments, []string{"--version"}) {
		t.Fatalf("unexpected arguments %v", record.Arguments)
	}
}

func TestRunnerVersionMissingBinary(t *testing.T) {
	runner := NewRunner(Config{BinaryPath: "/nonexistent/claude-binary"}, nil)

	_, err := runner.Version(context.Background())

	if !errors.Is(err, ErrBinaryNotFound) {
		t.Fatalf("expected ErrBinaryNotFound, got %v", err)
	}
}

func TestRunnerVersionPassesConfigDir(t *testing.T) {
	harness := newHelperHarness(t, Config{ConfigDir: "/tmp/claude-config-test"}, helperScenario{jsonLines: "2.1.0\n"})

	if _, err := harness.runner.Version(context.Background()); err != nil {
		t.Fatal(err)
	}

	record := harness.record(t)
	if !record.HasConfigDir || record.ConfigDir != "/tmp/claude-config-test" {
		t.Fatalf("config dir not forwarded: %+v", record)
	}
}

func TestRunnerVersionFailedExit(t *testing.T) {
	harness := newHelperHarness(t, Config{}, helperScenario{exitCode: 3})

	_, err := harness.runner.Version(context.Background())

	if !errors.Is(err, ErrRunFailed) {
		t.Fatalf("expected ErrRunFailed, got %v", err)
	}
}
