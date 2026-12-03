package diary

import (
	"database/sql"
	"errors"
	"fmt"
	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/diary"
	"nas-go/api/pkg/utils"
	"time"
)

const diaryRunningActivityLockKey int64 = 7301904820011

type Repository struct {
	DbContext *database.DbContext
}

func NewRepository(database *database.DbContext) *Repository {
	return &Repository{database}
}

func (r *Repository) GetDbContext() *database.DbContext {
	return r.DbContext
}

func (repository *Repository) CreateDiary(transaction *sql.Tx, diary DiaryModel) (DiaryModel, error) {
	fail := func(err error) (DiaryModel, error) {
		return diary, fmt.Errorf("CreateDiary: %v", err)
	}

	args := []any{
		diary.Name,
		diary.Description,
		diary.StartTime,
	}

	query := queries.InsertDiaryQuery

	var diaryId int
	err := transaction.QueryRow(
		query,
		args...,
	).Scan(&diaryId)

	if err != nil {
		return fail(err)
	}

	diary.ID = diaryId

	return diary, nil
}

func (r *Repository) GetDiary(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryModel], error) {
	paginationResponse := utils.PaginationResponse[DiaryModel]{
		Items: []DiaryModel{},
		Pagination: utils.Pagination{
			Page:     page,
			PageSize: pageSize,
			HasNext:  false,
			HasPrev:  false,
		},
	}

	args := []any{
		!filter.ID.HasValue,
		filter.ID.Value,
		!filter.Name.HasValue,
		filter.Name.Value,
		!filter.Description.HasValue,
		filter.Description.Value,
		!filter.StartTime.HasValue,
		filter.StartTime.Value,
		!filter.EndTime.HasValue,
		filter.EndTime.Value,
		!filter.DateRange.HasValue,
		filter.DateRange.Value.Start,
		filter.DateRange.Value.End,
		pageSize + 1,
		utils.CalculateOffset(page, pageSize),
		!filter.StartedFrom.HasValue,
		filter.StartedFrom.Value,
		!filter.StartedBefore.HasValue,
		filter.StartedBefore.Value,
	}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(
			queries.GetDiaryQuery,
			args...,
		)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var diary DiaryModel
			if err := rows.Scan(
				&diary.ID,
				&diary.Name,
				&diary.Description,
				&diary.StartTime,
				&diary.EndTime,
			); err != nil {
				return err
			}
			paginationResponse.Items = append(paginationResponse.Items, diary)
		}

		return nil
	})

	if err != nil {
		return paginationResponse, fmt.Errorf("falha ao obter diário: %w", err)
	}

	paginationResponse.UpdatePagination()

	return paginationResponse, nil
}

func (repository *Repository) GetDiaryByID(transaction *sql.Tx, activityID int) (DiaryModel, error) {
	var diary DiaryModel
	err := transaction.QueryRow(queries.GetDiaryByIDQuery, activityID).Scan(
		&diary.ID,
		&diary.Name,
		&diary.Description,
		&diary.StartTime,
		&diary.EndTime,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return DiaryModel{}, ErrDiaryNotFound
	}
	if err != nil {
		return DiaryModel{}, fmt.Errorf("GetDiaryByID: %w", err)
	}
	return diary, nil
}

func (repository *Repository) FindOverlappingActivity(transaction *sql.Tx, period ActivityPeriod) (DiaryModel, bool, error) {
	var overlappingActivity DiaryModel
	err := transaction.QueryRow(
		queries.FindOverlappingActivityQuery,
		period.ActivityID,
		period.StartTime,
		period.EffectiveEnd,
		period.Now,
	).Scan(
		&overlappingActivity.ID,
		&overlappingActivity.Name,
		&overlappingActivity.Description,
		&overlappingActivity.StartTime,
		&overlappingActivity.EndTime,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return DiaryModel{}, false, nil
	}
	if err != nil {
		return DiaryModel{}, false, fmt.Errorf("FindOverlappingActivity: %w", err)
	}
	return overlappingActivity, true, nil
}

func (repository *Repository) UpdateDiary(transaction *sql.Tx, diary DiaryModel) (bool, error) {
	fail := func(err error) (bool, error) {
		return false, fmt.Errorf("UpdateDiary: %v", err)
	}

	result, err := transaction.Exec(
		queries.UpdateDiaryQuery,
		&diary.Name,
		&diary.Description,
		&diary.StartTime,
		&diary.EndTime,
		&diary.ID,
	)

	if err != nil {
		return fail(err)
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return fail(err)
	}

	if rowsAffected > 1 {
		transaction.Rollback()
		return fail(errors.New("multiple rows affected"))
	}

	return rowsAffected == 1, nil
}

func (repository *Repository) GetSummary(window SummaryWindow) (DiarySummary, error) {
	summary := DiarySummary{Activities: []ActivityTimeSpent{}}

	err := repository.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetDaySummaryQuery, window.DayStart, window.NextDayStart, window.Now)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var activity ActivityTimeSpent
			var longestActivity LongestActivity
			if err := rows.Scan(
				&activity.Name,
				&activity.DurationSeconds,
				&activity.Occurrences,
				&summary.TotalActivities,
				&summary.TotalTimeSpentSeconds,
				&longestActivity.Name,
				&longestActivity.DurationSeconds,
			); err != nil {
				return err
			}
			summary.Activities = append(summary.Activities, activity)
			summary.LongestActivity = &longestActivity
		}
		return rows.Err()
	})
	if err != nil {
		return DiarySummary{}, fmt.Errorf("GetSummary: %v", err)
	}

	return summary, nil
}

func (repository *Repository) LockRunningActivity(transaction *sql.Tx) error {
	if _, err := transaction.Exec(queries.LockRunningActivityQuery, diaryRunningActivityLockKey); err != nil {
		return fmt.Errorf("LockRunningActivity: %w", err)
	}
	return nil
}

func (repository *Repository) EndRunningActivities(transaction *sql.Tx, endTime time.Time) ([]DiaryModel, error) {
	rows, err := transaction.Query(queries.EndRunningActivitiesQuery, endTime)
	if err != nil {
		return nil, fmt.Errorf("EndRunningActivities: %w", err)
	}
	defer rows.Close()

	endedActivities := []DiaryModel{}
	for rows.Next() {
		var endedActivity DiaryModel
		if err := rows.Scan(
			&endedActivity.ID,
			&endedActivity.Name,
			&endedActivity.Description,
			&endedActivity.StartTime,
			&endedActivity.EndTime,
		); err != nil {
			return nil, fmt.Errorf("EndRunningActivities: %w", err)
		}
		endedActivities = append(endedActivities, endedActivity)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("EndRunningActivities: %w", err)
	}

	return endedActivities, nil
}

func (repository *Repository) DeleteDiary(transaction *sql.Tx, activityID int) (bool, error) {
	deletion, err := transaction.Exec(queries.DeleteDiaryQuery, activityID)
	if err != nil {
		return false, fmt.Errorf("DeleteDiary: %w", err)
	}
	deletedRows, err := deletion.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("DeleteDiary: %w", err)
	}
	return deletedRows == 1, nil
}

func (repository *Repository) GetRecentActivityNames(searchText string, limit int) ([]string, error) {
	activityNames := []string{}
	err := repository.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.RecentActivityNamesQuery, searchText, limit)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var activityName string
			if err := rows.Scan(&activityName); err != nil {
				return err
			}
			activityNames = append(activityNames, activityName)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("GetRecentActivityNames: %w", err)
	}
	return activityNames, nil
}
