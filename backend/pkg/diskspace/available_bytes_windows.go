//go:build windows

package diskspace

import "golang.org/x/sys/windows"

func AvailableBytesAt(path string) (int64, error) {
	usage, err := VolumeUsageAt(path)
	if err != nil {
		return 0, err
	}
	return usage.AvailableBytes, nil
}

// VolumeUsageAt reports the total and available bytes of the volume holding path.
func VolumeUsageAt(path string) (VolumeUsage, error) {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return VolumeUsage{}, err
	}

	var freeBytesAvailable, totalBytes, totalFreeBytes uint64
	if err := windows.GetDiskFreeSpaceEx(pathPtr, &freeBytesAvailable, &totalBytes, &totalFreeBytes); err != nil {
		return VolumeUsage{}, err
	}
	return VolumeUsage{TotalBytes: int64(totalBytes), AvailableBytes: int64(freeBytesAvailable)}, nil
}
