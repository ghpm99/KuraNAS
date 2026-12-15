package configuration

import (
	"bytes"
	"encoding/json"
	"errors"
	"nas-go/api/internal/config"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/logger"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type loggerMock struct {
	createCalled        bool
	completeCalled      bool
	completeErrorCalled bool
}

func (m *loggerMock) CreateLog(log logger.LoggerModel, object interface{}) (logger.LoggerModel, error) {
	m.createCalled = true
	return log, nil
}

func (m *loggerMock) GetLogByID(id int) (logger.LoggerModel, error) { return logger.LoggerModel{}, nil }
func (m *loggerMock) GetLogs(page, pageSize int) ([]logger.LoggerModel, error) {
	return nil, nil
}
func (m *loggerMock) UpdateLog(log logger.LoggerModel) error { return nil }
func (m *loggerMock) CompleteWithSuccessLog(log logger.LoggerModel) error {
	m.completeCalled = true
	return nil
}
func (m *loggerMock) CompleteWithErrorLog(log logger.LoggerModel, err error) error {
	m.completeErrorCalled = true
	return nil
}

type serviceMock struct {
	getSettingsFn          func() (SettingsDto, error)
	updateSettingsFn       func(request UpdateSettingsRequest) (SettingsDto, error)
	getTranslationFilePath func() (string, error)
	getEnvConfigFn         func() (EnvConfigDto, error)
	updateEnvConfigFn      func(request UpdateEnvConfigRequest) (EnvConfigDto, error)
	testDatabaseFn         func(request TestDatabaseRequest) error
	testPathFn             func(request TestPathRequest) error
}

func (m *serviceMock) GetSettings() (SettingsDto, error) {
	if m.getSettingsFn != nil {
		return m.getSettingsFn()
	}
	return SettingsDto{}, nil
}

func (m *serviceMock) UpdateSettings(request UpdateSettingsRequest) (SettingsDto, error) {
	if m.updateSettingsFn != nil {
		return m.updateSettingsFn(request)
	}
	return SettingsDto{}, nil
}

func (m *serviceMock) GetTranslationFilePath() (string, error) {
	if m.getTranslationFilePath != nil {
		return m.getTranslationFilePath()
	}
	return i18n.GetPathFileTranslate(), nil
}

func (m *serviceMock) ApplyRuntimeSettings() error {
	return nil
}

func (m *serviceMock) IsAIImageClassificationEnabled() (bool, error) {
	return true, nil
}

func (m *serviceMock) IndexingPreferences() IndexingPreferences {
	return DefaultIndexingPreferences()
}

func (m *serviceMock) GetEnvConfig() (EnvConfigDto, error) {
	if m.getEnvConfigFn != nil {
		return m.getEnvConfigFn()
	}
	return EnvConfigDto{}, nil
}

func (m *serviceMock) UpdateEnvConfig(request UpdateEnvConfigRequest) (EnvConfigDto, error) {
	if m.updateEnvConfigFn != nil {
		return m.updateEnvConfigFn(request)
	}
	return EnvConfigDto{}, nil
}

func (m *serviceMock) TestDatabaseConnection(request TestDatabaseRequest) error {
	if m.testDatabaseFn != nil {
		return m.testDatabaseFn(request)
	}
	return nil
}

func (m *serviceMock) TestPath(request TestPathRequest) error {
	if m.testPathFn != nil {
		return m.testPathFn(request)
	}
	return nil
}

func newTestContext(method string, body *bytes.Buffer) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)

	var requestBody *bytes.Buffer
	if body != nil {
		requestBody = body
	} else {
		requestBody = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, "/", requestBody)
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, rec
}

func TestNewHandler(t *testing.T) {
	l := &loggerMock{}
	h := NewHandler(&serviceMock{}, l)
	if h == nil {
		t.Fatalf("expected handler instance")
	}
}

