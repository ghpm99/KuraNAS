package configuration

import (
	"database/sql"
	"encoding/json"
	"errors"
	"nas-go/api/internal/config"
	"nas-go/api/internal/roots"
	"nas-go/api/pkg/database"
	"testing"
)

type serviceRepoMock struct {
	db                    *database.DbContext
	getSettingsDocumentFn func(settingKey string) (string, error)
	upsertSettingsFn      func(tx *sql.Tx, settingKey string, payload string) error
}

func (m *serviceRepoMock) GetDbContext() *database.DbContext { return m.db }

func (m *serviceRepoMock) GetSettingsDocument(settingKey string) (string, error) {
	if m.getSettingsDocumentFn != nil {
		return m.getSettingsDocumentFn(settingKey)
	}
	return "", sql.ErrNoRows
}

func (m *serviceRepoMock) UpsertSettingsDocument(tx *sql.Tx, settingKey string, payload string) error {
	if m.upsertSettingsFn != nil {
		return m.upsertSettingsFn(tx, settingKey, payload)
	}
	return nil
}

func newConfigurationServiceForTest(t *testing.T, repo *serviceRepoMock) *Service {
	t.Helper()
	repo.db = database.NewDbContext(nil)
	return &Service{Repository: repo}
}

func TestConfigurationServiceGetSettingsUsesDefaultsWhenMissing(t *testing.T) {
	originalEntryPoint := config.AppConfig.EntryPoint
	originalLang := config.AppConfig.Lang
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntryPoint
		config.AppConfig.Lang = originalLang
	})

	config.AppConfig.EntryPoint = "/runtime"
	config.AppConfig.Lang = "pt-BR"

	service := newConfigurationServiceForTest(t, &serviceRepoMock{
		getSettingsDocumentFn: func(settingKey string) (string, error) {
			if settingKey != settingsStorageKey {
				t.Fatalf("unexpected setting key %s", settingKey)
			}
			return "", sql.ErrNoRows
		},
	})

	settings, err := service.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings returned error: %v", err)
	}
	if settings.Language.Current != "pt-BR" {
		t.Fatalf("expected current locale from config, got %s", settings.Language.Current)
	}
	if settings.Players.ImageSlideshowSeconds != 4 {
		t.Fatalf("expected default slideshow seconds, got %d", settings.Players.ImageSlideshowSeconds)
	}
}

func TestConfigurationServiceUpdateSettingsPersistsNormalizedState(t *testing.T) {
	originalLang := config.AppConfig.Lang
	t.Cleanup(func() {
		config.AppConfig.Lang = originalLang
	})

	var storedPayload string
	service := newConfigurationServiceForTest(t, &serviceRepoMock{
		upsertSettingsFn: func(tx *sql.Tx, settingKey string, payload string) error {
			if settingKey != settingsStorageKey {
				t.Fatalf("unexpected setting key %s", settingKey)
			}
			storedPayload = payload
			return nil
		},
	})

	settings, err := service.UpdateSettings(UpdateSettingsRequest{
		Indexing: &IndexingSettingsRequest{
			ScanOnStartup:    boolPtr(false),
			ExtractMetadata:  boolPtr(true),
			GeneratePreviews: boolPtr(false),
		},
		Players: &PlayerSettingsRequest{
			RememberMusicQueue:    true,
			RememberVideoProgress: true,
			AutoplayNextVideo:     false,
			ImageSlideshowSeconds: 8,
		},
		Appearance: &AppearanceSettingsRequest{
			AccentColor:  "cyan",
			ReduceMotion: true,
			ThemeMode:    "light",
		},
		Language: &LanguageSettingsRequest{
			Current: "en-US",
		},
	})
	if err != nil {
		t.Fatalf("UpdateSettings returned error: %v", err)
	}

	if settings.Appearance.AccentColor != "cyan" {
		t.Fatalf("expected accent color to be persisted")
	}
	if settings.Appearance.ThemeMode != "light" {
		t.Fatalf("expected theme mode to be persisted")
	}
	if settings.Players.ImageSlideshowSeconds != 8 {
		t.Fatalf("expected slideshow seconds to be persisted")
	}
	if config.AppConfig.Lang != "en-US" {
		t.Fatalf("expected runtime language to be updated")
	}
	if storedPayload == "" {
		t.Fatalf("expected serialized payload to be stored")
	}
}

