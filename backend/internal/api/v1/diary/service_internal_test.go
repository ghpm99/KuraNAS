package diary

import (
	"database/sql"
	"errors"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/utils"
	"strings"
	"testing"
	"time"
)

type repoMock struct {
	getDiaryFn    func(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryModel], error)
	createDiaryFn func(transaction *sql.Tx, diary DiaryModel) (DiaryModel, error)
	updateDiaryFn func(transaction *sql.Tx, diary DiaryModel) (bool, error)
	getByIDFn     func(transaction *sql.Tx, activityID int) (DiaryModel, error)
	summaryFn     func(dateReference time.Time) (DiarySummary, error)
	lockFn        func(transaction *sql.Tx) error
	endRunningFn  func(transaction *sql.Tx, endTime time.Time) ([]DiaryModel, error)
	overlapFn     func(transaction *sql.Tx, period ActivityPeriod) (DiaryModel, bool, error)
	deleteFn      func(transaction *sql.Tx, activityID int) (bool, error)
	dbContext     *database.DbContext
}

func (r *repoMock) GetDbContext() *database.DbContext { return r.dbContext }
func (r *repoMock) CreateDiary(transaction *sql.Tx, diary DiaryModel) (DiaryModel, error) {
	if r.createDiaryFn != nil {
		return r.createDiaryFn(transaction, diary)
	}
	return diary, nil
}
func (r *repoMock) GetDiary(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryModel], error) {
	if r.getDiaryFn != nil {
		return r.getDiaryFn(filter, page, pageSize)
	}
	return utils.PaginationResponse[DiaryModel]{Items: []DiaryModel{}}, nil
}
func (r *repoMock) GetDiaryByID(transaction *sql.Tx, activityID int) (DiaryModel, error) {
	if r.getByIDFn != nil {
		return r.getByIDFn(transaction, activityID)
	}
	return DiaryModel{ID: activityID}, nil
}
func (r *repoMock) UpdateDiary(transaction *sql.Tx, diary DiaryModel) (bool, error) {
	if r.updateDiaryFn != nil {
		return r.updateDiaryFn(transaction, diary)
	}
	return true, nil
}
func (r *repoMock) GetSummary(dateReference time.Time) (DiarySummary, error) {
	if r.summaryFn != nil {
		return r.summaryFn(dateReference)
	}
	return DiarySummary{}, nil
}

func (r *repoMock) LockRunningActivity(transaction *sql.Tx) error {
	if r.lockFn != nil {
		return r.lockFn(transaction)
	}
	return nil
}
func (r *repoMock) FindOverlappingActivity(transaction *sql.Tx, period ActivityPeriod) (DiaryModel, bool, error) {
	if r.overlapFn != nil {
		return r.overlapFn(transaction, period)
	}
	return DiaryModel{}, false, nil
}

func (r *repoMock) DeleteDiary(transaction *sql.Tx, activityID int) (bool, error) {
	if r.deleteFn != nil {
		return r.deleteFn(transaction, activityID)
	}
	return true, nil
}

func (r *repoMock) EndRunningActivities(transaction *sql.Tx, endTime time.Time) ([]DiaryModel, error) {
	if r.endRunningFn != nil {
		return r.endRunningFn(transaction, endTime)
	}
	return nil, nil
}

func newServiceForTest(t *testing.T, mock *repoMock) *Service {
	t.Helper()
	mock.dbContext = database.NewDbContext(nil)
	return &Service{Repository: mock}
}

