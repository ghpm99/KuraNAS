package engine

import (
	"errors"
	"nas-go/api/internal/roots"
	"sort"
	"sync"
	"testing"
)

type supervisorProbe struct {
	mu                 sync.Mutex
	reconciledRoots    []string
	availabilityByPath map[string]bool
	failingRoots       map[string]bool
}

func (probe *supervisorProbe) reconciled() []string {
	probe.mu.Lock()
	defer probe.mu.Unlock()
	return append([]string(nil), probe.reconciledRoots...)
}

func newProbedSupervisor(t *testing.T) (*rootWatcherSupervisor, *supervisorProbe) {
	t.Helper()
	probe := &supervisorProbe{availabilityByPath: map[string]bool{}, failingRoots: map[string]bool{}}
	supervisor := newRootWatcherSupervisor(&WorkerContext{})
	supervisor.isRootAvailable = func(root roots.Root) bool {
		probe.mu.Lock()
		defer probe.mu.Unlock()
		isAvailable, isKnown := probe.availabilityByPath[root.Path]
		return !isKnown || isAvailable
	}
	supervisor.startWatcher = func(rootPath string, onError func(error)) (*recursiveWatcher, error) {
		probe.mu.Lock()
		isFailing := probe.failingRoots[rootPath]
		probe.mu.Unlock()
		if isFailing {
			return nil, errors.New("too many open files")
		}
		return newRecursiveWatcher(rootPath, onError)
	}
	supervisor.enqueueReconcile = func(rootPath string) {
		probe.mu.Lock()
		defer probe.mu.Unlock()
		probe.reconciledRoots = append(probe.reconciledRoots, rootPath)
	}
	supervisor.startDispatchLoop = func(string, *recursiveWatcher) {}
	t.Cleanup(func() {
		roots.Reset()
		supervisor.mu.Lock()
		defer supervisor.mu.Unlock()
		for _, watcher := range supervisor.watchersByRoot {
			watcher.Close()
		}
	})
	return supervisor, probe
}

func assertWatchedRoots(t *testing.T, supervisor *rootWatcherSupervisor, expectedRoots ...string) {
	t.Helper()
	watchedRoots := supervisor.watchedRootPaths()
	sort.Strings(watchedRoots)
	sort.Strings(expectedRoots)
	if len(watchedRoots) != len(expectedRoots) {
		t.Fatalf("expected watched roots %v, got %v", expectedRoots, watchedRoots)
	}
	for index := range expectedRoots {
		if watchedRoots[index] != expectedRoots[index] {
			t.Fatalf("expected watched roots %v, got %v", expectedRoots, watchedRoots)
		}
	}
}

func TestSupervisorWithoutRootsWatchesNothing(t *testing.T) {
	supervisor, _ := newProbedSupervisor(t)
	roots.Set([]roots.Root{})
	supervisor.syncWithRegistry()
	assertWatchedRoots(t, supervisor)
}

func TestSupervisorFollowsRegisteredRoots(t *testing.T) {
	supervisor, probe := newProbedSupervisor(t)
	primaryRoot := t.TempDir()
	registeredLater := t.TempDir()

	roots.Set([]roots.Root{{ID: 1, Path: primaryRoot, Enabled: true}})
	supervisor.syncWithRegistry()
	assertWatchedRoots(t, supervisor, primaryRoot)

	roots.Set([]roots.Root{{ID: 1, Path: primaryRoot, Enabled: true}, {ID: 2, Path: registeredLater, Enabled: true}})
	supervisor.syncWithRegistry()
	assertWatchedRoots(t, supervisor, primaryRoot, registeredLater)

	if reconciled := probe.reconciled(); len(reconciled) != 0 {
		t.Fatalf("registration already launches its own indexing; no extra reconciliation expected, got %v", reconciled)
	}
}

func TestSupervisorClosesWatcherOfDisabledAndRemovedRoots(t *testing.T) {
	supervisor, _ := newProbedSupervisor(t)
	disabledRoot := t.TempDir()
	removedRoot := t.TempDir()

	roots.Set([]roots.Root{{ID: 1, Path: disabledRoot, Enabled: true}, {ID: 2, Path: removedRoot, Enabled: true}})
	supervisor.syncWithRegistry()
	supervisor.mu.Lock()
	removedWatcher := supervisor.watchersByRoot[removedRoot]
	supervisor.mu.Unlock()

	roots.Set([]roots.Root{{ID: 1, Path: disabledRoot, Enabled: false}})
	supervisor.syncWithRegistry()
	assertWatchedRoots(t, supervisor)

	if _, isOpen := <-removedWatcher.Events(); isOpen {
		t.Fatalf("the watcher of a removed root must be closed")
	}
}

func TestSupervisorReenablingRootWatchesItAgain(t *testing.T) {
	supervisor, _ := newProbedSupervisor(t)
	rootPath := t.TempDir()

	roots.Set([]roots.Root{{ID: 1, Path: rootPath, Enabled: false}})
	supervisor.syncWithRegistry()
	assertWatchedRoots(t, supervisor)

	roots.Set([]roots.Root{{ID: 1, Path: rootPath, Enabled: true}})
	supervisor.syncWithRegistry()
	assertWatchedRoots(t, supervisor, rootPath)
}

func TestSupervisorRewatchesAndReconcilesWhenVolumeReturns(t *testing.T) {
	supervisor, probe := newProbedSupervisor(t)
	externalRoot := t.TempDir()
	roots.Set([]roots.Root{{ID: 1, Path: externalRoot, Enabled: true}})

	supervisor.syncWithRegistry()
	assertWatchedRoots(t, supervisor, externalRoot)

	probe.mu.Lock()
	probe.availabilityByPath[externalRoot] = false
	probe.mu.Unlock()
	supervisor.syncWithRegistry()
	assertWatchedRoots(t, supervisor)

	probe.mu.Lock()
	probe.availabilityByPath[externalRoot] = true
	probe.mu.Unlock()
	supervisor.syncWithRegistry()
	assertWatchedRoots(t, supervisor, externalRoot)

	reconciled := probe.reconciled()
	if len(reconciled) != 1 || reconciled[0] != externalRoot {
		t.Fatalf("a returning volume must be reconciled once, got %v", reconciled)
	}
}

func TestSupervisorReconcilesAndRetriesRootWhoseWatcherFailed(t *testing.T) {
	supervisor, probe := newProbedSupervisor(t)
	rootPath := t.TempDir()
	probe.failingRoots[rootPath] = true
	roots.Set([]roots.Root{{ID: 1, Path: rootPath, Enabled: true}})

	supervisor.syncWithRegistry()
	assertWatchedRoots(t, supervisor)
	if reconciled := probe.reconciled(); len(reconciled) != 1 || reconciled[0] != rootPath {
		t.Fatalf("a failed watcher must enqueue a reconciliation of its root, got %v", reconciled)
	}

	supervisor.syncWithRegistry()
	if reconciled := probe.reconciled(); len(reconciled) != 1 {
		t.Fatalf("repeated failures must not pile up reconciliations, got %v", reconciled)
	}

	probe.mu.Lock()
	probe.failingRoots[rootPath] = false
	probe.mu.Unlock()
	supervisor.syncWithRegistry()
	assertWatchedRoots(t, supervisor, rootPath)
	if reconciled := probe.reconciled(); len(reconciled) != 2 {
		t.Fatalf("the watcher coming up after failures must reconcile what was missed, got %v", reconciled)
	}
}
