package watcher

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/files"
	"nas-go/api/internal/api/v1/libraries"
	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/internal/api/v1/watchfolders"
)

type fakeWatchFolderSvc struct {
	folders          []watchfolders.WatchFolderModel
	lastScanID       int
	lastScanAt       time.Time
	importedByFolder map[int]int
}

func (f *fakeWatchFolderSvc) AddWatchFolderImportedFiles(id int, importedFiles int) error {
	if f.importedByFolder == nil {
		f.importedByFolder = map[int]int{}
	}
	f.importedByFolder[id] += importedFiles
	return nil
}

func (f *fakeWatchFolderSvc) GetEnabledWatchFolders() ([]watchfolders.WatchFolderModel, error) {
	return f.folders, nil
}

func (f *fakeWatchFolderSvc) UpdateWatchFolderLastScan(id int, lastScanAt time.Time) error {
	f.lastScanID = id
	f.lastScanAt = lastScanAt
	return nil
}

type fakeLibrariesSvc struct{ base string }

func (f *fakeLibrariesSvc) GetLibraries() ([]libraries.LibraryDto, error) { return nil, nil }
func (f *fakeLibrariesSvc) GetLibraryByCategory(category libraries.LibraryCategory) (libraries.LibraryDto, error) {
	return libraries.LibraryDto{Category: string(category), Path: filepath.Join(f.base, string(category))}, nil
}
func (f *fakeLibrariesSvc) UpdateLibrary(category libraries.LibraryCategory, dto libraries.UpdateLibraryDto) (libraries.LibraryDto, error) {
	return libraries.LibraryDto{}, nil
}
func (f *fakeLibrariesSvc) CheckLibraryPath(category libraries.LibraryCategory, path string) error {
	return nil
}
func (f *fakeLibrariesSvc) ResolveLibraries() error { return nil }

type fakeFilesSvc struct {
	files.ServiceInterface
	jobs [][]string
}

func (f *fakeFilesSvc) CreateUploadProcessJob(paths []string) (int, error) {
	f.jobs = append(f.jobs, paths)
	return len(f.jobs), nil
}

func (f *fakeFilesSvc) CreateCaptureProcessJob(captureID int) (int, error) {
	return captureID, nil
}

func (f *fakeFilesSvc) DeleteFileRecord(id int) error {
	return nil
}

type fakeNotifSvc struct {
	notifications.ServiceInterface
	count int
	dtos  []notifications.CreateNotificationDto
}

func (f *fakeNotifSvc) GroupOrCreate(dto notifications.CreateNotificationDto) (notifications.NotificationDto, error) {
	f.count++
	f.dtos = append(f.dtos, dto)
	return notifications.NotificationDto{}, nil
}

func (f *fakeNotifSvc) countByType(notifType notifications.NotificationType) int {
	total := 0
	for _, dto := range f.dtos {
		if dto.Type == string(notifType) {
			total++
		}
	}
	return total
}

func TestFolderWatcherScanOnceImportsAndEnqueues(t *testing.T) {
	watchDir := t.TempDir()
	libBase := registerAvailableRoot(t)

	img := filepath.Join(watchDir, "a.jpg")
	vid := filepath.Join(watchDir, "b.mp4")
	for _, p := range []string{img, vid} {
		if err := os.WriteFile(p, []byte("payload"), 0644); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}

	wfSvc := &fakeWatchFolderSvc{folders: []watchfolders.WatchFolderModel{{ID: 7, Path: watchDir, Enabled: true}}}
	fSvc := &fakeFilesSvc{}
	nSvc := &fakeNotifSvc{}

	fw := NewFolderWatcher(wfSvc, &fakeLibrariesSvc{base: libBase}, fSvc, nSvc, time.Minute)
	scanAcrossStabilityWindow(fw)

	if _, err := os.Stat(img); !os.IsNotExist(err) {
		t.Fatalf("expected image moved out of watch folder")
	}
	if _, err := os.Stat(vid); !os.IsNotExist(err) {
		t.Fatalf("expected video moved out of watch folder")
	}
	if _, err := os.Stat(filepath.Join(libBase, string(libraries.LibraryCategoryImages), "a.jpg")); err != nil {
		t.Fatalf("expected image in images library: %v", err)
	}
	if _, err := os.Stat(filepath.Join(libBase, string(libraries.LibraryCategoryVideos), "b.mp4")); err != nil {
		t.Fatalf("expected video in videos library: %v", err)
	}
	if len(fSvc.jobs) != 2 {
		t.Fatalf("expected 2 upload-process jobs, got %d", len(fSvc.jobs))
	}
	if wfSvc.lastScanID != 7 {
		t.Fatalf("expected last scan update for folder 7, got %d", wfSvc.lastScanID)
	}
	if wfSvc.importedByFolder[7] != 2 {
		t.Fatalf("expected 2 imports counted for folder 7, got %d", wfSvc.importedByFolder[7])
	}
	if got := nSvc.countByType(notifications.NotificationTypeInfo); got != 0 {
		t.Fatalf("expected no per-file info notification, got %d", got)
	}
	if got := nSvc.countByType(notifications.NotificationTypeSuccess); got != 2 {
		t.Fatalf("expected one grouped import call per imported file, got %d", got)
	}
	for _, dto := range nSvc.dtos {
		if dto.GroupKey != "watch_import_7" {
			t.Fatalf("expected group key watch_import_7, got %q", dto.GroupKey)
		}
	}
}

