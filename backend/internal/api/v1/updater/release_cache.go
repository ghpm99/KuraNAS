package updater

import (
	"encoding/json"
	"errors"
	"fmt"
	"nas-go/api/pkg/applog"
	"net/http"
	"sync"
	"time"
)

const latestReleaseFreshness = 15 * time.Minute

var errGitHubRateLimited = errors.New("github api rate limit exceeded")

var nowFunc = time.Now

type latestReleaseCache struct {
	mutex      sync.Mutex
	etag       string
	release    GitHubRelease
	hasRelease bool
	fetchedAt  time.Time
}

var cachedLatestRelease = &latestReleaseCache{}

func resetLatestReleaseCache() {
	cachedLatestRelease = &latestReleaseCache{}
}

func fetchLatestRelease() (GitHubRelease, error) {
	return cachedLatestRelease.fetch()
}

func (cache *latestReleaseCache) fetch() (GitHubRelease, error) {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()

	if cache.isFresh() {
		return cache.release, nil
	}

	release, err := cache.requestFromGitHub()
	if err == nil {
		return release, nil
	}
	if cache.hasRelease && !errors.Is(err, errReleaseNotFound) {
		applog.Warn("updater: GitHub unavailable, reusing last known release", "tag", cache.release.TagName, "error", err.Error())
		return cache.release, nil
	}
	return GitHubRelease{}, err
}

func (cache *latestReleaseCache) isFresh() bool {
	return cache.hasRelease && nowFunc().Sub(cache.fetchedAt) < latestReleaseFreshness
}

func (cache *latestReleaseCache) requestFromGitHub() (GitHubRelease, error) {
	request, err := http.NewRequest(http.MethodGet, githubReleaseURL, nil)
	if err != nil {
		return GitHubRelease{}, err
	}
	request.Header.Set("Accept", "application/vnd.github.v3+json")
	request.Header.Set("User-Agent", "KuraNAS-Updater")
	if cache.hasRelease && cache.etag != "" {
		request.Header.Set("If-None-Match", cache.etag)
	}

	response, err := apiHTTPClient.Do(request)
	if err != nil {
		return GitHubRelease{}, err
	}
	defer response.Body.Close()

	switch {
	case response.StatusCode == http.StatusNotModified && cache.hasRelease:
		cache.fetchedAt = nowFunc()
		return cache.release, nil
	case response.StatusCode == http.StatusNotFound:
		return GitHubRelease{}, errReleaseNotFound
	case isRateLimitStatus(response.StatusCode):
		return GitHubRelease{}, fmt.Errorf("%w: GitHub API returned status %d", errGitHubRateLimited, response.StatusCode)
	case response.StatusCode != http.StatusOK:
		return GitHubRelease{}, fmt.Errorf("GitHub API returned status %d", response.StatusCode)
	}

	var release GitHubRelease
	if err := json.NewDecoder(response.Body).Decode(&release); err != nil {
		return GitHubRelease{}, err
	}
	cache.release = release
	cache.hasRelease = true
	cache.etag = response.Header.Get("ETag")
	cache.fetchedAt = nowFunc()
	return release, nil
}

func isRateLimitStatus(statusCode int) bool {
	return statusCode == http.StatusForbidden || statusCode == http.StatusTooManyRequests
}
