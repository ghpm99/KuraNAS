package autoshutdown

import (
	"errors"
	"testing"
	"time"
)

func TestVideoPlaybackActivityActiveWhenVideoIsPlaying(t *testing.T) {
	reasonKey, isActive, err := NewVideoPlaybackActivity(&stubRepository{isPlaying: true}).ActiveReasonKey(time.Now())

	if err != nil || !isActive || reasonKey != postponedPlaybackKey {
		t.Fatalf("got %q %v %v", reasonKey, isActive, err)
	}
}

func TestVideoPlaybackActivityInactiveWhenNothingPlays(t *testing.T) {
	_, isActive, err := NewVideoPlaybackActivity(&stubRepository{}).ActiveReasonKey(time.Now())

	if err != nil || isActive {
		t.Fatalf("expected inactive, got %v %v", isActive, err)
	}
}

func TestVideoPlaybackActivityPropagatesRepositoryError(t *testing.T) {
	_, _, err := NewVideoPlaybackActivity(&stubRepository{playbackErr: errors.New("boom")}).ActiveReasonKey(time.Now())

	if err == nil {
		t.Fatal("expected the repository error")
	}
}
