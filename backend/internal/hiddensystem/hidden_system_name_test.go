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
