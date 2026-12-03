package diary

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type diaryUpdateCapturingMock struct {
	diaryHandlerServiceMock
	editedID       int
	edition        ActivityEdition
	renamedID      int
	renamedName    string
	editFailure    error
	renameFailure  error
	wasEditCalled  bool
	wasRenameCalls bool
}

func (m *diaryUpdateCapturingMock) EditActivity(activityID int, edition ActivityEdition) (DiaryDto, error) {
	m.wasEditCalled = true
	m.editedID = activityID
	m.edition = edition
	if m.editFailure != nil {
		return DiaryDto{}, m.editFailure
	}
	return DiaryDto{ID: activityID, Name: edition.Name, Description: edition.Description, StartTime: edition.StartTime, EndedAt: edition.EndedAt}, nil
}

func (m *diaryUpdateCapturingMock) RenameActivity(activityID int, name string) (DiaryDto, error) {
	m.wasRenameCalls = true
	m.renamedID = activityID
	m.renamedName = name
	if m.renameFailure != nil {
		return DiaryDto{}, m.renameFailure
	}
	return DiaryDto{ID: activityID, Name: name}, nil
}

func putDiary(t *testing.T, service ServiceInterface, path string, body string, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPut, path, strings.NewReader(body))
	request.Header.Set("Content-Type", contentType)
	recorder := httptest.NewRecorder()
	newDiaryValidationRouter(service).ServeHTTP(recorder, request)
	return recorder
}

func TestUpdateDiaryHandlerDecodesTheFullJsonEditionFromThePathId(t *testing.T) {
	loadDiaryTranslations(t)
	service := &diaryUpdateCapturingMock{}
	body := `{"name":"  Reunião  ","description":"pauta","start_time":"2033-01-02T03:00:00Z","ended_at":"2033-01-02T04:30:00Z"}`

	recorder := putDiary(t, service, "/diary/12", body, "application/json")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", recorder.Code, recorder.Body.String())
	}
	expectedStart := time.Date(2033, 1, 2, 3, 0, 0, 0, time.UTC)
	expectedEnd := time.Date(2033, 1, 2, 4, 30, 0, 0, time.UTC)
	if service.editedID != 12 || service.edition.Name != "Reunião" || service.edition.Description != "pauta" ||
		!service.edition.StartTime.Equal(expectedStart) || service.edition.EndedAt == nil || !service.edition.EndedAt.Equal(expectedEnd) {
		t.Fatalf("handler decoded id=%d edition=%+v", service.editedID, service.edition)
	}
	if !strings.Contains(recorder.Body.String(), `"ended_at":"2033-01-02T04:30:00Z"`) {
		t.Fatalf("expected the edited activity in the response, got %s", recorder.Body.String())
	}
}

func TestUpdateDiaryHandlerTreatsNullOrMissingEndAsRunning(t *testing.T) {
	loadDiaryTranslations(t)
	bodies := map[string]string{
		"null end":    `{"name":"a","description":"","start_time":"2033-01-02T03:00:00Z","ended_at":null}`,
		"missing end": `{"name":"a","start_time":"2033-01-02T03:00:00Z"}`,
	}
	for caseName, body := range bodies {
		t.Run(caseName, func(t *testing.T) {
			service := &diaryUpdateCapturingMock{}

			recorder := putDiary(t, service, "/diary/1", body, "application/json")

			if recorder.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d body=%s", recorder.Code, recorder.Body.String())
			}
			if service.edition.EndedAt != nil || service.edition.Description != "" {
				t.Fatalf("expected running activity with empty description, got %+v", service.edition)
			}
		})
	}
}

