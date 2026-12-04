package assistant

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type sseStream struct {
	writer  http.ResponseWriter
	flusher http.Flusher
	isOpen  bool
}

func newSSEStream(writer http.ResponseWriter, flusher http.Flusher) *sseStream {
	return &sseStream{writer: writer, flusher: flusher}
}

func (stream *sseStream) open() {
	if stream.isOpen {
		return
	}
	header := stream.writer.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	header.Set("Connection", "keep-alive")
	header.Set("X-Accel-Buffering", "no")
	stream.writer.WriteHeader(http.StatusOK)
	stream.isOpen = true
}

func (stream *sseStream) send(event string, payload any) {
	stream.open()
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	fmt.Fprintf(stream.writer, "event: %s\ndata: %s\n\n", event, data)
	stream.flusher.Flush()
}
