package applog

import (
	"errors"
	"testing"
)

func TestErrorObserverReceivesLoggedErrors(t *testing.T) {
	observed := []error{}
	SetErrorObserver(func(err error) { observed = append(observed, err) })
	defer SetErrorObserver(nil)
	diskFailure := errors.New("disk failure")
	ErrorWithStack("read failed", diskFailure)
	NotifyErrorObserver(nil)
	SetErrorObserver(nil)
	NotifyErrorObserver(diskFailure)

	if len(observed) != 1 || observed[0] != diskFailure {
		t.Fatalf("unexpected observed errors %v", observed)
	}
}
