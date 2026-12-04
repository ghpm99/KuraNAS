package reindexkey

import "testing"

func TestKeysIdentifyTheScope(t *testing.T) {
	if All != "all" || ForRoot(3) != "root:3" || ForFolder(42) != "folder:42" {
		t.Fatalf("unexpected keys: %q %q %q", All, ForRoot(3), ForFolder(42))
	}
}
