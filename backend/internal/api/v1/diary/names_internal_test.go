package diary

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/diary"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
)

func TestGetRecentActivityNamesTrimsAndEscapesTheSearch(t *testing.T) {
	var receivedSearch string
	var receivedLimit int
	repository := &repoMock{namesFn: func(searchText string, limit int) ([]string, error) {
		receivedSearch = searchText
		receivedLimit = limit
		return []string{"100% foco"}, nil
	}}

	activityNames, err := (&Service{Repository: repository}).GetRecentActivityNames("  100%_a\\b  ")

	if err != nil {
		t.Fatalf("names: %v", err)
	}
	if receivedSearch != `100\%\_a\\b` || receivedLimit != recentActivityNamesLimit {
		t.Fatalf("unexpected search %q limit %d", receivedSearch, receivedLimit)
	}
	if len(activityNames.Names) != 1 || activityNames.Names[0] != "100% foco" {
		t.Fatalf("unexpected names %+v", activityNames)
	}
}

func TestGetRecentActivityNamesPropagatesFailure(t *testing.T) {
	namesFailure := errors.New("names failed")
	repository := &repoMock{namesFn: func(string, int) ([]string, error) { return nil, namesFailure }}

	_, err := (&Service{Repository: repository}).GetRecentActivityNames("")

	if !errors.Is(err, namesFailure) {
		t.Fatalf("expected %v, got %v", namesFailure, err)
	}
}

type diaryNamesCapturingMock struct {
	diaryHandlerServiceMock
	receivedSearch string
}

func (m *diaryNamesCapturingMock) GetRecentActivityNames(searchText string) (ActivityNames, error) {
	m.receivedSearch = searchText
	return ActivityNames{Names: []string{"Estudo", "Revisão"}}, nil
}

func TestRecentActivityNamesHandlerAnswersTheNamesObject(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &diaryNamesCapturingMock{}
	router := gin.New()
	router.GET("/diary/names", NewHandler(service, &diaryLoggerMock{}).GetRecentActivityNamesHandler)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/diary/names?q=est", nil))

	if recorder.Code != http.StatusOK || service.receivedSearch != "est" {
		t.Fatalf("expected 200 with q=est, got %d %q", recorder.Code, service.receivedSearch)
	}
	var decodedBody map[string][]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &decodedBody); err != nil {
		t.Fatalf("decode: %v body=%s", err, recorder.Body.String())
	}
	if len(decodedBody["names"]) != 2 {
		t.Fatalf("expected names array, got %s", recorder.Body.String())
	}
}

func TestRecentActivityNamesHandlerHidesFailures(t *testing.T) {
	loadDiaryTranslations(t)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/diary/names", NewHandler(&diaryHandlerErrServiceMock{}, &diaryLoggerMock{}).GetRecentActivityNamesHandler)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/diary/names", nil))

	if recorder.Code != http.StatusInternalServerError || strings.Contains(recorder.Body.String(), "names failed") {
		t.Fatalf("expected a translated 500, got %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestRepositoryGetRecentActivityNames(t *testing.T) {
	sqlDatabase, sqlMock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer sqlDatabase.Close()
	repository := NewRepository(database.NewDbContext(sqlDatabase))

	sqlMock.ExpectBegin()
	sqlMock.ExpectQuery(regexp.QuoteMeta(queries.RecentActivityNamesQuery)).
		WithArgs("est", 10).
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Estudo").AddRow("Teste"))
	sqlMock.ExpectCommit()
	sqlMock.ExpectBegin()
	sqlMock.ExpectQuery(regexp.QuoteMeta(queries.RecentActivityNamesQuery)).WillReturnError(errors.New("boom"))
	sqlMock.ExpectRollback()

	activityNames, err := repository.GetRecentActivityNames("est", 10)
	if err != nil || len(activityNames) != 2 || activityNames[0] != "Estudo" {
		t.Fatalf("unexpected %v %v", activityNames, err)
	}
	if _, err := repository.GetRecentActivityNames("x", 10); err == nil {
		t.Fatal("expected the query error")
	}
}
