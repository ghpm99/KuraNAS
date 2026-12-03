package diary

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
)

func TestDeleteActivityLocksThenDeletes(t *testing.T) {
	callOrder := []string{}
	var deletedID int
	repository := &repoMock{
		lockFn: func(*sql.Tx) error {
			callOrder = append(callOrder, "lock")
			return nil
		},
		deleteFn: func(transaction *sql.Tx, activityID int) (bool, error) {
			callOrder = append(callOrder, "delete")
			deletedID = activityID
			return true, nil
		},
	}

	err := (&Service{Repository: repository}).DeleteActivity(7)

	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if strings.Join(callOrder, ",") != "lock,delete" || deletedID != 7 {
		t.Fatalf("expected lock then delete of 7, got %v %d", callOrder, deletedID)
	}
}

func TestDeleteActivityReportsMissingActivityAndFailures(t *testing.T) {
	deleteFailure := errors.New("delete failed")
	lockFailure := errors.New("lock failed")
	cases := map[string]struct {
		repository    *repoMock
		expectedError error
	}{
		"missing": {&repoMock{deleteFn: func(*sql.Tx, int) (bool, error) { return false, nil }}, ErrDiaryNotFound},
		"delete":  {&repoMock{deleteFn: func(*sql.Tx, int) (bool, error) { return false, deleteFailure }}, deleteFailure},
		"lock":    {&repoMock{lockFn: func(*sql.Tx) error { return lockFailure }}, lockFailure},
	}
	for caseName, testCase := range cases {
		t.Run(caseName, func(t *testing.T) {
			err := (&Service{Repository: testCase.repository}).DeleteActivity(7)
			if !errors.Is(err, testCase.expectedError) {
				t.Fatalf("expected %v, got %v", testCase.expectedError, err)
			}
		})
	}
}

type diaryDeleteNotFoundMock struct {
	diaryHandlerServiceMock
}

func (m *diaryDeleteNotFoundMock) DeleteActivity(activityID int) error {
	return ErrDiaryNotFound
}

func TestDeleteDiaryHandlerResponses(t *testing.T) {
	loadDiaryTranslations(t)
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name         string
		service      ServiceInterface
		path         string
		expectedCode int
	}{
		{"deleted", &diaryHandlerServiceMock{}, "/diary/7", http.StatusNoContent},
		{"missing", &diaryDeleteNotFoundMock{}, "/diary/7", http.StatusNotFound},
		{"failure", &diaryHandlerErrServiceMock{}, "/diary/7", http.StatusInternalServerError},
		{"text id", &diaryHandlerServiceMock{}, "/diary/abc", http.StatusBadRequest},
		{"zero id", &diaryHandlerServiceMock{}, "/diary/0", http.StatusBadRequest},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			router := gin.New()
			router.DELETE("/diary/:id", NewHandler(testCase.service, &diaryLoggerMock{}).DeleteDiaryHandler)
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, testCase.path, nil))

			if recorder.Code != testCase.expectedCode {
				t.Fatalf("expected %d, got %d body=%s", testCase.expectedCode, recorder.Code, recorder.Body.String())
			}
			if strings.Contains(recorder.Body.String(), `"ERROR_`) {
				t.Fatalf("expected a translated message, got %s", recorder.Body.String())
			}
		})
	}
}

func TestRepositoryDeleteDiary(t *testing.T) {
	database, sqlMock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer database.Close()

	sqlMock.ExpectBegin()
	sqlMock.ExpectExec("DELETE FROM\\s+activity_diary").WithArgs(7).WillReturnResult(sqlmock.NewResult(0, 1))
	sqlMock.ExpectExec("DELETE FROM\\s+activity_diary").WithArgs(8).WillReturnResult(sqlmock.NewResult(0, 0))
	sqlMock.ExpectExec("DELETE FROM\\s+activity_diary").WithArgs(9).WillReturnError(errors.New("boom"))
	sqlMock.ExpectExec("DELETE FROM\\s+activity_diary").WithArgs(10).WillReturnResult(sqlmock.NewErrorResult(errors.New("rows")))

	transaction, err := database.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	repository := &Repository{}

	if isDeleted, deleteErr := repository.DeleteDiary(transaction, 7); deleteErr != nil || !isDeleted {
		t.Fatalf("expected deletion, got %v %v", isDeleted, deleteErr)
	}
	if isDeleted, deleteErr := repository.DeleteDiary(transaction, 8); deleteErr != nil || isDeleted {
		t.Fatalf("expected nothing deleted, got %v %v", isDeleted, deleteErr)
	}
	if _, deleteErr := repository.DeleteDiary(transaction, 9); deleteErr == nil {
		t.Fatal("expected the exec error")
	}
	if _, deleteErr := repository.DeleteDiary(transaction, 10); deleteErr == nil {
		t.Fatal("expected the rows affected error")
	}
}
