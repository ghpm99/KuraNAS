package engine

import (
	"log"
	"os"
	"path/filepath"

	"nas-go/api/internal/api/v1/files"
	"nas-go/api/internal/api/v1/trash"
	"nas-go/api/internal/hiddensystem"

	"github.com/fsnotify/fsnotify"
)

type recursiveWatcher struct {
	root    string
	watcher *fsnotify.Watcher
	events  chan string
	onError func(error)
	done    chan struct{}
}

func newRecursiveWatcher(root string, onError func(error)) (*recursiveWatcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	recursive := &recursiveWatcher{
		root:    root,
		watcher: watcher,
		events:  make(chan string, 1024),
		onError: onError,
		done:    make(chan struct{}),
	}

	if err := recursive.watchTree(root, false); err != nil {
		watcher.Close()
		return nil, err
	}

	go recursive.run()
	return recursive, nil
}

// Events emits the paths that changed on disk, one per event.
func (rw *recursiveWatcher) Events() <-chan string {
	return rw.events
}

func (rw *recursiveWatcher) Close() error {
	close(rw.done)
	return rw.watcher.Close()
}

func (rw *recursiveWatcher) watchTree(dir string, emitPaths bool) error {
	return filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if path != rw.root && hiddensystem.IsHiddenSystemName(entry.Name()) {
			return skipHiddenSystemEntry(entry)
		}
		if entry.IsDir() {
			if trash.IsInsideTrash(rw.root, path) {
				return filepath.SkipDir
			}
			if watchErr := rw.watcher.Add(path); watchErr != nil {
				log.Printf("[watcher] failed to watch %q: %v\n", path, watchErr)
			}
		}
		if emitPaths && path != dir {
			rw.emit(path)
		}
		return nil
	})
}

func (rw *recursiveWatcher) emit(path string) {
	if files.IsUploadTemporaryFile(path) {
		return
	}
	select {
	case rw.events <- path:
	case <-rw.done:
	}
}

func (rw *recursiveWatcher) run() {
	defer close(rw.events)
	for {
		select {
		case <-rw.done:
			return
		case event, ok := <-rw.watcher.Events:
			if !ok {
				return
			}
			rw.handleEvent(event)
		case err, ok := <-rw.watcher.Errors:
			if !ok {
				return
			}
			rw.handleError(err)
		}
	}
}

func (rw *recursiveWatcher) handleEvent(event fsnotify.Event) {
	if event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename) == 0 {
		return
	}

	if trash.IsInsideTrash(rw.root, event.Name) {
		return
	}
	if hiddensystem.IsHiddenSystemName(filepath.Base(event.Name)) {
		return
	}

	if event.Op&fsnotify.Create != 0 {
		if info, statErr := os.Stat(event.Name); statErr == nil && info.IsDir() {
			if err := rw.watchTree(event.Name, true); err != nil {
				rw.handleError(err)
			}
		}
	}

	rw.emit(event.Name)
}

func (rw *recursiveWatcher) handleError(err error) {
	if err == nil {
		return
	}
	log.Printf("[watcher] filesystem watcher error: %v\n", err)
	if rw.onError != nil {
		rw.onError(err)
	}
}
