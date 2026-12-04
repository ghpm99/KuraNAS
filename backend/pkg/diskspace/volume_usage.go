package diskspace

// VolumeUsage is the capacity of one filesystem volume, in bytes.
type VolumeUsage struct {
	TotalBytes     int64
	AvailableBytes int64
}
