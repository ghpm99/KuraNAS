package engine

import (
	"log"
	"nas-go/api/internal/roots"
	"nas-go/api/internal/worker/job"
	"sync"
	"time"
)

const rootAvailabilityPoll = 30 * time.Second

type rootWatcherStarter func(rootPath string, onError func(error)) (*recursiveWatcher, error)

type rootWatcherSupervisor struct {
	mu                 sync.Mutex
	context            *WorkerContext
	watchersByRoot     map[string]*recursiveWatcher
	rootsMissingEvents map[string]bool
	startWatcher       rootWatcherStarter
	isRootAvailable    func(roots.Root) bool
	enqueueReconcile   func(rootPath string)
	startDispatchLoop  func(rootPath string, watcher *recursiveWatcher)
}

func newRootWatcherSupervisor(context *WorkerContext) *rootWatcherSupervisor {
	supervisor := &rootWatcherSupervisor{
		context:            context,
		watchersByRoot:     make(map[string]*recursiveWatcher),
		rootsMissingEvents: make(map[string]bool),
		startWatcher:       newRecursiveWatcher,
		isRootAvailable:    roots.IsAvailable,
	}
	supervisor.enqueueReconcile = supervisor.enqueueRootReconciliation
	supervisor.startDispatchLoop = func(rootPath string, watcher *recursiveWatcher) {
		go watcherDispatchLoop(context, rootPath, watcher)
	}
	return supervisor
}

func (supervisor *rootWatcherSupervisor) run() {
	supervisor.syncWithRegistry()
	availabilityTicker := time.NewTicker(rootAvailabilityPoll)
	defer availabilityTicker.Stop()

	for {
		select {
		case <-roots.Changes():
		case <-availabilityTicker.C:
		}
		supervisor.syncWithRegistry()
	}
}

func (supervisor *rootWatcherSupervisor) syncWithRegistry() {
	supervisor.mu.Lock()
	defer supervisor.mu.Unlock()

	watchableRoots := supervisor.collectWatchableRoots()
	supervisor.closeWatchersOutside(watchableRoots)
	for rootPath := range watchableRoots {
		supervisor.ensureWatching(rootPath)
	}
}

func (supervisor *rootWatcherSupervisor) collectWatchableRoots() map[string]bool {
	watchableRoots := make(map[string]bool)
	availableRoots, missingRoots := []roots.Root{}, []roots.Root{}
	for _, root := range roots.Enabled() {
		if !supervisor.isRootAvailable(root) {
			supervisor.rootsMissingEvents[root.Path] = true
			missingRoots = append(missingRoots, root)
			continue
		}
		watchableRoots[root.Path] = true
		availableRoots = append(availableRoots, root)
	}
	if supervisor.context != nil && supervisor.context.RootAvailabilityObserver != nil {
		supervisor.context.RootAvailabilityObserver.ObserveRoots(availableRoots, missingRoots)
	}
	return watchableRoots
}

func (supervisor *rootWatcherSupervisor) closeWatchersOutside(watchableRoots map[string]bool) {
	for rootPath, watcher := range supervisor.watchersByRoot {
		if watchableRoots[rootPath] {
			continue
		}
		if err := watcher.Close(); err != nil {
			log.Printf("[watcher] failed to close watcher for %q: %v\n", rootPath, err)
		}
		delete(supervisor.watchersByRoot, rootPath)
	}
}

func (supervisor *rootWatcherSupervisor) ensureWatching(rootPath string) {
	if _, isWatched := supervisor.watchersByRoot[rootPath]; isWatched {
		return
	}

	watcher, err := supervisor.startWatcher(rootPath, func(error) {
		supervisor.enqueueReconcile(rootPath)
	})
	if err != nil {
		supervisor.handleWatcherStartFailure(rootPath, err)
		return
	}
	supervisor.watchersByRoot[rootPath] = watcher
	supervisor.startDispatchLoop(rootPath, watcher)

	if supervisor.rootsMissingEvents[rootPath] {
		delete(supervisor.rootsMissingEvents, rootPath)
		supervisor.enqueueReconcile(rootPath)
	}
}

func (supervisor *rootWatcherSupervisor) handleWatcherStartFailure(rootPath string, err error) {
	log.Printf("[watcher] native watcher unavailable for %q (%v); reconciling and retrying\n", rootPath, err)
	if supervisor.rootsMissingEvents[rootPath] {
		return
	}
	supervisor.rootsMissingEvents[rootPath] = true
	supervisor.enqueueReconcile(rootPath)
}

func (supervisor *rootWatcherSupervisor) watchedRootPaths() []string {
	supervisor.mu.Lock()
	defer supervisor.mu.Unlock()

	rootPaths := make([]string, 0, len(supervisor.watchersByRoot))
	for rootPath := range supervisor.watchersByRoot {
		rootPaths = append(rootPaths, rootPath)
	}
	return rootPaths
}

func (supervisor *rootWatcherSupervisor) enqueueRootReconciliation(rootPath string) {
	if err := enqueueFilesystemEventJob(supervisor.context, rootPath, job.JobPriorityNormal); err != nil {
		log.Printf("[watcher] failed to enqueue reconciliation for %q: %v\n", rootPath, err)
	}
}
