package storagepath

import (
	"errors"
	"testing"
)

func TestFindOverlap(t *testing.T) {
	cases := []struct {
		name         string
		candidate    string
		areaPath     string
		isOverlapped bool
	}{
		{"equal", "/data/a", "/data/a", true},
		{"equal with trailing separator", "/data/a/", "/data/a", true},
		{"candidate inside area", "/data/a/b", "/data/a", true},
		{"candidate contains area", "/data", "/data/a", true},
		{"sibling sharing a prefix", "/data/a", "/data/ab", false},
		{"sibling sharing a prefix reversed", "/data/ab", "/data/a", false},
		{"unrelated", "/data/a", "/mnt/b", false},
		{"empty area ignored", "/data/a", "", false},
		{"blank area ignored", "/data/a", "  ", false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			area := Area{Kind: AreaColdTier, Path: testCase.areaPath}
			found, isOverlapped := FindOverlap(testCase.candidate, []Area{area})
			if isOverlapped != testCase.isOverlapped {
				t.Fatalf("expected overlap=%v, got %v", testCase.isOverlapped, isOverlapped)
			}
			if isOverlapped && found != area {
				t.Fatalf("expected %+v, got %+v", area, found)
			}
		})
	}
}

func TestFindOverlapReturnsFirstConflictingArea(t *testing.T) {
	areas := []Area{
		{Kind: AreaStorageRoot, Path: "/mnt/other", Label: "other"},
		{Kind: AreaStorageRoot, Path: "/data", Label: "data"},
		{Kind: AreaColdTier, Path: "/data/cold"},
	}

	found, isOverlapped := FindOverlap("/data/a", areas)
	if !isOverlapped || found.Label != "data" {
		t.Fatalf("expected the data root, got %+v (%v)", found, isOverlapped)
	}
}

func TestOverlapErrorMatchesSentinel(t *testing.T) {
	var err error = &OverlapError{Area: Area{Kind: AreaBackupDestination, Path: "/b"}}

	if !errors.Is(err, ErrPathOverlap) {
		t.Fatalf("expected errors.Is(ErrPathOverlap)")
	}
	if errors.Is(err, ErrPathMissing) {
		t.Fatalf("must not match unrelated sentinels")
	}
}

func TestCheckNoOverlapExcludesOwnKindAndHandlesNilProvider(t *testing.T) {
	provider := func() ([]Area, error) {
		return []Area{
			{Kind: AreaColdTier, Path: "/data/cold"},
			{Kind: AreaBackupDestination, Path: "/data/backup"},
		}, nil
	}

	if err := CheckNoOverlap("/data/cold", provider, AreaColdTier); err != nil {
		t.Fatalf("own area must be ignored, got %v", err)
	}
	var overlap *OverlapError
	if err := CheckNoOverlap("/data/cold/x", provider, AreaBackupDestination); !errors.As(err, &overlap) || overlap.Area.Kind != AreaColdTier {
		t.Fatalf("expected cold tier overlap, got %v", err)
	}
	if err := CheckNoOverlap("/data/cold", nil, ""); err != nil {
		t.Fatalf("nil provider must not fail, got %v", err)
	}
}

func TestCheckNoOverlapPropagatesProviderError(t *testing.T) {
	providerErr := errors.New("boom")
	provider := func() ([]Area, error) { return nil, providerErr }

	if err := CheckNoOverlap("/data", provider, ""); !errors.Is(err, providerErr) {
		t.Fatalf("expected provider error, got %v", err)
	}
}

func TestFindOverlapIgnoresLetterCaseOnCaseInsensitiveFileSystems(t *testing.T) {
	previous := pathsIgnoreCase
	pathsIgnoreCase = true
	t.Cleanup(func() { pathsIgnoreCase = previous })

	areas := []Area{{Kind: AreaWatchFolder, Path: "/Data/Downloads"}}
	if _, overlaps := FindOverlap("/data/downloads/Camera", areas); !overlaps {
		t.Fatalf("a nested path differing only in case must overlap")
	}
	if !IsSamePath("/DATA/Downloads", "/data/downloads") {
		t.Fatalf("paths differing only in case must be the same folder")
	}
}

func TestFindOverlapKeepsLetterCaseOnCaseSensitiveFileSystems(t *testing.T) {
	previous := pathsIgnoreCase
	pathsIgnoreCase = false
	t.Cleanup(func() { pathsIgnoreCase = previous })

	if _, overlaps := FindOverlap("/data/downloads", []Area{{Kind: AreaWatchFolder, Path: "/Data/Downloads"}}); overlaps {
		t.Fatalf("on a case-sensitive file system these are different folders")
	}
	if IsSamePath("/DATA/Downloads", "/data/downloads") {
		t.Fatalf("on a case-sensitive file system these are different folders")
	}
}
