package autoshutdown

import (
	"time"

	"nas-go/api/pkg/applog"
)

// ActivitySource tells the scheduler whether something the owner would not
// want interrupted is running. ActiveReasonKey returns the i18n key that
// explains the postponement when isActive is true.
type ActivitySource interface {
	ActiveReasonKey(now time.Time) (reasonKey string, isActive bool, err error)
}

func firstActiveReasonKey(sources []ActivitySource, now time.Time) (string, bool) {
	for _, source := range sources {
		reasonKey, isActive, err := source.ActiveReasonKey(now)
		if err != nil {
			applog.ErrorWithStack("autoshutdown: failed to read activity source", err)
			continue
		}
		if isActive {
			return reasonKey, true
		}
	}
	return "", false
}
