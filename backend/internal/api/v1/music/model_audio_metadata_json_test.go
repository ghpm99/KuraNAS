package music

import (
	"encoding/json"
	"testing"
)

func TestAudioMetadataModelSerializesOnlySnakeCaseKeys(t *testing.T) {
	encoded, err := json.Marshal(AudioMetadataModel{ID: 1, FileId: 2, Path: "/a.mp3"})
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]any
	if err := json.Unmarshal(encoded, &keys); err != nil {
		t.Fatal(err)
	}
	for _, expectedKey := range []string{"id", "file_id", "path", "created_at", "title"} {
		if _, found := keys[expectedKey]; !found {
			t.Errorf("chave %q ausente", expectedKey)
		}
	}
	for _, legacyKey := range []string{"ID", "FileId", "Path", "CreatedAt"} {
		if _, found := keys[legacyKey]; found {
			t.Errorf("chave %q não deveria existir", legacyKey)
		}
	}
}
