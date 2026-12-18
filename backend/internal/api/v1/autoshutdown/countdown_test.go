package autoshutdown

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestCountdownPostponedStatusJSONShape(t *testing.T) {
	countdown := NewCountdown()
	countdown.postpone("backup running")

	encoded, err := json.Marshal(countdown.Status())
	if err != nil {
		t.Fatal(err)
	}

	expected := `{"state":"postponed","shutdown_at":null,"seconds_remaining":null,"postponed_reason":"backup running"}`
	if string(encoded) != expected {
		t.Fatalf("expected %s, got %s", expected, encoded)
	}
}

func TestCountdownCancelTodayWhenPostponedReturnsNotInWarningPeriod(t *testing.T) {
	countdown := NewCountdown()
	countdown.postpone("backup running")

	if _, err := countdown.CancelToday(); !errors.Is(err, ErrNotInWarningPeriod) {
		t.Fatalf("expected ErrNotInWarningPeriod, got %v", err)
	}
	if countdown.Status().State != statePostponed {
		t.Fatalf("expected postponement to remain, got %+v", countdown.Status())
	}
}

func TestCountdownClearPostponementReturnsToIdleAndKeepsWarning(t *testing.T) {
	countdown := NewCountdown()
	countdown.postpone("backup running")
	countdown.clearPostponement()
	if countdown.Status().State != stateIdle || countdown.Status().PostponedReason != "" {
		t.Fatalf("expected idle, got %+v", countdown.Status())
	}

	countdown.begin(countdown.nowFn().Add(60e9), Occurrence{})
	countdown.clearPostponement()
	if countdown.Status().State != stateWarning {
		t.Fatalf("expected warning untouched, got %+v", countdown.Status())
	}
}