func TestGetAboutHandler(t *testing.T) {
	l := &loggerMock{}
	h := NewHandler(&serviceMock{
		getSettingsFn: func() (SettingsDto, error) {
			return SettingsDto{
				Language: LanguageSettingsDto{Current: "pt-BR"},
			}, nil
		},
	}, l)
	ctx, rec := newTestContext(http.MethodGet, nil)

	config.AppConfig.EntryPoint = "/data"
	config.AppConfig.Lang = "en-US"
	config.AppConfig.EnableWorkers = true
	config.AppConfig.StartupTime = time.Now()

	h.GetAboutHandler(ctx)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"lang":"pt-BR"`) {
		t.Fatalf("expected response to contain service language, got %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"log_dir":`) {
		t.Fatalf("expected log_dir in the about response, got %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"server_language":"en-US"`) {
		t.Fatalf("expected server_language from the LANGUAGE env, got %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"startup_time":"`+config.AppConfig.StartupTime.Format(time.RFC3339)+`"`) {
		t.Fatalf("expected RFC3339 startup_time with offset, got %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"statup_time":"`) || !strings.Contains(rec.Body.String(), `"build_date":""`) {
		t.Fatalf("expected legacy statup_time kept and empty build_date in dev, got %s", rec.Body.String())
	}
	if !l.createCalled || !l.completeCalled {
		t.Fatalf("expected logger create and complete calls")
	}
}

func TestGetTranslationJson(t *testing.T) {
	l := &loggerMock{}
	h := NewHandler(&serviceMock{
		getTranslationFilePath: func() (string, error) {
			return i18n.GetPathFileTranslateByLang("en-US"), nil
		},
	}, l)
	ctx, rec := newTestContext(http.MethodGet, nil)

	h.GetTranslationJson(ctx)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected translation response status 200, got %d", rec.Code)
	}
	if !l.createCalled || !l.completeCalled {
		t.Fatalf("expected logger calls in translation endpoint")
	}
}

func TestGetSettingsHandler(t *testing.T) {
	l := &loggerMock{}
	h := NewHandler(&serviceMock{
		getSettingsFn: func() (SettingsDto, error) {
			return SettingsDto{
				Language: LanguageSettingsDto{Current: "en-US", Available: []string{"en-US", "pt-BR"}},
			}, nil
		},
	}, l)
	ctx, rec := newTestContext(http.MethodGet, nil)

	h.GetSettingsHandler(ctx)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"current":"en-US"`) {
		t.Fatalf("expected settings payload, got %s", rec.Body.String())
	}
}

func TestGetSettingsHandlerServiceError(t *testing.T) {
	l := &loggerMock{}
	h := NewHandler(&serviceMock{
		getSettingsFn: func() (SettingsDto, error) {
			return SettingsDto{}, errors.New("load failed")
		},
	}, l)
	ctx, rec := newTestContext(http.MethodGet, nil)

	h.GetSettingsHandler(ctx)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}
	if !l.completeErrorCalled {
		t.Fatalf("expected error log completion")
	}
}

func TestUpdateSettingsHandler(t *testing.T) {
	l := &loggerMock{}
	h := NewHandler(&serviceMock{
		updateSettingsFn: func(request UpdateSettingsRequest) (SettingsDto, error) {
			if request.Language.Current != "en-US" {
				t.Fatalf("expected request language to be passed through")
			}
			return SettingsDto{
				Language: LanguageSettingsDto{Current: request.Language.Current},
			}, nil
		},
	}, l)

	body := bytes.NewBufferString(`{
		"indexing": {"scan_on_startup": true, "extract_metadata": true, "generate_previews": true},
		"players": {"remember_music_queue": true, "remember_video_progress": true, "autoplay_next_video": true, "image_slideshow_seconds": 4},
		"appearance": {"accent_color": "violet", "reduce_motion": false},
		"language": {"current": "en-US"}
	}`)
	ctx, rec := newTestContext(http.MethodPut, body)

	h.UpdateSettingsHandler(ctx)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"current":"en-US"`) {
		t.Fatalf("expected updated settings response, got %s", rec.Body.String())
	}
}

// TestUpdateSettingsHandlerDecodesNestedPayload pins the request seam for the
// nested settings DTO: it captures the whole UpdateSettingsRequest the handler
// decodes from the body the Settings screen sends (service/configuration.ts →
// PUT settings) and asserts fields across every group. A json tag drift in any
// group fails here instead of silently dropping that setting in production.
func TestUpdateSettingsHandlerDecodesNestedPayload(t *testing.T) {
	var captured UpdateSettingsRequest
	l := &loggerMock{}
	h := NewHandler(&serviceMock{
		updateSettingsFn: func(request UpdateSettingsRequest) (SettingsDto, error) {
			captured = request
			return SettingsDto{}, nil
		},
	}, l)

	body := bytes.NewBufferString(`{
		"indexing": {"scan_on_startup": true, "extract_metadata": false, "generate_previews": true},
		"captures": {"save_path": "/data/Capturas"},
		"ai": {"image_classification": true},
		"players": {"remember_music_queue": true, "remember_video_progress": false, "autoplay_next_video": true, "image_slideshow_seconds": 7},
		"appearance": {"accent_color": "violet", "reduce_motion": true, "theme_mode": "system"},
		"language": {"current": "pt-BR"}
	}`)
	ctx, rec := newTestContext(http.MethodPut, body)

	h.UpdateSettingsHandler(ctx)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !derefBool(captured.Indexing.ScanOnStartup, false) || derefBool(captured.Indexing.ExtractMetadata, true) || !derefBool(captured.Indexing.GeneratePreviews, false) {
		t.Fatalf("indexing group did not decode: %+v", captured.Indexing)
	}
	if captured.Captures.SavePath != "/data/Capturas" {
		t.Fatalf("captures.save_path did not decode: %q", captured.Captures.SavePath)
	}
	if !captured.AI.ImageClassification {
		t.Fatalf("ai.image_classification did not decode: %+v", captured.AI)
	}
	if captured.Players.ImageSlideshowSeconds != 7 || !captured.Players.AutoplayNextVideo {
		t.Fatalf("players group did not decode: %+v", captured.Players)
	}
	if captured.Appearance.AccentColor != "violet" || !captured.Appearance.ReduceMotion {
		t.Fatalf("appearance group did not decode: %+v", captured.Appearance)
	}
	if captured.Appearance.ThemeMode != "system" {
		t.Fatalf("appearance.theme_mode did not decode: %+v", captured.Appearance)
	}
	if captured.Language.Current != "pt-BR" {
		t.Fatalf("language.current did not decode: %q", captured.Language.Current)
	}
}

func TestUpdateSettingsHandlerInvalidJSON(t *testing.T) {
	l := &loggerMock{}
	h := NewHandler(&serviceMock{}, l)
	ctx, rec := newTestContext(http.MethodPut, bytes.NewBufferString(`{`))

	h.UpdateSettingsHandler(ctx)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestUpdateSettingsHandlerRejectsInvalidThemeMode(t *testing.T) {
	h := NewHandler(&serviceMock{
		updateSettingsFn: func(request UpdateSettingsRequest) (SettingsDto, error) {
			return SettingsDto{}, ErrInvalidThemeMode
		},
	}, &loggerMock{})

	body := bytes.NewBufferString(`{"appearance": {"accent_color": "violet", "theme_mode": "sepia"}}`)
	ctx, rec := newTestContext(http.MethodPut, body)

	h.UpdateSettingsHandler(ctx)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateSettingsHandlerRespondsWithFieldOfInvalidSetting(t *testing.T) {
	testCases := map[string]struct {
		body          string
		expectedField string
	}{
		"accent color":      {`{"appearance": {"accent_color": "red"}}`, "appearance.accent_color"},
		"theme mode":        {`{"appearance": {"accent_color": "violet", "theme_mode": "sepia"}}`, "appearance.theme_mode"},
		"slideshow seconds": {`{"players": {"image_slideshow_seconds": 3}}`, "players.image_slideshow_seconds"},
		"language":          {`{"language": {"current": "xx-XX"}}`, "language.current"},
		"scan interval":     {`{"indexing": {"scan_interval_hours": 0}}`, "indexing.scan_interval_hours"},
		"captures path":     {`{"captures": {"save_path": "relative/path"}}`, "captures.save_path"},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			service := newServiceWithStoredDocument(t, storedNonDefaultDocument)
			handler := NewHandler(service, &loggerMock{})
			ctx, rec := newTestContext(http.MethodPut, bytes.NewBufferString(testCase.body))

			handler.UpdateSettingsHandler(ctx)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
			}
			var response map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatalf("invalid response body: %v", err)
			}
			if response["field"] != testCase.expectedField {
				t.Fatalf("expected field %s, got %q", testCase.expectedField, response["field"])
			}
			if response["error"] == "" || response["error"] == i18n.GetMessage("ERROR_INVALID_REQUEST") {
				t.Fatalf("expected a specific message, got %q", response["error"])
			}
		})
	}
}
