//go:build !windows

package analytics

import (
	"fmt"
	"os"
	"syscall"
)

func readVolumeCapacity(path string) (VolumeCapacity, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return VolumeCapacity{}, err
	}

	pathInfo, err := os.Stat(path)
	if err != nil {
		return VolumeCapacity{}, err
	}
	pathStat, isUnixStat := pathInfo.Sys().(*syscall.Stat_t)
	if !isUnixStat {
		return VolumeCapacity{}, fmt.Errorf("device id unavailable for %s", path)
	}

	return VolumeCapacity{
		VolumeID:   fmt.Sprintf("dev:%d", uint64(pathStat.Dev)),
		TotalBytes: int64(stat.Blocks) * int64(stat.Bsize),
		FreeBytes:  int64(stat.Bavail) * int64(stat.Bsize),
	}, nil
}
