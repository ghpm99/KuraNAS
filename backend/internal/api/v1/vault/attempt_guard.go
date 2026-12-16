package vault

import (
	"sync"
	"time"
)

const (
	maxConsecutiveFailures = 5
	lockoutDuration        = 5 * time.Minute
)

// AttemptGuard counts consecutive invalid codes for every client together and
// suspends unlocking for lockoutDuration once maxConsecutiveFailures is hit.
type AttemptGuard struct {
	mutex            sync.Mutex
	consecutiveFails int
	lockedUntil      time.Time
	now              func() time.Time
}

func NewAttemptGuard(now func() time.Time) *AttemptGuard {
	return &AttemptGuard{now: now}
}

// LockedUntil returns the end of the active lockout, if there is one.
func (g *AttemptGuard) LockedUntil() (lockedUntil time.Time, isLocked bool) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return g.activeLockoutLocked()
}

func (g *AttemptGuard) activeLockoutLocked() (time.Time, bool) {
	if g.lockedUntil.IsZero() {
		return time.Time{}, false
	}
	if !g.now().Before(g.lockedUntil) {
		g.lockedUntil = time.Time{}
		g.consecutiveFails = 0
		return time.Time{}, false
	}
	return g.lockedUntil, true
}

// RegisterFailure records an invalid code. When it triggers the lockout,
// isLockedNow is true and lockedUntil carries the end of the lockout.
func (g *AttemptGuard) RegisterFailure() (remainingAttempts int, lockedUntil time.Time, isLockedNow bool) {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	if activeUntil, isLocked := g.activeLockoutLocked(); isLocked {
		return 0, activeUntil, false
	}

	g.consecutiveFails++
	if g.consecutiveFails < maxConsecutiveFailures {
		return maxConsecutiveFailures - g.consecutiveFails, time.Time{}, false
	}

	g.lockedUntil = g.now().Add(lockoutDuration)
	return 0, g.lockedUntil, true
}

func (g *AttemptGuard) Reset() {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.consecutiveFails = 0
	g.lockedUntil = time.Time{}
}
