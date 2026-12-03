package diary

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
)

func TestEditActivityChecksOverlapBeforeUpdatingWithTheEffectivePeriod(t *testing.T) {
	editedStart := time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local)
	editedEnd := time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local)
	var checkedPeriod ActivityPeriod
	isUpdateCalled := false
	repository := &repoMock{
		getByIDFn: func(*sql.Tx, int) (DiaryModel, error) { return DiaryModel{ID: 7, Name: "a"}, nil },
		overlapFn: func(transaction *sql.Tx, period ActivityPeriod) (DiaryModel, bool, error) {
			checkedPeriod = period
			return DiaryModel{}, false, nil
		},
		updateDiaryFn: func(*sql.Tx, DiaryModel) (bool, error) {
			isUpdateCalled = true
			return true, nil
		},
	}

	_, err := (&Service{Repository: repository}).EditActivity(7, ActivityEdition{Name: "a", StartTime: editedStart, EndedAt: &editedEnd})

	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	if checkedPeriod.ActivityID != 7 || !checkedPeriod.StartTime.Equal(editedStart) || !checkedPeriod.EffectiveEnd.Equal(editedEnd) {
		t.Fatalf("unexpected checked period %+v", checkedPeriod)
	}
	if !isUpdateCalled {
		t.Fatal("expected the update after a clean overlap check")
	}
}

func TestEditActivityAsRunningChecksUntilNow(t *testing.T) {
	var checkedPeriod ActivityPeriod
	repository := &repoMock{
		getByIDFn: func(*sql.Tx, int) (DiaryModel, error) { return DiaryModel{ID: 7, Name: "a"}, nil },
		overlapFn: func(transaction *sql.Tx, period ActivityPeriod) (DiaryModel, bool, error) {
			checkedPeriod = period
			return DiaryModel{}, false, nil
		},
	}
	beforeEdit := time.Now()

	_, err := (&Service{Repository: repository}).EditActivity(7, ActivityEdition{Name: "a", StartTime: beforeEdit.Add(-time.Hour)})

	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	if checkedPeriod.EffectiveEnd.Before(beforeEdit) || !checkedPeriod.EffectiveEnd.Equal(checkedPeriod.Now) {
		t.Fatalf("expected a running activity to be checked until now, got %+v", checkedPeriod)
	}
}

func TestEditActivityRefusesAnOverlapWithoutUpdating(t *testing.T) {
	conflictStart := time.Date(2026, 12, 3, 9, 30, 0, 0, time.Local)
	repository := &repoMock{
		getByIDFn: func(*sql.Tx, int) (DiaryModel, error) { return DiaryModel{ID: 7, Name: "a"}, nil },
		overlapFn: func(*sql.Tx, ActivityPeriod) (DiaryModel, bool, error) {
			return DiaryModel{ID: 8, Name: "Reunião", StartTime: conflictStart}, true, nil
		},
		updateDiaryFn: func(*sql.Tx, DiaryModel) (bool, error) {
			t.Fatal("update must not run when the period overlaps")
			return false, nil
		},
	}

	_, err := (&Service{Repository: repository}).EditActivity(7, ActivityEdition{Name: "a", StartTime: conflictStart.Add(-time.Hour)})

	var overlapError *ActivityOverlapError
	if !errors.As(err, &overlapError) || overlapError.ConflictingActivity.ID != 8 {
		t.Fatalf("expected an overlap with activity 8, got %v", err)
	}
}

func TestEditActivityPropagatesOverlapCheckFailure(t *testing.T) {
	checkFailure := errors.New("overlap query failed")
	repository := &repoMock{
		getByIDFn: func(*sql.Tx, int) (DiaryModel, error) { return DiaryModel{ID: 7, Name: "a"}, nil },
		overlapFn: func(*sql.Tx, ActivityPeriod) (DiaryModel, bool, error) { return DiaryModel{}, false, checkFailure },
	}

	_, err := (&Service{Repository: repository}).RenameActivity(7, "b")

	if !errors.Is(err, checkFailure) {
		t.Fatalf("expected %v, got %v", checkFailure, err)
	}
}

type diaryOverlapServiceMock struct {
	diaryHandlerServiceMock
	conflictingActivity DiaryDto
}

func (m *diaryOverlapServiceMock) EditActivity(activityID int, edition ActivityEdition) (DiaryDto, error) {
	return DiaryDto{}, &ActivityOverlapError{ConflictingActivity: m.conflictingActivity}
}

func TestUpdateDiaryHandlerAnswersConflictNamingTheConflictingActivity(t *testing.T) {
	loadDiaryTranslations(t)
	gin.SetMode(gin.TestMode)
	conflictStart := time.Date(2026, 12, 3, 9, 30, 0, 0, time.Local)
	conflictEnd := time.Date(2026, 12, 3, 10, 15, 0, 0, time.Local)
	cases := map[string]DiaryDto{
		"ended activity":   {ID: 8, Name: "Reunião", StartTime: conflictStart, EndedAt: &conflictEnd},
		"running activity": {ID: 9, Name: "Estudo", StartTime: conflictStart},
	}
	for caseName, conflictingActivity := range cases {
		t.Run(caseName, func(t *testing.T) {
			router := gin.New()
			router.PUT("/diary/:id", NewHandler(&diaryOverlapServiceMock{conflictingActivity: conflictingActivity}, &diaryLoggerMock{}).UpdateDiaryHandler)
			request := httptest.NewRequest(http.MethodPut, "/diary/7", strings.NewReader(`{"name":"a","start_time":"2026-12-03T09:00:00-03:00"}`))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusConflict {
				t.Fatalf("expected 409, got %d body=%s", recorder.Code, recorder.Body.String())
			}
			body := recorder.Body.String()
			if strings.Contains(body, `"ERROR_`) || !strings.Contains(body, conflictingActivity.Name) || !strings.Contains(body, "03/12/2026 09:30") {
				t.Fatalf("expected a translated message naming the conflict, got %s", body)
			}
		})
	}
}

func TestRepositoryFindOverlappingActivity(t *testing.T) {
	database, sqlMock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer database.Close()
	period := ActivityPeriod{
		ActivityID:   7,
		StartTime:    time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local),
		EffectiveEnd: time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local),
		Now:          time.Date(2026, 12, 3, 18, 0, 0, 0, time.Local),
	}
	columns := []string{"id", "name", "description", "start_time", "end_time"}

	sqlMock.ExpectBegin()
	sqlMock.ExpectQuery("FROM\\s+activity_diary").
		WithArgs(period.ActivityID, period.StartTime, period.EffectiveEnd, period.Now).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(8, "Reunião", "", period.StartTime, nil))
	sqlMock.ExpectQuery("FROM\\s+activity_diary").
		WillReturnRows(sqlmock.NewRows(columns))
	sqlMock.ExpectQuery("FROM\\s+activity_diary").
		WillReturnError(errors.New("boom"))

	transaction, err := database.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	repository := &Repository{}

	overlapping, hasConflict, err := repository.FindOverlappingActivity(transaction, period)
	if err != nil || !hasConflict || overlapping.ID != 8 {
		t.Fatalf("expected conflict with 8, got %+v %v %v", overlapping, hasConflict, err)
	}
	if _, hasConflict, err = repository.FindOverlappingActivity(transaction, period); err != nil || hasConflict {
		t.Fatalf("expected no conflict, got %v %v", hasConflict, err)
	}
	if _, _, err = repository.FindOverlappingActivity(transaction, period); err == nil {
		t.Fatal("expected the query error")
	}
}
