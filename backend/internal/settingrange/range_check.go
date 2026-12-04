package settingrange

import (
	"errors"
	"fmt"
	"net/http"

	"nas-go/api/pkg/i18n"
)

// ErrOutOfRange matches any *RangeError through errors.Is.
var ErrOutOfRange = errors.New("setting value out of range")

// RangeError reports that the setting named Field (its JSON name) is outside
// the inclusive range Minimum..Maximum.
type RangeError struct {
	Field   string
	Minimum int64
	Maximum int64
}

func (rangeError *RangeError) Error() string {
	return fmt.Sprintf("%s must be between %d and %d", rangeError.Field, rangeError.Minimum, rangeError.Maximum)
}

func (rangeError *RangeError) Is(target error) bool {
	return target == ErrOutOfRange
}

// Bounds is one setting's JSON name with its inclusive limits and the value
// received for it.
type Bounds struct {
	Field   string
	Value   int64
	Minimum int64
	Maximum int64
}

// FirstViolation returns a *RangeError for the first bounds whose value is
// outside its limits, or nil when every value fits.
func FirstViolation(checks ...Bounds) error {
	for _, check := range checks {
		if check.Value < check.Minimum || check.Value > check.Maximum {
			return &RangeError{Field: check.Field, Minimum: check.Minimum, Maximum: check.Maximum}
		}
	}
	return nil
}

// ResponseFor maps a *RangeError to a 400 body carrying the translated message
// and the offending field. isRangeError is false for any other error.
func ResponseFor(err error) (status int, body map[string]any, isRangeError bool) {
	var rangeError *RangeError
	if !errors.As(err, &rangeError) {
		return 0, nil, false
	}
	message := i18n.Translate("SETTING_OUT_OF_RANGE", rangeError.Minimum, rangeError.Maximum)
	return http.StatusBadRequest, map[string]any{"error": message, "field": rangeError.Field}, true
}
