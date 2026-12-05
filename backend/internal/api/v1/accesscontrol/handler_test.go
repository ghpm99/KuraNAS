package accesscontrol

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newHandlerRouter(t *testing.T) (*gin.Engine, ServiceInterface) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	service := NewService(newFakeRepository())
	handler := NewHandler(service, nil)

	router := gin.New()
	group := router.Group("/access-control")
	group.GET("/ips", handler.GetAllowedIPsHandler)
	group.POST("/ips", handler.CreateAllowedIPHandler)
	group.PUT("/ips/:id", handler.UpdateAllowedIPHandler)
	group.DELETE("/ips/:id", handler.DeleteAllowedIPHandler)
	group.GET("/client-ip", handler.GetClientIPHandler)
	return router, service
}

func doJSON(router *gin.Engine, method, url string, payload any) *httptest.ResponseRecorder {
	var body *bytes.Buffer
	if payload != nil {
		raw, _ := json.Marshal(payload)
		body = bytes.NewBuffer(raw)
	} else {
		body = bytes.NewBuffer(nil)
	}
	req := httptest.NewRequest(method, url, body)
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "127.0.0.1:9999"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestAllowedIPsCRUDHandlers(t *testing.T) {
	router, _ := newHandlerRouter(t)

	// Create
	rec := doJSON(router, http.MethodPost, "/access-control/ips", CreateAllowedIPDto{CIDR: "192.168.1.10", Label: "notebook"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var created AllowedIPDto
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	if created.CIDR != "192.168.1.10/32" || !created.Enabled {
		t.Fatalf("unexpected created entry: %+v", created)
	}

	// Invalid CIDR → 400
	if rec := doJSON(router, http.MethodPost, "/access-control/ips", CreateAllowedIPDto{CIDR: "bogus"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid cidr: expected 400, got %d", rec.Code)
	}
	if rec := doJSON(router, http.MethodPost, "/access-control/ips", CreateAllowedIPDto{CIDR: "192.168.1.10/32"}); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate: expected 409, got %d", rec.Code)
	}
	// Missing body → 400
	if rec := doJSON(router, http.MethodPost, "/access-control/ips", nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty body: expected 400, got %d", rec.Code)
	}

	// List
	rec = doJSON(router, http.MethodGet, "/access-control/ips", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", rec.Code)
	}
	var listed []AllowedIPDto
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil || len(listed) != 1 {
		t.Fatalf("expected 1 listed entry, got %v (%v)", listed, err)
	}

	// Update
	disabled := false
	rec = doJSON(router, http.MethodPut, fmt.Sprintf("/access-control/ips/%d", created.ID), UpdateAllowedIPDto{Enabled: &disabled})
	if rec.Code != http.StatusOK {
		t.Fatalf("update: expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var updated AllowedIPDto
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil || updated.Enabled {
		t.Fatalf("expected disabled entry, got %+v (%v)", updated, err)
	}

	// Update errors: bad id, not found
	if rec := doJSON(router, http.MethodPut, "/access-control/ips/abc", UpdateAllowedIPDto{}); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad id: expected 400, got %d", rec.Code)
	}
	if rec := doJSON(router, http.MethodPut, "/access-control/ips/999", UpdateAllowedIPDto{}); rec.Code != http.StatusNotFound {
		t.Fatalf("missing id: expected 404, got %d", rec.Code)
	}

	// Delete
	if rec := doJSON(router, http.MethodDelete, fmt.Sprintf("/access-control/ips/%d", created.ID), nil); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: expected 204, got %d", rec.Code)
	}
	if rec := doJSON(router, http.MethodDelete, fmt.Sprintf("/access-control/ips/%d", created.ID), nil); rec.Code != http.StatusNotFound {
		t.Fatalf("delete again: expected 404, got %d", rec.Code)
	}
	if rec := doJSON(router, http.MethodDelete, "/access-control/ips/abc", nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("delete bad id: expected 400, got %d", rec.Code)
	}
}

// TestCreateAllowedIPHandlerDecodesPayload pins the request seam: it proves the
// handler decodes the exact JSON the frontend sends (service/accessControl.ts →
// POST /access-control/ips) into CreateAllowedIPDto — including the optional
// label — round-tripping through the real service. A json tag drift fails here
// instead of breaking the frontend integration silently.
func TestCreateAllowedIPHandlerDecodesPayload(t *testing.T) {
	router, _ := newHandlerRouter(t)

	rec := doJSON(router, http.MethodPost, "/access-control/ips", map[string]any{
		"cidr":  "10.0.0.5",
		"label": "notebook-sala",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}

	var created AllowedIPDto
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	if created.CIDR != "10.0.0.5/32" {
		t.Fatalf("cidr did not decode/normalize, got %q", created.CIDR)
	}
	if created.Label != "notebook-sala" {
		t.Fatalf("label did not decode, got %q", created.Label)
	}
}

func TestGetClientIPHandlerEchoesConnectionIP(t *testing.T) {
	router, _ := newHandlerRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/access-control/client-ip", nil)
	req.RemoteAddr = "[::ffff:192.168.1.77]:1234"
	// Forged proxy header must not change the reported IP.
	req.Header.Set("X-Forwarded-For", "1.2.3.4")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body ClientAccessDto
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.IP != "192.168.1.77" {
		t.Fatalf("expected unmapped connection IP, got %q", body.IP)
	}
	if body.Allowed || body.MatchedEntry != nil {
		t.Fatalf("unlisted device must not be allowed, got %+v", body)
	}
}

func getClientAccess(t *testing.T, router *gin.Engine, remoteAddr string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/access-control/client-ip", nil)
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return rec, body
}

func TestGetClientIPHandlerReportsLoopbackWithoutEntry(t *testing.T) {
	router, _ := newHandlerRouter(t)

	rec, body := getClientAccess(t, router, "127.0.0.1:9999")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if body["allowed"] != true || body["is_loopback"] != true {
		t.Fatalf("loopback must be allowed, got %v", body)
	}
	if entry, hasKey := body["matched_entry"]; !hasKey || entry != nil {
		t.Fatalf("matched_entry must be present and null, got %v", body)
	}
}

func TestGetClientIPHandlerMatchesIPv4MappedAddressAgainstV4Entry(t *testing.T) {
	router, service := newHandlerRouter(t)
	created, err := service.CreateAllowedIP(CreateAllowedIPDto{CIDR: "192.168.1.0/24", Label: "lan"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	rec, body := getClientAccess(t, router, "[::ffff:192.168.1.50]:1234")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if body["ip"] != "192.168.1.50" || body["allowed"] != true || body["is_loopback"] != false {
		t.Fatalf("unexpected body %v", body)
	}
	entry, isObject := body["matched_entry"].(map[string]any)
	if !isObject || int(entry["id"].(float64)) != created.ID || entry["cidr"] != "192.168.1.0/24" || entry["label"] != "lan" || entry["enabled"] != true {
		t.Fatalf("unexpected matched_entry %v", body["matched_entry"])
	}
}

func TestGetClientIPHandlerReportsNoMatch(t *testing.T) {
	router, service := newHandlerRouter(t)
	if _, err := service.CreateAllowedIP(CreateAllowedIPDto{CIDR: "10.0.0.0/24"}); err != nil {
		t.Fatalf("create: %v", err)
	}

	_, body := getClientAccess(t, router, "192.168.1.50:1234")

	if body["allowed"] != false || body["matched_entry"] != nil {
		t.Fatalf("expected not allowed without entry, got %v", body)
	}
}

func TestGetClientIPHandlerReportsUnparseableAddressAsBlocked(t *testing.T) {
	router, _ := newHandlerRouter(t)

	rec, body := getClientAccess(t, router, "not-an-ip")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if body["allowed"] != false || body["is_loopback"] != false || body["matched_entry"] != nil {
		t.Fatalf("unexpected body %v", body)
	}
}

func TestGetClientIPHandlerRepositoryErrorReturns500(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repository := &getByIDFailsRepository{fakeRepository: newFakeRepository()}
	service := NewService(repository)
	if _, err := service.CreateAllowedIP(CreateAllowedIPDto{CIDR: "192.168.1.0/24"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	router := gin.New()
	router.GET("/access-control/client-ip", NewHandler(service, nil).GetClientIPHandler)

	rec, body := getClientAccess(t, router, "192.168.1.50:1234")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	if body["error"] == nil || body["error"] == "" {
		t.Fatalf("expected an error message, got %v", body)
	}
}
