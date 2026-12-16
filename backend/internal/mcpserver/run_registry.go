package mcpserver

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"nas-go/api/pkg/applog"
)

const runIDByteLength = 32

var (
	ErrItemKeyNotAllowed = errors.New("item key is not part of this run")
	ErrRunEnded          = errors.New("run has ended")
)

// Run is one AI execution authorized to use the MCP endpoint. It carries the
// context toolset name, an opaque payload for that toolset and the collector
// of the results the AI submits.
type Run struct {
	id          string
	contextName string
	expiresAt   time.Time
	payload     any

	mutex           sync.Mutex
	allowedItemKeys map[string]struct{}
	submittedValues map[string]json.RawMessage
	isEnded         bool
}

func (run *Run) ID() string           { return run.id }
func (run *Run) ContextName() string  { return run.contextName }
func (run *Run) ExpiresAt() time.Time { return run.expiresAt }
func (run *Run) Payload() any         { return run.payload }

// Submit stores the value for an item of the batch, replacing any earlier
// submission of the same key. Keys outside the batch are refused.
func (run *Run) Submit(itemKey string, submittedValue json.RawMessage) error {
	run.mutex.Lock()
	defer run.mutex.Unlock()
	if run.isEnded {
		return ErrRunEnded
	}
	if _, isAllowed := run.allowedItemKeys[itemKey]; !isAllowed {
		return fmt.Errorf("%w: %q", ErrItemKeyNotAllowed, itemKey)
	}
	run.submittedValues[itemKey] = append(json.RawMessage(nil), submittedValue...)
	return nil
}

// Results returns a copy of the values submitted so far, by item key.
func (run *Run) Results() map[string]json.RawMessage {
	run.mutex.Lock()
	defer run.mutex.Unlock()
	resultsCopy := make(map[string]json.RawMessage, len(run.submittedValues))
	for itemKey, submittedValue := range run.submittedValues {
		resultsCopy[itemKey] = append(json.RawMessage(nil), submittedValue...)
	}
	return resultsCopy
}

func (run *Run) end() {
	run.mutex.Lock()
	defer run.mutex.Unlock()
	run.isEnded = true
}

func (run *Run) hasEnded() bool {
	run.mutex.Lock()
	defer run.mutex.Unlock()
	return run.isEnded
}

// Registry tracks the active runs by their secret identifier.
type Registry struct {
	now      func() time.Time
	mutex    sync.Mutex
	runsByID map[string]*Run
}

func NewRegistry(now func() time.Time) *Registry {
	return &Registry{now: now, runsByID: make(map[string]*Run)}
}

// Start registers a run valid for ttl and returns it with the function that
// ends it immediately.
func (registry *Registry) Start(contextName string, allowedItemKeys []string, payload any, ttl time.Duration) (*Run, func()) {
	allowedKeySet := make(map[string]struct{}, len(allowedItemKeys))
	for _, itemKey := range allowedItemKeys {
		allowedKeySet[itemKey] = struct{}{}
	}
	run := &Run{
		id:              newRunID(),
		contextName:     contextName,
		expiresAt:       registry.now().Add(ttl),
		payload:         payload,
		allowedItemKeys: allowedKeySet,
		submittedValues: make(map[string]json.RawMessage),
	}

	registry.mutex.Lock()
	registry.runsByID[run.id] = run
	registry.mutex.Unlock()

	applog.Info("mcp run started", "context", contextName)
	return run, func() { registry.end(run) }
}

// Lookup returns the run only while it is active and not expired.
func (registry *Registry) Lookup(runID string) (*Run, bool) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	run, exists := registry.runsByID[runID]
	if !exists {
		return nil, false
	}
	if run.hasEnded() || !registry.now().Before(run.expiresAt) {
		delete(registry.runsByID, runID)
		run.end()
		return nil, false
	}
	return run, true
}

func (registry *Registry) end(run *Run) {
	registry.mutex.Lock()
	_, wasActive := registry.runsByID[run.id]
	delete(registry.runsByID, run.id)
	registry.mutex.Unlock()
	run.end()
	if wasActive {
		applog.Info("mcp run ended", "context", run.contextName)
	}
}

func newRunID() string {
	randomBuffer := make([]byte, runIDByteLength)
	_, _ = rand.Read(randomBuffer)
	return hex.EncodeToString(randomBuffer)
}
