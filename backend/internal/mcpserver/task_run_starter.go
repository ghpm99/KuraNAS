package mcpserver

import (
	"encoding/json"
	"strconv"
	"time"

	"nas-go/api/pkg/ai/providers/claudecli"
)

type taskPayload struct {
	tasks []claudecli.TaskSpec
	nonce string
}

type registryTaskRun struct {
	run           *Run
	mcpConfigJSON string
	end           func()
}

func (taskRun *registryTaskRun) MCPConfigJSON() string { return taskRun.mcpConfigJSON }

func (taskRun *registryTaskRun) Results() map[string]json.RawMessage { return taskRun.run.Results() }

func (taskRun *registryTaskRun) End() { taskRun.end() }

// TaskRunStarter adapts the Registry to claudecli.TaskRunStarter: the context
// of the run is the AI function and its tasks are indexed by "0".."N-1".
type TaskRunStarter struct {
	registry *Registry
	baseURL  string
}

func NewTaskRunStarter(registry *Registry, baseURL string) *TaskRunStarter {
	return &TaskRunStarter{registry: registry, baseURL: baseURL}
}

func (starter *TaskRunStarter) StartTaskRun(function string, tasks []claudecli.TaskSpec, ttl time.Duration) (claudecli.TaskRun, error) {
	taskIDs := make([]string, len(tasks))
	for position := range tasks {
		taskIDs[position] = strconv.Itoa(position)
	}
	run, endRun := starter.registry.Start(function, taskIDs, taskPayload{tasks: tasks, nonce: newRunID()[:nonceLength]}, ttl)
	mcpConfigJSON, err := CLIConfigJSON(starter.baseURL, run.ID())
	if err != nil {
		endRun()
		return nil, err
	}
	return &registryTaskRun{run: run, mcpConfigJSON: mcpConfigJSON, end: endRun}, nil
}
