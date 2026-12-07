package autoshutdown

import "time"

const postponedPlaybackKey = "AUTO_SHUTDOWN_POSTPONED_PLAYBACK"

// VideoPlaybackActivity is the ActivitySource that reports a video being
// played by any client, judged by its recent playback state sync.
type VideoPlaybackActivity struct {
	repository RepositoryInterface
}

func NewVideoPlaybackActivity(repository RepositoryInterface) *VideoPlaybackActivity {
	return &VideoPlaybackActivity{repository: repository}
}

func (a *VideoPlaybackActivity) ActiveReasonKey(now time.Time) (string, bool, error) {
	isPlaying, err := a.repository.HasActiveVideoPlayback()
	if err != nil || !isPlaying {
		return "", false, err
	}
	return postponedPlaybackKey, true, nil
}