func TestUpdateDiaryHandlerAcceptsEndEqualToStart(t *testing.T) {
	loadDiaryTranslations(t)
	service := &diaryUpdateCapturingMock{}
	body := `{"name":"a","start_time":"2033-01-02T03:00:00Z","ended_at":"2033-01-02T03:00:00Z"}`

	recorder := putDiary(t, service, "/diary/1", body, "application/json")

	if recorder.Code != http.StatusOK || !service.wasEditCalled {
		t.Fatalf("expected 200 and an edit, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestUpdateDiaryHandlerRejectsInvalidJsonEditions(t *testing.T) {
	loadDiaryTranslations(t)
	cases := map[string]struct {
		path string
		body string
	}{
		"end before start":     {"/diary/1", `{"name":"a","start_time":"2033-01-02T03:00:00Z","ended_at":"2033-01-02T02:59:59Z"}`},
		"missing start":        {"/diary/1", `{"name":"a"}`},
		"zero start":           {"/diary/1", `{"name":"a","start_time":"0001-01-01T00:00:00Z"}`},
		"malformed json":       {"/diary/1", `{`},
		"blank name":           {"/diary/1", `{"name":"  ","start_time":"2033-01-02T03:00:00Z"}`},
		"too long description": {"/diary/1", `{"name":"a","description":"` + strings.Repeat("d", maxActivityDescriptionLength+1) + `","start_time":"2033-01-02T03:00:00Z"}`},
		"non numeric id":       {"/diary/abc", `{"name":"a","start_time":"2033-01-02T03:00:00Z"}`},
		"zero id":              {"/diary/0", `{"name":"a","start_time":"2033-01-02T03:00:00Z"}`},
		"negative id":          {"/diary/-3", `{"name":"a","start_time":"2033-01-02T03:00:00Z"}`},
	}
	for caseName, testCase := range cases {
		t.Run(caseName, func(t *testing.T) {
			service := &diaryUpdateCapturingMock{}

			recorder := putDiary(t, service, testCase.path, testCase.body, "application/json")

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d body=%s", recorder.Code, recorder.Body.String())
			}
			if service.wasEditCalled || strings.Contains(recorder.Body.String(), `"ERROR_`) {
				t.Fatalf("service must not be called and message must be translated: %s", recorder.Body.String())
			}
		})
	}
}

func TestUpdateDiaryHandlerTranslatesEndBeforeStart(t *testing.T) {
	loadDiaryTranslations(t)
	body := `{"name":"a","start_time":"2033-01-02T03:00:00Z","ended_at":"2033-01-02T02:00:00Z"}`

	recorder := putDiary(t, &diaryUpdateCapturingMock{}, "/diary/1", body, "application/json")

	if recorder.Code != http.StatusBadRequest || strings.Contains(recorder.Body.String(), "ERROR_DIARY_END_BEFORE_START") {
		t.Fatalf("expected translated 400, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestUpdateDiaryHandlerMapsServiceFailures(t *testing.T) {
	loadDiaryTranslations(t)
	body := `{"name":"a","start_time":"2033-01-02T03:00:00Z"}`
	cases := map[string]struct {
		failure      error
		expectedCode int
	}{
		"missing activity": {ErrDiaryNotFound, http.StatusNotFound},
		"unexpected":       {errors.New("boom"), http.StatusInternalServerError},
	}
	for caseName, testCase := range cases {
		t.Run(caseName, func(t *testing.T) {
			recorder := putDiary(t, &diaryUpdateCapturingMock{editFailure: testCase.failure}, "/diary/99", body, "application/json")

			if recorder.Code != testCase.expectedCode {
				t.Fatalf("expected %d, got %d body=%s", testCase.expectedCode, recorder.Code, recorder.Body.String())
			}
			if strings.Contains(recorder.Body.String(), `"ERROR_`) || strings.Contains(recorder.Body.String(), "boom") {
				t.Fatalf("expected translated message without raw error, got %s", recorder.Body.String())
			}
		})
	}
}

func TestUpdateDiaryHandlerFormRenamesThroughThePathId(t *testing.T) {
	loadDiaryTranslations(t)
	service := &diaryUpdateCapturingMock{}

	recorder := putDiary(t, service, "/diary/5", "data="+url.QueryEscape("  novo nome "), "application/x-www-form-urlencoded")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", recorder.Code, recorder.Body.String())
	}
	if service.renamedID != 5 || service.renamedName != "novo nome" || service.wasEditCalled {
		t.Fatalf("expected rename of 5 to %q, got id=%d name=%q edit=%v", "novo nome", service.renamedID, service.renamedName, service.wasEditCalled)
	}
}

func TestUpdateDiaryHandlerFormMapsMissingActivityToTranslatedNotFound(t *testing.T) {
	loadDiaryTranslations(t)
	service := &diaryUpdateCapturingMock{renameFailure: ErrDiaryNotFound}

	recorder := putDiary(t, service, "/diary/404", "data=x", "application/x-www-form-urlencoded")

	if recorder.Code != http.StatusNotFound || strings.Contains(recorder.Body.String(), `"ERROR_`) {
		t.Fatalf("expected translated 404, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}
