package dependencies

import (
	"context"
	"errors"
	"testing"
)

func TestParseFfmpegVersion(t *testing.T) {
	cases := map[string]string{
		"ffmpeg version 6.1.1-3ubuntu5 Copyright (c) 2000-2023\nbuilt with gcc": "6.1.1-3ubuntu5",
		"ffmpeg version 7.1-full_build-www.gyan.dev Copyright (c) 2000-2024":    "7.1-full_build-www.gyan.dev",
		"ffmpeg version n7.1 Copyright (c) 2000-2024":                           "7.1",
		"ffmpeg version N-12345-gabc Copyright":                                 "N-12345-gabc",
		"":                                                                      "",
		"something unexpected":                                                  "",
	}
	for firstLine, expectedVersion := range cases {
		if got := ParseFfmpegVersion(firstLine); got != expectedVersion {
			t.Errorf("ParseFfmpegVersion(%q) = %q, want %q", firstLine, got, expectedVersion)
		}
	}
}

func TestFfmpegProbeDetect(t *testing.T) {
	foundPath := func(string) (string, error) { return "/usr/bin/ffmpeg", nil }
	missingPath := func(string) (string, error) { return "", errors.New("not found") }
	runOk := func(context.Context, string, ...string) ([]byte, error) {
		return []byte("ffmpeg version 7.1.1-x Copyright"), nil
	}
	runFails := func(context.Context, string, ...string) ([]byte, error) { return nil, errors.New("boom") }

	if got := NewFfmpegProbeWith(foundPath, runOk).Detect(context.Background()); !got.IsInstalled || got.Version != "7.1.1-x" {
		t.Errorf("installed probe = %+v", got)
	}
	if got := NewFfmpegProbeWith(missingPath, runOk).Detect(context.Background()); got.IsInstalled || got.Version != "" {
		t.Errorf("missing probe = %+v", got)
	}
	if got := NewFfmpegProbeWith(foundPath, runFails).Detect(context.Background()); got.IsInstalled {
		t.Errorf("failing run probe = %+v", got)
	}
}

func TestFfmpegProbeName(t *testing.T) {
	if NewFfmpegProbe().Name() != NameFfmpeg {
		t.Error("unexpected name")
	}
}

func TestFfmpegProbeDetectTimeoutIsInconclusive(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	probe := NewFfmpegProbeWith(
		func(string) (string, error) { return "/usr/bin/ffmpeg", nil },
		func(context.Context, string, ...string) ([]byte, error) { return nil, ctx.Err() },
	)

	detection := probe.Detect(ctx)

	if detection.IsInstalled || !detection.IsInconclusive {
		t.Fatalf("expected inconclusive, got %+v", detection)
	}
}

func TestFfmpegProbeDetectMissingBinaryIsConclusive(t *testing.T) {
	probe := NewFfmpegProbeWith(
		func(string) (string, error) { return "", errors.New("not found") },
		nil,
	)

	detection := probe.Detect(context.Background())

	if detection.IsInstalled || detection.IsInconclusive {
		t.Fatalf("expected conclusive not installed, got %+v", detection)
	}
}
