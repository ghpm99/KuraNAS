package app

import (
	"time"

	"nas-go/api/internal/api/v1/autoshutdown"
	"nas-go/api/internal/api/v1/files"
)

type uploadActivityReporter interface {
	HasUploadActivitySince(since time.Time) (bool, error)
}

func autoShutdownActivitySources(appContext *AppContext) []autoshutdown.ActivitySource {
	var activitySources []autoshutdown.ActivitySource
	if appContext.AutoShutdown.Repository != nil {
		activitySources = append(activitySources, autoshutdown.NewRunningJobActivity(appContext.AutoShutdown.Repository))
	}
	uploadCheckers := autoShutdownUploadCheckers(appContext)
	activitySources = append(activitySources, autoshutdown.NewUploadActivity(autoshutdown.RecentUploadActivityWindow, uploadCheckers...))
	if appContext.AutoShutdown.Repository != nil {
		activitySources = append(activitySources, autoshutdown.NewVideoPlaybackActivity(appContext.AutoShutdown.Repository))
		activitySources = append(activitySources, autoshutdown.NewMusicPlaybackActivity(appContext.AutoShutdown.Repository))
	}
	return activitySources
}

func autoShutdownUploadCheckers(appContext *AppContext) []autoshutdown.UploadActivityChecker {
	uploadCheckers := []autoshutdown.UploadActivityChecker{files.HasUploadActivitySince}
	if appContext.Captures != nil {
		uploadCheckers = appendUploadChecker(uploadCheckers, appContext.Captures.Service)
	}
	if appContext.Takeout != nil {
		uploadCheckers = appendUploadChecker(uploadCheckers, appContext.Takeout.Service)
	}
	return uploadCheckers
}

func appendUploadChecker(uploadCheckers []autoshutdown.UploadActivityChecker, service any) []autoshutdown.UploadActivityChecker {
	reporter, isReporter := service.(uploadActivityReporter)
	if !isReporter {
		return uploadCheckers
	}
	return append(uploadCheckers, reporter.HasUploadActivitySince)
}
