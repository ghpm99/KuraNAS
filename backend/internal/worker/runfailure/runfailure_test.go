package runfailure

import (
	"errors"
	"fmt"
	"io/fs"
	"syscall"
	"testing"

	"nas-go/api/internal/storagevolume"
)

func TestReasonKeyFor(t *testing.T) {
	testCases := []struct {
		name     string
		err      error
		expected string
	}{
		{"no space", fmt.Errorf("write: %w", syscall.ENOSPC), ReasonNoSpace},
		{"permission", fmt.Errorf("open: %w", fs.ErrPermission), ReasonPermissionDenied},
		{"missing", fmt.Errorf("stat: %w", fs.ErrNotExist), ReasonMissing},
		{"checksum", fmt.Errorf("copy: %w", ErrChecksumMismatch), ReasonChecksum},
		{"unavailable", fmt.Errorf("root: %w", storagevolume.ErrVolumeUnavailable), ReasonUnavailable},
		{"unknown", errors.New("boom"), ReasonUnknown},
		{"nil", nil, ReasonUnknown},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := ReasonKeyFor(testCase.err); got != testCase.expected {
				t.Fatalf("ReasonKeyFor = %q, want %q", got, testCase.expected)
			}
		})
	}
}

func TestAppendStopsAtCap(t *testing.T) {
	var failedItems []FailedItem
	for index := 0; index < MaxFailedItems+10; index++ {
		failedItems = Append(failedItems, fmt.Sprintf("/file-%d", index), syscall.ENOSPC)
	}
	if len(failedItems) != MaxFailedItems {
		t.Fatalf("len = %d, want %d", len(failedItems), MaxFailedItems)
	}
	if failedItems[0].Path != "/file-0" || failedItems[0].ReasonKey != ReasonNoSpace {
		t.Fatalf("first item = %+v", failedItems[0])
	}
}
