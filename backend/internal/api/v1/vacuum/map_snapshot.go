package vacuum

import (
	"time"

	"nas-go/api/pkg/tuyacloud"
)

const mapLifetime = 30 * time.Second

type mapSnapshot struct {
	layout       tuyacloud.MapLayout
	readAt       time.Time
	checkedAt    time.Time
	cloudFailure error
}

func (snapshot mapSnapshot) isFreshAt(instant time.Time) bool {
	return !snapshot.checkedAt.IsZero() && instant.Sub(snapshot.checkedAt) < mapLifetime
}
