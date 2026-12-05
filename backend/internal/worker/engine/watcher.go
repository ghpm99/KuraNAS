package engine

import (
	"log"
	"nas-go/api/internal/worker/job"
	"os"
	"path/filepath"
	"time"

	"nas-go/api/internal/api/v1/files"
	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagevolume"
)

const watcherMaxIndividualJobs = 50
const watcherDebounceWindow = 2 * time.Second
const watcherFlushPoll = 500 * time.Millisecond

type eventBatcher struct {
	pending        map[string]struct{}
	lastDispatchAt time.Time
	debounceWindow time.Duration
}

func newEventBatcher(debounceWindow time.Duration) *eventBatcher {
	return &eventBatcher{
		pending:        map[string]struct{}{},
		debounceWindow: debounceWindow,
	}
}

func (b *eventBatcher) add(path string) {
	b.pending[path] = struct{}{}
}

func (b *eventBatcher) flush(now time.Time) []string {
	if len(b.pending) == 0 {
		return nil
	}
	if !b.lastDispatchAt.IsZero() && now.Sub(b.lastDispatchAt) < b.debounceWindow {
		return nil
	}

	toDispatch := make([]string, 0, len(b.pending))
	for path := range b.pending {
		toDispatch = append(toDispatch, path)
	}
	b.pending = map[string]struct{}{}
	b.lastDispatchAt = now
	return toDispatch
}

func startRootWatchers(context *WorkerContext) {
	go newRootWatcherSupervisor(context).run()
	go reconciliationLoop(context)
}

func watcherDispatchLoop(context *WorkerContext, rootPath string, watcher *recursiveWatcher) {
	batcher := newEventBatcher(watcherDebounceWindow)
	ticker := time.NewTicker(watcherFlushPoll)
	defer ticker.Stop()

	for {
		select {
		case path, ok := <-watcher.Events():
			if !ok {
				return
			}
			batcher.add(path)
		case <-ticker.C:
			changed := batcher.flush(time.Now())
			if len(changed) == 0 {
				continue
			}

			if context != nil && context.JobOrchestrator != nil {
				dispatchWatcherChanges(context, rootPath, changed)
			}
		}
	}
}

const defaultReconcileInterval = 24 * time.Hour

func nextReconcileWait(context *WorkerContext) time.Duration {
	scanInterval := currentIndexingPreferences(context).ScanInterval
	if scanInterval <= 0 {
		return defaultReconcileInterval
	}
	return scanInterval
}

const reconcileIntervalPoll = time.Minute

func reconciliationLoop(context *WorkerContext) {
	runReconciliationLoop(context, sleepUnlessStopped, time.Now)
}

func sleepUnlessStopped(wait time.Duration) bool {
	time.Sleep(wait)
	return true
}

func runReconciliationLoop(context *WorkerContext, waitForNextCheck func(wait time.Duration) bool, now func() time.Time) {
	lastReconcileAt := now()
	for waitForNextCheck(reconcileIntervalPoll) {
		if now().Sub(lastReconcileAt) < nextReconcileWait(context) {
			continue
		}
		lastReconcileAt = now()
		enqueuePeriodicReconciliation(context)
	}
}

func enqueuePeriodicReconciliation(context *WorkerContext) {
	for _, root := range roots.Enabled() {
		if err := enqueueFilesystemEventJob(context, root.Path, job.JobPriorityLow); err != nil {
			log.Printf("[watcher] failed to enqueue periodic reconciliation for %q: %v\n", root.Path, err)
		}
	}
}

func dispatchWatcherChanges(context *WorkerContext, rootPath string, changed []string) {
	if len(changed) > watcherMaxIndividualJobs {
		if err := enqueueFilesystemEventJob(context, rootPath, job.JobPriorityNormal); err != nil {
			log.Printf("[watcher] failed to enqueue full fs_event job: %v\n", err)
		}
		return
	}

	for _, path := range changed {
		if storagevolume.IsMarkerFile(filepath.Base(path)) {
			continue
		}
		info, statErr := os.Stat(path)

		if statErr != nil {
			payload, err := marshalPayload(StepFilePayload{Path: path})
			if err != nil {
				log.Printf("[watcher] failed to marshal mark_deleted payload for %q: %v\n", path, err)
				continue
			}
			if _, err := context.JobOrchestrator.CreateJob(PlannedJob{
				Type:     job.JobTypeFSEvent,
				Priority: job.JobPriorityNormal,
				Scope:    job.JobScope{Path: path},
				Steps: []PlannedStep{
					{
						Key:         "mark_deleted",
						Type:        job.StepTypeMarkDeleted,
						MaxAttempts: 1,
						Payload:     payload,
					},
				},
			}); err != nil {
				log.Printf("[watcher] failed to create mark_deleted job for %q: %v\n", path, err)
			}
			continue
		}

		if info.IsDir() {
			if context.FilesService == nil {
				continue
			}
			if err := persistDirectoryRow(context.FilesService, path, info); err != nil {
				log.Printf("[watcher] failed to persist directory row for %q: %v\n", path, err)
			}
			continue
		}

		fileDto := files.FileDto{
			Path:       path,
			ParentPath: filepath.Dir(path),
		}
		if parseErr := fileDto.ParseFileInfoToFileDto(info); parseErr != nil {
			continue
		}

		plan, planErr := buildFileProcessingPlan(fileDto, job.JobTypeFSEvent, job.JobPriorityNormal, currentIndexingPreferences(context))
		if planErr != nil {
			log.Printf("[watcher] failed to build plan for %q: %v\n", path, planErr)
			continue
		}

		if _, err := context.JobOrchestrator.CreateJob(plan); err != nil {
			log.Printf("[watcher] failed to create job for %q: %v\n", path, err)
		}
	}
}
