package jobs

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nas-go/api/internal/worker/job"
	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

const rawServerError = "open /srv/kuranas/thumbs/a.jpg: permission denied"

func loadTranslationsForTest(t *testing.T) {
	t.Helper()
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("load translations: %v", err)
	}
}

func TestStepFailureReasonIsTranslatedPerStepType(t *testing.T) {
	loadTranslationsForTest(t)
	for _, stepType := range job.AllStepTypes() {
		key := stepFailureKeyPrefix + strings.ToUpper(string(stepType))
		reason := stepFailureReason(string(stepType), rawServerError)
		if reason == "" || reason == key || strings.Contains(reason, rawServerError) {
			t.Fatalf("step type %s has no translated reason (got %q)", stepType, reason)
		}
	}
}

func TestStepFailureReasonUsesGenericKeyForUnknownType(t *testing.T) {
	loadTranslationsForTest(t)
	reason := stepFailureReason("something_new", rawServerError)
	if reason == "" || reason == unknownStepFailureKey || strings.Contains(reason, rawServerError) {
		t.Fatalf("expected generic translated reason, got %q", reason)
	}
}

func TestStepFailureReasonIsEmptyWithoutError(t *testing.T) {
	loadTranslationsForTest(t)
	if reason := stepFailureReason("thumbnail", ""); reason != "" {
		t.Fatalf("expected empty reason, got %q", reason)
	}
}

func TestJobFailureReasonPrefersFailedStepReason(t *testing.T) {
	loadTranslationsForTest(t)
	steps := []StepModel{
		{Type: "metadata", Status: "completed"},
		{Type: "thumbnail", Status: "failed", LastError: rawServerError},
	}
	expected := stepFailureReason("thumbnail", rawServerError)
	if reason := JobFailureReason(rawServerError, steps); reason != expected {
		t.Fatalf("expected %q, got %q", expected, reason)
	}
}

func TestJobFailureReasonFallsBackToGenericKey(t *testing.T) {
	loadTranslationsForTest(t)
	reason := JobFailureReason(rawServerError, nil)
	if reason == "" || reason == genericJobFailureKey || strings.Contains(reason, rawServerError) {
		t.Fatalf("expected generic translated reason, got %q", reason)
	}
	if JobFailureReason("", nil) != "" {
		t.Fatalf("expected empty reason without error")
	}
}

func TestFailureReasonKeysExistInBothLocales(t *testing.T) {
	for _, locale := range []string{"pt-BR", "en-US"} {
		catalog := readCatalog(t, locale)
		keys := []string{genericJobFailureKey, unknownStepFailureKey}
		for _, stepType := range job.AllStepTypes() {
			keys = append(keys, stepFailureKeyPrefix+strings.ToUpper(string(stepType)))
		}
		for _, key := range keys {
			if catalog[key] == "" {
				t.Fatalf("locale %s is missing key %s", locale, key)
			}
		}
	}
}

func TestToStepDtoHidesRawErrorAndPayload(t *testing.T) {
	loadTranslationsForTest(t)
	dto, err := toStepDto(StepModel{
		Type:      "thumbnail",
		Status:    "failed",
		LastError: rawServerError,
		Payload:   []byte(`{"output_dir":"/srv/kuranas/out","binary":"/usr/bin/ffmpeg"}`),
	})
	if err != nil {
		t.Fatalf("toStepDto: %v", err)
	}
	payload, isMap := dto.Payload.(map[string]any)
	if !isMap || len(payload) != 0 {
		t.Fatalf("expected empty payload object, got %#v", dto.Payload)
	}
	if dto.LastError == "" || dto.LastError == rawServerError {
		t.Fatalf("unexpected last_error %q", dto.LastError)
	}
}

func TestHandlerNeverExposesRawFailureText(t *testing.T) {
	loadTranslationsForTest(t)
	gin.SetMode(gin.TestMode)
	service := NewService(&jobsServiceRepoMock{
		getJobByIDFn: func(id int) (JobModel, error) {
			return JobModel{ID: id, Type: "upload_process", Status: "failed", Scope: []byte(`{}`), LastError: rawServerError}, nil
		},
		getStepsByJobFn: func(jobID int) ([]StepModel, error) {
			return []StepModel{{ID: 1, JobID: jobID, Type: "thumbnail", Status: "failed", LastError: rawServerError, Payload: []byte(`{"output_dir":"/srv/kuranas"}`)}}, nil
		},
	}, nil)
	handler := NewHandler(service)
	router := gin.New()
	router.GET("/jobs/:id", handler.GetJobByIDHandler)
	router.GET("/jobs/:id/steps", handler.GetStepsByJobIDHandler)

	for _, route := range []string{"/jobs/3", "/jobs/3/steps"} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, route, nil))
		body := recorder.Body.String()
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d", route, recorder.Code)
		}
		if strings.Contains(body, rawServerError) || strings.Contains(body, "/srv/kuranas") {
			t.Fatalf("%s leaked raw server text: %s", route, body)
		}
		if !strings.Contains(body, `"last_error":"`) {
			t.Fatalf("%s should carry a translated last_error: %s", route, body)
		}
	}
}
