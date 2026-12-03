package diary

import (
	"strings"
	"unicode/utf8"

	"nas-go/api/pkg/i18n"
)

const (
	maxActivityNameLength        = 200
	maxActivityDescriptionLength = 256
)

func normalizeActivityName(name string) string {
	return strings.TrimSpace(name)
}

func activityNameValidationMessage(normalizedName string) string {
	if normalizedName == "" {
		return i18n.GetMessage("ERROR_DIARY_NAME_REQUIRED")
	}
	if utf8.RuneCountInString(normalizedName) > maxActivityNameLength {
		return i18n.Translate("ERROR_DIARY_NAME_TOO_LONG", maxActivityNameLength)
	}
	return ""
}

func activityDescriptionValidationMessage(description string) string {
	if utf8.RuneCountInString(description) > maxActivityDescriptionLength {
		return i18n.Translate("ERROR_DIARY_DESCRIPTION_TOO_LONG", maxActivityDescriptionLength)
	}
	return ""
}

func activityTextValidationMessage(normalizedName string, description string) string {
	if nameMessage := activityNameValidationMessage(normalizedName); nameMessage != "" {
		return nameMessage
	}
	return activityDescriptionValidationMessage(description)
}
