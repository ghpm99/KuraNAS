package watcher

import (
	"nas-go/api/internal/api/v1/files"
	"nas-go/api/internal/api/v1/libraries"
	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/internal/api/v1/watchfolders"
	"nas-go/api/pkg/applog"
	"sync"
	"time"
)

type FolderWatcher struct {
	watchFolderService WatchFolderService
	librariesService   libraries.ServiceInterface
	filesService       files.ServiceInterface
	notification       notifications.ServiceInterface
	interval           time.Duration
	stability          *fileStabilityTracker
	stopChan           chan struct{}
	doneChan           chan struct{}
	mu                 sync.Mutex
	running            bool
}

type WatchFolderService interface {
	GetEnabledWatchFolders() ([]watchfolders.WatchFolderModel, error)
	UpdateWatchFolderLastScan(id int, lastScanAt time.Time) error
	AddWatchFolderImportedFiles(id int, importedFiles int) error
}

func NewFolderWatcher(
	watchFolderService WatchFolderService,
	librariesService libraries.ServiceInterface,
	filesService files.ServiceInterface,
	notificationService notifications.ServiceInterface,
	interval time.Duration,
) *FolderWatcher {
	if interval <= 0 {
		interval = 60 * time.Second
	}

	return &FolderWatcher{
		watchFolderService: watchFolderService,
		librariesService:   librariesService,
		filesService:       filesService,
		notification:       notificationService,
		interval:           interval,
		stability:          newFileStabilityTracker(),
		stopChan:           make(chan struct{}),
		doneChan:           make(chan struct{}),
	}
}

func (fw *FolderWatcher) Start() {
	fw.mu.Lock()
	if fw.running {
		fw.mu.Unlock()
		return
	}
	fw.running = true
	fw.mu.Unlock()

	applog.GoRestart("folder-watcher", fw.loop)
}

func (fw *FolderWatcher) Stop() {
	fw.mu.Lock()
	if !fw.running {
		fw.mu.Unlock()
		return
	}
	close(fw.stopChan)
	fw.running = false
	fw.mu.Unlock()

	<-fw.doneChan
}

func (fw *FolderWatcher) loop() {
	defer close(fw.doneChan)

	fw.scanOnce()
	ticker := time.NewTicker(fw.interval)
	defer ticker.Stop()

	for {
		select {
		case <-fw.stopChan:
			return
		case <-ticker.C:
			fw.scanOnce()
		}
	}
}

func (fw *FolderWatcher) scanOnce() {
	if fw.watchFolderService == nil || fw.librariesService == nil || fw.filesService == nil {
		return
	}

	watchFolders, err := fw.watchFolderService.GetEnabledWatchFolders()
	if err != nil {
		applog.ErrorWithStack("watcher list enabled watch folders failed", err)
		return
	}

	for _, watchFolder := range watchFolders {
		applog.Debug("watch folder scan started", "path", watchFolder.Path)

		scannedFiles, scanErr := ScanWatchFolder(watchFolder)
		if scanErr != nil {
			applog.ErrorWithStack("watcher scan watch folder failed", scanErr, "path", watchFolder.Path)
			continue
		}

		importedFiles, processErr := fw.ProcessScannedFiles(watchFolder, fw.selectStableFiles(watchFolder, scannedFiles))
		if processErr != nil {
			applog.ErrorWithStack("watcher process scanned files failed", processErr, "path", watchFolder.Path)
		}
		if countErr := fw.watchFolderService.AddWatchFolderImportedFiles(watchFolder.ID, importedFiles); countErr != nil {
			applog.ErrorWithStack("watcher add imported count failed", countErr, "path", watchFolder.Path)
		}

		if updateErr := fw.watchFolderService.UpdateWatchFolderLastScan(watchFolder.ID, time.Now()); updateErr != nil {
			applog.ErrorWithStack("watcher update last scan failed", updateErr, "path", watchFolder.Path)
		}

		applog.Debug("watch folder scan completed", "path", watchFolder.Path, "count", len(scannedFiles))
	}
}

func (fw *FolderWatcher) selectStableFiles(watchFolder watchfolders.WatchFolderModel, scannedFiles []ScannedFile) []ScannedFile {
	stableFiles := make([]ScannedFile, 0, len(scannedFiles))
	seenPaths := make(map[string]bool, len(scannedFiles))
	for _, scannedFile := range scannedFiles {
		seenPaths[scannedFile.SourcePath] = true
		if fw.stability.isStable(scannedFile.SourcePath, scannedFile.Size, scannedFile.ModTime) {
			stableFiles = append(stableFiles, scannedFile)
		}
	}
	fw.stability.forgetUnder(watchFolder.Path, seenPaths)
	return stableFiles
}
