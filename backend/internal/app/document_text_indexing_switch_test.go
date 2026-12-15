package app

import (
	"testing"

	"nas-go/api/internal/api/v1/configuration"
)

type fakeIndexingPreferencesReader struct {
	preferences configuration.IndexingPreferences
}

func (reader *fakeIndexingPreferencesReader) IndexingPreferences() configuration.IndexingPreferences {
	return reader.preferences
}

func TestConfigurationDocumentTextIndexingSwitchReflectsPreferenceOnEveryCall(t *testing.T) {
	reader := &fakeIndexingPreferencesReader{preferences: configuration.IndexingPreferences{IndexDocumentText: true}}
	indexingSwitch := newConfigurationDocumentTextIndexingSwitch(reader)

	if !indexingSwitch.IsDocumentTextIndexingEnabled() {
		t.Fatal("expected enabled while the preference is on")
	}

	reader.preferences.IndexDocumentText = false
	if indexingSwitch.IsDocumentTextIndexingEnabled() {
		t.Fatal("expected disabled after the preference was turned off")
	}
}
