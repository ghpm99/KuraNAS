package autoshutdown

import (
	"errors"
	"testing"
	"time"
)

func TestMusicPlaybackActivityActiveWhenMusicIsPlaying(t *testing.T) {
	reasonKey, isActive, err := NewMusicPlaybackActivity(&stubRepository{isMusicPlaying: true}).ActiveReasonKey(time.Now())

	if err != nil || !isActive || reasonKey != postponedMusicPlaybackKey {
		t.Fatalf("got %q %v %v", reasonKey, isActive, err)
	}
}

func TestMusicPlaybackActivityInactiveWhenNothingPlays(t *testing.T) {
	_, isActive, err := NewMusicPlaybackActivity(&stubRepository{}).ActiveReasonKey(time.Now())

	if err != nil || isActive {
		t.Fatalf("expected inactive, got %v %v", isActive, err)
	}
}

func TestMusicPlaybackActivityPropagatesRepositoryError(t *testing.T) {
	_, _, err := NewMusicPlaybackActivity(&stubRepository{musicErr: errors.New("boom")}).ActiveReasonKey(time.Now())

	if err == nil {
		t.Fatal("expected the repository error")
	}
}
