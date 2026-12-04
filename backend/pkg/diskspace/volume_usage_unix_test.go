//go:build !windows

package diskspace

import "testing"

func TestVolumeUsageAtReportsTotalAtLeastAvailable(t *testing.T) {
	usage, err := VolumeUsageAt(t.TempDir())
	if err != nil {
		t.Fatalf("VolumeUsageAt: %v", err)
	}
	if usage.AvailableBytes <= 0 || usage.TotalBytes < usage.AvailableBytes {
		t.Fatalf("usage = %+v, want total >= available > 0", usage)
	}
}

func TestVolumeUsageAtMissingPathFails(t *testing.T) {
	if _, err := VolumeUsageAt(t.TempDir() + "/missing"); err == nil {
		t.Fatal("expected an error for a missing path")
	}
}
