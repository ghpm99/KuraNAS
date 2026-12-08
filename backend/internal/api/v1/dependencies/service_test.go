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
