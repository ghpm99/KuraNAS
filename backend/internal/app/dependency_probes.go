package app

import (
	"context"

	"nas-go/api/internal/api/v1/dependencies"
	"nas-go/api/internal/api/v1/ingest"
	ollamamgmt "nas-go/api/internal/api/v1/ollama"
)

type DependenciesContext struct {
	Handler *dependencies.Handler
	Service dependencies.ServiceInterface
}

type ytDlpProbe struct {
	ytdlp *ingest.YtDlpService
}

func (probe ytDlpProbe) Name() string {
	return dependencies.NameYtDlp
}

func (probe ytDlpProbe) Detect(context.Context) dependencies.Detection {
	if probe.ytdlp == nil {
		return dependencies.Detection{}
	}
	installedVersion := probe.ytdlp.InstalledVersion()
	return dependencies.Detection{IsInstalled: installedVersion != "", Version: installedVersion}
}

type ollamaProbe struct {
	service ollamamgmt.ServiceInterface
}

func (probe ollamaProbe) Name() string {
	return dependencies.NameOllama
}

func (probe ollamaProbe) Detect(ctx context.Context) dependencies.Detection {
	if probe.service == nil {
		return dependencies.Detection{}
	}
	status := probe.service.GetStatus(ctx)
	return dependencies.Detection{IsInstalled: status.Reachable, Version: status.Version}
}

func newDependenciesContext(ingestContext *IngestContext, ollamaContext *OllamaContext) *DependenciesContext {
	var ytdlp *ingest.YtDlpService
	if ingestContext != nil {
		ytdlp = ingestContext.YtDlp
	}
	var ollamaService ollamamgmt.ServiceInterface
	if ollamaContext != nil {
		ollamaService = ollamaContext.Service
	}
	service := dependencies.NewService(
		dependencies.NewFfmpegProbe(),
		ytDlpProbe{ytdlp: ytdlp},
		ollamaProbe{service: ollamaService},
	)
	return &DependenciesContext{Handler: dependencies.NewHandler(service), Service: service}
}
