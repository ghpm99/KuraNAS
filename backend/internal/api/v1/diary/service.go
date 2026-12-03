package diary

import (
	"database/sql"
	"errors"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/utils"
	"time"
)

var ErrDiaryNotFound = errors.New("diary not found")

var ErrNoRunningActivity = errors.New("no running diary activity")

type Service struct {
	Repository RepositoryInterface
	Tasks      chan utils.Task
}

func NewService(repository RepositoryInterface, tasksChannel chan utils.Task) ServiceInterface {
	return &Service{Repository: repository, Tasks: tasksChannel}
}

func (s *Service) withTransaction(fn func(tx *sql.Tx) error) (err error) {
	return database.ExecOptionalTx(s.Repository.GetDbContext(), fn)
}

func (service *Service) CreateDiary(diaryDto DiaryDto) (diaryDtoResult DiaryDto, err error) {
	err = service.withTransaction(func(tx *sql.Tx) error {
		if err := service.Repository.LockRunningActivity(tx); err != nil {
			return err
		}

		startedAt := time.Now()
		if _, err := service.Repository.EndRunningActivities(tx, startedAt); err != nil {
			return err
		}

		diaryDto.StartTime = startedAt
		diaryDto.EndTime = utils.Optional[time.Time]{HasValue: false}

		diaryModel, err := diaryDto.ToModel()
		if err != nil {
			return err
		}

		createdModel, err := service.Repository.CreateDiary(tx, diaryModel)
		if err != nil {
			return err
		}

		diaryDtoResult, err = createdModel.ToDto()
		return err
	})

	return
}

func (service *Service) GetDiary(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryDto], error) {

	diaryModel, err := service.Repository.GetDiary(filter, page, pageSize)
	if err != nil {
		return utils.PaginationResponse[DiaryDto]{}, err
	}

	paginationReponse, err := ParsePaginationToDto(&diaryModel)

	if err != nil {
		return utils.PaginationResponse[DiaryDto]{}, err
	}

	return paginationReponse, nil
}

func (service *Service) EditActivity(activityID int, edition ActivityEdition) (DiaryDto, error) {
	return service.updateActivity(activityID, func(activity *DiaryModel) {
		activity.Name = edition.Name
		activity.Description = edition.Description
		activity.StartTime = toServerTime(edition.StartTime)
		activity.EndTime = toNullTime(edition.EndedAt)
	})
}

func (service *Service) RenameActivity(activityID int, name string) (DiaryDto, error) {
	return service.updateActivity(activityID, func(activity *DiaryModel) {
		activity.Name = name
	})
}

func (service *Service) updateActivity(activityID int, applyChange func(activity *DiaryModel)) (updatedActivity DiaryDto, err error) {
	err = service.withTransaction(func(tx *sql.Tx) error {
		if err := service.Repository.LockRunningActivity(tx); err != nil {
			return err
		}

		activity, err := service.Repository.GetDiaryByID(tx, activityID)
		if err != nil {
			return err
		}

		applyChange(&activity)

		isUpdated, err := service.Repository.UpdateDiary(tx, activity)
		if err != nil {
			return err
		}
		if !isUpdated {
			return ErrDiaryNotFound
		}

		updatedActivity, err = activity.ToDto()
		updatedActivity.CalculateDuration()
		return err
	})

	return
}

func toNullTime(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: toServerTime(*value), Valid: true}
}

func toServerTime(instant time.Time) time.Time {
	return instant.In(time.Local)
}

func (service *Service) GetSummary() (DiarySummary, error) {
	filter := DiaryFilter{
		DateRange: utils.Optional[DateRange]{
			HasValue: true,
			Value: DateRange{
				Start: time.Now().Add(time.Hour * -1),
				End:   time.Now(),
			},
		},
	}

	diaryModelPagination, err := service.Repository.GetDiary(filter, 1, 200)

	if err != nil {
		return DiarySummary{}, err
	}

	diaryDtoPagination, err := ParsePaginationToDto(&diaryModelPagination)

	if err != nil {
		return DiarySummary{}, err
	}

	totalActivities := len(diaryDtoPagination.Items)
	TotalTimeSpentSeconds, err := calculateDailyDuration(diaryDtoPagination.Items)
	if err != nil {
		return DiarySummary{}, err
	}

	longestActivity, err := getLongestActivity(diaryDtoPagination.Items)
	if err != nil {
		return DiarySummary{}, err
	}

	return DiarySummary{
		Date:                  time.Now(),
		TotalActivities:       totalActivities,
		TotalTimeSpentSeconds: TotalTimeSpentSeconds,
		LongestActivity:       &longestActivity,
	}, nil
}

func calculateDailyDuration(diaryDtos []DiaryDto) (int, error) {
	totalDuration := 0

	for _, diaryDto := range diaryDtos {
		if diaryDto.EndTime.HasValue {
			duration := int(diaryDto.EndTime.Value.Sub(diaryDto.StartTime).Seconds())
			totalDuration += duration
		} else {
			duration := int(time.Since(diaryDto.StartTime).Seconds())
			totalDuration += duration
		}
	}

	return totalDuration, nil
}

func getLongestActivity(diaryDtos []DiaryDto) (LongestActivity, error) {
	longestActivity := LongestActivity{
		Name:              "",
		DurationSeconds:   0,
		DurationFormatted: "",
	}

	for _, diaryDto := range diaryDtos {
		if diaryDto.EndTime.HasValue {
			duration := int(diaryDto.EndTime.Value.Sub(diaryDto.StartTime).Seconds())
			if duration > longestActivity.DurationSeconds {
				longestActivity.DurationSeconds = duration
				longestActivity.Name = diaryDto.Name
			}
		} else {
			duration := int(time.Since(diaryDto.StartTime).Seconds())
			if duration > longestActivity.DurationSeconds {
				longestActivity.DurationSeconds = duration
				longestActivity.Name = diaryDto.Name
			}
		}
	}

	return longestActivity, nil
}

func (service *Service) DuplicateDiary(id int) (DiaryDto, error) {
	filter := DiaryFilter{
		ID: utils.Optional[int]{
			HasValue: true,
			Value:    id,
		},
	}

	diaryModelPagination, err := service.Repository.GetDiary(filter, 1, 1)

	if err != nil {
		return DiaryDto{}, err
	}

	if len(diaryModelPagination.Items) == 0 {
		return DiaryDto{}, ErrDiaryNotFound
	}

	diaryDtoCurrent, err := diaryModelPagination.Items[0].ToDto()

	if err != nil {
		return DiaryDto{}, err
	}

	diaryDtoNew, err := service.CreateDiary(diaryDtoCurrent)
	if err != nil {
		return DiaryDto{}, err
	}

	return diaryDtoNew, nil
}

func (service *Service) StopRunningActivity() (stoppedActivity DiaryDto, err error) {
	err = service.withTransaction(func(tx *sql.Tx) error {
		if err := service.Repository.LockRunningActivity(tx); err != nil {
			return err
		}

		endedActivities, err := service.Repository.EndRunningActivities(tx, time.Now())
		if err != nil {
			return err
		}
		if len(endedActivities) == 0 {
			return ErrNoRunningActivity
		}

		stoppedModel := latestStartedActivity(endedActivities)
		stoppedActivity, err = stoppedModel.ToDto()
		stoppedActivity.CalculateDuration()
		return err
	})

	return
}

func latestStartedActivity(activities []DiaryModel) DiaryModel {
	latestActivity := activities[0]
	for _, activity := range activities[1:] {
		if activity.StartTime.After(latestActivity.StartTime) {
			latestActivity = activity
		}
	}
	return latestActivity
}
