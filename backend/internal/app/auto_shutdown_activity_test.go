package app

import (
	"testing"

	"nas-go/api/internal/api/v1/captures"
	"nas-go/api/internal/api/v1/takeout"
)

func TestAutoShutdownUploadCheckersAlwaysIncludeFiles(t *testing.T) {
	checkers := autoShutdownUploadCheckers(&AppContext{})

	if len(checkers) != 1 {
		t.Fatalf("expected only the files checker, got %d", len(checkers))
	}
}

func TestAutoShutdownUploadCheckersIncludeCapturesAndTakeout(t *testing.T) {
	appContext := &AppContext{
		Captures: &CapturesContext{Service: &captures.Service{}},
		Takeout:  &TakeoutContext{Service: &takeout.Service{}},
	}

	checkers := autoShutdownUploadCheckers(appContext)

	if len(checkers) != 3 {
		t.Fatalf("expected files, captures and takeout checkers, got %d", len(checkers))
	}
}

func TestAutoShutdownUploadCheckersSkipNilServices(t *testing.T) {
	appContext := &AppContext{Captures: &CapturesContext{}, Takeout: &TakeoutContext{}}

	checkers := autoShutdownUploadCheckers(appContext)

	if len(checkers) != 1 {
		t.Fatalf("expected only the files checker, got %d", len(checkers))
	}
}

func TestAutoShutdownActivitySourcesPlaceUploadAfterRunningJob(t *testing.T) {
	appContext := &AppContext{AutoShutdown: &AutoShutdownContext{}}

	if sources := autoShutdownActivitySources(appContext); len(sources) != 1 {
		t.Fatalf("expected only the upload source without a repository, got %d", len(sources))
	}
}
