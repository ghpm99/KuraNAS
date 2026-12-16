package vault

import (
	"testing"
	"time"
)

func TestSessionExpiresAfterIdleTimeout(t *testing.T) {
	clock := newFakeClock()
	store := NewSessionStore(clock.Now)
	token, _, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}

	clock.Advance(4 * time.Minute)
	if _, isValid := store.Renew(token); !isValid {
		t.Fatal("session used within the idle window must stay valid")
	}
	clock.Advance(4 * time.Minute)
	if _, isValid := store.Renew(token); !isValid {
		t.Fatal("renewal must restart the idle period")
	}
	clock.Advance(5*time.Minute + time.Second)
	if _, isValid := store.Renew(token); isValid {
		t.Fatal("session idle for more than 5 minutes must expire")
	}
}

func TestSessionExpiresAfterAbsoluteTimeoutEvenWhenActive(t *testing.T) {
	clock := newFakeClock()
	store := NewSessionStore(clock.Now)
	token, _, _ := store.Open()

	for elapsed := time.Duration(0); elapsed < 30*time.Minute; elapsed += 2 * time.Minute {
		if _, isValid := store.Renew(token); !isValid {
			t.Fatalf("session must be valid at %v", elapsed)
		}
		clock.Advance(2 * time.Minute)
	}
	clock.Advance(time.Minute)
	if _, isValid := store.Renew(token); isValid {
		t.Fatal("session older than 30 minutes must expire")
	}
}

func TestSessionExpiresAtNeverPassesTheAbsoluteDeadline(t *testing.T) {
	clock := newFakeClock()
	store := NewSessionStore(clock.Now)
	startedAt := clock.Now()
	token, _, _ := store.Open()

	for elapsed := 0; elapsed < 28; elapsed += 2 {
		clock.Advance(2 * time.Minute)
		store.Renew(token)
	}
	clock.Advance(time.Minute)
	expiresAt, isValid := store.Renew(token)

	if !isValid || !expiresAt.Equal(startedAt.Add(30*time.Minute)) {
		t.Fatalf("expected the absolute deadline, got %v (valid=%v)", expiresAt, isValid)
	}
}

func TestPeekDoesNotRenewAndCloseEndsTheSession(t *testing.T) {
	clock := newFakeClock()
	store := NewSessionStore(clock.Now)
	token, firstExpiry, _ := store.Open()

	clock.Advance(time.Minute)
	peekedExpiry, isValid := store.Peek(token)
	if !isValid || !peekedExpiry.Equal(firstExpiry) {
		t.Fatalf("peek must not move the deadline: %v vs %v", peekedExpiry, firstExpiry)
	}

	store.Close(token)
	if _, isValid := store.Peek(token); isValid {
		t.Fatal("closed session must be invalid")
	}
}

func TestUnknownOrEmptyTokenIsInvalid(t *testing.T) {
	store := NewSessionStore(newFakeClock().Now)
	for _, token := range []string{"", "nope"} {
		if _, isValid := store.Renew(token); isValid {
			t.Fatalf("token %q must be invalid", token)
		}
	}
}

func TestSessionStoreKeepsOnlyTheTokenHash(t *testing.T) {
	store := NewSessionStore(newFakeClock().Now)
	token, _, _ := store.Open()

	for storedKey := range store.entries {
		if storedKey == token {
			t.Fatal("the raw token must never be a key of the store")
		}
	}
}
