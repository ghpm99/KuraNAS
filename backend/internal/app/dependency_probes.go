package app

import (
	"context"

	"nas-go/api/internal/api/v1/aiproviders"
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

func newDependenciesContext(ingestContext *IngestContext, ollamaContext *OllamaContext, aiProvidersContext *AIProvidersContext) *DependenciesContext {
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
		dependencies.NewClaudeProbe(claudeSettingsReaderOf(aiProvidersContext)),
	)
	return &DependenciesContext{Handler: dependencies.NewHandler(service), Service: service}
}

func claudeSettingsReaderOf(aiProvidersContext *AIProvidersContext) dependencies.ClaudeSettingsReader {
	return func() dependencies.ClaudeSettings {
		settings := dependencies.ClaudeSettings{BinaryPath: aiproviders.DefaultClaudeCLIBinaryPath}
		if aiProvidersContext == nil || aiProvidersContext.Service == nil {
			return settings
		}
		models, err := aiProvidersContext.Service.GetProviderModels()
		if err != nil {
			return settings
		}
		for _, model := range models {
			if model.Name != aiproviders.ProviderClaudeCLI {
				continue
			}
			if model.Params.BinaryPath != "" {
				settings.BinaryPath = model.Params.BinaryPath
			}
			settings.ConfigDir = model.Params.ConfigDir
		}
		return settings
	}
}
