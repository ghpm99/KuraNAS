package configuration

import (
	"fmt"
	"nas-go/api/pkg/i18n"
	"strings"
)

const (
	fieldAppearanceAccentColor     = "appearance.accent_color"
	fieldAppearanceThemeMode       = "appearance.theme_mode"
	fieldPlayersSlideshowSeconds   = "players.image_slideshow_seconds"
	fieldLanguageCurrent           = "language.current"
	fieldIndexingScanIntervalHours = "indexing.scan_interval_hours"
	fieldCapturesSavePath          = "captures.save_path"
)

// SettingsFieldError is the validation failure of a single settings field.
// Field is "<group>.<json key>", MessageKey is the i18n key of the user-facing
// reason, Value is the offending input (used when the message has a %s
// placeholder) and Cause is the sentinel kept for errors.Is.
type SettingsFieldError struct {
	Field      string
	MessageKey string
	Value      string
	Cause      error
}

func (e *SettingsFieldError) Error() string {
	return fmt.Sprintf("%s: %s: %s", e.Cause, e.Field, e.MessageKey)
}

func (e *SettingsFieldError) Unwrap() error {
	return e.Cause
}

func newSettingsFieldError(field string, messageKey string, value string, cause error) *SettingsFieldError {
	return &SettingsFieldError{Field: field, MessageKey: messageKey, Value: value, Cause: cause}
}

func settingsFieldErrorMessage(fieldError *SettingsFieldError) string {
	message := i18n.GetMessage(fieldError.MessageKey)
	if !strings.Contains(message, "%s") {
		return message
	}
	return i18n.Translate(fieldError.MessageKey, fieldError.Value)
}
