package claudecli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"nas-go/api/pkg/ai"
)

const (
	maxStreamLineBytes = 4 * 1024 * 1024
	killedPipeGrace    = 2 * time.Second
	mcpConfigFileName  = "mcp-config.json"
	versionTimeout     = 10 * time.Second
)

// RunInput describes one execution of the CLI.
type RunInput struct {
	Prompt           string
	SystemPrompt     string
	MCPConfigJSON    string
	AllowedMCPServer string
	ResumeSessionID  string
	PersistSession   bool
	OnText           func(string) error
}

// RunOutput is what one execution of the CLI produced.
type RunOutput struct {
	FinalText    string
	SessionID    string
	Model        string
	InputTokens  int
	OutputTokens int
}

// Executor runs the CLI once.
type Executor interface {
	Run(ctx context.Context, input RunInput) (RunOutput, error)
}

type commandFactory func(ctx context.Context, binaryPath string, arguments []string) *exec.Cmd

func defaultCommandFactory(ctx context.Context, binaryPath string, arguments []string) *exec.Cmd {
	return exec.CommandContext(ctx, binaryPath, arguments...)
}

// Runner executes the Claude Code CLI as a child process.
type Runner struct {
	config         Config
	now            func() time.Time
	commandFactory commandFactory
}

// NewRunner builds a Runner; now is used to resolve quota reset times.
func NewRunner(config Config, now func() time.Time) *Runner {
	return &Runner{config: config.withDefaults(), now: now, commandFactory: defaultCommandFactory}
}

func (runner *Runner) Run(ctx context.Context, input RunInput) (RunOutput, error) {
	runContext, cancelRun := context.WithTimeout(ctx, runner.config.Timeout)
	defer cancelRun()

	workingDir, err := os.MkdirTemp("", "kuranas-claude-cli-")
	if err != nil {
		return RunOutput{}, fmt.Errorf("%w: create working directory: %w", ErrRunFailed, err)
	}
	defer os.RemoveAll(workingDir)

	mcpConfigPath, err := writeMCPConfig(workingDir, input.MCPConfigJSON)
	if err != nil {
		return RunOutput{}, err
	}

	command := runner.prepareCommand(runContext, input, workingDir, mcpConfigPath)
	stdout, err := command.StdoutPipe()
	if err != nil {
		return RunOutput{}, fmt.Errorf("%w: stdout pipe: %w", ErrRunFailed, err)
	}
	var stderr limitedBuffer
	command.Stderr = &stderr

	if err := command.Start(); err != nil {
		return RunOutput{}, classifyStartError(err)
	}

	accumulator := &streamAccumulator{onText: input.OnText}
	readErr := readStream(stdout, accumulator)
	if readErr != nil {
		cancelRun()
	}
	waitErr := command.Wait()

	if readErr != nil {
		return RunOutput{}, readErr
	}
	if runContext.Err() != nil {
		return RunOutput{}, ai.ClassifyTransportError(runContext, runContext.Err())
	}
	return runner.buildOutput(accumulator, waitErr, stderr.String())
}

// Version runs `<binary> --version`, which consumes no quota, and returns the
// first output line. A missing binary yields ErrBinaryNotFound.
func (runner *Runner) Version(ctx context.Context) (string, error) {
	versionContext, cancelVersion := context.WithTimeout(ctx, versionTimeout)
	defer cancelVersion()

	command := runner.commandFactory(versionContext, runner.config.BinaryPath, []string{"--version"})
	command.Env = append(baseEnvironment(command), configDirEnvironment(runner.config.ConfigDir)...)
	command.WaitDelay = killedPipeGrace
	output, err := command.Output()
	if err != nil {
		return "", classifyVersionError(versionContext, err)
	}
	return firstLineOf(string(output)), nil
}

func classifyVersionError(versionContext context.Context, err error) error {
	if versionContext.Err() != nil {
		return ai.ClassifyTransportError(versionContext, versionContext.Err())
	}
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return ErrBinaryNotFound
	}
	return fmt.Errorf("%w: version: %w", ErrRunFailed, err)
}

func firstLineOf(text string) string {
	firstLine, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(firstLine)
}

func writeMCPConfig(workingDir string, mcpConfigJSON string) (string, error) {
	if mcpConfigJSON == "" {
		return "", nil
	}
	mcpConfigPath := filepath.Join(workingDir, mcpConfigFileName)
	if err := os.WriteFile(mcpConfigPath, []byte(mcpConfigJSON), 0o600); err != nil {
		return "", fmt.Errorf("%w: write mcp config: %w", ErrRunFailed, err)
	}
	return mcpConfigPath, nil
}

func (runner *Runner) prepareCommand(ctx context.Context, input RunInput, workingDir string, mcpConfigPath string) *exec.Cmd {
	command := runner.commandFactory(ctx, runner.config.BinaryPath, buildArguments(runner.config, input, mcpConfigPath))
	command.Dir = workingDir
	command.Stdin = strings.NewReader(input.Prompt)
	command.Env = append(baseEnvironment(command), configDirEnvironment(runner.config.ConfigDir)...)
	command.WaitDelay = killedPipeGrace
	configureProcessTree(command)
	return command
}

func baseEnvironment(command *exec.Cmd) []string {
	if command.Env != nil {
		return command.Env
	}
	return os.Environ()
}

func configDirEnvironment(configDir string) []string {
	if configDir == "" {
		return nil
	}
	return []string{"CLAUDE_CONFIG_DIR=" + configDir}
}

func classifyStartError(err error) error {
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return ErrBinaryNotFound
	}
	return fmt.Errorf("%w: start process: %w", ErrRunFailed, err)
}

func readStream(stdout io.Reader, accumulator *streamAccumulator) error {
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), maxStreamLineBytes)
	for scanner.Scan() {
		if err := accumulator.consume(scanner.Bytes()); err != nil {
			return err
		}
	}
	_, _ = io.Copy(io.Discard, stdout)
	return nil
}

func (runner *Runner) buildOutput(accumulator *streamAccumulator, waitErr error, stderrText string) (RunOutput, error) {
	exitCode := exitCodeOf(waitErr)
	if accumulator.hasResult && accumulator.isError {
		return RunOutput{}, classifyFailure(accumulator.resolvedFinalText()+"\n"+stderrText, accumulator.subtype, exitCode, runner.now())
	}
	if !accumulator.hasResult && waitErr != nil {
		return RunOutput{}, classifyFailure(stderrText, "", exitCode, runner.now())
	}
	if !accumulator.hasResult {
		return RunOutput{}, fmt.Errorf("%w: no result event exit_code=%d", ErrRunFailed, exitCode)
	}
	return RunOutput{
		FinalText:    accumulator.resolvedFinalText(),
		SessionID:    accumulator.sessionID,
		Model:        accumulator.model,
		InputTokens:  accumulator.inputTokens,
		OutputTokens: accumulator.outputTokens,
	}, nil
}

func exitCodeOf(waitErr error) int {
	if waitErr == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}
