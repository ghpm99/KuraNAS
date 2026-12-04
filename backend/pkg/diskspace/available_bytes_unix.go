//go:build !windows

package diskspace

import "syscall"

func AvailableBytesAt(path string) (int64, error) {
	usage, err := VolumeUsageAt(path)
	if err != nil {
		return 0, err
	}
	return usage.AvailableBytes, nil
}

// VolumeUsageAt reports the total and available bytes of the volume holding path.
func VolumeUsageAt(path string) (VolumeUsage, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return VolumeUsage{}, err
	}
	blockSize := int64(stat.Bsize)
	return VolumeUsage{
		TotalBytes:     int64(stat.Blocks) * blockSize,
		AvailableBytes: int64(stat.Bavail) * blockSize,
	}, nil
}
