package diary

import (
	"time"

	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

const diaryDateLayout = "2006-01-02"

func parseDiaryDay(rawDay string) (time.Time, bool) {
	parsedDay, err := time.ParseInLocation(diaryDateLayout, rawDay, time.Local)
	return parsedDay, err == nil
}

func parseSummaryDay(rawDay string) (time.Time, bool) {
	if rawDay == "" {
		now := time.Now()
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local), true
	}
	return parseDiaryDay(rawDay)
}

func startOfFollowingDay(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day()+1, 0, 0, 0, 0, time.Local)
}

func parseDiaryListFilter(c *gin.Context) (DiaryFilter, string) {
	filter := DiaryFilter{}

	if rawDateFrom := c.Query("date_from"); rawDateFrom != "" {
		dateFrom, isValid := parseDiaryDay(rawDateFrom)
		if !isValid {
			return filter, i18n.GetMessage("ERROR_DIARY_INVALID_DATE")
		}
		filter.StartedFrom = utils.Optional[time.Time]{HasValue: true, Value: dateFrom}
	}

	if rawDateTo := c.Query("date_to"); rawDateTo != "" {
		dateTo, isValid := parseDiaryDay(rawDateTo)
		if !isValid {
			return filter, i18n.GetMessage("ERROR_DIARY_INVALID_DATE")
		}
		filter.StartedBefore = utils.Optional[time.Time]{HasValue: true, Value: startOfFollowingDay(dateTo)}
	}

	if filter.StartedFrom.HasValue && filter.StartedBefore.HasValue && !filter.StartedFrom.Value.Before(filter.StartedBefore.Value) {
		return filter, i18n.GetMessage("ERROR_DIARY_INVALID_DATE_RANGE")
	}

	return filter, ""
}
