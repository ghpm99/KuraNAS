package files

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	queries "nas-go/api/pkg/database/queries/files"
	"nas-go/api/pkg/utils"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type starredRecentServiceMock struct {
	filesHandlerServiceMock
	requestedStarred  [][2]int
	requestedListings []StarredListing
	requestedRecent   [][2]int
	starredPage       utils.PaginationResponse[FileDto]
	changedPage       utils.PaginationResponse[FileDto]
	requestedChanged  [][2]int
	recentPage        utils.PaginationResponse[FileDto]
	listingError      error
}

func (m *starredRecentServiceMock) GetStarredFiles(page int, pageSize int, listing StarredListing) (utils.PaginationResponse[FileDto], error) {
	m.requestedStarred = append(m.requestedStarred, [2]int{page, pageSize})
	m.requestedListings = append(m.requestedListings, listing)
	return m.starredPage, m.listingError
}

func (m *starredRecentServiceMock) GetRecentlyAccessedFiles(page int, pageSize int) (utils.PaginationResponse[FileDto], error) {
	m.requestedRecent = append(m.requestedRecent, [2]int{page, pageSize})
	return m.recentPage, m.listingError
}

func (m *starredRecentServiceMock) GetRecentlyChangedFiles(page int, pageSize int) (utils.PaginationResponse[FileDto], error) {
	m.requestedChanged = append(m.requestedChanged, [2]int{page, pageSize})
	return m.changedPage, m.listingError
}

func newStarredRecentRouter(service *starredRecentServiceMock) *gin.Engine {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(service, &filesRecentServiceMock{}, &filesLoggerMock{})
	router := gin.New()
	router.GET("/files/starred", handler.GetStarredFilesHandler)
	router.GET("/files/recent-files", handler.GetRecentlyAccessedFilesHandler)
	router.GET("/files/recently-changed", handler.GetRecentlyChangedFilesHandler)
	return router
}

func TestStarredAndRecentHandlersPassDecodedPagination(t *testing.T) {
	service := &starredRecentServiceMock{
		starredPage: utils.PaginationResponse[FileDto]{Items: []FileDto{{ID: 4, Name: "fav", Path: "/tmp/fav"}}},
		recentPage:  utils.PaginationResponse[FileDto]{Items: []FileDto{{ID: 5, Name: "seen", Path: "/tmp/seen"}}},
	}
	router := newStarredRecentRouter(service)

	for _, route := range []string{"/files/starred?page=3&page_size=7", "/files/recent-files?page=3&page_size=7"} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, route, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d body=%s", route, recorder.Code, recorder.Body.String())
		}
		var body utils.PaginationResponse[FileDto]
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || len(body.Items) != 1 {
			t.Fatalf("%s: unexpected body %s err=%v", route, recorder.Body.String(), err)
		}
	}

	expectedPage := [2]int{3, 7}
	if len(service.requestedStarred) != 1 || service.requestedStarred[0] != expectedPage {
		t.Fatalf("starred received %v, expected %v", service.requestedStarred, expectedPage)
	}
	if len(service.requestedRecent) != 1 || service.requestedRecent[0] != expectedPage {
		t.Fatalf("recent received %v, expected %v", service.requestedRecent, expectedPage)
	}
}

func TestStarredAndRecentHandlersDefaultAndInvalidPagination(t *testing.T) {
	service := &starredRecentServiceMock{}
	router := newStarredRecentRouter(service)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/files/starred", nil))
	if recorder.Code != http.StatusOK || service.requestedStarred[0] != [2]int{1, 15} {
		t.Fatalf("expected default page 1/15, got code=%d %v", recorder.Code, service.requestedStarred)
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/files/recent-files?page=abc", nil))
	if recorder.Code != http.StatusBadRequest || len(service.requestedRecent) != 0 {
		t.Fatalf("expected 400 without service call, got %d", recorder.Code)
	}
}

func TestStarredAndRecentHandlersMapServiceErrorToInternal(t *testing.T) {
	service := &starredRecentServiceMock{listingError: errors.New("db down")}
	router := newStarredRecentRouter(service)

	for _, route := range []string{"/files/starred", "/files/recent-files"} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, route, nil))
		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("%s: expected 500, got %d", route, recorder.Code)
		}
	}
}

func TestServiceStarredAndRecentConvertPagesAndPropagateErrors(t *testing.T) {
	service := newFilesServiceForTest(t, &filesRepoMock{
		getStarredFilesFn: func(page int, pageSize int, listing StarredListing) (utils.PaginationResponse[FileModel], error) {
			return utils.PaginationResponse[FileModel]{Items: []FileModel{sampleModel(8, "fav", File)}}, nil
		},
		getRecentlyAccessedFilesFn: func(page int, pageSize int) (utils.PaginationResponse[FileModel], error) {
			return utils.PaginationResponse[FileModel]{}, errors.New("recent failed")
		},
	})

	starred, err := service.GetStarredFiles(1, 10, DefaultStarredListing)
	if err != nil || len(starred.Items) != 1 || starred.Items[0].ID != 8 {
		t.Fatalf("unexpected starred page %+v err=%v", starred, err)
	}
	if _, err := service.GetRecentlyAccessedFiles(1, 10); err == nil {
		t.Fatalf("expected recent error")
	}

	failing := newFilesServiceForTest(t, &filesRepoMock{
		getStarredFilesFn: func(page int, pageSize int, listing StarredListing) (utils.PaginationResponse[FileModel], error) {
			return utils.PaginationResponse[FileModel]{}, errors.New("starred failed")
		},
	})
	if _, err := failing.GetStarredFiles(1, 10, DefaultStarredListing); err == nil {
		t.Fatalf("expected starred error")
	}
	if recent, err := failing.GetRecentlyAccessedFiles(1, 10); err != nil || len(recent.Items) != 0 {
		t.Fatalf("expected empty recent page, got %+v err=%v", recent, err)
	}
}

