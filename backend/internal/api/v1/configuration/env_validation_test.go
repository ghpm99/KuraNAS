package configuration

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"nas-go/api/internal/config"
	"nas-go/api/pkg/i18n"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var fakeLocales = []string{"en-US", "pt-BR"}

func sanitizeSingle(t *testing.T, key string, value string) error {
	t.Helper()
	_, err := sanitizeEnvChanges(map[string]string{key: value}, fakeLocales)
	return err
}

func requireFieldError(t *testing.T, err error, key string, messageKey string) *EnvFieldError {
	t.Helper()
	var fieldError *EnvFieldError
	if !errors.As(err, &fieldError) {
		t.Fatalf("expected EnvFieldError, got %v", err)
	}
	if !errors.Is(err, ErrInvalidEnvValue) {
		t.Fatalf("EnvFieldError must wrap ErrInvalidEnvValue")
	}
	if fieldError.Key != key || fieldError.MessageKey != messageKey {
		t.Fatalf("expected %s/%s, got %s/%s", key, messageKey, fieldError.Key, fieldError.MessageKey)
	}
	return fieldError
}

func TestEnvFieldValidations(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "yt-dlp")
	if err := os.WriteFile(file, []byte("bin"), 0o600); err != nil {
		t.Fatal(err)
	}
	validKey := base64.StdEncoding.EncodeToString(make([]byte, 32))

	cases := []struct {
		name       string
		key        string
		value      string
		messageKey string
	}{
		{"language valid", "LANGUAGE", "pt-BR", ""},
		{"language empty", "LANGUAGE", "", ""},
		{"language unavailable", "LANGUAGE", "xx-XX", "ERROR_ENV_LANGUAGE_UNAVAILABLE"},
		{"port valid", "DB_PORT", "5432", ""},
		{"port zero", "DB_PORT", "0", "ERROR_ENV_PORT_OUT_OF_RANGE"},
		{"port too big", "DB_PORT", "65536", "ERROR_ENV_PORT_OUT_OF_RANGE"},
		{"port text", "DB_PORT", "abc", "ERROR_ENV_PORT_OUT_OF_RANGE"},
		{"port empty", "DB_PORT", "", "ERROR_ENV_PORT_OUT_OF_RANGE"},
		{"entry point valid", "ENTRY_POINT", dir, ""},
		{"entry point missing", "ENTRY_POINT", filepath.Join(dir, "missing"), "ERROR_ENV_DIRECTORY_NOT_FOUND"},
		{"entry point relative", "ENTRY_POINT", "relative", "ERROR_ENV_DIRECTORY_NOT_FOUND"},
		{"entry point is file", "ENTRY_POINT", file, "ERROR_ENV_DIRECTORY_NOT_FOUND"},
		{"entry point empty", "ENTRY_POINT", "", "ERROR_ENV_DIRECTORY_NOT_FOUND"},
		{"ytdlp valid", "YTDLP_PATH", file, ""},
		{"ytdlp empty", "YTDLP_PATH", "", ""},
		{"ytdlp missing", "YTDLP_PATH", filepath.Join(dir, "missing"), "ERROR_ENV_FILE_NOT_FOUND"},
		{"ytdlp directory", "YTDLP_PATH", dir, "ERROR_ENV_FILE_NOT_FOUND"},
		{"int invalid", "LOG_MAX_SIZE_MB", "0", "ERROR_ENV_POSITIVE_INTEGER"},
		{"int valid", "LOG_MAX_SIZE_MB", "10", ""},
		{"bool invalid", "ENABLE_WORKERS", "yes", "ERROR_ENV_BOOLEAN"},
		{"bool valid", "ENABLE_WORKERS", "true", ""},
		{"origins empty", "ALLOWED_ORIGINS", " ", "ERROR_ENV_ORIGINS_REQUIRED"},
		{"origins scheme", "ALLOWED_ORIGINS", "ftp://x", "ERROR_ENV_ORIGINS_INVALID_SCHEME"},
		{"origins valid", "ALLOWED_ORIGINS", "http://a.com, *", ""},
		{"token invalid", "EMAIL_TOKEN_KEY", "short", "ERROR_ENV_TOKEN_KEY_INVALID"},
		{"token valid", "EMAIL_TOKEN_KEY", validKey, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := sanitizeSingle(t, tc.key, tc.value)
			if tc.messageKey == "" {
				if err != nil {
					t.Fatalf("expected valid, got %v", err)
				}
				return
			}
			requireFieldError(t, err, tc.key, tc.messageKey)
		})
	}
}

