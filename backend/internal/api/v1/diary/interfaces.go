package diary

import (
	"database/sql"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/utils"
	"time"
)

type RepositoryInterface interface {
	GetDbContext() *database.DbContext
	CreateDiary(transaction *sql.Tx, diary DiaryModel) (DiaryModel, error)
	GetDiary(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryModel], error)
	GetDiaryByID(transaction *sql.Tx, activityID int) (DiaryModel, error)
	UpdateDiary(transaction *sql.Tx, diary DiaryModel) (bool, error)
	GetSummary(window SummaryWindow) (DiarySummary, error)
	LockRunningActivity(transaction *sql.Tx) error
	EndRunningActivities(transaction *sql.Tx, endTime time.Time) ([]DiaryModel, error)
	FindOverlappingActivity(transaction *sql.Tx, period ActivityPeriod) (DiaryModel, bool, error)
	DeleteDiary(transaction *sql.Tx, activityID int) (bool, error)
	GetRecentActivityNames(searchText string, limit int) ([]string, error)
}

type ServiceInterface interface {
	CreateDiary(diaryDto DiaryDto) (diaryDtoResult DiaryDto, err error)
	GetDiary(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryDto], error)
	EditActivity(activityID int, edition ActivityEdition) (DiaryDto, error)
	RenameActivity(activityID int, name string) (DiaryDto, error)
	GetSummary(day time.Time) (DiarySummary, error)
	DuplicateDiary(id int) (DiaryDto, error)
	StopRunningActivity() (DiaryDto, error)
	DeleteActivity(activityID int) error
	GetRecentActivityNames(searchText string) (ActivityNames, error)
}
