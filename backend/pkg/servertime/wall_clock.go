package servertime

import "time"

// AsServerWallClock reinterprets the wall-clock fields of a value read from a
// zone-less TIMESTAMP column in time.Local, keeping the stored hour and date.
func AsServerWallClock(storedTime time.Time) time.Time {
	return time.Date(
		storedTime.Year(), storedTime.Month(), storedTime.Day(),
		storedTime.Hour(), storedTime.Minute(), storedTime.Second(), storedTime.Nanosecond(),
		time.Local,
	)
}
