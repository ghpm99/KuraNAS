package storageroots

import (
	"errors"
	"testing"

	"nas-go/api/internal/config"
)

type indexLauncherMock struct {
	launchedKeys  []string
	launchedPaths [][]string
	launchErr     error
}

func (launcher *indexLauncherMock) LaunchReindex(reindexKey string, paths []string) (int, bool, error) {
	if launcher.launchErr != nil {
		return 0, false, launcher.launchErr
	}
	launcher.launchedKeys = append(launcher.launchedKeys, reindexKey)
	launcher.launchedPaths = append(launcher.launchedPaths, paths)
	return 900 + len(launcher.launchedKeys), false, nil
}

func TestCreateAndReenableReturnTheTrackedIndexingJob(t *testing.T) {
	service, _, trigger := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""
	launcher := &indexLauncherMock{}
	service.SetIndexLauncher(launcher)

	created, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "primary"})
	if err != nil {
		t.Fatalf("CreateRoot: %v", err)
	}
	if created.IndexingJobID == nil || *created.IndexingJobID != 901 {
		t.Fatalf("create must return the indexing job, got %v", created.IndexingJobID)
	}

	disabled := false
	secondary, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "secondary", Enabled: &disabled})
	if err != nil {
		t.Fatalf("CreateRoot secondary: %v", err)
	}
	if secondary.IndexingJobID != nil {
		t.Fatalf("a disabled root must not be indexed, got job %v", *secondary.IndexingJobID)
	}

	enabled := true
	reenabled, err := service.UpdateRoot(secondary.ID, UpdateStorageRootDto{Enabled: &enabled})
	if err != nil {
		t.Fatalf("UpdateRoot: %v", err)
	}
	if reenabled.IndexingJobID == nil || *reenabled.IndexingJobID != 902 {
		t.Fatalf("re-enable must return the indexing job, got %v", reenabled.IndexingJobID)
	}
	if launcher.launchedKeys[1] != "root:2" || launcher.launchedPaths[1][0] != secondary.Path {
		t.Fatalf("unexpected launch %v %v", launcher.launchedKeys, launcher.launchedPaths)
	}
	if len(trigger.scanned()) != 0 {
		t.Fatalf("the tracked job replaces the scan task, got scans %v", trigger.scanned())
	}
}

func TestIndexingFallsBackToScanTaskWhenTheLauncherFails(t *testing.T) {
	service, _, trigger := newServiceForTest(t)
	config.AppConfig.EntryPoint = ""
	service.SetIndexLauncher(&indexLauncherMock{launchErr: errors.New("jobs table locked")})

	created, err := service.CreateRoot(CreateStorageRootDto{Path: t.TempDir(), Label: "primary"})
	if err != nil {
		t.Fatalf("CreateRoot: %v", err)
	}
	if created.IndexingJobID != nil {
		t.Fatalf("no job id when the launch failed, got %v", *created.IndexingJobID)
	}
	if scans := trigger.scanned(); len(scans) != 1 || scans[0] != created.Path {
		t.Fatalf("expected a fallback scan of the new root, got %v", scans)
	}
}