func TestConfigurationServiceUpdateSettingsValidatesRequest(t *testing.T) {
	service := newConfigurationServiceForTest(t, &serviceRepoMock{})

	_, err := service.UpdateSettings(UpdateSettingsRequest{
		Players: &PlayerSettingsRequest{
			ImageSlideshowSeconds: 1,
		},
		Appearance: &AppearanceSettingsRequest{
			AccentColor: "unknown",
		},
		Language: &LanguageSettingsRequest{
			Current: "de-DE",
		},
	})
	if err == nil {
		t.Fatalf("expected validation error")
	}
	if !errors.Is(err, ErrInvalidSettingsRequest) {
		t.Fatalf("expected invalid request error, got %v", err)
	}
}

func validCapturesUpdateRequest(savePath string) UpdateSettingsRequest {
	return UpdateSettingsRequest{
		Captures:   &CapturesSettingsRequest{SavePath: savePath},
		Players:    &PlayerSettingsRequest{ImageSlideshowSeconds: 4},
		Appearance: &AppearanceSettingsRequest{AccentColor: "violet"},
		Language:   &LanguageSettingsRequest{Current: "en-US"},
	}
}

func TestConfigurationServiceUpdateSettingsRejectsCapturesPathInsideRoot(t *testing.T) {
	originalEntry := config.AppConfig.EntryPoint
	originalCaptures := config.AppConfig.CapturesPath
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntry
		config.AppConfig.CapturesPath = originalCaptures
		roots.Reset()
	})
	config.AppConfig.EntryPoint = "/srv/media"
	roots.Set([]roots.Root{{Path: "/srv/media", Label: "media", Enabled: true}})

	service := newConfigurationServiceForTest(t, &serviceRepoMock{})

	for _, inside := range []string{"/srv/media", "/srv/media/capturas/.uploads"} {
		_, err := service.UpdateSettings(validCapturesUpdateRequest(inside))
		if !errors.Is(err, ErrCapturesPathInsideRoot) {
			t.Fatalf("path %q: expected ErrCapturesPathInsideRoot, got %v", inside, err)
		}
	}
}

