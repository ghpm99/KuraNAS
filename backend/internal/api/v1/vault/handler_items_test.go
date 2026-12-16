package vault

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
)

func openedFixture(t *testing.T) (*vaultFixture, string) {
	t.Helper()
	fixture := newVaultFixture(t)
	secret, _ := fixture.configure(t)
	return fixture, openSession(t, fixture, secret)
}

func TestItemRoutesAnswer401LockedWithoutSession(t *testing.T) {
	fixture := newVaultFixture(t)
	fixture.configure(t)

	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/items"},
		{http.MethodGet, "/items/1"},
		{http.MethodGet, "/items/1/password"},
		{http.MethodPost, "/items"},
		{http.MethodPut, "/items/1"},
		{http.MethodDelete, "/items/1"},
	} {
		recorder := fixture.do(route.method, route.path, `{"title":"x"}`, "")
		if recorder.Code != http.StatusUnauthorized || decodeBody(t, recorder)["reason"] != "locked" {
			t.Fatalf("%s %s: expected 401 locked, got %d %s", route.method, route.path, recorder.Code, recorder.Body.String())
		}
	}
}

func TestItemEndpointsContractAcrossTheWholeLifecycle(t *testing.T) {
	fixture, token := openedFixture(t)

	created := fixture.do(http.MethodPost, "/items", `{"title":"GitHub","username":"dono","password":"hunter2-x","url":"https://github.com","notes":"2fa"}`, token)
	createdBody := decodeBody(t, created)
	itemPath := "/items/" + strconv.Itoa(int(createdBody["id"].(float64)))

	detail := fixture.do(http.MethodGet, itemPath, "", token)
	revealed := fixture.do(http.MethodGet, itemPath+"/password", "", token)
	listing := fixture.do(http.MethodGet, "/items?q=git&page=1&page_size=10", "", token)
	updated := fixture.do(http.MethodPut, itemPath, `{"title":"GitHub pessoal","username":"dono2","url":"https://github.com","notes":""}`, token)
	revealedAfterUpdate := fixture.do(http.MethodGet, itemPath+"/password", "", token)
	deleted := fixture.do(http.MethodDelete, itemPath, "", token)
	afterDelete := fixture.do(http.MethodGet, itemPath, "", token)

	if created.Code != http.StatusCreated || createdBody["title"] != "GitHub" || createdBody["username"] != "dono" || createdBody["url"] != "https://github.com" || createdBody["notes"] != "2fa" {
		t.Fatalf("unexpected create response %d %v", created.Code, createdBody)
	}
	for name, recorder := range map[string]string{"create": created.Body.String(), "detail": detail.Body.String(), "listing": listing.Body.String(), "update": updated.Body.String()} {
		if strings.Contains(recorder, "hunter2-x") || strings.Contains(recorder, `"password"`) {
			t.Fatalf("%s response leaks the password: %s", name, recorder)
		}
	}
	if decodeBody(t, revealed)["password"] != "hunter2-x" {
		t.Fatalf("unexpected reveal %s", revealed.Body.String())
	}
	listingBody := decodeBody(t, listing)
	pagination := listingBody["pagination"].(map[string]any)
	if len(listingBody["items"].([]any)) != 1 || pagination["page"] != float64(1) || pagination["page_size"] != float64(10) || pagination["has_next"] != false || pagination["has_prev"] != false {
		t.Fatalf("unexpected listing %s", listing.Body.String())
	}
	if updated.Code != http.StatusOK || decodeBody(t, updated)["title"] != "GitHub pessoal" {
		t.Fatalf("unexpected update %d %s", updated.Code, updated.Body.String())
	}
	if decodeBody(t, revealedAfterUpdate)["password"] != "hunter2-x" {
		t.Fatal("update without password must keep the current one")
	}
	if deleted.Code != http.StatusNoContent || afterDelete.Code != http.StatusNotFound {
		t.Fatalf("unexpected delete %d / get-after-delete %d", deleted.Code, afterDelete.Code)
	}
}

func TestItemEndpointsRejectBadInput(t *testing.T) {
	fixture, token := openedFixture(t)

	for _, scenario := range []struct {
		name, method, path, body string
		expected                 int
	}{
		{"missing title", http.MethodPost, "/items", `{"title":""}`, http.StatusBadRequest},
		{"malformed body", http.MethodPost, "/items", `nope`, http.StatusBadRequest},
		{"non numeric id", http.MethodGet, "/items/abc", "", http.StatusBadRequest},
		{"unknown id", http.MethodGet, "/items/999", "", http.StatusNotFound},
		{"unknown id update", http.MethodPut, "/items/999", `{"title":"x"}`, http.StatusNotFound},
		{"unknown id delete", http.MethodDelete, "/items/999", "", http.StatusNotFound},
		{"bad pagination", http.MethodGet, "/items?page=abc", "", http.StatusBadRequest},
	} {
		if recorder := fixture.do(scenario.method, scenario.path, scenario.body, token); recorder.Code != scenario.expected {
			t.Fatalf("%s: expected %d, got %d (%s)", scenario.name, scenario.expected, recorder.Code, recorder.Body.String())
		}
	}
}
