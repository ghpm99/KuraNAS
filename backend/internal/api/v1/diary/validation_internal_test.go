package diary

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

func loadDiaryTranslations(t *testing.T) {
	t.Helper()
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("load translations: %v", err)
	}
}

func TestActivityNameValidationAcceptsAccentedNameUpToTheLimit(t *testing.T) {
	loadDiaryTranslations(t)
	accentedName := strings.Repeat("é", maxActivityNameLength)

	if message := activityNameValidationMessage(accentedName); message != "" {
		t.Fatalf("expected a %d-character accented name to be valid, got %q", maxActivityNameLength, message)
	}
}

func TestActivityNameValidationRejectsBlankAndTooLongNames(t *testing.T) {
	loadDiaryTranslations(t)
	cases := map[string]string{
		"blank":    normalizeActivityName("   "),
		"too long": strings.Repeat("a", maxActivityNameLength+1),
	}
	for caseName, activityName := range cases {
		t.Run(caseName, func(t *testing.T) {
			message := activityNameValidationMessage(activityName)
			if message == "" || strings.HasPrefix(message, "ERROR_") {
				t.Fatalf("expected a translated validation message, got %q", message)
			}
		})
	}
}

func TestActivityTextValidationRejectsTooLongDescription(t *testing.T) {
	loadDiaryTranslations(t)
	message := activityTextValidationMessage("ok", strings.Repeat("d", maxActivityDescriptionLength+1))

	if message == "" || strings.HasPrefix(message, "ERROR_") {
		t.Fatalf("expected a translated description message, got %q", message)
	}
}

type diaryCreateCapturingMock struct {
	diaryHandlerServiceMock
	createdName string
}

func (m *diaryCreateCapturingMock) CreateDiary(diaryDto DiaryDto) (DiaryDto, error) {
	m.createdName = diaryDto.Name
	return diaryDto, nil
}

func newDiaryValidationRouter(service ServiceInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(service, &diaryLoggerMock{})
	router := gin.New()
	router.POST("/diary", handler.CreateDiaryHandler)
	router.PUT("/diary/:id", handler.UpdateDiaryHandler)
	return router
}

func TestCreateDiaryHandlerTrimsTheName(t *testing.T) {
	service := &diaryCreateCapturingMock{}
	router := newDiaryValidationRouter(service)
	request := httptest.NewRequest(http.MethodPost, "/diary", strings.NewReader(`{"name":"  Revisão de código  "}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", recorder.Code, recorder.Body.String())
	}
	if service.createdName != "Revisão de código" {
		t.Fatalf("expected trimmed name, got %q", service.createdName)
	}
}

func TestDiaryHandlersRejectInvalidActivityText(t *testing.T) {
	loadDiaryTranslations(t)
	router := newDiaryValidationRouter(&diaryHandlerServiceMock{})
	tooLongName := strings.Repeat("a", maxActivityNameLength+1)
	cases := []struct {
		name        string
		method      string
		path        string
		body        string
		contentType string
	}{
		{"create blank name", http.MethodPost, "/diary", `{"name":"   "}`, "application/json"},
		{"create too long name", http.MethodPost, "/diary", `{"name":"` + tooLongName + `"}`, "application/json"},
		{"create too long description", http.MethodPost, "/diary", `{"name":"ok","description":"` + strings.Repeat("d", maxActivityDescriptionLength+1) + `"}`, "application/json"},
		{"update too long name", http.MethodPut, "/diary/1", "data=" + url.QueryEscape(tooLongName), "application/x-www-form-urlencoded"},
		{"update blank name", http.MethodPut, "/diary/1", "data=" + url.QueryEscape("   "), "application/x-www-form-urlencoded"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			request := httptest.NewRequest(testCase.method, testCase.path, strings.NewReader(testCase.body))
			request.Header.Set("Content-Type", testCase.contentType)
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d body=%s", recorder.Code, recorder.Body.String())
			}
			if strings.Contains(recorder.Body.String(), `"ERROR_`) {
				t.Fatalf("expected a translated message, got %s", recorder.Body.String())
			}
		})
	}
}
