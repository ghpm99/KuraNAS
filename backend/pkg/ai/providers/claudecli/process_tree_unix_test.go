//go:build !windows

package claudecli

import (
	"context"
	"errors"
	"nas-go/api/pkg/ai"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func readPid(t *testing.T, pidFile string) int {
	t.Helper()
	content, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("child pid not recorded: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil {
		t.Fatal(err)
	}
	return pid
}

func isProcessAlive(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	status, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return true
	}
	fields := strings.Fields(string(status))
	return len(fields) < 3 || fields[2] != "Z"
}

func waitUntilGone(pid int, limit time.Duration) bool {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if !isProcessAlive(pid) {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return !isProcessAlive(pid)
}

func TestRunnerTimeoutKillsProcessTree(t *testing.T) {
	childPidFile := t.TempDir() + "/child.pid"
	harness := newHelperHarness(t, Config{Timeout: 1500 * time.Millisecond}, helperScenario{
		extraEnv: []string{helperHangEnv + "=" + childPidFile},
	})

	startedAt := time.Now()
	_, err := harness.runner.Run(context.Background(), RunInput{Prompt: "p"})
	if !errors.Is(err, ai.ErrProviderTimeout) {
		t.Fatalf("expected ErrProviderTimeout, got %v", err)
	}
	if elapsed := time.Since(startedAt); elapsed > 10*time.Second {
		t.Fatalf("timeout took too long: %v", elapsed)
	}

	childPid := readPid(t, childPidFile)
	if !waitUntilGone(childPid, 3*time.Second) {
		_ = syscall.Kill(childPid, syscall.SIGKILL)
		t.Fatalf("child process %d survived the timeout", childPid)
	}
}
