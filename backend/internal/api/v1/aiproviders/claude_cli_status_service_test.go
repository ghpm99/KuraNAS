package aiproviders

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"nas-go/api/pkg/i18n"
)

type lastTestStub struct {
	lastTest    ClaudeCLILastTest
	hasLastTest bool
}

func (stub lastTestStub) LastTest() (ClaudeCLILastTest, bool) { return stub.lastTest, stub.hasLastTest }

func statusRepository(isEnabled bool) *fakeRepository {
	repository := newFakeRepository()
	repository.providers[ProviderClaudeCLI] = ProviderModel{Name: ProviderClaudeCLI, Enabled: isEnabled}
	return repository
}

func TestClaudeCLIStatusDisabled(t *testing.T) {
	service := NewClaudeCLIStatusService(statusRepository(false), func() (time.Time, bool) { return time.Now().Add(time.Hour), true }, lastTestStub{})

	status, err := service.Status()

	if err != nil {
		t.Fatal(err)
	}
	if status.Enabled || status.Available || status.UnavailableUntil != nil || status.LastTest != nil {
		t.Fatalf("unexpected status %+v", status)
	}
}

func TestClaudeCLIStatusEnabledWithoutBlock(t *testing.T) {
	testedAt := time.Now()
	lastTests := lastTestStub{lastTest: ClaudeCLILastTest{OK: true, TestedAt: testedAt}, hasLastTest: true}
	service := NewClaudeCLIStatusService(statusRepository(true), func() (time.Time, bool) { return time.Time{}, false }, lastTests)

	status, err := service.Status()

	if err != nil {
		t.Fatal(err)
	}
	if !status.Enabled || !status.Available || status.UnavailableUntil != nil || status.LastTest == nil || !status.LastTest.OK {
		t.Fatalf("unexpected status %+v", status)
	}
}

func TestClaudeCLIStatusReflectsCurrentQuotaBlock(t *testing.T) {
	until := time.Now().Add(time.Hour)
	isBlocked := true
	service := NewClaudeCLIStatusService(statusRepository(true), func() (time.Time, bool) { return until, isBlocked }, lastTestStub{})

	blocked, _ := service.Status()
	isBlocked = false
	released, _ := service.Status()

	if blocked.Available || blocked.UnavailableUntil == nil || !blocked.UnavailableUntil.Equal(until) {
		t.Fatalf("unexpected blocked status %+v", blocked)
	}
	if !released.Available || released.UnavailableUntil != nil {
		t.Fatalf("unexpected released status %+v", released)
	}
}

func TestClaudeCLIStatusWithoutQuotaReader(t *testing.T) {
	service := NewClaudeCLIStatusService(statusRepository(true), nil, lastTestStub{})

	status, err := service.Status()

	if err != nil || !status.Available {
		t.Fatalf("unexpected %+v %v", status, err)
	}
}

func TestClaudeCLIStatusConfigurationError(t *testing.T) {
	service := NewClaudeCLIStatusService(failingRepository{newFakeRepository()}, nil, lastTestStub{})

	if _, err := service.Status(); err == nil {
		t.Fatal("expected error")
	}
}

type statusStub struct {
	status ClaudeCLIStatus
	err    error
}

func (stub statusStub) Status() (ClaudeCLIStatus, error) { return stub.status, stub.err }

func TestGetClaudeCLIStatusHandler(t *testing.T) {
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(&serviceMock{})
	handler.SetClaudeCLI(nil, statusStub{status: ClaudeCLIStatus{Enabled: true, Available: true}})
	ctx, rec := newTestContext(http.MethodGet, "/x", nil)

	handler.GetClaudeCLIStatusHandler(ctx)

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || body["enabled"] != true || body["available"] != true {
		t.Fatalf("unexpected %d %v", rec.Code, body)
	}
}

func TestGetClaudeCLIStatusHandlerError(t *testing.T) {
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(&serviceMock{})
	handler.SetClaudeCLI(nil, statusStub{err: http.ErrAbortHandler})
	ctx, rec := newTestContext(http.MethodGet, "/x", nil)

	handler.GetClaudeCLIStatusHandler(ctx)

	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), i18n.GetMessage("ERROR_AI_CLAUDE_CLI_STATUS_LOAD")) {
		t.Fatalf("unexpected %d %s", rec.Code, rec.Body.String())
	}
}
