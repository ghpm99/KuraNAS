package configuration

import (
	"bytes"
	"encoding/json"
	"errors"
	"nas-go/api/internal/config"
	"nas-go/api/internal/roots"
	"net/http"
	"testing"
)

const storedNonDefaultDocument = `{
	"indexing":{"scan_on_startup":true,"extract_metadata":false,"generate_previews":true,"index_document_text":false,"scan_interval_hours":48},
	"captures":{"save_path":"/data/stored-captures"},
	"ai":{"image_classification":false},
	"players":{"remember_music_queue":true,"remember_video_progress":true,"autoplay_next_video":true,"image_slideshow_seconds":12},
	"appearance":{"accent_color":"rose","reduce_motion":true,"theme_mode":"light"},
	"language":{"current":"en-US"}
}`

func decodeUpdateRequest(t *testing.T, rawBody string) UpdateSettingsRequest {
	t.Helper()
	var captured UpdateSettingsRequest
	handler := NewHandler(&serviceMock{
		updateSettingsFn: func(request UpdateSettingsRequest) (SettingsDto, error) {
			captured = request
			return SettingsDto{}, nil
		},
	}, &loggerMock{})
	ctx, recorder := newTestContext(http.MethodPut, bytes.NewBufferString(rawBody))

	handler.UpdateSettingsHandler(ctx)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	return captured
}

func assertStoredGroupsUntouched(t *testing.T, settings SettingsDto, untouchedGroups ...string) {
	t.Helper()
	for _, group := range untouchedGroups {
		switch group {
		case "indexing":
			if settings.Indexing.ExtractMetadata || settings.Indexing.IndexDocumentText || settings.Indexing.ScanIntervalHours != 48 {
				t.Fatalf("indexing group changed: %+v", settings.Indexing)
			}
		case "captures":
			if settings.Captures.SavePath != "/data/stored-captures" {
				t.Fatalf("captures group changed: %+v", settings.Captures)
			}
		case "ai":
			if settings.AI.ImageClassification {
				t.Fatalf("ai group changed: %+v", settings.AI)
			}
		case "players":
			players := settings.Players
			if !players.RememberMusicQueue || !players.RememberVideoProgress || !players.AutoplayNextVideo || players.ImageSlideshowSeconds != 12 {
				t.Fatalf("players group changed: %+v", players)
			}
		case "appearance":
			appearance := settings.Appearance
			if appearance.AccentColor != "rose" || !appearance.ReduceMotion || appearance.ThemeMode != "light" {
				t.Fatalf("appearance group changed: %+v", appearance)
			}
		case "language":
			if settings.Language.Current != "en-US" {
				t.Fatalf("language group changed: %+v", settings.Language)
			}
		}
	}
}

func TestUpdateSettingsOnlyAppearanceKeepsOtherGroups(t *testing.T) {
	service := newServiceWithStoredDocument(t, storedNonDefaultDocument)

	settings, err := service.UpdateSettings(UpdateSettingsRequest{
		Appearance: &AppearanceSettingsRequest{AccentColor: "cyan", ReduceMotion: false, ThemeMode: "dark"},
	})
	if err != nil {
		t.Fatalf("UpdateSettings returned error: %v", err)
	}

	if settings.Appearance.AccentColor != "cyan" || settings.Appearance.ReduceMotion || settings.Appearance.ThemeMode != "dark" {
		t.Fatalf("appearance not replaced: %+v", settings.Appearance)
	}
	assertStoredGroupsUntouched(t, settings, "indexing", "captures", "ai", "players", "language")
}

func TestUpdateSettingsOnlyPlayersDoesNotValidateStoredAppearance(t *testing.T) {
	invalidAppearanceDocument := `{"appearance":{"accent_color":"bogus","theme_mode":"bogus"}}`
	service := newServiceWithStoredDocument(t, invalidAppearanceDocument)

	settings, err := service.UpdateSettings(UpdateSettingsRequest{
		Players: &PlayerSettingsRequest{RememberMusicQueue: true, ImageSlideshowSeconds: 20},
	})
	if err != nil {
		t.Fatalf("UpdateSettings returned error: %v", err)
	}

	if !settings.Players.RememberMusicQueue || settings.Players.ImageSlideshowSeconds != 20 {
		t.Fatalf("players not replaced: %+v", settings.Players)
	}
}

func TestUpdateSettingsRejectsInvalidValueInsidePresentGroup(t *testing.T) {
	testCases := map[string]UpdateSettingsRequest{
		"accent color":     {Appearance: &AppearanceSettingsRequest{AccentColor: "bogus"}},
		"theme mode":       {Appearance: &AppearanceSettingsRequest{AccentColor: "violet", ThemeMode: "bogus"}},
		"slideshow":        {Players: &PlayerSettingsRequest{ImageSlideshowSeconds: 3}},
		"language":         {Language: &LanguageSettingsRequest{Current: "xx-XX"}},
		"scan interval":    {Indexing: &IndexingSettingsRequest{ScanIntervalHours: intPtr(0)}},
		"captures relpath": {Captures: &CapturesSettingsRequest{SavePath: "relative/path"}},
	}
	expectedErrors := map[string]error{
		"accent color":     ErrInvalidSettingsRequest,
		"theme mode":       ErrInvalidThemeMode,
		"slideshow":        ErrInvalidSettingsRequest,
		"language":         ErrInvalidSettingsRequest,
		"scan interval":    ErrScanIntervalOutOfRange,
		"captures relpath": ErrInvalidSettingsRequest,
	}
	for name, request := range testCases {
		t.Run(name, func(t *testing.T) {
			service := newServiceWithStoredDocument(t, storedNonDefaultDocument)

			_, err := service.UpdateSettings(request)

			if !errors.Is(err, expectedErrors[name]) {
				t.Fatalf("expected %v, got %v", expectedErrors[name], err)
			}
		})
	}
}

