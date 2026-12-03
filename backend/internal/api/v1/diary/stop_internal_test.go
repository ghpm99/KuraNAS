package diary

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestStopRunningActivityLocksThenEndsAndReturnsTheStoppedActivity(t *testing.T) {
	startTime := time.Now().Add(-time.Hour)
	callOrder := []string{}
	var usedEndTime time.Time
	repository := &repoMock{
		lockFn: func(transaction *sql.Tx) error {
			callOrder = append(callOrder, "lock")
			return nil
		},
		endRunningFn: func(transaction *sql.Tx, endTime time.Time) ([]DiaryModel, error) {
			callOrder = append(callOrder, "end")
			usedEndTime = endTime
			return []DiaryModel{
				{ID: 4, Name: "older", StartTime: startTime.Add(-time.Hour), EndTime: sql.NullTime{Time: endTime, Valid: true}},
				{ID: 5, Name: "current", StartTime: startTime, EndTime: sql.NullTime{Time: endTime, Valid: true}},
			}, nil
		},
	}
	service := &Service{Repository: repository}

	stoppedActivity, err := service.StopRunningActivity()

	if err != nil {
		t.Fatalf("stop: %v", err)
	}
	if strings.Join(callOrder, ",") != "lock,end" {
		t.Fatalf("expected lock then end, got %v", callOrder)
	}
	if stoppedActivity.ID != 5 || stoppedActivity.EndedAt == nil || !stoppedActivity.EndedAt.Equal(usedEndTime) {
		t.Fatalf("expected the latest started activity ended at %v, got %+v", usedEndTime, stoppedActivity)
	}
	if stoppedActivity.Duration <= 0 {
		t.Fatalf("expected a positive duration, got %d", stoppedActivity.Duration)
	}
}

func TestStopRunningActivityWithoutRunningActivityReportsIt(t *testing.T) {
	service := &Service{Repository: &repoMock{}}

	_, err := service.StopRunningActivity()

	if !errors.Is(err, ErrNoRunningActivity) {
		t.Fatalf("expected ErrNoRunningActivity, got %v", err)
	}
}

func TestStopRunningActivityPropagatesRepositoryFailures(t *testing.T) {
	lockFailure := errors.New("lock failed")
	endFailure := errors.New("end failed")
	cases := map[string]struct {
		repository    *repoMock
		expectedError error
	}{
		"lock": {&repoMock{lockFn: func(*sql.Tx) error { return lockFailure }}, lockFailure},
		"end":  {&repoMock{endRunningFn: func(*sql.Tx, time.Time) ([]DiaryModel, error) { return nil, endFailure }}, endFailure},
	}
	for caseName, testCase := range cases {
		t.Run(caseName, func(t *testing.T) {
			_, err := (&Service{Repository: testCase.repository}).StopRunningActivity()
			if !errors.Is(err, testCase.expectedError) {
				t.Fatalf("expected %v, got %v", testCase.expectedError, err)
			}
		})
	}
}

type diaryNoRunningActivityMock struct {
	diaryHandlerServiceMock
}

func (m *diaryNoRunningActivityMock) StopRunningActivity() (DiaryDto, error) {
	return DiaryDto{}, ErrNoRunningActivity
}

func TestStopDiaryHandlerResponses(t *testing.T) {
	loadDiaryTranslations(t)
	gin.SetMode(gin.TestMode)
	cases := map[string]struct {
		service      ServiceInterface
		expectedCode int
	}{
		"stopped":            {&diaryHandlerServiceMock{}, http.StatusOK},
		"no running":         {&diaryNoRunningActivityMock{}, http.StatusConflict},
		"repository failure": {&diaryHandlerErrServiceMock{}, http.StatusInternalServerError},
	}
	for caseName, testCase := range cases {
		t.Run(caseName, func(t *testing.T) {
			router := gin.New()
			router.POST("/diary/stop", NewHandler(testCase.service, &diaryLoggerMock{}).StopDiaryHandler)
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/diary/stop", nil))

			if recorder.Code != testCase.expectedCode {
				t.Fatalf("expected %d, got %d body=%s", testCase.expectedCode, recorder.Code, recorder.Body.String())
			}
			if strings.Contains(recorder.Body.String(), `"ERROR_`) {
				t.Fatalf("expected a translated message, got %s", recorder.Body.String())
			}
		})
	}
}
