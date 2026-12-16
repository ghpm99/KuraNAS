package vault

import (
	"errors"
	"time"
)

var (
	ErrAlreadyConfigured = errors.New("vault: already configured and no open session")
	ErrNotConfigured     = errors.New("vault: second factor not configured")
	ErrNoPendingSetup    = errors.New("vault: no pending setup or it expired")
	ErrSessionLocked     = errors.New("vault: session missing, invalid or expired")
	ErrItemNotFound      = errors.New("vault: item not found")
	ErrItemTitleRequired = errors.New("vault: item title is required")
	ErrInvalidRequest    = errors.New("vault: invalid request")
)

// InvalidCodeError reports a rejected TOTP or recovery code together with how
// many attempts remain before the lockout.
type InvalidCodeError struct {
	RemainingAttempts int
}

func (e *InvalidCodeError) Error() string {
	return "vault: invalid code"
}

// LockedOutError reports that unlocking is suspended until LockedUntil.
type LockedOutError struct {
	LockedUntil time.Time
}

func (e *LockedOutError) Error() string {
	return "vault: unlock is locked out"
}
