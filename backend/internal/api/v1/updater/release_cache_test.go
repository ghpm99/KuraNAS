package updater

import (
	"errors"
	"io"
	"nas-go/api/pkg/i18n"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type gitHubReply struct {
	statusCode int
	body       string
	etag       string
}

func replyWith(reply gitHubReply) *http.Response {
	header := make(http.Header)
	if reply.etag != "" {
		header.Set("ETag", reply.etag)
	}
	return &http.Response{
		StatusCode: reply.statusCode,
		Body:       io.NopCloser(strings.NewReader(reply.body)),
		Header:     header,
	}
}

const releaseBody = `{"tag_name":"v26.0.76.5","html_url":"https://example.com/release","assets":[]}`

func withControlledClock(t *testing.T) *time.Time {
	t.Helper()
	currentTime := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	originalNow := nowFunc
	nowFunc = func() time.Time { return currentTime }
	t.Cleanup(func() { nowFunc = originalNow })
	return &currentTime
}

func scriptGitHub(t *testing.T, replies ...gitHubReply) *[]*http.Request {
	t.Helper()
	receivedRequests := []*http.Request{}
	withMockHTTPClients(t, func(request *http.Request) (*http.Response, error) {
		receivedRequests = append(receivedRequests, request)
		if len(receivedRequests) > len(replies) {
			t.Fatalf("unexpected GitHub request #%d", len(receivedRequests))
		}
		return replyWith(replies[len(receivedRequests)-1]), nil
	})
	return &receivedRequests
}

func TestFetchLatestReleaseReusesFreshReleaseWithoutCallingGitHub(t *testing.T) {
	withControlledClock(t)
	receivedRequests := scriptGitHub(t, gitHubReply{statusCode: http.StatusOK, body: releaseBody, etag: `"v1"`})

	for range 5 {
		release, err := fetchLatestRelease()
		if err != nil || release.TagName != "v26.0.76.5" {
			t.Fatalf("expected cached release, got %+v err=%v", release, err)
		}
	}
	if len(*receivedRequests) != 1 {
		t.Fatalf("expected a single GitHub request, got %d", len(*receivedRequests))
	}
}

func TestFetchLatestReleaseRevalidatesStaleReleaseWithETag(t *testing.T) {
	currentTime := withControlledClock(t)
	receivedRequests := scriptGitHub(t,
		gitHubReply{statusCode: http.StatusOK, body: releaseBody, etag: `"v1"`},
		gitHubReply{statusCode: http.StatusNotModified},
	)

	if _, err := fetchLatestRelease(); err != nil {
		t.Fatalf("first fetch failed: %v", err)
	}
	*currentTime = currentTime.Add(latestReleaseFreshness)
	release, err := fetchLatestRelease()

	if err != nil || release.TagName != "v26.0.76.5" {
		t.Fatalf("expected revalidated release, got %+v err=%v", release, err)
	}
	if conditionalHeader := (*receivedRequests)[1].Header.Get("If-None-Match"); conditionalHeader != `"v1"` {
		t.Fatalf("expected If-None-Match \"v1\", got %q", conditionalHeader)
	}
}

func TestFetchLatestReleaseFallsBackToLastKnownReleaseWhenRateLimited(t *testing.T) {
	currentTime := withControlledClock(t)
	scriptGitHub(t,
		gitHubReply{statusCode: http.StatusOK, body: releaseBody},
		gitHubReply{statusCode: http.StatusForbidden, body: `{"message":"API rate limit exceeded"}`},
	)

	if _, err := fetchLatestRelease(); err != nil {
		t.Fatalf("first fetch failed: %v", err)
	}
	*currentTime = currentTime.Add(latestReleaseFreshness)
	release, err := fetchLatestRelease()

	if err != nil || release.TagName != "v26.0.76.5" {
		t.Fatalf("expected last known release, got %+v err=%v", release, err)
	}
}

func TestFetchLatestReleaseReportsRateLimitWithoutKnownRelease(t *testing.T) {
	for _, statusCode := range []int{http.StatusForbidden, http.StatusTooManyRequests} {
		scriptGitHub(t, gitHubReply{statusCode: statusCode})

		_, err := fetchLatestRelease()

		if !errors.Is(err, errGitHubRateLimited) {
			t.Fatalf("status %d: expected errGitHubRateLimited, got %v", statusCode, err)
		}
	}
}

func TestFetchLatestReleaseNetworkFailureWithoutKnownReleaseFails(t *testing.T) {
	withMockHTTPClients(t, func(request *http.Request) (*http.Response, error) {
		return nil, errors.New("dial tcp: no route to host")
	})

	if _, err := fetchLatestRelease(); err == nil {
		t.Fatal("expected network error")
	}
}

func TestGetUpdateStatusHandlerRateLimitedRespondsWithSpecificMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("failed to load translations: %v", err)
	}
	scriptGitHub(t, gitHubReply{statusCode: http.StatusForbidden})
	t.Cleanup(resetServiceFns)
	resetServiceFns()

	router := gin.New()
	handler := NewHandler(NewService(), &updaterLoggerMock{})
	router.GET("/update/status", handler.GetUpdateStatusHandler)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/update/status", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recorder.Code)
	}
	rateLimitMessage := i18n.GetMessage("ERROR_UPDATE_RATE_LIMITED")
	if rateLimitMessage == "ERROR_UPDATE_RATE_LIMITED" || !strings.Contains(recorder.Body.String(), rateLimitMessage) {
		t.Fatalf("expected rate limit message key, got %s", recorder.Body.String())
	}
}
