package autoshutdown

import "time"

const postponedMusicPlaybackKey = "AUTO_SHUTDOWN_POSTPONED_MUSIC"

// MusicPlaybackActivity is the ActivitySource that reports music being played
// by any client, judged by its recent player state sync.
type MusicPlaybackActivity struct {
	repository RepositoryInterface
}

func NewMusicPlaybackActivity(repository RepositoryInterface) *MusicPlaybackActivity {
	return &MusicPlaybackActivity{repository: repository}
}

func (a *MusicPlaybackActivity) ActiveReasonKey(now time.Time) (string, bool, error) {
	isPlaying, err := a.repository.HasActiveMusicPlayback()
	if err != nil || !isPlaying {
		return "", false, err
	}
	return postponedMusicPlaybackKey, true, nil
}
