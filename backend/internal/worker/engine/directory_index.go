package engine

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"time"

	"nas-go/api/internal/api/v1/files"
	"nas-go/api/pkg/utils"
)

func persistDirectoryRow(service files.ServiceInterface, path string, info os.FileInfo) error {
	dirDto := files.FileDto{
		Path:       path,
		ParentPath: filepath.Dir(path),
	}
	if err := dirDto.ParseFileInfoToFileDto(info); err != nil {
		return err
	}

	existing, err := service.GetFileByNameAndPath(dirDto.Name, dirDto.Path)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_, createErr := service.CreateFile(dirDto)
			return createErr
		}
		return err
	}

	if !existing.DeletedAt.HasValue {
		return nil
	}

	existing.DeletedAt = utils.Optional[time.Time]{}
	existing.UpdatedAt = dirDto.UpdatedAt
	_, updateErr := service.UpdateFile(existing)
	return updateErr
}
