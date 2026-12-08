package app

import (
	"errors"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestIsSystemdStoppingState(t *testing.T) {
	cases := map[string]bool{
		"stopping\n":   true,
		"  stopping  ": true,
		"running\n":    false,
		"degraded":     false,
		"":             false,
		"not stopping": false,
	}
	for output, expected := range cases {
		if got := IsSystemdStoppingState(output); got != expected {
			t.Fatalf("IsSystemdStoppingState(%q) = %v, want %v", output, got, expected)
		}
	}
}

func TestStopForMachineShutdownRecordsMachineEventThenStops(t *testing.T) {
	spy := &systemEventServiceSpy{}
	application := &Application{Router: gin.New(), SystemEvents: spy}

	if err := application.StopForMachineShutdown(); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if spy.machineShutdownCalls != 1 {
		t.Fatalf("expected one machine shutdown event, got %d", spy.machineShutdownCalls)
	}
	if spy.shutdownCalls != 1 {
		t.Fatalf("expected Stop to record the process shutdown event once, got %d", spy.shutdownCalls)
	}
}

func TestStopForMachineShutdownIgnoresRecordFailure(t *testing.T) {
	spy := &systemEventServiceSpy{machineShutdownErr: errors.New("insert failed")}
	application := &Application{Router: gin.New(), SystemEvents: spy}

	if err := application.StopForMachineShutdown(); err != nil {
		t.Fatalf("expected success despite record failure, got %v", err)
	}
	if spy.shutdownCalls != 1 {
		t.Fatalf("expected Stop to still run, got %d shutdown calls", spy.shutdownCalls)
	}
}

func TestStopForMachineShutdownNilApplication(t *testing.T) {
	var application *Application
	if err := application.StopForMachineShutdown(); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}
