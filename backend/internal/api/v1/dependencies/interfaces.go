package dependencies

import "context"

const (
	NameFfmpeg = "ffmpeg"
	NameYtDlp  = "ytdlp"
	NameOllama = "ollama"
	NameClaude = "claude"
)

// Probe detects one external dependency. Detect never returns an error: a
// failing detection is reported as not installed.
type Probe interface {
	Name() string
	Detect(ctx context.Context) Detection
}

type ServiceInterface interface {
	List(ctx context.Context) []DependencyDto
}
