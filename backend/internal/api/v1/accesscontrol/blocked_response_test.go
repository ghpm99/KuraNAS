package accesscontrol

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

const browserAccept = "text/html,application/xhtml+xml,*/*;q=0.8"

func newBlockedRouter(t *testing.T) *gin.Engine {
	t.Helper()
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("load translations: %v", err)
	}
	router, _ := newWhitelistedRouter(t)
	router.NoRoute(func(c *gin.Context) { c.String(http.StatusOK, "spa") })
	return router
}

func blockedRequest(router *gin.Engine, path string, accept string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.RemoteAddr = "192.168.1.66:4321"
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestBlockedBrowserNavigationGetsHTMLPage(t *testing.T) {
	router := newBlockedRouter(t)

	for _, path := range []string{"/", "/some/spa/route"} {
		rec := blockedRequest(router, path, browserAccept)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s: expected 403, got %d", path, rec.Code)
		}
		if contentType := rec.Header().Get("Content-Type"); contentType != "text/html; charset=utf-8" {
			t.Fatalf("%s: unexpected content type %q", path, contentType)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: page must not be cached", path)
		}
		body := rec.Body.String()
		if !strings.Contains(body, i18n.GetMessage("ACCESS_BLOCKED_PAGE_TITLE")) || !strings.Contains(body, "192.168.1.66") {
			t.Fatalf("%s: page must carry translated title and IP, got %q", path, body)
		}
	}
}

func TestBlockedNonNavigationKeepsJSONBody(t *testing.T) {
	router := newBlockedRouter(t)

	cases := []struct{ path, accept string }{
		{"/", "application/json"},
		{"/", ""},
		{"/api/v1/files", browserAccept},
		{"/dav/x", browserAccept},
	}
	for _, tc := range cases {
		rec := blockedRequest(router, tc.path, tc.accept)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s (%q): expected 403, got %d", tc.path, tc.accept, rec.Code)
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s (%q): body must be JSON: %v", tc.path, tc.accept, err)
		}
		if body["error"] == "" || body["ip"] != "192.168.1.66" {
			t.Fatalf("%s (%q): unexpected JSON body %v", tc.path, tc.accept, body)
		}
	}
}

func TestRenderBlockedPageEscapesIP(t *testing.T) {
	page, err := renderBlockedPage("<script>alert(1)</script>")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if strings.Contains(string(page), "<script>") {
		t.Fatalf("IP must be HTML-escaped, got %q", page)
	}
}
