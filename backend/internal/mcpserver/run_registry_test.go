package mcpserver

import (
	"encoding/json"
	"errors"
	"regexp"
	"testing"
	"time"
)

type fakeClock struct{ current time.Time }

func (clock *fakeClock) now() time.Time { return clock.current }

func newTestRegistry() (*Registry, *fakeClock) {
	clock := &fakeClock{current: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	return NewRegistry(clock.now), clock
}

func TestRunIDIs256BitHexAndUnique(t *testing.T) {
	registry, _ := newTestRegistry()
	firstRun, _ := registry.Start("a", nil, nil, time.Minute)
	secondRun, _ := registry.Start("a", nil, nil, time.Minute)

	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(firstRun.ID()) {
		t.Fatalf("run id = %q, want 64 hex chars", firstRun.ID())
	}
	if firstRun.ID() == secondRun.ID() {
		t.Fatal("run ids must be distinct")
	}
}

func TestLookupFailsAfterEndAndAfterExpiry(t *testing.T) {
	registry, clock := newTestRegistry()
	endedRun, endRun := registry.Start("a", nil, nil, time.Minute)
	expiringRun, _ := registry.Start("a", nil, nil, time.Minute)

	if _, found := registry.Lookup(endedRun.ID()); !found {
		t.Fatal("active run must be found")
	}
	endRun()
	if _, found := registry.Lookup(endedRun.ID()); found {
		t.Fatal("ended run must not be found")
	}

	clock.current = clock.current.Add(time.Minute)
	if _, found := registry.Lookup(expiringRun.ID()); found {
		t.Fatal("expired run must not be found")
	}
	if _, found := registry.Lookup("unknown"); found {
		t.Fatal("unknown run must not be found")
	}
}

func TestSubmitRefusesKeyOutsideBatchAndReplacesRepeatedKey(t *testing.T) {
	registry, _ := newTestRegistry()
	run, endRun := registry.Start("a", []string{"one", "two"}, nil, time.Minute)

	if err := run.Submit("three", json.RawMessage(`1`)); !errors.Is(err, ErrItemKeyNotAllowed) {
		t.Fatalf("err = %v, want ErrItemKeyNotAllowed", err)
	}
	_ = run.Submit("one", json.RawMessage(`1`))
	_ = run.Submit("one", json.RawMessage(`2`))
	if got := string(run.Results()["one"]); got != "2" {
		t.Fatalf("one = %s, want the second submission", got)
	}
	endRun()
	if err := run.Submit("two", json.RawMessage(`3`)); !errors.Is(err, ErrRunEnded) {
		t.Fatalf("err = %v, want ErrRunEnded", err)
	}
}

func TestResultsReturnsACopy(t *testing.T) {
	registry, _ := newTestRegistry()
	run, _ := registry.Start("a", []string{"one"}, nil, time.Minute)
	_ = run.Submit("one", json.RawMessage(`1`))

	run.Results()["one"][0] = '9'
	delete(run.Results(), "one")

	if got := string(run.Results()["one"]); got != "1" {
		t.Fatalf("one = %s, want 1 (Results must be a copy)", got)
	}
}