func TestConfigurationServiceUpdateSettingsAcceptsCapturesPathOutsideRoots(t *testing.T) {
	originalEntry := config.AppConfig.EntryPoint
	originalCaptures := config.AppConfig.CapturesPath
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntry
		config.AppConfig.CapturesPath = originalCaptures
		roots.Reset()
	})
	config.AppConfig.EntryPoint = "/srv/media"
	roots.Set([]roots.Root{{Path: "/srv/media", Label: "media", Enabled: true}})

	service := newConfigurationServiceForTest(t, &serviceRepoMock{})

	settings, err := service.UpdateSettings(validCapturesUpdateRequest("/srv/capturas"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if settings.Captures.SavePath != "/srv/capturas" {
		t.Fatalf("expected captures path persisted, got %q", settings.Captures.SavePath)
	}
	if config.AppConfig.CapturesPath != "/srv/capturas" {
		t.Fatalf("expected runtime captures path applied, got %q", config.AppConfig.CapturesPath)
	}
}

func TestConfigurationServiceGetTranslationFilePathFallsBackOnError(t *testing.T) {
	originalLang := config.AppConfig.Lang
	t.Cleanup(func() {
		config.AppConfig.Lang = originalLang
	})
	config.AppConfig.Lang = "en-US"

	service := newConfigurationServiceForTest(t, &serviceRepoMock{
		getSettingsDocumentFn: func(settingKey string) (string, error) {
			return "", errors.New("read failed")
		},
	})

	path, err := service.GetTranslationFilePath()
	if err == nil {
		t.Fatalf("expected error to be returned")
	}
	if path == "" {
		t.Fatalf("expected fallback translation path")
	}
}

func TestConfigurationServiceApplyRuntimeSettingsUsesStoredLocale(t *testing.T) {
	originalLang := config.AppConfig.Lang
	t.Cleanup(func() {
		config.AppConfig.Lang = originalLang
	})
	config.AppConfig.Lang = "pt-BR"

	payload, err := json.Marshal(settingsState{
		Language: languageSettingsState{
			Current: "en-US",
		},
	})
	if err != nil {
		t.Fatalf("failed to marshal stored settings: %v", err)
	}

	service := newConfigurationServiceForTest(t, &serviceRepoMock{
		getSettingsDocumentFn: func(settingKey string) (string, error) {
			if settingKey != settingsStorageKey {
				t.Fatalf("unexpected setting key %s", settingKey)
			}
			return string(payload), nil
		},
	})

	if err := service.ApplyRuntimeSettings(); err != nil {
		t.Fatalf("ApplyRuntimeSettings returned error: %v", err)
	}
	if config.AppConfig.Lang != "en-US" {
		t.Fatalf("expected runtime language to be updated, got %s", config.AppConfig.Lang)
	}
}

func TestResolveLocaleAllBranches(t *testing.T) {
	originalLang := config.AppConfig.Lang
	t.Cleanup(func() {
		config.AppConfig.Lang = originalLang
	})

	t.Run("uses value when available", func(t *testing.T) {
		config.AppConfig.Lang = ""
		got := resolveLocale("pt-BR", []string{"en-US", "pt-BR"})
		if got != "pt-BR" {
			t.Fatalf("expected pt-BR, got %s", got)
		}
	})

	t.Run("falls back to config when value empty", func(t *testing.T) {
		config.AppConfig.Lang = "pt-BR"
		got := resolveLocale("", []string{"en-US", "pt-BR"})
		if got != "pt-BR" {
			t.Fatalf("expected pt-BR from config, got %s", got)
		}
	})

	t.Run("falls back to default when both empty", func(t *testing.T) {
		config.AppConfig.Lang = ""
		got := resolveLocale("", []string{"en-US", "fr-FR"})
		if got != "en-US" {
			t.Fatalf("expected en-US default, got %s", got)
		}
	})

	t.Run("returns value when no available locales", func(t *testing.T) {
		config.AppConfig.Lang = ""
		got := resolveLocale("ja-JP", nil)
		if got != "ja-JP" {
			t.Fatalf("expected ja-JP, got %s", got)
		}
	})

	t.Run("falls back to default locale when value not in list", func(t *testing.T) {
		config.AppConfig.Lang = ""
		got := resolveLocale("ja-JP", []string{"fr-FR", "en-US"})
		if got != "en-US" {
			t.Fatalf("expected en-US fallback, got %s", got)
		}
	})

	t.Run("returns first available when nothing matches", func(t *testing.T) {
		config.AppConfig.Lang = ""
		got := resolveLocale("ja-JP", []string{"fr-FR", "de-DE"})
		if got != "fr-FR" {
			t.Fatalf("expected first available fr-FR, got %s", got)
		}
	})
}

func TestNormalizeSlideshowSeconds(t *testing.T) {
	if got := normalizeSlideshowSeconds(8, 4); got != 8 {
		t.Fatalf("expected 8, got %d", got)
	}
	if got := normalizeSlideshowSeconds(5, 4); got != 4 {
		t.Fatalf("expected fallback 4, got %d", got)
	}
}

func TestNormalizeAccentColor(t *testing.T) {
	if got := normalizeAccentColor("cyan", "violet"); got != "cyan" {
		t.Fatalf("expected cyan, got %s", got)
	}
	if got := normalizeAccentColor("blue", "violet"); got != "violet" {
		t.Fatalf("expected fallback violet, got %s", got)
	}
}

func TestNormalizeThemeMode(t *testing.T) {
	if got := normalizeThemeMode("light", "dark"); got != "light" {
		t.Fatalf("expected light, got %s", got)
	}
	if got := normalizeThemeMode("system", "dark"); got != "system" {
		t.Fatalf("expected system, got %s", got)
	}
	if got := normalizeThemeMode("", "dark"); got != "dark" {
		t.Fatalf("expected fallback dark for absent value, got %s", got)
	}
	if got := normalizeThemeMode("sepia", "dark"); got != "dark" {
		t.Fatalf("expected fallback dark for unknown value, got %s", got)
	}
}

func TestValidateThemeMode(t *testing.T) {
	for _, accepted := range []string{"", "dark", "light", "system"} {
		if err := validateThemeMode(accepted); err != nil {
			t.Fatalf("expected %q to be accepted, got %v", accepted, err)
		}
	}
	if err := validateThemeMode("sepia"); !errors.Is(err, ErrInvalidThemeMode) {
		t.Fatalf("expected ErrInvalidThemeMode, got %v", err)
	}
}

func TestBuildDefaultSettingsUsesDarkTheme(t *testing.T) {
	if got := buildDefaultSettings([]string{"en-US"}).Appearance.ThemeMode; got != "dark" {
		t.Fatalf("expected dark default, got %s", got)
	}
}

func TestValidateUpdateRequestBranches(t *testing.T) {
	validRequest := UpdateSettingsRequest{
		Appearance: &AppearanceSettingsRequest{AccentColor: "violet"},
		Players:    &PlayerSettingsRequest{ImageSlideshowSeconds: 4},
		Language:   &LanguageSettingsRequest{Current: "en-US"},
	}

	t.Run("valid request", func(t *testing.T) {
		err := validateUpdateRequest(validRequest, []string{"en-US"})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("invalid accent color", func(t *testing.T) {
		req := validRequest
		req.Appearance = &AppearanceSettingsRequest{AccentColor: "red"}
		err := validateUpdateRequest(req, []string{"en-US"})
		if !errors.Is(err, ErrInvalidSettingsRequest) {
			t.Fatalf("expected ErrInvalidSettingsRequest, got %v", err)
		}
	})

	t.Run("invalid slideshow seconds", func(t *testing.T) {
		req := validRequest
		req.Players = &PlayerSettingsRequest{ImageSlideshowSeconds: 99}
		err := validateUpdateRequest(req, []string{"en-US"})
		if !errors.Is(err, ErrInvalidSettingsRequest) {
			t.Fatalf("expected ErrInvalidSettingsRequest, got %v", err)
		}
	})

	t.Run("invalid locale", func(t *testing.T) {
		config.AppConfig.Lang = ""
		req := validRequest
		req.Language = &LanguageSettingsRequest{Current: "xx-XX"}
		err := validateUpdateRequest(req, []string{"en-US", "pt-BR"})
		if !errors.Is(err, ErrInvalidSettingsRequest) {
			t.Fatalf("expected ErrInvalidSettingsRequest, got %v", err)
		}
	})
}

func TestConfigurationServiceGetSettingsDefaultsAIImageClassificationEnabled(t *testing.T) {
	service := newConfigurationServiceForTest(t, &serviceRepoMock{
		getSettingsDocumentFn: func(string) (string, error) {
			return "", sql.ErrNoRows
		},
	})

	settings, err := service.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings returned error: %v", err)
	}
	if !settings.AI.ImageClassification {
		t.Fatalf("expected AI image classification enabled by default")
	}
}

func TestConfigurationServiceUpdateSettingsPersistsAIToggle(t *testing.T) {
	originalLang := config.AppConfig.Lang
	t.Cleanup(func() { config.AppConfig.Lang = originalLang })
	config.AppConfig.Lang = "en-US"

	var storedPayload string
	service := newConfigurationServiceForTest(t, &serviceRepoMock{
		upsertSettingsFn: func(_ *sql.Tx, _ string, payload string) error {
			storedPayload = payload
			return nil
		},
	})

	settings, err := service.UpdateSettings(UpdateSettingsRequest{
		AI:         &AISettingsRequest{ImageClassification: false},
		Players:    &PlayerSettingsRequest{ImageSlideshowSeconds: 4},
		Appearance: &AppearanceSettingsRequest{AccentColor: "violet"},
		Language:   &LanguageSettingsRequest{Current: "en-US"},
	})
	if err != nil {
		t.Fatalf("UpdateSettings returned error: %v", err)
	}
	if settings.AI.ImageClassification {
		t.Fatalf("expected AI image classification to be disabled after update")
	}

	var stored settingsState
	if err := json.Unmarshal([]byte(storedPayload), &stored); err != nil {
		t.Fatalf("failed to unmarshal stored payload: %v", err)
	}
	if stored.AI.ImageClassification == nil || *stored.AI.ImageClassification {
		t.Fatalf("expected persisted AI toggle to be false")
	}
}

func TestConfigurationServiceIsAIImageClassificationEnabled(t *testing.T) {
	t.Run("defaults to enabled when document missing", func(t *testing.T) {
		service := newConfigurationServiceForTest(t, &serviceRepoMock{
			getSettingsDocumentFn: func(string) (string, error) { return "", sql.ErrNoRows },
		})
		enabled, err := service.IsAIImageClassificationEnabled()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !enabled {
			t.Fatalf("expected enabled by default")
		}
	})

	t.Run("defaults to enabled when AI section absent", func(t *testing.T) {
		payload, _ := json.Marshal(settingsState{})
		service := newConfigurationServiceForTest(t, &serviceRepoMock{
			getSettingsDocumentFn: func(string) (string, error) { return string(payload), nil },
		})
		enabled, err := service.IsAIImageClassificationEnabled()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !enabled {
			t.Fatalf("expected enabled when AI section absent")
		}
	})

	t.Run("returns stored false", func(t *testing.T) {
		disabled := false
		payload, _ := json.Marshal(settingsState{AI: aiSettingsState{ImageClassification: &disabled}})
		service := newConfigurationServiceForTest(t, &serviceRepoMock{
			getSettingsDocumentFn: func(string) (string, error) { return string(payload), nil },
		})
		enabled, err := service.IsAIImageClassificationEnabled()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if enabled {
			t.Fatalf("expected disabled when stored false")
		}
	})

	t.Run("propagates read error but fails open", func(t *testing.T) {
		service := newConfigurationServiceForTest(t, &serviceRepoMock{
			getSettingsDocumentFn: func(string) (string, error) { return "", errors.New("boom") },
		})
		enabled, err := service.IsAIImageClassificationEnabled()
		if err == nil {
			t.Fatalf("expected error to be propagated")
		}
		if !enabled {
			t.Fatalf("expected fail-open (enabled) on read error")
		}
	})

	t.Run("propagates unmarshal error but fails open", func(t *testing.T) {
		service := newConfigurationServiceForTest(t, &serviceRepoMock{
			getSettingsDocumentFn: func(string) (string, error) { return "{invalid", nil },
		})
		enabled, err := service.IsAIImageClassificationEnabled()
		if err == nil {
			t.Fatalf("expected error to be propagated")
		}
		if !enabled {
			t.Fatalf("expected fail-open (enabled) on unmarshal error")
		}
	})
}

func TestValidateUpdateRequestReturnsSettingsFieldErrors(t *testing.T) {
	availableLocales := []string{"en-US"}
	testCases := map[string]struct {
		request          UpdateSettingsRequest
		expectedField    string
		expectedKey      string
		expectedSentinel error
	}{
		"accent color": {
			request:          UpdateSettingsRequest{Appearance: &AppearanceSettingsRequest{AccentColor: "red"}},
			expectedField:    "appearance.accent_color",
			expectedKey:      "ERROR_SETTINGS_ACCENT_COLOR_INVALID",
			expectedSentinel: ErrInvalidSettingsRequest,
		},
		"theme mode": {
			request:          UpdateSettingsRequest{Appearance: &AppearanceSettingsRequest{AccentColor: "violet", ThemeMode: "sepia"}},
			expectedField:    "appearance.theme_mode",
			expectedKey:      "ERROR_INVALID_THEME_MODE",
			expectedSentinel: ErrInvalidThemeMode,
		},
		"slideshow seconds": {
			request:          UpdateSettingsRequest{Players: &PlayerSettingsRequest{ImageSlideshowSeconds: 3}},
			expectedField:    "players.image_slideshow_seconds",
			expectedKey:      "ERROR_SETTINGS_SLIDESHOW_SECONDS_INVALID",
			expectedSentinel: ErrInvalidSettingsRequest,
		},
		"language": {
			request:          UpdateSettingsRequest{Language: &LanguageSettingsRequest{Current: "xx-XX"}},
			expectedField:    "language.current",
			expectedKey:      "ERROR_SETTINGS_LANGUAGE_UNAVAILABLE",
			expectedSentinel: ErrInvalidSettingsRequest,
		},
		"scan interval": {
			request:          UpdateSettingsRequest{Indexing: &IndexingSettingsRequest{ScanIntervalHours: intPtr(0)}},
			expectedField:    "indexing.scan_interval_hours",
			expectedKey:      "ERROR_SCAN_INTERVAL_OUT_OF_RANGE",
			expectedSentinel: ErrScanIntervalOutOfRange,
		},
		"captures path not absolute": {
			request:          UpdateSettingsRequest{Captures: &CapturesSettingsRequest{SavePath: "relative/path"}},
			expectedField:    "captures.save_path",
			expectedKey:      "ERROR_SETTINGS_CAPTURES_PATH_NOT_ABSOLUTE",
			expectedSentinel: ErrInvalidSettingsRequest,
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			err := validateUpdateRequest(testCase.request, availableLocales)

			var fieldError *SettingsFieldError
			if !errors.As(err, &fieldError) {
				t.Fatalf("expected SettingsFieldError, got %v", err)
			}
			if fieldError.Field != testCase.expectedField || fieldError.MessageKey != testCase.expectedKey {
				t.Fatalf("expected %s/%s, got %s/%s", testCase.expectedField, testCase.expectedKey, fieldError.Field, fieldError.MessageKey)
			}
			if !errors.Is(err, testCase.expectedSentinel) {
				t.Fatalf("expected sentinel %v to be preserved, got %v", testCase.expectedSentinel, err)
			}
		})
	}
}
