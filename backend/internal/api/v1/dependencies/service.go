package dependencies

import (
	"context"
	"sync"
	"time"

	"nas-go/api/pkg/i18n"
)

const (
	probeTimeout  = 3 * time.Second
	detectionsTTL = 30 * time.Second
)

type textKeys struct {
	enables            string
	unavailableWithout string
}

var textKeysByName = map[string]textKeys{
	NameFfmpeg: {"DEPENDENCY_FFMPEG_ENABLES", "DEPENDENCY_FFMPEG_UNAVAILABLE_WITHOUT"},
	NameYtDlp:  {"DEPENDENCY_YTDLP_ENABLES", "DEPENDENCY_YTDLP_UNAVAILABLE_WITHOUT"},
	NameOllama: {"DEPENDENCY_OLLAMA_ENABLES", "DEPENDENCY_OLLAMA_UNAVAILABLE_WITHOUT"},
}

type Service struct {
	probes []Probe
	now    func() time.Time

	mutex         sync.Mutex
	cachedAt      time.Time
	cachedDtos    []DependencyDto
	hasCachedDtos bool
}

func NewService(probes ...Probe) *Service {
	return &Service{probes: probes, now: time.Now}
}

func (service *Service) SetClock(now func() time.Time) {
	service.now = now
}

// List returns one entry per probe, in probe order. Detections are cached for
// 30 seconds so repeated page loads do not spawn processes each time.
func (service *Service) List(ctx context.Context) []DependencyDto {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.hasCachedDtos && service.now().Sub(service.cachedAt) < detectionsTTL {
		return cloneDtos(service.cachedDtos)
	}

	service.cachedDtos = service.detectAll(ctx)
	service.cachedAt = service.now()
	service.hasCachedDtos = true
	return cloneDtos(service.cachedDtos)
}

func (service *Service) detectAll(ctx context.Context) []DependencyDto {
	dtos := make([]DependencyDto, 0, len(service.probes))
	for _, probe := range service.probes {
		dtos = append(dtos, buildDto(probe.Name(), detectWithTimeout(ctx, probe)))
	}
	return dtos
}

func detectWithTimeout(ctx context.Context, probe Probe) Detection {
	probeContext, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	detection := probe.Detect(probeContext)
	if !detection.IsInstalled {
		return Detection{}
	}
	return detection
}

func buildDto(name string, detection Detection) DependencyDto {
	keys := textKeysByName[name]
	return DependencyDto{
		Name:               name,
		Installed:          detection.IsInstalled,
		Version:            detection.Version,
		Enables:            i18n.GetMessage(keys.enables),
		UnavailableWithout: i18n.GetMessage(keys.unavailableWithout),
	}
}

func cloneDtos(dtos []DependencyDto) []DependencyDto {
	return append([]DependencyDto{}, dtos...)
}
