//go:build windows

package analytics

import (
	"strings"

	"golang.org/x/sys/windows"
)

func readVolumeCapacity(path string) (VolumeCapacity, error) {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return VolumeCapacity{}, err
	}

	var volumeMountPoint [windows.MAX_PATH + 1]uint16
	if err := windows.GetVolumePathName(pathPtr, &volumeMountPoint[0], uint32(len(volumeMountPoint))); err != nil {
		return VolumeCapacity{}, err
	}

	var freeBytesAvailable uint64
	var totalBytes uint64
	var totalFreeBytes uint64
	if err := windows.GetDiskFreeSpaceEx(pathPtr, &freeBytesAvailable, &totalBytes, &totalFreeBytes); err != nil {
		return VolumeCapacity{}, err
	}

	return VolumeCapacity{
		VolumeID:   strings.ToLower(windows.UTF16ToString(volumeMountPoint[:])),
		TotalBytes: int64(totalBytes),
		FreeBytes:  int64(freeBytesAvailable),
	}, nil
}
