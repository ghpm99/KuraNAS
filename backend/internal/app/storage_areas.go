package app

import (
	"nas-go/api/internal/api/v1/backup"
	"nas-go/api/internal/api/v1/storageroots"
	"nas-go/api/internal/api/v1/tiering"
	"nas-go/api/internal/api/v1/watchfolders"
	"nas-go/api/internal/storagepath"
)

func newStorageAreasProvider(
	rootsRepository storageroots.RepositoryInterface,
	tieringService tiering.ServiceInterface,
	backupService backup.ServiceInterface,
	watchFoldersRepository watchfolders.RepositoryInterface,
) storagepath.AreasProvider {
	return func() ([]storagepath.Area, error) {
		rootModels, err := rootsRepository.GetAll()
		if err != nil {
			return nil, err
		}
		areas := make([]storagepath.Area, 0, len(rootModels)+2)
		for _, rootModel := range rootModels {
			areas = append(areas, storagepath.Area{Kind: storagepath.AreaStorageRoot, Path: rootModel.Path, Label: rootModel.Label})
		}

		tieringSettings, err := tieringService.GetSettings()
		if err != nil {
			return nil, err
		}
		if tieringSettings.ColdDirPath != "" {
			areas = append(areas, storagepath.Area{Kind: storagepath.AreaColdTier, Path: tieringSettings.ColdDirPath})
		}

		backupSettings, err := backupService.GetSettings()
		if err != nil {
			return nil, err
		}
		if backupSettings.DestinationPath != "" {
			areas = append(areas, storagepath.Area{Kind: storagepath.AreaBackupDestination, Path: backupSettings.DestinationPath})
		}

		watchFolderModels, err := watchFoldersRepository.GetAll()
		if err != nil {
			return nil, err
		}
		for _, watchFolderModel := range watchFolderModels {
			areas = append(areas, storagepath.Area{Kind: storagepath.AreaWatchFolder, Path: watchFolderModel.Path})
		}
		return areas, nil
	}
}
