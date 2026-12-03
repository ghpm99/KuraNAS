package diary

import (
	"database/sql"
	"nas-go/api/pkg/utils"
	"time"
)

type DiaryDto struct {
	ID          int                       `json:"id"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	StartTime   time.Time                 `json:"start_time"`
	EndTime     utils.Optional[time.Time] `json:"end_time"`
	EndedAt     *time.Time                `json:"ended_at"`
	Duration    int                       `json:"duration"`
}

type ActivityEdition struct {
	Name        string
	Description string
	StartTime   time.Time
	EndedAt     *time.Time
}

type ActivityPeriod struct {
	ActivityID   int
	StartTime    time.Time
	EffectiveEnd time.Time
	Now          time.Time
}

type ActivityNames struct {
	Names []string `json:"names"`
}

type DiaryId struct {
	ID int `json:"id"`
}

func (diaryDto *DiaryDto) CalculateDuration() {
	if diaryDto.EndTime.HasValue {
		diaryDto.Duration = int(diaryDto.EndTime.Value.Sub(diaryDto.StartTime).Seconds())
	} else {
		diaryDto.Duration = int(time.Since(diaryDto.StartTime).Seconds())
	}
}

type LongestActivity struct {
	Name              string `json:"name"`
	DurationSeconds   int    `json:"duration_seconds"`
	DurationFormatted string `json:"duration_formatted"`
}

type ActivityTimeSpent struct {
	Name            string `json:"name"`
	DurationSeconds int    `json:"duration_seconds"`
	Occurrences     int    `json:"occurrences"`
}

type SummaryWindow struct {
	DayStart     time.Time
	NextDayStart time.Time
	Now          time.Time
}

type DiarySummary struct {
	Date                  time.Time           `json:"date"`
	TotalActivities       int                 `json:"total_activities"`
	TotalTimeSpentSeconds int                 `json:"total_time_spent_seconds"`
	LongestActivity       *LongestActivity    `json:"longest_activity,omitempty"`
	Activities            []ActivityTimeSpent `json:"activities"`
}

func (diaryModel *DiaryModel) ToDto() (DiaryDto, error) {
	diaryDto := DiaryDto{
		ID:          diaryModel.ID,
		Name:        diaryModel.Name,
		Description: diaryModel.Description,
		StartTime:   asServerWallClock(diaryModel.StartTime),
	}
	diaryDto.EndTime = toOptionalTime(diaryModel.EndTime)
	diaryDto.EndedAt = toEndedAt(diaryDto.EndTime)
	return diaryDto, nil
}

func toOptionalTime(value sql.NullTime) utils.Optional[time.Time] {
	if !value.Valid || value.Time.IsZero() {
		return utils.Optional[time.Time]{HasValue: false}
	}
	return utils.Optional[time.Time]{HasValue: true, Value: asServerWallClock(value.Time)}
}

func asServerWallClock(storedTime time.Time) time.Time {
	return time.Date(
		storedTime.Year(), storedTime.Month(), storedTime.Day(),
		storedTime.Hour(), storedTime.Minute(), storedTime.Second(), storedTime.Nanosecond(),
		time.Local,
	)
}

func toEndedAt(endTime utils.Optional[time.Time]) *time.Time {
	if !endTime.HasValue {
		return nil
	}
	endedAt := endTime.Value
	return &endedAt
}

type DateRange struct {
	Start time.Time
	End   time.Time
}

type DiaryFilter struct {
	ID            utils.Optional[int]
	Name          utils.Optional[string]
	Description   utils.Optional[string]
	StartTime     utils.Optional[time.Time]
	EndTime       utils.Optional[time.Time]
	DateRange     utils.Optional[DateRange]
	StartedFrom   utils.Optional[time.Time]
	StartedBefore utils.Optional[time.Time]
}

func ParsePaginationToDto(pagination *utils.PaginationResponse[DiaryModel]) (utils.PaginationResponse[DiaryDto], error) {
	paginationResponse := utils.PaginationResponse[DiaryDto]{
		Items: []DiaryDto{},
		Pagination: utils.Pagination{
			Page:     pagination.Pagination.Page,
			PageSize: pagination.Pagination.PageSize,
			HasNext:  false,
			HasPrev:  false,
		},
	}

	for _, fileModel := range pagination.Items {
		fileDtoResult, err := fileModel.ToDto()

		if err != nil {
			return paginationResponse, err
		}
		fileDtoResult.CalculateDuration()
		paginationResponse.Items = append(paginationResponse.Items, fileDtoResult)
	}
	paginationResponse.Pagination = pagination.Pagination

	return paginationResponse, nil
}