func TestServiceCreateDiaryLocksEndsRunningAndStartsAtSameInstant(t *testing.T) {
	callOrder := []string{}
	var endedAt time.Time
	var insertedStart time.Time
	mock := &repoMock{
		lockFn: func(transaction *sql.Tx) error {
			callOrder = append(callOrder, "lock")
			return nil
		},
		endRunningFn: func(transaction *sql.Tx, endTime time.Time) ([]DiaryModel, error) {
			callOrder = append(callOrder, "end")
			endedAt = endTime
			return []DiaryModel{{ID: 1}}, nil
		},
		createDiaryFn: func(transaction *sql.Tx, diary DiaryModel) (DiaryModel, error) {
			callOrder = append(callOrder, "insert")
			insertedStart = diary.StartTime
			diary.ID = 2
			return diary, nil
		},
		getDiaryFn: func(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryModel], error) {
			t.Fatalf("CreateDiary must not read the diary outside the transaction")
			return utils.PaginationResponse[DiaryModel]{}, nil
		},
	}
	service := newServiceForTest(t, mock)

	created, err := service.CreateDiary(DiaryDto{Name: "new", Description: "desc"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if created.Name != "new" {
		t.Fatalf("expected created diary name new, got %s", created.Name)
	}
	if strings.Join(callOrder, ",") != "lock,end,insert" {
		t.Fatalf("unexpected call order %v", callOrder)
	}
	if endedAt.IsZero() || !insertedStart.Equal(endedAt) {
		t.Fatalf("expected insert start %v to equal end instant %v", insertedStart, endedAt)
	}
}

func TestServiceCreateDiaryStopsOnLockOrEndFailure(t *testing.T) {
	lockFailure := errors.New("lock failed")
	endFailure := errors.New("end failed")
	inserted := false
	createDiaryFn := func(transaction *sql.Tx, diary DiaryModel) (DiaryModel, error) {
		inserted = true
		return diary, nil
	}

	lockMock := &repoMock{
		lockFn:        func(transaction *sql.Tx) error { return lockFailure },
		createDiaryFn: createDiaryFn,
	}
	if _, err := newServiceForTest(t, lockMock).CreateDiary(DiaryDto{Name: "n"}); !errors.Is(err, lockFailure) {
		t.Fatalf("expected lock failure, got %v", err)
	}

	endMock := &repoMock{
		endRunningFn: func(transaction *sql.Tx, endTime time.Time) ([]DiaryModel, error) {
			return nil, endFailure
		},
		createDiaryFn: createDiaryFn,
	}
	if _, err := newServiceForTest(t, endMock).CreateDiary(DiaryDto{Name: "n"}); !errors.Is(err, endFailure) {
		t.Fatalf("expected end failure, got %v", err)
	}
	if inserted {
		t.Fatalf("insert must not run after a lock or end failure")
	}
}

func TestServiceGetDiaryAndUpdate(t *testing.T) {
	mock := &repoMock{
		getDiaryFn: func(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryModel], error) {
			return utils.PaginationResponse[DiaryModel]{
				Items: []DiaryModel{{ID: 1, Name: "a", Description: "b", StartTime: time.Now()}},
				Pagination: utils.Pagination{
					Page: 1, PageSize: 10,
				},
			}, nil
		},
		updateDiaryFn: func(transaction *sql.Tx, diary DiaryModel) (bool, error) {
			return diary.ID == 1, nil
		},
	}
	service := newServiceForTest(t, mock)

	diaries, err := service.GetDiary(DiaryFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(diaries.Items) != 1 {
		t.Fatalf("expected one diary item")
	}

	renamed, err := service.RenameActivity(1, "a")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if renamed.Name != "a" {
		t.Fatalf("expected renamed activity, got %+v", renamed)
	}
}

func TestServiceGetSummaryAndDuplicate(t *testing.T) {
	now := time.Now()
	mock := &repoMock{
		getDiaryFn: func(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryModel], error) {
			// Duplicate path asks id filter with one item.
			if filter.ID.HasValue {
				return utils.PaginationResponse[DiaryModel]{
					Items: []DiaryModel{
						{ID: filter.ID.Value, Name: "copy-me", Description: "d", StartTime: now.Add(-30 * time.Minute)},
					},
				}, nil
			}

			// Summary path asks date range and expects at least one entry.
			return utils.PaginationResponse[DiaryModel]{
				Items: []DiaryModel{
					{
						ID:          1,
						Name:        "activity",
						Description: "desc",
						StartTime:   now.Add(-1 * time.Hour),
						EndTime: sql.NullTime{
							Valid: true,
							Time:  now,
						},
					},
				},
			}, nil
		},
		createDiaryFn: func(transaction *sql.Tx, diary DiaryModel) (DiaryModel, error) {
			diary.ID = 999
			return diary, nil
		},
	}
	service := newServiceForTest(t, mock)

	summary, err := service.GetSummary()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if summary.TotalActivities < 1 {
		t.Fatalf("expected at least one activity in summary")
	}

	duplicated, err := service.DuplicateDiary(7)
	if err != nil {
		t.Fatalf("expected duplicate to succeed, got %v", err)
	}
	if duplicated.Name != "copy-me" {
		t.Fatalf("expected duplicated name copy-me, got %s", duplicated.Name)
	}
}

func TestServiceErrorPaths(t *testing.T) {
	mock := &repoMock{
		getDiaryFn: func(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryModel], error) {
			return utils.PaginationResponse[DiaryModel]{}, errors.New("repo error")
		},
	}
	service := newServiceForTest(t, mock)

	if _, err := service.GetDiary(DiaryFilter{}, 1, 10); err == nil {
		t.Fatalf("expected get diary error")
	}
	if _, err := service.GetSummary(); err == nil {
		t.Fatalf("expected summary error")
	}
}

