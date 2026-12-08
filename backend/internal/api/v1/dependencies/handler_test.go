package dependencies

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubService struct{ dtos []DependencyDto }

func (service stubService) List(context.Context) []DependencyDto { return service.dtos }

func TestListDependenciesHandlerJsonShape(t *testing.T) {
	router := newTestRouter(stubService{dtos: []DependencyDto{{Name: NameFfmpeg, Installed: true, Version: "7.1", Enables: "a", UnavailableWithout: "b"}}})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/dependencies", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	var body []map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"name", "installed", "version", "enables", "unavailable_without"} {
		if _, ok := body[0][key]; !ok {
			t.Errorf("missing key %s in %v", key, body[0])
		}
	}
}