func TestUpdateSettingsEmptyRequestKeepsEverything(t *testing.T) {
	service := newServiceWithStoredDocument(t, storedNonDefaultDocument)

	settings, err := service.UpdateSettings(UpdateSettingsRequest{})
	if err != nil {
		t.Fatalf("UpdateSettings returned error: %v", err)
	}

	assertStoredGroupsUntouched(t, settings, "indexing", "captures", "ai", "players", "appearance", "language")
}

func TestUpdateSettingsFullPayloadReplacesEveryGroup(t *testing.T) {
	originalEntryPoint := config.AppConfig.EntryPoint
	t.Cleanup(func() {
		config.AppConfig.EntryPoint = originalEntryPoint
		roots.Reset()
	})
	config.AppConfig.EntryPoint = "/srv/media"
	roots.Set([]roots.Root{{Path: "/srv/media", Label: "media", Enabled: true}})
	service := newServiceWithStoredDocument(t, storedNonDefaultDocument)

	settings, err := service.UpdateSettings(UpdateSettingsRequest{
		Indexing:   &IndexingSettingsRequest{ScanOnStartup: boolPtr(false), ExtractMetadata: boolPtr(true), GeneratePreviews: boolPtr(false), IndexDocumentText: boolPtr(true), ScanIntervalHours: intPtr(6)},
		Captures:   &CapturesSettingsRequest{SavePath: "/data/new-captures"},
		AI:         &AISettingsRequest{ImageClassification: true},
		Players:    &PlayerSettingsRequest{ImageSlideshowSeconds: 4},
		Appearance: &AppearanceSettingsRequest{AccentColor: "violet", ThemeMode: "dark"},
		Language:   &LanguageSettingsRequest{Current: "en-US"},
	})
	if err != nil {
		t.Fatalf("UpdateSettings returned error: %v", err)
	}

	if settings.Indexing.ScanOnStartup || !settings.Indexing.ExtractMetadata || !settings.Indexing.IndexDocumentText || settings.Indexing.ScanIntervalHours != 6 {
		t.Fatalf("indexing not replaced: %+v", settings.Indexing)
	}
	if settings.Captures.SavePath != "/data/new-captures" || !settings.AI.ImageClassification {
		t.Fatalf("captures/ai not replaced: %+v %+v", settings.Captures, settings.AI)
	}
	if settings.Players.RememberMusicQueue || settings.Players.ImageSlideshowSeconds != 4 {
		t.Fatalf("players not replaced: %+v", settings.Players)
	}
	if settings.Appearance.AccentColor != "violet" || settings.Appearance.ReduceMotion || settings.Appearance.ThemeMode != "dark" {
		t.Fatalf("appearance not replaced: %+v", settings.Appearance)
	}
}

func TestUpdateSettingsHandlerDecodesOmittedGroupsAsNil(t *testing.T) {
	request := decodeUpdateRequest(t, `{"appearance":{"accent_color":"cyan","reduce_motion":false,"theme_mode":"dark"}}`)

	if request.Appearance == nil || request.Appearance.AccentColor != "cyan" {
		t.Fatalf("appearance did not decode: %+v", request.Appearance)
	}
	if request.Indexing != nil || request.Captures != nil || request.AI != nil || request.Players != nil || request.Language != nil {
		t.Fatalf("omitted groups must decode as nil: %+v", request)
	}
}

func TestUpdateSettingsHandlerDecodesEmptyBodyAsNoGroups(t *testing.T) {
	request := decodeUpdateRequest(t, `{}`)

	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if request.Indexing != nil || request.Appearance != nil || request.Players != nil {
		t.Fatalf("empty body must carry no groups: %s", encoded)
	}
}

func TestUpdateSettingsIndexingKeyAloneKeepsOtherIndexingKeys(t *testing.T) {
	service := newServiceWithStoredDocument(t, storedNonDefaultDocument)
	request := decodeUpdateRequest(t, `{"indexing":{"index_document_text":true}}`)

	settings, err := service.UpdateSettings(request)
	if err != nil {
		t.Fatalf("UpdateSettings returned error: %v", err)
	}

	indexing := settings.Indexing
	if !indexing.IndexDocumentText {
		t.Fatalf("index_document_text not applied: %+v", indexing)
	}
	if !indexing.ScanOnStartup || indexing.ExtractMetadata || !indexing.GeneratePreviews || indexing.ScanIntervalHours != 48 {
		t.Fatalf("indexing keys not sent were changed: %+v", indexing)
	}
}