func TestServiceDuplicateDiaryErrorPaths(t *testing.T) {
	t.Run("duplicate returns not found when source diary is missing", func(t *testing.T) {
		mock := &repoMock{
			getDiaryFn: func(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryModel], error) {
				if filter.ID.HasValue {
					return utils.PaginationResponse[DiaryModel]{Items: []DiaryModel{}}, nil
				}
				return utils.PaginationResponse[DiaryModel]{Items: []DiaryModel{}}, nil
			},
		}
		service := newServiceForTest(t, mock)
		if _, err := service.DuplicateDiary(10); !errors.Is(err, ErrDiaryNotFound) {
			t.Fatalf("expected ErrDiaryNotFound, got %v", err)
		}
	})

	t.Run("duplicate propagates create error", func(t *testing.T) {
		now := time.Now()
		mock := &repoMock{
			getDiaryFn: func(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryModel], error) {
				if filter.ID.HasValue {
					return utils.PaginationResponse[DiaryModel]{
						Items: []DiaryModel{{ID: 1, Name: "source", StartTime: now}},
					}, nil
				}
				return utils.PaginationResponse[DiaryModel]{Items: []DiaryModel{}}, nil
			},
			createDiaryFn: func(transaction *sql.Tx, diary DiaryModel) (DiaryModel, error) {
				return DiaryModel{}, errors.New("create failed")
			},
		}
		service := newServiceForTest(t, mock)
		if _, err := service.DuplicateDiary(1); err == nil {
			t.Fatalf("expected duplicate create error")
		}
	})
}

func TestCalculateDailyDurationAndLongestActivity(t *testing.T) {
	now := time.Now()
	entries := []DiaryDto{
		{
			Name:      "closed",
			StartTime: now.Add(-2 * time.Hour),
			EndTime:   utils.Optional[time.Time]{HasValue: true, Value: now.Add(-1 * time.Hour)},
		},
		{
			Name:      "open",
			StartTime: now.Add(-30 * time.Minute),
			EndTime:   utils.Optional[time.Time]{HasValue: false},
		},
	}

	duration, err := calculateDailyDuration(entries)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if duration <= 0 {
		t.Fatalf("expected positive total duration")
	}

	longest, err := getLongestActivity(entries)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if longest.Name == "" {
		t.Fatalf("expected longest activity name")
	}
}

