package servertime

import (
	"testing"
	"time"
)

func TestAsServerWallClockKeepsWallClockInLocalZone(t *testing.T) {
	originalLocation := time.Local
	time.Local = time.FixedZone("server", -3*60*60)
	defer func() { time.Local = originalLocation }()

	storedTime := time.Date(2026, 12, 3, 22, 55, 10, 0, time.UTC)

	formatted := AsServerWallClock(storedTime).Format(time.RFC3339)

	if formatted != "2026-12-03T22:55:10-03:00" {
		t.Fatalf("formatted = %s", formatted)
	}
}
