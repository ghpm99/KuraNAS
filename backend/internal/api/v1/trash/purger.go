package trash

import (
	"log"
	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"time"
)

const purgeFailureGroupKey = "trash-purge-failed"

type Notifier interface {
	GroupOrCreate(dto notifications.CreateNotificationDto) (notifications.NotificationDto, error)
}

// Purger enforces the retention policy in the background: once at startup and
// then on every tick, items older than the configured retention are removed
// for good. It is the "agendador" of the trash — no orchestrator job needed,
// purging is cheap and idempotent.
type Purger struct {
	service  ServiceInterface
	notifier Notifier
	interval time.Duration
	stop     chan struct{}
	done     chan struct{}
}

// DefaultPurgeInterval keeps the worst-case overshoot of the retention window
// to half a day.
const DefaultPurgeInterval = 12 * time.Hour

func NewPurger(service ServiceInterface, interval time.Duration) *Purger {
	if interval <= 0 {
		interval = DefaultPurgeInterval
	}
	return &Purger{
		service:  service,
		interval: interval,
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
}

func (p *Purger) SetNotifier(notifier Notifier) {
	p.notifier = notifier
}

func (p *Purger) notifyPurgeFailure() {
	if p.notifier == nil {
		return
	}
	_, err := p.notifier.GroupOrCreate(notifications.CreateNotificationDto{
		Type:     string(notifications.NotificationTypeError),
		Title:    i18n.GetMessage("TRASH_PURGE_FAILED_NOTIF_TITLE"),
		Message:  i18n.GetMessage("TRASH_PURGE_FAILED_NOTIF_MESSAGE"),
		GroupKey: purgeFailureGroupKey,
		Target:   notifications.ScreenTargetOrNil(notifications.NotificationScreenTrash),
	})
	if err != nil {
		applog.Warn("trash: could not raise purge failure notification", "error", err.Error())
	}
}

func (p *Purger) Start() {
	go p.run()
}

func (p *Purger) Stop() {
	close(p.stop)
	<-p.done
}

func (p *Purger) run() {
	defer close(p.done)

	p.purge()

	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.purge()
		case <-p.stop:
			return
		}
	}
}

func (p *Purger) purge() {
	outcome, err := p.service.PurgeExpired()
	if err != nil {
		log.Printf("trash: scheduled purge failed: %v", err)
		p.notifyPurgeFailure()
		return
	}
	if outcome.Purged > 0 || outcome.Failed > 0 {
		log.Printf("trash: scheduled purge removed %d expired item(s), %d failed", outcome.Purged, outcome.Failed)
	}
}