func TestFolderWatcherTenFilesShareOneGroupKey(t *testing.T) {
	watchDir := t.TempDir()
	for index := 0; index < 10; index++ {
		filePath := filepath.Join(watchDir, fmt.Sprintf("photo-%d.jpg", index))
		if err := os.WriteFile(filePath, []byte("payload"), 0644); err != nil {
			t.Fatalf("write %s: %v", filePath, err)
		}
	}

	watchFoldersService := &fakeWatchFolderSvc{folders: []watchfolders.WatchFolderModel{{ID: 3, Path: watchDir, Enabled: true}}}
	notificationService := &fakeNotifSvc{}
	fw := NewFolderWatcher(watchFoldersService, &fakeLibrariesSvc{base: registerAvailableRoot(t)}, &fakeFilesSvc{}, notificationService, time.Minute)
	scanAcrossStabilityWindow(fw)

	if len(notificationService.dtos) != 10 {
		t.Fatalf("expected 10 grouped calls, got %d", len(notificationService.dtos))
	}
	for _, dto := range notificationService.dtos {
		if dto.GroupKey != "watch_import_3" || dto.Type != string(notifications.NotificationTypeSuccess) {
			t.Fatalf("unexpected notification %+v", dto)
		}
	}
}

func TestFolderWatcherImportNotificationCarriesNoServerPath(t *testing.T) {
	watchDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(watchDir, "photo.jpg"), []byte("payload"), 0644); err != nil {
		t.Fatalf("write photo: %v", err)
	}
	watchFoldersService := &fakeWatchFolderSvc{folders: []watchfolders.WatchFolderModel{{ID: 4, Path: watchDir, Label: "Câmera", Enabled: true}}}
	notificationService := &fakeNotifSvc{}
	fw := NewFolderWatcher(watchFoldersService, &fakeLibrariesSvc{base: registerAvailableRoot(t)}, &fakeFilesSvc{}, notificationService, time.Minute)
	scanAcrossStabilityWindow(fw)

	if len(notificationService.dtos) != 1 {
		t.Fatalf("expected one notification, got %d", len(notificationService.dtos))
	}
	dto := notificationService.dtos[0]
	metadata, _ := dto.Metadata.(map[string]any)
	if _, hasPath := metadata["watch_path"]; hasPath {
		t.Fatalf("metadata must not expose the watched path: %v", metadata)
	}
	if strings.Contains(dto.Message, watchDir) {
		t.Fatalf("message must not expose the watched path: %q", dto.Message)
	}
}

func TestFolderWatcherStartStopLifecycle(t *testing.T) {
	wfSvc := &fakeWatchFolderSvc{}
	fw := NewFolderWatcher(wfSvc, &fakeLibrariesSvc{base: registerAvailableRoot(t)}, &fakeFilesSvc{}, &fakeNotifSvc{}, 10*time.Millisecond)

	fw.Start()
	fw.Start()
	fw.Stop()
	fw.Stop()
}

func scanAcrossStabilityWindow(fw *FolderWatcher) *manualClock {
	clock := &manualClock{current: time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)}
	fw.stability.now = clock.now
	fw.scanOnce()
	clock.advance(stableFileWindow)
	fw.scanOnce()
	return clock
}

