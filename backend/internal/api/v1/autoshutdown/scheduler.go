package autoshutdown

import (
	"time"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
)

// DefaultCheckInterval is the schedule-evaluation tick. One minute is enough
// because the configured time has minute granularity; the end of the warning
// period is handled by a dedicated timer so the countdown stays second-precise
// without querying the settings every second.
const DefaultCheckInterval = time.Minute

// Scheduler powers the machine off at the configured local time. At the
// configured minute it opens a warning period (shared through Countdown) and
// notifies; only when that period ends uncancelled does it issue the OS
// shutdown. A per-day guard keeps it from firing twice on the same day, which
// also makes a cancellation last until the next day.
type Scheduler struct {
	service              SchedulerInterface
	countdown            *Countdown
	shutdownFn           func() error
	notifyFn             func(graceSeconds int)
	nowFn                func() time.Time
	interval             time.Duration
	lastFired            string
	isLastFiredLoaded    bool
	activitySources      []ActivitySource
	notifyPostponedFn    func(reasonText string)
	postponedDay         string
	postponedOccurrence  string
	postponedNotifiedDay string
	graceSeconds         int
	warningStarted       chan struct{}
	stop                 chan struct{}
	done                 chan struct{}
}

// NewScheduler builds the scheduler. shutdownFn performs the immediate OS
// shutdown and is injectable so tests never power anything off; a nil
// shutdownFn falls back to the platform default. notifyFn may be nil.
func NewScheduler(service SchedulerInterface, countdown *Countdown, shutdownFn func() error, notifyFn func(graceSeconds int), interval time.Duration) *Scheduler {
	if shutdownFn == nil {
		shutdownFn = ExecuteShutdown
	}
	if interval <= 0 {
		interval = DefaultCheckInterval
	}
	return &Scheduler{
		service:        service,
		countdown:      countdown,
		shutdownFn:     shutdownFn,
		notifyFn:       notifyFn,
		nowFn:          time.Now,
		interval:       interval,
		warningStarted: make(chan struct{}, 1),
		stop:           make(chan struct{}),
		done:           make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	go s.run()
}

func (s *Scheduler) Stop() {
	close(s.stop)
	<-s.done
}

func (s *Scheduler) run() {
	defer close(s.done)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	var warningEnd <-chan time.Time
	for {
		select {
		case <-ticker.C:
			s.tick()
		case <-s.warningStarted:
			warningEnd = time.After(s.countdown.remaining(s.nowFn()))
		case <-warningEnd:
			warningEnd = nil
			s.shutdownIfWarningElapsed()
		case <-s.stop:
			return
		}
	}
}

// WithActivitySources makes the scheduler postpone the shutdown while any of
// the sources reports activity.
func (s *Scheduler) WithActivitySources(sources ...ActivitySource) *Scheduler {
	s.activitySources = sources
	return s
}

// WithPostponedNotifier sets the callback invoked once per day, with the
// translated reason, when the shutdown is first postponed.
func (s *Scheduler) WithPostponedNotifier(notifyPostponedFn func(reasonText string)) *Scheduler {
	s.notifyPostponedFn = notifyPostponedFn
	return s
}

func (s *Scheduler) tick() {
	s.shutdownIfWarningElapsed()

	now := s.nowFn()
	today := now.Format("2006-01-02")
	s.dropPostponementFromPreviousDay(today)

	if s.postponedDay == today {
		s.reevaluatePostponement(now, today)
		return
	}

	if !s.loadLastFiredDay() {
		return
	}

	due, err := s.service.DueNow(now)
	if err != nil {
		applog.ErrorWithStack("autoshutdown: failed to evaluate schedule", err)
		return
	}
	if !due.IsDue || s.lastFired == due.Day {
		return
	}
	s.graceSeconds = due.GraceSeconds
	s.openWarningUnlessBusy(now, today, due.Day)
}

func (s *Scheduler) loadLastFiredDay() bool {
	if s.isLastFiredLoaded {
		return true
	}
	lastFiredDay, err := s.service.LastFiredDay()
	if err != nil {
		applog.ErrorWithStack("autoshutdown: failed to load last fired day", err)
		return false
	}
	s.lastFired = lastFiredDay
	s.isLastFiredLoaded = true
	return true
}

func (s *Scheduler) dropPostponementFromPreviousDay(today string) {
	if s.postponedDay == "" || s.postponedDay == today {
		return
	}
	s.postponedDay = ""
	s.countdown.clearPostponement()
}

func (s *Scheduler) reevaluatePostponement(now time.Time, today string) {
	isEnabled, err := s.service.IsEnabled()
	if err != nil {
		applog.ErrorWithStack("autoshutdown: failed to read enabled flag", err)
		return
	}
	if !isEnabled {
		s.postponedDay = ""
		s.countdown.clearPostponement()
		return
	}
	s.openWarningUnlessBusy(now, today, s.postponedOccurrence)
}

func (s *Scheduler) openWarningUnlessBusy(now time.Time, today string, occurrenceDay string) {
	if reasonKey, isBusy := firstActiveReasonKey(s.activitySources, now); isBusy {
		s.postpone(reasonKey, today, occurrenceDay)
		return
	}

	s.postponedDay = ""
	s.countdown.clearPostponement()
	s.lastFired = occurrenceDay
	s.recordFiredDay(occurrenceDay)
	s.countdown.begin(now.Add(time.Duration(s.graceSeconds) * time.Second))
	s.signalWarningStarted()
	applog.Info("autoshutdown: warning period started", "grace_seconds", s.graceSeconds)

	if s.notifyFn != nil {
		s.notifyFn(s.graceSeconds)
	}
	s.shutdownIfWarningElapsed()
}

func (s *Scheduler) recordFiredDay(occurrenceDay string) {
	if err := s.service.RecordFiredDay(occurrenceDay); err != nil {
		applog.ErrorWithStack("autoshutdown: failed to persist last fired day", err)
	}
}

func (s *Scheduler) postpone(reasonKey string, today string, occurrenceDay string) {
	reasonText := i18n.GetMessage(reasonKey)
	s.postponedDay = today
	s.postponedOccurrence = occurrenceDay
	s.countdown.postpone(reasonText)
	applog.Info("autoshutdown: shutdown postponed by running activity", "reason_key", reasonKey)

	if s.postponedNotifiedDay == today || s.notifyPostponedFn == nil {
		return
	}
	s.postponedNotifiedDay = today
	s.notifyPostponedFn(reasonText)
}

func (s *Scheduler) signalWarningStarted() {
	select {
	case s.warningStarted <- struct{}{}:
	default:
	}
}

func (s *Scheduler) shutdownIfWarningElapsed() {
	if !s.countdown.finishIfElapsed(s.nowFn()) {
		return
	}
	now := s.nowFn()
	if reasonKey, isBusy := firstActiveReasonKey(s.activitySources, now); isBusy {
		s.postpone(reasonKey, now.Format("2006-01-02"), s.lastFired)
		return
	}
	applog.Info("autoshutdown: warning period ended, shutting down")
	if err := s.shutdownFn(); err != nil {
		applog.ErrorWithStack("autoshutdown: failed to trigger shutdown", err)
	}
}
