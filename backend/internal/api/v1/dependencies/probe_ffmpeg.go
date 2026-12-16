package dependencies

import (
	"context"
	"os/exec"
	"strings"
)

const ffmpegBinaryName = "ffmpeg"

type CommandRunner func(ctx context.Context, name string, args ...string) ([]byte, error)

type FfmpegProbe struct {
	lookPath func(file string) (string, error)
	run      CommandRunner
}

func NewFfmpegProbe() *FfmpegProbe {
	return &FfmpegProbe{lookPath: exec.LookPath, run: runCommand}
}

func NewFfmpegProbeWith(lookPath func(file string) (string, error), run CommandRunner) *FfmpegProbe {
	return &FfmpegProbe{lookPath: lookPath, run: run}
}

func (probe *FfmpegProbe) Name() string {
	return NameFfmpeg
}

func (probe *FfmpegProbe) Detect(ctx context.Context) Detection {
	binaryPath, err := probe.lookPath(ffmpegBinaryName)
	if err != nil {
		return Detection{}
	}
	versionOutput, err := probe.run(ctx, binaryPath, "-version")
	if err != nil {
		return Detection{IsInconclusive: ctx.Err() != nil}
	}
	return Detection{IsInstalled: true, Version: ParseFfmpegVersion(string(versionOutput))}
}

// ParseFfmpegVersion extracts the version token from the first line of
// `ffmpeg -version`, dropping the "n" prefix of git release tags. It returns
// "" when the line has no recognizable version.
func ParseFfmpegVersion(versionOutput string) string {
	firstLine, _, _ := strings.Cut(versionOutput, "\n")
	tokens := strings.Fields(firstLine)
	if len(tokens) < 3 || tokens[1] != "version" {
		return ""
	}
	return trimGitTagPrefix(tokens[2])
}

func trimGitTagPrefix(version string) string {
	if len(version) > 1 && version[0] == 'n' && version[1] >= '0' && version[1] <= '9' {
		return version[1:]
	}
	return version
}

func runCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).Output()
}
