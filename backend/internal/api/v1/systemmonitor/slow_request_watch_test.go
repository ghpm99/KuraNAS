package systemmonitor

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func newSlowRequestRouter(fixture recorderFixture) *gin.Engine {
	gin.SetMode(gin.TestMode)
	watch := newSlowRequestWatch(fixture.recorder)
	watch.threshold = 20 * time.Millisecond
	watch.runAfter = func(_ time.Duration, record func()) { record() }
	router := gin.New()
	router.Use(watch.Middleware())
	waitThenAnswer := func(c *gin.Context) {
		time.Sleep(30 * time.Millisecond)
		c.String(http.StatusOK, "ok")
	}
	router.GET("/files/:id", waitThenAnswer)
	router.GET("/files/stream/:id", waitThenAnswer)
	router.GET("/fast", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{}) })
	router.GET("/early", func(c *gin.Context) {
		c.Writer.Flush()
		time.Sleep(30 * time.Millisecond)
		_, _ = c.Writer.WriteString("late body")
	})
	return router
}

func TestSlowRequestsAreRecordedByRoute(t *testing.T) {
	fixture := newRecorderFixture(t)
	router := newSlowRequestRouter(fixture)
	for _, path := range []string{"/files/1", "/files/2?secret=abc", "/files/stream/1", "/fast", "/early", "/unknown"} {
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}
	fixture.recorder.Flush()

	saved := fixture.repository.saved(KindSlowRequest)
	if len(saved) != 1 || saved[0].incident.Component != "GET /files/:id" || saved[0].incident.OccurrenceCount != 2 {
		t.Fatalf("unexpected slow incidents %+v", saved)
	}
}

func TestSlowRequestDuringAFreezeIsAttributedToTheFreeze(t *testing.T) {
	fixture := newRecorderFixture(t)
	router := newSlowRequestRouter(fixture)
	fixture.recorder.RecordFinished(KindFreeze, "", time.Now().Add(-time.Minute), time.Now().Add(time.Minute))
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/files/1", nil))
	fixture.recorder.Flush()

	if saved := fixture.repository.saved(KindSlowRequest); len(saved) != 0 {
		t.Fatalf("the freeze explains the slowness, got %+v", saved)
	}
}