func TestRepositoryStarredAndRecentQueries(t *testing.T) {
	repo, mock, db := newRepoWithMock(t)
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetStarredFilesQuery)).
		WithArgs("all", pq.Array(mediaFormats()), 11, 10).
		WillReturnRows(addFileRow(sqlmock.NewRows(fileRowColumns()), 1, "a", "/tmp/a"))
	mock.ExpectRollback()
	starred, err := repo.GetStarredFiles(2, 10, DefaultStarredListing)
	if err != nil || len(starred.Items) != 1 {
		t.Fatalf("GetStarredFiles failed len=%d err=%v", len(starred.Items), err)
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(queries.GetRecentlyAccessedFilesQuery)).
		WithArgs(11, 0).
		WillReturnRows(addFileRow(sqlmock.NewRows(fileRowColumns()), 2, "b", "/tmp/b"))
	mock.ExpectRollback()
	recent, err := repo.GetRecentlyAccessedFiles(1, 10)
	if err != nil || len(recent.Items) != 1 {
		t.Fatalf("GetRecentlyAccessedFiles failed len=%d err=%v", len(recent.Items), err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestGetStarredFilesHandlerForwardsKindAndSort(t *testing.T) {
	testCases := []struct {
		query    string
		expected StarredListing
	}{
		{"", StarredListing{Kind: StarredKindAll, Sort: StarredSortByName}},
		{"?kind=folders", StarredListing{Kind: StarredKindFolders, Sort: StarredSortByName}},
		{"?kind=files&sort=name", StarredListing{Kind: StarredKindFiles, Sort: StarredSortByName}},
		{"?kind=media&sort=starred_at", StarredListing{Kind: StarredKindMedia, Sort: StarredSortByStarredAt}},
		{"?sort=starred_at", StarredListing{Kind: StarredKindAll, Sort: StarredSortByStarredAt}},
	}
	for _, testCase := range testCases {
		service := &starredRecentServiceMock{}
		recorder := httptest.NewRecorder()
		newStarredRecentRouter(service).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/files/starred"+testCase.query, nil))
		if recorder.Code != http.StatusOK || len(service.requestedListings) != 1 || service.requestedListings[0] != testCase.expected {
			t.Fatalf("%q: code=%d listings=%v expected %v", testCase.query, recorder.Code, service.requestedListings, testCase.expected)
		}
	}
}

func TestGetStarredFilesHandlerRejectsInvalidKindAndSort(t *testing.T) {
	for _, query := range []string{"?kind=documents", "?sort=size", "?kind=ALL"} {
		service := &starredRecentServiceMock{}
		recorder := httptest.NewRecorder()
		newStarredRecentRouter(service).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/files/starred"+query, nil))
		if recorder.Code != http.StatusBadRequest || len(service.requestedListings) != 0 {
			t.Fatalf("%q: expected 400 without service call, got %d", query, recorder.Code)
		}
	}
}

func TestRecentlyChangedHandlerPassesPaginationAndReturnsPage(t *testing.T) {
	service := &starredRecentServiceMock{
		changedPage: utils.PaginationResponse[FileDto]{Items: []FileDto{{ID: 9, Name: "edited", Path: "/tmp/edited"}}},
	}
	router := newStarredRecentRouter(service)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/files/recently-changed?page=2&page_size=4", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", recorder.Code, recorder.Body.String())
	}
	var body utils.PaginationResponse[FileDto]
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || len(body.Items) != 1 || body.Items[0].ID != 9 {
		t.Fatalf("unexpected body %s err=%v", recorder.Body.String(), err)
	}
	if len(service.requestedChanged) != 1 || service.requestedChanged[0] != [2]int{2, 4} {
		t.Fatalf("received %v", service.requestedChanged)
	}
}

func TestRecentlyChangedHandlerRejectsInvalidPageAndMapsServiceError(t *testing.T) {
	service := &starredRecentServiceMock{}
	router := newStarredRecentRouter(service)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/files/recently-changed?page=abc", nil))
	if recorder.Code != http.StatusBadRequest || len(service.requestedChanged) != 0 {
		t.Fatalf("expected 400 without service call, got %d", recorder.Code)
	}

	failing := newStarredRecentRouter(&starredRecentServiceMock{listingError: errors.New("db down")})
	recorder = httptest.NewRecorder()
	failing.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/files/recently-changed", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recorder.Code)
	}
}
