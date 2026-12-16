package vault

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type vaultFixture struct {
	router     *gin.Engine
	service    *Service
	repository *memoryRepository
	clock      *fakeClock
}

func newVaultFixture(t *testing.T) *vaultFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	service, repository, clock := newTestService(t)
	router := gin.New()
	NewHandler(service).RegisterRoutes(router.Group("/api/v1/vault"))
	return &vaultFixture{router: router, service: service, repository: repository, clock: clock}
}

func (f *vaultFixture) do(method string, path string, body string, sessionToken string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/api/v1/vault"+path, strings.NewReader(body))
	request.RemoteAddr = "192.168.0.50:51234"
	request.Header.Set("Content-Type", "application/json")
	if sessionToken != "" {
		request.Header.Set(SessionHeader, sessionToken)
	}
	recorder := httptest.NewRecorder()
	f.router.ServeHTTP(recorder, request)
	return recorder
}

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %q: %v", recorder.Body.String(), err)
	}
	return body
}

func (f *vaultFixture) configure(t *testing.T) (secret string, confirmation map[string]any) {
	t.Helper()
	setup := f.do(http.MethodPost, "/setup", "", "")
	secret = decodeBody(t, setup)["secret"].(string)
	body, _ := json.Marshal(map[string]string{"code": authenticatorCode(t, secret, f.clock.Now())})
	confirmed := f.do(http.MethodPost, "/setup/confirm", string(body), "")
	if confirmed.Code != http.StatusCreated {
		t.Fatalf("confirm failed: %d %s", confirmed.Code, confirmed.Body.String())
	}
	return secret, decodeBody(t, confirmed)
}
