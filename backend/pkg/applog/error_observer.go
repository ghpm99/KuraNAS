package applog

import "sync/atomic"

type errorObserver func(err error)

var currentErrorObserver atomic.Pointer[errorObserver]

// SetErrorObserver registers the function that receives every logged error, or
// removes it when observe is nil. The observer must not log an error itself.
func SetErrorObserver(observe func(err error)) {
	if observe == nil {
		currentErrorObserver.Store(nil)
		return
	}
	observer := errorObserver(observe)
	currentErrorObserver.Store(&observer)
}

// NotifyErrorObserver hands err to the registered observer, if there is one.
func NotifyErrorObserver(err error) {
	if observer := currentErrorObserver.Load(); observer != nil && err != nil {
		(*observer)(err)
	}
}
