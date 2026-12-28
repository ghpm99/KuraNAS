package capturedate

import (
	"testing"
	"time"
)

func TestParseExif(t *testing.T) {
	testCases := []struct {
		name         string
		rawTimestamp string
		isValid      bool
		expected     time.Time
	}{
		{"regular", "2021:07:15 18:30:05", true, time.Date(2021, 7, 15, 18, 30, 5, 0, time.UTC)},
		{"trailing nul and spaces", " 2021:07:15 18:30:05\x00 ", true, time.Date(2021, 7, 15, 18, 30, 5, 0, time.UTC)},
		{"blank", "", false, time.Time{}},
		{"zero date", "0000:00:00 00:00:00", false, time.Time{}},
		{"month out of range", "2021:13:15 18:30:05", false, time.Time{}},
		{"day out of range", "2021:02:31 18:30:05", false, time.Time{}},
		{"dash separated", "2021-07-15 18:30:05", false, time.Time{}},
		{"before 1900", "1800:01:01 00:00:00", false, time.Time{}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			parsedTimestamp, isValid := ParseExif(testCase.rawTimestamp)
			if isValid != testCase.isValid {
				t.Fatalf("isValid = %v, want %v", isValid, testCase.isValid)
			}
			if isValid && !parsedTimestamp.Equal(testCase.expected) {
				t.Fatalf("parsed = %v, want %v", parsedTimestamp, testCase.expected)
			}
		})
	}
}
