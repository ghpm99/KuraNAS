package watcher

import (
	"io/fs"
	"nas-go/api/internal/api/v1/libraries"
	"nas-go/api/internal/api/v1/trash"
	"nas-go/api/internal/api/v1/watchfolders"
	"nas-go/api/pkg/utils"
	"path/filepath"
	"sort"
	"strings"
)

type ScannedFile struct {
	SourcePath string
	Category   libraries.LibraryCategory
}

func ScanWatchFolder(watchFolder watchfolders.WatchFolderModel) ([]ScannedFile, error) {
	files := make([]ScannedFile, 0)
	err := filepath.WalkDir(watchFolder.Path, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == trash.DirName {
				return fs.SkipDir
			}
			return nil
		}

		category, ok := classifyWatchFile(path)
		if !ok {
			return nil
		}

		files = append(files, ScannedFile{
			SourcePath: path,
			Category:   category,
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
