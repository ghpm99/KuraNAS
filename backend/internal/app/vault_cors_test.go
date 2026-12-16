package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCorsLetsABrowserSendAndReadTheVaultSessionHeaders(t *testing.T) {
	router := SetUpRouter()
	registerCorsRoutes(router, buildRouteContext())
	router.GET("/ping", func(c *gin.Context) {
		c.Header("X-KuraNAS-Vault-Session-Expires-At", "2026-12-16T12:05:00Z")
		c.Status(http.StatusNoContent)
	})

	preflight := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	preflight.Header.Set("Origin", "http://localhost:5173")
	preflight.Header.Set("Access-Control-Request-Method", http.MethodGet)
	preflight.Header.Set("Access-Control-Request-Headers", "x-kuranas-vault-session")
	preflightRecorder := httptest.NewRecorder()
	router.ServeHTTP(preflightRecorder, preflight)

	allowedHeaders := strings.ToLower(preflightRecorder.Header().Get("Access-Control-Allow-Headers"))
	if !strings.Contains(allowedHeaders, "x-kuranas-vault-session") {
		t.Fatalf("expected the vault session header to be allowed, got %q", allowedHeaders)
	}

	actual := httptest.NewRequest(http.MethodGet, "/ping", nil)
	actual.Header.Set("Origin", "http://localhost:5173")
	actualRecorder := httptest.NewRecorder()
	router.ServeHTTP(actualRecorder, actual)

	exposedHeaders := strings.ToLower(actualRecorder.Header().Get("Access-Control-Expose-Headers"))
	if !strings.Contains(exposedHeaders, "x-kuranas-vault-session-expires-at") {
		t.Fatalf("expected the expiry header to be exposed, got %q", exposedHeaders)
	}
}
