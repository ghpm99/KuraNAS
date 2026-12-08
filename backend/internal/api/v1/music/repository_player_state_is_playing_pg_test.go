package music

import "testing"

func TestPlayerStateRoundTripsIsPlaying_Postgres(t *testing.T) {
	environment := newCatalogTestEnvironment(t)
	service := environment.service
	isPlaying := true
	isPaused := false
	steps := []struct {
		name     string
		request  UpdatePlayerStateRequest
		expected bool
	}{
		{"playing", UpdatePlayerStateRequest{IsPlaying: &isPlaying}, true},
		{"absent resets to false", UpdatePlayerStateRequest{}, false},
		{"playing again", UpdatePlayerStateRequest{IsPlaying: &isPlaying}, true},
		{"paused", UpdatePlayerStateRequest{IsPlaying: &isPaused}, false},
	}

	for _, step := range steps {
		if _, err := service.UpdatePlayerState("device-aaaaaaaa", step.request); err != nil {
			t.Fatalf("%s: update: %v", step.name, err)
		}
		state, err := service.GetPlayerState("device-aaaaaaaa")
		if err != nil || state.IsPlaying != step.expected {
			t.Fatalf("%s: expected %v, got %v %v", step.name, step.expected, state.IsPlaying, err)
		}
	}
}
