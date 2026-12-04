package storagepath

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckFolderRejectsWithSpecificReason(t *testing.T) {
	existingFile := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(existingFile, []byte("content"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	cases := []struct {
		name      string
		candidate string
		expected  error
	}{
		{"empty", "", ErrPathEmpty},
		{"blank", "   ", ErrPathEmpty},
		{"relative", "relative/path", ErrPathRelative},
		{"missing", filepath.Join(t.TempDir(), "missing"), ErrPathMissing},
		{"not a directory", existingFile, ErrPathNotDirectory},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := CheckFolder(testCase.candidate); !errors.Is(err, testCase.expected) {
				t.Fatalf("expected %v, got %v", testCase.expected, err)
			}
		})
	}
}

func TestCheckFolderReturnsCleanedPathAndLeavesNoProbeBehind(t *testing.T) {
	directory := t.TempDir()

	cleanPath, err := CheckFolder("  " + directory + string(filepath.Separator) + "." + "  ")
	if err != nil {
		t.Fatalf("CheckFolder: %v", err)
	}
	if cleanPath != directory {
		t.Fatalf("expected %q, got %q", directory, cleanPath)
	}
	remaining, err := os.ReadDir(directory)
	if err != nil || len(remaining) != 0 {
		t.Fatalf("expected an empty directory, got %v (err %v)", remaining, err)
	}
}

func TestCheckFolderRejectsUnreadableDirectory(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission checks are bypassed for root")
	}
	directory := t.TempDir()
	if err := os.Chmod(directory, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(directory, 0o755) })

	if _, err := CheckFolder(directory); !errors.Is(err, ErrPathNotReadable) {
		t.Fatalf("expected ErrPathNotReadable, got %v", err)
	}
}

func TestCheckFolderRejectsUnwritableDirectory(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission checks are bypassed for root")
	}
	directory := t.TempDir()
	if err := os.Chmod(directory, 0o555); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(directory, 0o755) })

	if _, err := CheckFolder(directory); !errors.Is(err, ErrPathNotWritable) {
		t.Fatalf("expected ErrPathNotWritable, got %v", err)
	}
}

func TestCheckAbsoluteNeverTouchesTheDisk(t *testing.T) {
	cleanPath, err := CheckAbsolute("/does/not/../exist/")
	if err != nil || cleanPath != "/does/exist" {
		t.Fatalf("expected /does/exist, got %q (err %v)", cleanPath, err)
	}
}
