package watcher

import (
	"io/fs"
	"nas-go/api/internal/api/v1/libraries"
	"nas-go/api/internal/api/v1/trash"
	"nas-go/api/internal/api/v1/watchfolders"
	"nas-go/api/internal/hiddensystem"
	"nas-go/api/pkg/utils"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type ScannedFile struct {
	SourcePath   string
	RelativePath string
	Category     libraries.LibraryCategory
	Size         int64
	ModTime      time.Time
}

func ScanWatchFolder(watchFolder watchfolders.WatchFolderModel) ([]ScannedFile, error) {
	files := make([]ScannedFile, 0)
	err := filepath.WalkDir(watchFolder.Path, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if hiddensystem.IsHiddenSystemName(d.Name()) {
			return skipHiddenSystemEntry(d)
		}
		if d.IsDir() {
			if d.Name() == trash.DirName {
				return fs.SkipDir
			}
			return nil
		}

		category, isMedia := classifyWatchFile(path)
		if !isMedia {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}
		relativePath, err := filepath.Rel(watchFolder.Path, path)
		if err != nil {
			return nil
		}

		files = append(files, ScannedFile{
			SourcePath:   path,
			RelativePath: relativePath,
			Category:     category,
			Size:         info.Size(),
			ModTime:      info.ModTime(),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(files, func(i int, j int) bool {
		return files[i].SourcePath < files[j].SourcePath
	})

	return files, nil
}

func classifyWatchFile(path string) (libraries.LibraryCategory, bool) {
	formatType := utils.GetFormatTypeByExtension(strings.ToLower(filepath.Ext(path)))
	switch formatType.Type {
	case utils.FormatTypeImage:
		return libraries.LibraryCategoryImages, true
	case utils.FormatTypeAudio:
		return libraries.LibraryCategoryMusic, true
	case utils.FormatTypeVideo:
		return libraries.LibraryCategoryVideos, true
	case utils.FormatTypeDocument:
		return libraries.LibraryCategoryDocuments, true
	default:
		return "", false
	}
}

func skipHiddenSystemEntry(entry fs.DirEntry) error {
	if entry.IsDir() {
		return fs.SkipDir
	}
	return nil
}
