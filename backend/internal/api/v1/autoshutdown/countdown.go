package autoshutdown

import (
	"errors"
	"math"
	"sync"
	"time"
)

const (
	stateIdle      = "idle"
	stateWarning   = "warning"
	statePostponed = "postponed"
)

// ErrNotInWarningPeriod is returned when a cancel is requested while no
// shutdown warning is counting down.
var ErrNotInWarningPeriod = errors.New("autoshutdown: no shutdown warning in progress")

// Countdown is the shared, goroutine-safe state of the shutdown warning: the
// scheduler starts and finishes it, the HTTP handlers read and cancel it.
type Countdown struct {
	mutex            sync.Mutex
	nowFn            func() time.Time
	state            string
	shutdownAt       time.Time
	occurrence       Occurrence
	postponedMessage string
	onCancel         func(occurrence Occurrence)
}

func NewCountdown() *Countdown {
	return &Countdown{nowFn: time.Now, state: stateIdle}
}

// SetCancelListener registers the callback invoked, after a successful
// cancellation, with the occurrence whose warning was cancelled.
func (c *Countdown) SetCancelListener(onCancel func(occurrence Occurrence)) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.onCancel = onCancel
}

func (c *Countdown) begin(shutdownAt time.Time, occurrence Occurrence) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.state = stateWarning
	c.shutdownAt = shutdownAt
	c.occurrence = occurrence
	c.postponedMessage = ""
}

func (c *Countdown) postpone(reasonText string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.state = statePostponed
	c.postponedMessage = reasonText
}

func (c *Countdown) clearPostponement() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.state != statePostponed {
		return
	}
	c.state = stateIdle
	c.postponedMessage = ""
}

func (c *Countdown) finishIfElapsed(now time.Time) (Occurrence, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.state != stateWarning || now.Before(c.shutdownAt) {
		return Occurrence{}, false
	}
	c.state = stateIdle
	return c.occurrence, true
}

func (c *Countdown) remaining(now time.Time) time.Duration {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return max(c.shutdownAt.Sub(now), 0)
}

// Status reports the current state: idle, warning (counting down) or
// postponed (a running activity is holding the shutdown back).
func (c *Countdown) Status() StatusDto {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.state == statePostponed {
		return StatusDto{State: statePostponed, PostponedReason: c.postponedMessage}
	}
	if c.state != stateWarning {
		return StatusDto{State: stateIdle}
	}
	secondsRemaining := max(int(math.Ceil(c.shutdownAt.Sub(c.nowFn()).Seconds())), 0)
	shutdownAt := c.shutdownAt
	return StatusDto{State: stateWarning, ShutdownAt: &shutdownAt, SecondsRemaining: &secondsRemaining}
}

// CancelToday aborts the running warning so today's shutdown does not happen,
// returning the new status. It fails with ErrNotInWarningPeriod when idle.
func (c *Countdown) CancelToday() (StatusDto, error) {
	c.mutex.Lock()
	if c.state != stateWarning {
		c.mutex.Unlock()
		return StatusDto{}, ErrNotInWarningPeriod
	}
	c.state = stateIdle
	cancelledOccurrence := c.occurrence
	onCancel := c.onCancel
	c.mutex.Unlock()
	if onCancel != nil {
		onCancel(cancelledOccurrence)
	}
	return c.Status(), nil
}