func TestEnvFieldErrorNeverCarriesSecretValue(t *testing.T) {
	err := sanitizeSingle(t, "EMAIL_TOKEN_KEY", "super-secret-value")
	fieldError := requireFieldError(t, err, "EMAIL_TOKEN_KEY", "ERROR_ENV_TOKEN_KEY_INVALID")
	if fieldError.Value != "" || strings.Contains(err.Error(), "super-secret-value") {
		t.Fatalf("secret leaked: %q / %v", fieldError.Value, err)
	}
}

func TestUpdateEnvConfigRejectsUnavailableLanguage(t *testing.T) {
	withTempEnvFile(t, "")
	service := &Service{}

	_, err := service.UpdateEnvConfig(UpdateEnvConfigRequest{Changes: map[string]string{"LANGUAGE": "xx-XX"}})

	requireFieldError(t, err, "LANGUAGE", "ERROR_ENV_LANGUAGE_UNAVAILABLE")
}

func TestUpdateEnvConfigHandlerFieldError(t *testing.T) {
	originalLang := config.AppConfig.Lang
	t.Cleanup(func() { config.AppConfig.Lang = originalLang })
	config.AppConfig.Lang = "en-US"
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("LoadTranslations failed: %v", err)
	}

	cases := []struct {
		name         string
		fieldError   *EnvFieldError
		wantContains string
	}{
		{"interpolated", &EnvFieldError{Key: "LANGUAGE", MessageKey: "ERROR_ENV_LANGUAGE_UNAVAILABLE", Value: "xx-XX"}, "xx-XX"},
		{"static", &EnvFieldError{Key: "DB_PORT", MessageKey: "ERROR_ENV_PORT_OUT_OF_RANGE", Value: "99999"}, "65535"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(&serviceMock{
				updateEnvConfigFn: func(request UpdateEnvConfigRequest) (EnvConfigDto, error) {
					return EnvConfigDto{}, tc.fieldError
				},
			}, &loggerMock{})
			ctx, rec := newTestContext(http.MethodPut, bytes.NewBufferString(`{"changes":{}}`))

			h.UpdateEnvConfigHandler(ctx)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", rec.Code)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["field"] != tc.fieldError.Key {
				t.Fatalf("unexpected field %q", body["field"])
			}
			if body["error"] == tc.fieldError.MessageKey || !strings.Contains(body["error"], tc.wantContains) || strings.Contains(body["error"], "%!") {
				t.Fatalf("unexpected error text %q", body["error"])
			}
		})
	}
}

func TestUpdateEnvConfigHandlerNeverEchoesSecret(t *testing.T) {
	withTempEnvFile(t, "")
	service := &Service{}
	h := NewHandler(service, &loggerMock{})
	ctx, rec := newTestContext(http.MethodPut, bytes.NewBufferString(`{"changes":{"EMAIL_TOKEN_KEY":"super-secret-value"},"confirmed":true}`))

	h.UpdateEnvConfigHandler(ctx)

	if rec.Code != http.StatusBadRequest || strings.Contains(rec.Body.String(), "super-secret-value") {
		t.Fatalf("unexpected response %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"field":"EMAIL_TOKEN_KEY"`) {
		t.Fatalf("missing field in %s", rec.Body.String())
	}
}
