package claudecli

import (
	"encoding/json"
	"strings"
)

type streamTextBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type streamLine struct {
	Type      string  `json:"type"`
	Subtype   string  `json:"subtype"`
	SessionID string  `json:"session_id"`
	Model     string  `json:"model"`
	IsError   bool    `json:"is_error"`
	Result    *string `json:"result"`
	Usage     struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
	Event struct {
		Type  string `json:"type"`
		Delta struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"delta"`
	} `json:"event"`
	Message struct {
		Content []streamTextBlock `json:"content"`
	} `json:"message"`
}

type streamAccumulator struct {
	onText        func(string) error
	assistantText strings.Builder
	finalText     *string
	sessionID     string
	model         string
	inputTokens   int
	outputTokens  int
	hasResult     bool
	isError       bool
	subtype       string
}

func (accumulator *streamAccumulator) consume(rawLine []byte) error {
	var line streamLine
	if err := json.Unmarshal(rawLine, &line); err != nil {
		return nil
	}
	switch line.Type {
	case "system":
		accumulator.consumeSystem(line)
	case "stream_event":
		return accumulator.consumeStreamEvent(line)
	case "assistant":
		accumulator.consumeAssistant(line)
	case "result":
		accumulator.consumeResult(line)
	}
	return nil
}

func (accumulator *streamAccumulator) consumeSystem(line streamLine) {
	if line.Subtype != "init" {
		return
	}
	accumulator.sessionID = line.SessionID
	accumulator.model = line.Model
}

func (accumulator *streamAccumulator) consumeStreamEvent(line streamLine) error {
	isTextDelta := line.Event.Type == "content_block_delta" && line.Event.Delta.Type == "text_delta"
	if !isTextDelta || accumulator.onText == nil {
		return nil
	}
	return accumulator.onText(line.Event.Delta.Text)
}

func (accumulator *streamAccumulator) consumeAssistant(line streamLine) {
	for _, block := range line.Message.Content {
		if block.Type == "text" {
			accumulator.assistantText.WriteString(block.Text)
		}
	}
}

func (accumulator *streamAccumulator) consumeResult(line streamLine) {
	accumulator.hasResult = true
	accumulator.isError = line.IsError
	accumulator.subtype = line.Subtype
	accumulator.finalText = line.Result
	accumulator.inputTokens = line.Usage.InputTokens
	accumulator.outputTokens = line.Usage.OutputTokens
	if line.SessionID != "" {
		accumulator.sessionID = line.SessionID
	}
}

func (accumulator *streamAccumulator) resolvedFinalText() string {
	if accumulator.finalText != nil {
		return *accumulator.finalText
	}
	return accumulator.assistantText.String()
}
