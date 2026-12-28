package systemmonitor

import (
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

const (
	slowRequestThreshold   = 2 * time.Second
	freezeDetectionLatency = 2 * time.Second
)

var routesWithoutResponseDeadline = []string{
	"/upload", "/download", "/stream", "/blob", "/transcode", "/remux", "/capture",
	"/assistant", "/mcp", "/ai/", "/takeout", "/ingest", "/test", "/update/apply",
}

// slowRequestWatch measures how long each request takes to start answering.
type slowRequestWatch struct {
	recorder        *Recorder
	threshold       time.Duration
	runAfter        func(delay time.Duration, record func())
	ongoingRequests atomic.Int64
}

func newSlowRequestWatch(recorder *Recorder) *slowRequestWatch {
	return &slowRequestWatch{
		recorder:  recorder,
		threshold: slowRequestThreshold,
		runAfter:  func(delay time.Duration, record func()) { time.AfterFunc(delay, record) },
	}
}

// Middleware records the requests that take too long to send their first byte.
func (watch *slowRequestWatch) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !hasResponseDeadline(c.FullPath()) {
			c.Next()
			return
		}
		startedAt := time.Now()
		watch.ongoingRequests.Add(1)
		defer watch.ongoingRequests.Add(-1)
		answerClock := &firstByteClock{ResponseWriter: c.Writer}
		c.Writer = answerClock
		c.Next()

		answeredAt := answerClock.firstByteAt()
		if answeredAt.Sub(startedAt) < watch.threshold {
			return
		}
		route := c.Request.Method + " " + c.FullPath()
		ongoingRequests := watch.ongoingRequests.Load()
		watch.runAfter(freezeDetectionLatency, func() {
			watch.record(route, startedAt, answeredAt, ongoingRequests)
		})
	}
}

func (watch *slowRequestWatch) record(route string, startedAt time.Time, answeredAt time.Time, ongoingRequests int64) {
	if watch.recorder.WasFrozenDuring(startedAt, answeredAt) {
		return
	}
	watch.recorder.RecordRepeatable(KindSlowRequest, route, startedAt, answeredAt, Evidence{
		ObservedAt: startedAt,
		Source:     evidenceSourceSelf,
		Description: i18n.Translate("SYSTEM_MONITOR_EVIDENCE_SLOW_REQUEST",
			answeredAt.Sub(startedAt).Milliseconds(), ongoingRequests),
	})
}

func hasResponseDeadline(route string) bool {
	if route == "" {
		return false
	}
	for _, fragment := range routesWithoutResponseDeadline {
		if strings.Contains(route, fragment) {
			return false
		}
	}
	return true
}

type firstByteClock struct {
	gin.ResponseWriter
	once      sync.Once
	startedAt time.Time
}

func (clock *firstByteClock) markFirstByte() {
	clock.once.Do(func() { clock.startedAt = time.Now() })
}

func (clock *firstByteClock) firstByteAt() time.Time {
	clock.markFirstByte()
	return clock.startedAt
}

func (clock *firstByteClock) Write(content []byte) (int, error) {
	clock.markFirstByte()
	return clock.ResponseWriter.Write(content)
}

func (clock *firstByteClock) WriteString(content string) (int, error) {
	clock.markFirstByte()
	return clock.ResponseWriter.WriteString(content)
}

func (clock *firstByteClock) WriteHeaderNow() {
	clock.markFirstByte()
	clock.ResponseWriter.WriteHeaderNow()
}

func (clock *firstByteClock) Flush() {
	clock.markFirstByte()
	clock.ResponseWriter.Flush()
}
