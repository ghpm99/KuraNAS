package updater

import (
	"nas-go/api/pkg/applog"
	"time"
)

const (
	DefaultCheckInterval     = 12 * time.Hour
	DefaultCheckInitialDelay = 3 * time.Minute
)

type UpdateChecker struct {
	service      UpdateCheckService
	interval     time.Duration
	initialDelay time.Duration
	stop         chan struct{}
	done         chan struct{}
}

type UpdateCheckService interface {
	CheckForUpdate() (UpdateStatusDto, error)
}

func NewUpdateChecker(service UpdateCheckService, interval time.Duration, initialDelay time.Duration) *UpdateChecker {
	if interval <= 0 {
		interval = DefaultCheckInterval
	}
	if initialDelay < 0 {
		initialDelay = DefaultCheckInitialDelay
	}
	return &UpdateChecker{
		service:      service,
		interval:     interval,
		initialDelay: initialDelay,
		stop:         make(chan struct{}),
		done:         make(chan struct{}),
	}
}

func (c *UpdateChecker) Start() {
	applog.Go("update-checker", c.run)
}

func (c *UpdateChecker) Stop() {
	close(c.stop)
	<-c.done
}

func (c *UpdateChecker) run() {
	defer close(c.done)

	firstRun := time.NewTimer(c.initialDelay)
	defer firstRun.Stop()

	select {
	case <-firstRun.C:
		c.check()
	case <-c.stop:
		return
	}

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.check()
		case <-c.stop:
			return
		}
	}
}

func (c *UpdateChecker) check() {
	if _, err := c.service.CheckForUpdate(); err != nil {
		applog.Warn("updater: periodic update check failed", "error", err.Error())
	}
}
