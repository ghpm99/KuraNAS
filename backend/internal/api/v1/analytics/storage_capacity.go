package analytics

import (
	"errors"

	"nas-go/api/internal/roots"
	"nas-go/api/pkg/applog"
)

var ErrStorageCapacityUnavailable = errors.New("storage capacity unavailable for every enabled root")

// VolumeCapacity is the size of one physical volume; VolumeID is stable per
// volume so roots sharing it are counted once.
type VolumeCapacity struct {
	VolumeID   string
	TotalBytes int64
	FreeBytes  int64
}

// StorageCapacityReader returns the summed total and free bytes of the
// volumes behind every enabled storage root.
type StorageCapacityReader interface {
	ReadCapacity() (totalBytes int64, freeBytes int64, err error)
}

type enabledRootsCapacityReader struct {
	listEnabledRootPaths func() []string
	readVolume           func(path string) (VolumeCapacity, error)
}

func newEnabledRootsCapacityReader() StorageCapacityReader {
	return &enabledRootsCapacityReader{
		listEnabledRootPaths: listEnabledRootPaths,
		readVolume:           readVolumeCapacity,
	}
}

func listEnabledRootPaths() []string {
	enabledRoots := roots.Enabled()
	paths := make([]string, 0, len(enabledRoots))
	for _, root := range enabledRoots {
		paths = append(paths, root.Path)
	}
	return paths
}

func (reader *enabledRootsCapacityReader) ReadCapacity() (int64, int64, error) {
	volumesById := map[string]VolumeCapacity{}
	for _, rootPath := range reader.listEnabledRootPaths() {
		volume, err := reader.readVolume(rootPath)
		if err != nil {
			applog.Warn("analytics: storage root capacity unreadable", "path", rootPath, "error", err)
			continue
		}
		volumesById[volume.VolumeID] = volume
	}

	if len(volumesById) == 0 {
		return 0, 0, ErrStorageCapacityUnavailable
	}

	var totalBytes, freeBytes int64
	for _, volume := range volumesById {
		totalBytes += volume.TotalBytes
		freeBytes += volume.FreeBytes
	}
	return totalBytes, freeBytes, nil
}
