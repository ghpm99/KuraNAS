package mcpserver

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	nonceLength = 16
	imageMIME   = "image/png"
)

var errTaskNotInRun = errors.New("task id is not part of this run")

// ResultValidator refuses a result that does not satisfy the AI function contract.
type ResultValidator func(result json.RawMessage) error

// TaskToolset serves the generic get_task, submit_result and list_tasks tools
// of one AI function, validating every result with that function's validator.
type TaskToolset struct {
	function  string
	validator ResultValidator
}

func NewTaskToolset(function string, validator ResultValidator) *TaskToolset {
	return &TaskToolset{function: function, validator: validator}
}

func (toolset *TaskToolset) ContextName() string { return toolset.function }

type taskIDInput struct {
	ID string `json:"id" jsonschema:"task id returned by list_tasks or given in the prompt"`
}

type submitResultInput struct {
	ID     string `json:"id" jsonschema:"task id"`
	Result any    `json:"result" jsonschema:"the JSON answer for the task, as an object or as a JSON string"`
}

type noInput struct{}

func (toolset *TaskToolset) Register(server *mcp.Server, run *Run) {
	payload, isTaskPayload := run.Payload().(taskPayload)
	if !isTaskPayload {
		return
	}
	mcp.AddTool(server, &mcp.Tool{Name: "get_task", Description: "Get the instructions, input data and images of one task."},
		func(_ context.Context, _ *mcp.CallToolRequest, input taskIDInput) (*mcp.CallToolResult, any, error) {
			return getTask(payload, input.ID), nil, nil
		})
	mcp.AddTool(server, &mcp.Tool{Name: "submit_result", Description: "Submit the JSON answer of one task. It is validated and refused with a reason when invalid."},
		func(_ context.Context, _ *mcp.CallToolRequest, input submitResultInput) (*mcp.CallToolResult, any, error) {
			return toolset.submitResult(run, payload, input), nil, nil
		})
	mcp.AddTool(server, &mcp.Tool{Name: "list_tasks", Description: "List the ids of the tasks that still have no accepted result."},
		func(_ context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, any, error) {
			return textResult(strings.Join(pendingTaskIDs(payload, run), ", ")), nil, nil
		})
}

func getTask(payload taskPayload, taskID string) *mcp.CallToolResult {
	position, err := taskPosition(payload, taskID)
	if err != nil {
		return errorResult(err.Error())
	}
	task := payload.tasks[position]
	content := []mcp.Content{&mcp.TextContent{Text: "Instructions:\n" + task.Instructions + "\n\nInput:\n" + fenceInput(task.Input, payload.nonce)}}
	for _, encodedImage := range task.Images {
		imageBytes, err := base64.StdEncoding.DecodeString(encodedImage)
		if err != nil {
			return errorResult("task image is not valid base64")
		}
		content = append(content, &mcp.ImageContent{Data: imageBytes, MIMEType: imageMIME})
	}
	return &mcp.CallToolResult{Content: content}
}

func (toolset *TaskToolset) submitResult(run *Run, payload taskPayload, input submitResultInput) *mcp.CallToolResult {
	if _, err := taskPosition(payload, input.ID); err != nil {
		return errorResult(err.Error())
	}
	resultJSON, err := normalizeResult(input.Result)
	if err != nil {
		return errorResult(err.Error())
	}
	if err := toolset.validator(resultJSON); err != nil {
		return errorResult("result refused: " + err.Error())
	}
	if err := run.Submit(input.ID, resultJSON); err != nil {
		return errorResult(err.Error())
	}
	return textResult("accepted")
}

func normalizeResult(submitted any) (json.RawMessage, error) {
	if text, isText := submitted.(string); isText && json.Valid([]byte(text)) {
		return json.RawMessage(text), nil
	}
	encoded, err := json.Marshal(submitted)
	if err != nil {
		return nil, fmt.Errorf("result is not valid JSON: %w", err)
	}
	return encoded, nil
}

func taskPosition(payload taskPayload, taskID string) (int, error) {
	position, err := strconv.Atoi(taskID)
	if err != nil || position < 0 || position >= len(payload.tasks) || strconv.Itoa(position) != taskID {
		return 0, fmt.Errorf("%w: %q", errTaskNotInRun, taskID)
	}
	return position, nil
}

func pendingTaskIDs(payload taskPayload, run *Run) []string {
	submitted := run.Results()
	var pending []string
	for position := range payload.tasks {
		taskID := strconv.Itoa(position)
		if _, isDone := submitted[taskID]; !isDone {
			pending = append(pending, taskID)
		}
	}
	return pending
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

func errorResult(reason string) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: reason}}}
}
