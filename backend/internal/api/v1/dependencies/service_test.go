package dependencies

import (
	"context"
	"testing"
	"time"
)

type fakeProbe struct {
	name       string
	detection  Detection
	callsCount int
}

func (probe *fakeProbe) Name() string { return probe.name }

func (probe *fakeProbe) Detect(context.Context) Detection {
	probe.callsCount++
	return probe.detection
}

func newTestService(clock *time.Time) (*Service, []*fakeProbe) {
	probes := []*fakeProbe{
		{name: NameFfmpeg, detection: Detection{IsInstalled: true, Version: "7.1"}},
		{name: NameYtDlp},
		{name: NameOllama, detection: Detection{Version: "stale-version"}},
	}
	service := NewService(probes[0], probes[1], probes[2])
	service.SetClock(func() time.Time { return *clock })
	return service, probes
}

func TestListKeepsProbeOrderAndTranslatedTexts(t *testing.T) {
	clock := time.Now()
	service, _ := newTestService(&clock)

	dtos := service.List(context.Background())

	if len(dtos) != 3 || dtos[0].Name != NameFfmpeg || dtos[1].Name != NameYtDlp || dtos[2].Name != NameOllama {
		t.Fatalf("unexpected order: %+v", dtos)
	}
	for _, dto := range dtos {
		if dto.Enables == "" || dto.UnavailableWithout == "" {
			t.Errorf("empty translated text: %+v", dto)
		}
	}
	if !dtos[0].Installed || dtos[0].Version != "7.1" {
		t.Errorf("ffmpeg dto = %+v", dtos[0])
	}
}

func TestListClearsVersionWhenNotInstalled(t *testing.T) {
	clock := time.Now()
	service, _ := newTestService(&clock)

	dtos := service.List(context.Background())

	if dtos[2].Installed || dtos[2].Version != "" {
		t.Errorf("ollama dto = %+v", dtos[2])
	}
}

func TestListCachesForThirtySecondsThenRefreshes(t *testing.T) {
	clock := time.Now()
	service, probes := newTestService(&clock)

	service.List(context.Background())
	clock = clock.Add(29 * time.Second)
	service.List(context.Background())
	if probes[0].callsCount != 1 {
		t.Fatalf("expected cache hit, probe called %d times", probes[0].callsCount)
	}

	clock = clock.Add(2 * time.Second)
	service.List(context.Background())
	if probes[0].callsCount != 2 {
		t.Fatalf("expected refresh, probe called %d times", probes[0].callsCount)
	}
}

type scriptedProbe struct {
	detections []Detection
	callsCount int
}

func (probe *scriptedProbe) Name() string { return NameFfmpeg }

func (probe *scriptedProbe) Detect(context.Context) Detection {
	detection := probe.detections[min(probe.callsCount, len(probe.detections)-1)]
	probe.callsCount++
	return detection
}

func newScriptedService(clock *time.Time, detections ...Detection) (*Service, *scriptedProbe) {
	probe := &scriptedProbe{detections: detections}
	service := NewService(probe)
	service.SetClock(func() time.Time { return *clock })
	return service, probe
}

func TestListKeepsInstalledWhenLaterProbeTimesOut(t *testing.T) {
	clock := time.Now()
	service, _ := newScriptedService(&clock, Detection{IsInstalled: true, Version: "7.1"}, Detection{IsInconclusive: true})
	service.List(context.Background())
	clock = clock.Add(detectionsTTL + time.Second)

	dtos := service.List(context.Background())

	if !dtos[0].Installed || dtos[0].Version != "7.1" {
		t.Fatalf("expected installed kept, got %+v", dtos[0])
	}
}

func TestListReportsNotInstalledWhenBinaryIsConclusivelyMissing(t *testing.T) {
	clock := time.Now()
	service, _ := newScriptedService(&clock, Detection{IsInstalled: true, Version: "7.1"}, Detection{})
	service.List(context.Background())
	clock = clock.Add(detectionsTTL + time.Second)

	dtos := service.List(context.Background())

	if dtos[0].Installed {
		t.Fatalf("expected not installed, got %+v", dtos[0])
	}
}

func TestListRetriesTimeoutWithoutHistoryAndRecovers(t *testing.T) {
	clock := time.Now()
	service, probe := newScriptedService(&clock, Detection{IsInconclusive: true}, Detection{IsInstalled: true, Version: "7.1"})

	dtos := service.List(context.Background())

	if !dtos[0].Installed || probe.callsCount != 2 {
		t.Fatalf("expected retry to detect install, got %+v calls=%d", dtos[0], probe.callsCount)
	}
}

func TestListDoesNotCacheTimeoutWithoutHistory(t *testing.T) {
	clock := time.Now()
	service, probe := newScriptedService(&clock, Detection{IsInconclusive: true})

	service.List(context.Background())
	service.List(context.Background())

	if probe.callsCount != 4 {
		t.Fatalf("expected no caching of timeout, calls=%d", probe.callsCount)
	}
}
