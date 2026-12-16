package claudecli

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"
)

const (
	helperActiveEnv   = "CLAUDECLI_HELPER_ACTIVE"
	helperScriptEnv   = "CLAUDECLI_HELPER_SCRIPT"
	helperRecordEnv   = "CLAUDECLI_HELPER_RECORD"
	helperStderrEnv   = "CLAUDECLI_HELPER_STDERR"
	helperExitEnv     = "CLAUDECLI_HELPER_EXIT"
	helperHangEnv     = "CLAUDECLI_HELPER_HANG_CHILD_PID_FILE"
	helperConfigProbe = "CLAUDE_CONFIG_DIR"
)

type helperRecord struct {
	Arguments      []string `json:"arguments"`
	Stdin          string   `json:"stdin"`
	WorkingDir     string   `json:"working_dir"`
	WorkingDirKids []string `json:"working_dir_entries"`
	ConfigDir      string   `json:"config_dir"`
	HasConfigDir   bool     `json:"has_config_dir"`
	MCPConfig      string   `json:"mcp_config"`
}

func TestMain(m *testing.M) {
	if os.Getenv(helperActiveEnv) == "1" {
		runHelperProcess()
		return
	}
	os.Exit(m.Run())
}

func runHelperProcess() {
	stdin, _ := io.ReadAll(os.Stdin)
	workingDir, _ := os.Getwd()
	entries, _ := os.ReadDir(workingDir)
	record := helperRecord{Arguments: os.Args[1:], Stdin: string(stdin), WorkingDir: workingDir, WorkingDirKids: []string{}}
	for _, entry := range entries {
		record.WorkingDirKids = append(record.WorkingDirKids, entry.Name())
	}
	record.ConfigDir, record.HasConfigDir = os.LookupEnv(helperConfigProbe)
	record.MCPConfig = readMCPConfigArgument(os.Args[1:])
	if recordPath := os.Getenv(helperRecordEnv); recordPath != "" {
		encoded, _ := json.Marshal(record)
		_ = os.WriteFile(recordPath, encoded, 0o600)
	}
	if childPidFile := os.Getenv(helperHangEnv); childPidFile != "" {
		hangWithChild(childPidFile)
	}
	if script := os.Getenv(helperScriptEnv); script != "" {
		content, _ := os.ReadFile(script)
		os.Stdout.Write(content)
	}
	os.Stderr.WriteString(os.Getenv(helperStderrEnv))
	exitCode, _ := strconv.Atoi(os.Getenv(helperExitEnv))
	os.Exit(exitCode)
}

func readMCPConfigArgument(arguments []string) string {
	for index, argument := range arguments[:max(len(arguments)-1, 0)] {
		if argument != "--mcp-config" {
			continue
		}
		content, _ := os.ReadFile(arguments[index+1])
		return string(content)
	}
	return ""
}

func hangWithChild(childPidFile string) {
	child := exec.Command("sleep", "60")
	_ = child.Start()
	_ = os.WriteFile(childPidFile, []byte(strconv.Itoa(child.Process.Pid)), 0o600)
	time.Sleep(time.Minute)
	os.Exit(0)
}

type helperScenario struct {
	jsonLines string
	stderr    string
	exitCode  int
	extraEnv  []string
}

type helperHarness struct {
	recordPath string
	runner     *Runner
}

func newHelperHarness(t *testing.T, config Config, scenario helperScenario) *helperHarness {
	t.Helper()
	directory := t.TempDir()
	scriptPath := directory + "/script.jsonl"
	if err := os.WriteFile(scriptPath, []byte(scenario.jsonLines), 0o600); err != nil {
		t.Fatal(err)
	}
	harness := &helperHarness{recordPath: directory + "/record.json"}
	environment := append(os.Environ(),
		helperActiveEnv+"=1",
		helperScriptEnv+"="+scriptPath,
		helperRecordEnv+"="+harness.recordPath,
		helperStderrEnv+"="+scenario.stderr,
		helperExitEnv+"="+strconv.Itoa(scenario.exitCode),
	)
	environment = append(environment, scenario.extraEnv...)
	harness.runner = NewRunner(config, time.Now)
	harness.runner.commandFactory = func(ctx context.Context, _ string, arguments []string) *exec.Cmd {
		command := exec.CommandContext(ctx, os.Args[0], arguments...)
		command.Env = environment
		return command
	}
	return harness
}

func (harness *helperHarness) record(t *testing.T) helperRecord {
	t.Helper()
	content, err := os.ReadFile(harness.recordPath)
	if err != nil {
		t.Fatalf("helper did not record its invocation: %v", err)
	}
	var record helperRecord
	if err := json.Unmarshal(content, &record); err != nil {
		t.Fatal(err)
	}
	return record
}