func TestWithTransactionUsesDbContext(t *testing.T) {
	s := &Service{
		Repository: &repoMock{
			dbContext: database.NewDbContext(nil),
		},
	}

	called := false
	err := s.withTransaction(func(tx *sql.Tx) error {
		called = true
		return nil
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !called {
		t.Fatalf("expected transaction callback to be called")
	}
}

func TestServiceEditActivityLocksReadsByIdThenUpdatesAndReturnsTheEditedActivity(t *testing.T) {
	startedAt := time.Date(2033, 1, 2, 3, 0, 0, 0, time.UTC)
	endedAt := startedAt.Add(90 * time.Minute)
	callOrder := []string{}
	var updatedModel DiaryModel
	mock := &repoMock{
		lockFn: func(*sql.Tx) error {
			callOrder = append(callOrder, "lock")
			return nil
		},
		getByIDFn: func(_ *sql.Tx, activityID int) (DiaryModel, error) {
			callOrder = append(callOrder, "get")
			return DiaryModel{ID: activityID, Name: "old", Description: "old description", StartTime: startedAt.Add(-time.Hour)}, nil
		},
		updateDiaryFn: func(_ *sql.Tx, activity DiaryModel) (bool, error) {
			callOrder = append(callOrder, "update")
			updatedModel = activity
			return true, nil
		},
	}
	service := newServiceForTest(t, mock)

	edited, err := service.EditActivity(8, ActivityEdition{Name: "new", Description: "new description", StartTime: startedAt, EndedAt: &endedAt})

	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	if strings.Join(callOrder, ",") != "lock,get,update" {
		t.Fatalf("expected lock,get,update, got %v", callOrder)
	}
	if updatedModel.ID != 8 || updatedModel.Name != "new" || updatedModel.Description != "new description" ||
		!updatedModel.StartTime.Equal(startedAt) || !updatedModel.EndTime.Valid || !updatedModel.EndTime.Time.Equal(endedAt) {
		t.Fatalf("unexpected persisted model %+v", updatedModel)
	}
	if edited.EndedAt == nil || !edited.EndedAt.Equal(endedAt) || edited.Duration != 5400 {
		t.Fatalf("unexpected edited dto %+v", edited)
	}
}

func TestServiceEditActivityWithoutEndMakesItRunning(t *testing.T) {
	var updatedModel DiaryModel
	mock := &repoMock{
		getByIDFn: func(_ *sql.Tx, activityID int) (DiaryModel, error) {
			return DiaryModel{ID: activityID, EndTime: sql.NullTime{Time: time.Now(), Valid: true}}, nil
		},
		updateDiaryFn: func(_ *sql.Tx, activity DiaryModel) (bool, error) {
			updatedModel = activity
			return true, nil
		},
	}

	edited, err := newServiceForTest(t, mock).EditActivity(1, ActivityEdition{Name: "n", StartTime: time.Now().Add(-time.Minute)})

	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	if updatedModel.EndTime.Valid || edited.EndedAt != nil {
		t.Fatalf("expected a running activity, got %+v / %+v", updatedModel, edited)
	}
}

func TestServiceRenameActivityKeepsDescriptionAndPeriod(t *testing.T) {
	startedAt := time.Date(2033, 1, 2, 3, 0, 0, 0, time.UTC)
	endTime := sql.NullTime{Time: startedAt.Add(time.Hour), Valid: true}
	var updatedModel DiaryModel
	mock := &repoMock{
		getByIDFn: func(_ *sql.Tx, activityID int) (DiaryModel, error) {
			return DiaryModel{ID: activityID, Name: "old", Description: "keep", StartTime: startedAt, EndTime: endTime}, nil
		},
		updateDiaryFn: func(_ *sql.Tx, activity DiaryModel) (bool, error) {
			updatedModel = activity
			return true, nil
		},
	}

	_, err := newServiceForTest(t, mock).RenameActivity(3, "renamed")

	if err != nil {
		t.Fatalf("rename: %v", err)
	}
	if updatedModel.Name != "renamed" || updatedModel.Description != "keep" || !updatedModel.StartTime.Equal(startedAt) || updatedModel.EndTime != endTime {
		t.Fatalf("unexpected persisted model %+v", updatedModel)
	}
}

func TestServiceUpdateActivityReportsNotFoundAndRepositoryFailures(t *testing.T) {
	repositoryFailure := errors.New("repository failed")
	cases := map[string]struct {
		repository    *repoMock
		expectedError error
	}{
		"lock failure":       {&repoMock{lockFn: func(*sql.Tx) error { return repositoryFailure }}, repositoryFailure},
		"missing activity":   {&repoMock{getByIDFn: func(*sql.Tx, int) (DiaryModel, error) { return DiaryModel{}, ErrDiaryNotFound }}, ErrDiaryNotFound},
		"read failure":       {&repoMock{getByIDFn: func(*sql.Tx, int) (DiaryModel, error) { return DiaryModel{}, repositoryFailure }}, repositoryFailure},
		"update failure":     {&repoMock{updateDiaryFn: func(*sql.Tx, DiaryModel) (bool, error) { return false, repositoryFailure }}, repositoryFailure},
		"no row was updated": {&repoMock{updateDiaryFn: func(*sql.Tx, DiaryModel) (bool, error) { return false, nil }}, ErrDiaryNotFound},
	}
	for caseName, testCase := range cases {
		t.Run(caseName, func(t *testing.T) {
			_, err := newServiceForTest(t, testCase.repository).RenameActivity(1, "n")
			if !errors.Is(err, testCase.expectedError) {
				t.Fatalf("expected %v, got %v", testCase.expectedError, err)
			}
		})
	}
}

func TestEditActivityStoresTheInstantInTheServerTimeZone(t *testing.T) {
	originalLocation := time.Local
	time.Local = time.FixedZone("server", -3*60*60)
	defer func() { time.Local = originalLocation }()

	var storedActivity DiaryModel
	repository := &repoMock{
		getByIDFn: func(transaction *sql.Tx, activityID int) (DiaryModel, error) {
			return DiaryModel{ID: activityID, Name: "a"}, nil
		},
		updateDiaryFn: func(transaction *sql.Tx, activity DiaryModel) (bool, error) {
			storedActivity = activity
			return true, nil
		},
	}
	startInUTC := time.Date(2026, 12, 3, 11, 0, 0, 0, time.UTC)
	endInUTC := time.Date(2026, 12, 3, 12, 30, 0, 0, time.UTC)

	_, err := (&Service{Repository: repository}).EditActivity(7, ActivityEdition{Name: "a", StartTime: startInUTC, EndedAt: &endInUTC})

	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	if storedActivity.StartTime.Hour() != 8 || storedActivity.EndTime.Time.Hour() != 9 {
		t.Fatalf("expected server wall clock 08:00-09:30, got %v - %v", storedActivity.StartTime, storedActivity.EndTime.Time)
	}
}
