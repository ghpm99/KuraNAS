package settingrange

import (
	"errors"
	"net/http"
	"testing"
)

func TestFirstViolationReportsTheFirstFieldOutOfItsBounds(t *testing.T) {
	err := FirstViolation(
		Bounds{Field: "retention_days", Value: 30, Minimum: 1, Maximum: 3650},
		Bounds{Field: "interval_hours", Value: 0, Minimum: 1, Maximum: 720},
		Bounds{Field: "min_age_days", Value: -5, Minimum: 1, Maximum: 3650},
	)

	var rangeError *RangeError
	if !errors.As(err, &rangeError) || rangeError.Field != "interval_hours" || rangeError.Minimum != 1 || rangeError.Maximum != 720 {
		t.Fatalf("expected interval_hours violation, got %v", err)
	}
	if !errors.Is(err, ErrOutOfRange) {
		t.Fatalf("RangeError must match ErrOutOfRange")
	}
}

func TestFirstViolationAcceptsBoundaryValues(t *testing.T) {
	if err := FirstViolation(Bounds{Field: "a", Value: 1, Minimum: 1, Maximum: 2}, Bounds{Field: "b", Value: 2, Minimum: 1, Maximum: 2}); err != nil {
		t.Fatalf("boundary values must pass, got %v", err)
	}
}

func TestResponseForMapsOnlyRangeErrors(t *testing.T) {
	status, body, isRangeError := ResponseFor(&RangeError{Field: "interval_hours", Minimum: 1, Maximum: 720})
	if !isRangeError || status != http.StatusBadRequest || body["field"] != "interval_hours" || body["error"] == "" {
		t.Fatalf("status=%d body=%v", status, body)
	}
	if _, _, isRangeError := ResponseFor(errors.New("other")); isRangeError {
		t.Fatalf("plain errors must not map")
	}
}
