package app

import "nas-go/api/internal/api/v1/configuration"

type indexingPreferencesReader interface {
	IndexingPreferences() configuration.IndexingPreferences
}

type configurationDocumentTextIndexingSwitch struct {
	preferences indexingPreferencesReader
}

func newConfigurationDocumentTextIndexingSwitch(preferences indexingPreferencesReader) *configurationDocumentTextIndexingSwitch {
	return &configurationDocumentTextIndexingSwitch{preferences: preferences}
}

func (indexingSwitch *configurationDocumentTextIndexingSwitch) IsDocumentTextIndexingEnabled() bool {
	return indexingSwitch.preferences.IndexingPreferences().IndexDocumentText
}
