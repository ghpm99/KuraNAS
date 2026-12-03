package diary

import (
	"strings"
	"time"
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

func activityPeriodValidationMessage(startTime time.Time, endedAt *time.Time) string {
	if endedAt != nil && endedAt.Before(startTime) {
		return i18n.GetMessage("ERROR_DIARY_END_BEFORE_START")
	}
	return ""
}

func activityTextValidationMessage(normalizedName string, description string) string {
	if nameMessage := activityNameValidationMessage(normalizedName); nameMessage != "" {
		return nameMessage
	}
	return activityDescriptionValidationMessage(description)
}

const activityTimeLayout = "02/01/2006 15:04"

func activityOverlapMessage(conflictingActivity DiaryDto) string {
	if conflictingActivity.EndedAt == nil {
		return i18n.Translate(
			"ERROR_DIARY_OVERLAPS_RUNNING_ACTIVITY",
			conflictingActivity.Name,
			conflictingActivity.StartTime.Format(activityTimeLayout),
		)
	}
	return i18n.Translate(
		"ERROR_DIARY_OVERLAPS_ACTIVITY",
		conflictingActivity.Name,
		conflictingActivity.StartTime.Format(activityTimeLayout),
		conflictingActivity.EndedAt.Format(activityTimeLayout),
	)
}
