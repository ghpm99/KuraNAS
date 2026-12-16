package vault

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

const (
	sessionIdleTimeout     = 5 * time.Minute
	sessionAbsoluteTimeout = 30 * time.Minute
	sessionTokenBytes      = 32
)

type sessionEntry struct {
	startedAt  time.Time
	lastUsedAt time.Time
}

func (entry sessionEntry) expiresAt() time.Time {
	idleDeadline := entry.lastUsedAt.Add(sessionIdleTimeout)
	absoluteDeadline := entry.startedAt.Add(sessionAbsoluteTimeout)
	if absoluteDeadline.Before(idleDeadline) {
		return absoluteDeadline
	}
	return idleDeadline
}

func (entry sessionEntry) isExpiredAt(moment time.Time) bool {
	return !moment.Before(entry.expiresAt())
}

// SessionStore keeps vault sessions in process memory, indexed only by the
// SHA-256 hash of the token, so a restart closes every session.
type SessionStore struct {
	mutex   sync.Mutex
	entries map[string]sessionEntry
	now     func() time.Time
}

func NewSessionStore(now func() time.Time) *SessionStore {
	return &SessionStore{entries: map[string]sessionEntry{}, now: now}
}

func hashSessionToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

// Open starts a session and returns its token, shown to the client only once.
func (s *SessionStore) Open() (token string, expiresAt time.Time, err error) {
	tokenBytes := make([]byte, sessionTokenBytes)
	if _, err = rand.Read(tokenBytes); err != nil {
		return "", time.Time{}, fmt.Errorf("vault: generate session token: %w", err)
	}
	token = base64.RawURLEncoding.EncodeToString(tokenBytes)

	s.mutex.Lock()
	defer s.mutex.Unlock()

	moment := s.now()
	s.removeExpiredLocked(moment)
	entry := sessionEntry{startedAt: moment, lastUsedAt: moment}
	s.entries[hashSessionToken(token)] = entry
	return token, entry.expiresAt(), nil
}

// Renew validates the token and, when valid, restarts its idle period.
func (s *SessionStore) Renew(token string) (expiresAt time.Time, isValid bool) {
	return s.lookup(token, true)
}

// Peek validates the token without renewing it.
func (s *SessionStore) Peek(token string) (expiresAt time.Time, isValid bool) {
	return s.lookup(token, false)
}

func (s *SessionStore) lookup(token string, shouldRenew bool) (time.Time, bool) {
	if token == "" {
		return time.Time{}, false
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	tokenHash := hashSessionToken(token)
	entry, exists := s.entries[tokenHash]
	if !exists {
		return time.Time{}, false
	}

	moment := s.now()
	if entry.isExpiredAt(moment) {
		delete(s.entries, tokenHash)
		return time.Time{}, false
	}

	if shouldRenew {
		entry.lastUsedAt = moment
		s.entries[tokenHash] = entry
	}
	return entry.expiresAt(), true
}

func (s *SessionStore) Close(token string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.entries, hashSessionToken(token))
}

func (s *SessionStore) removeExpiredLocked(moment time.Time) {
	for tokenHash, entry := range s.entries {
		if entry.isExpiredAt(moment) {
			delete(s.entries, tokenHash)
		}
	}
}
