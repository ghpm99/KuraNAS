package hiddensystem

import "testing"

func TestIsHiddenSystemNameMatchesTheFixedListIgnoringCase(t *testing.T) {
	hiddenNames := []string{"desktop.ini", "Desktop.ini", "Thumbs.db", ".DS_Store", "$RECYCLE.BIN", "System Volume Information"}
	for _, hiddenName := range hiddenNames {
		if !IsHiddenSystemName(hiddenName) {
			t.Fatalf("%q must be a hidden system name", hiddenName)
		}
	}
}

func TestIsHiddenSystemNameKeepsOwnerDotFiles(t *testing.T) {
	ownerNames := []string{".notes.txt", ".config", "thumbs.db.jpg", "photo.jpg", "System Volume"}
	for _, ownerName := range ownerNames {
		if IsHiddenSystemName(ownerName) {
			t.Fatalf("%q belongs to the owner and must not be hidden", ownerName)
		}
	}
}

func TestHasHiddenSystemSegmentFindsAnyLevel(t *testing.T) {
	if !HasHiddenSystemSegment("/data/$RECYCLE.BIN/S-1-5/photo.jpg") {
		t.Fatalf("a file inside a hidden system folder must be detected")
	}
	if !HasHiddenSystemSegment("/data/fotos/Thumbs.db") {
		t.Fatalf("a hidden system file must be detected")
	}
	if HasHiddenSystemSegment("/data/fotos/.notes/photo.jpg") {
		t.Fatalf("owner dot folders must not be detected")
	}
}
