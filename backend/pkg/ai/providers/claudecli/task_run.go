package claudecli

import (
	"encoding/json"
	"time"
)

const MCPServerName = "kuranas"

// TaskSpec is one AI request exposed to the CLI as a task it fetches and answers
// through the MCP server. Images are base64-encoded PNGs.
type TaskSpec struct {
	Instructions string
	Input        string
	Images       []string
}

// TaskRunStarter opens an MCP-backed run for the tasks of one AI function.
type TaskRunStarter interface {
	StartTaskRun(function string, tasks []TaskSpec, ttl time.Duration) (TaskRun, error)
}

// TaskRun is the live MCP run of one CLI execution. Results are the validated
// answers by task id ("0".."N-1"); End must be called when the execution ends.
type TaskRun interface {
	MCPConfigJSON() string
	Results() map[string]json.RawMessage
	End()
}