func TestFolderWatcherWaitsForFileToStopGrowing(t *testing.T) {
	watchDir := t.TempDir()
	libBase := registerAvailableRoot(t)
	growingVideo := filepath.Join(watchDir, "big.mp4")
	if err := os.WriteFile(growingVideo, []byte("part"), 0644); err != nil {
		t.Fatalf("write video: %v", err)
	}

	filesService := &fakeFilesSvc{}
	fw := NewFolderWatcher(&fakeWatchFolderSvc{folders: []watchfolders.WatchFolderModel{{ID: 1, Path: watchDir, Enabled: true}}}, &fakeLibrariesSvc{base: libBase}, filesService, &fakeNotifSvc{}, time.Minute)
	clock := &manualClock{current: time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)}
	fw.stability.now = clock.now

	fw.scanOnce()
	if _, err := os.Stat(growingVideo); err != nil {
		t.Fatalf("a file seen for the first time must stay in the watch folder: %v", err)
	}

	clock.advance(time.Minute)
	if err := os.WriteFile(growingVideo, []byte("part-and-more-bytes"), 0644); err != nil {
		t.Fatalf("grow video: %v", err)
	}
	fw.scanOnce()
	if _, err := os.Stat(growingVideo); err != nil {
		t.Fatalf("a file still being copied must stay in the watch folder: %v", err)
	}

	clock.advance(stableFileWindow)
	fw.scanOnce()
	if _, err := os.Stat(growingVideo); !os.IsNotExist(err) {
		t.Fatalf("a file unchanged for the stability window must be imported")
	}
	if len(filesService.jobs) != 1 {
		t.Fatalf("expected exactly one import, got %d", len(filesService.jobs))
	}
}

func TestFolderWatcherNeverImportsPartialDownloads(t *testing.T) {
	watchDir := t.TempDir()
	partialNames := []string{"movie.mp4.part", "photo.jpg.crdownload", "song.mp3.tmp"}
	for _, partialName := range partialNames {
		if err := os.WriteFile(filepath.Join(watchDir, partialName), []byte("payload"), 0644); err != nil {
			t.Fatalf("write %s: %v", partialName, err)
		}
	}

	filesService := &fakeFilesSvc{}
	fw := NewFolderWatcher(&fakeWatchFolderSvc{folders: []watchfolders.WatchFolderModel{{ID: 1, Path: watchDir, Enabled: true}}}, &fakeLibrariesSvc{base: registerAvailableRoot(t)}, filesService, &fakeNotifSvc{}, time.Minute)
	scanAcrossStabilityWindow(fw)

	for _, partialName := range partialNames {
		if _, err := os.Stat(filepath.Join(watchDir, partialName)); err != nil {
			t.Fatalf("%s must stay in the watch folder: %v", partialName, err)
		}
	}
	if len(filesService.jobs) != 0 {
		t.Fatalf("partial downloads must never be imported, got %d jobs", len(filesService.jobs))
	}
}

func TestFolderWatcherPreservesSubfoldersInTheLibrary(t *testing.T) {
	watchDir := t.TempDir()
	libBase := registerAvailableRoot(t)
	tripFolder := filepath.Join(watchDir, "Viagem 2026", "Praia")
	if err := os.MkdirAll(tripFolder, 0755); err != nil {
		t.Fatalf("mkdir trip folder: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tripFolder, "sunset.jpg"), []byte("payload"), 0644); err != nil {
		t.Fatalf("write photo: %v", err)
	}
	if err := os.WriteFile(filepath.Join(watchDir, "loose.jpg"), []byte("payload"), 0644); err != nil {
		t.Fatalf("write loose photo: %v", err)
	}

	fw := NewFolderWatcher(&fakeWatchFolderSvc{folders: []watchfolders.WatchFolderModel{{ID: 1, Path: watchDir, Enabled: true}}}, &fakeLibrariesSvc{base: libBase}, &fakeFilesSvc{}, &fakeNotifSvc{}, time.Minute)
	scanAcrossStabilityWindow(fw)

	imagesLibrary := filepath.Join(libBase, string(libraries.LibraryCategoryImages))
	if _, err := os.Stat(filepath.Join(imagesLibrary, "Viagem 2026", "Praia", "sunset.jpg")); err != nil {
		t.Fatalf("expected the subfolder structure kept in the library: %v", err)
	}
	if _, err := os.Stat(filepath.Join(imagesLibrary, "loose.jpg")); err != nil {
		t.Fatalf("expected a top-level file at the library root: %v", err)
	}
}
