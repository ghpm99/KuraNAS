package storageroots

import (
	"bytes"
	"errors"
	"net/http"
	"strings"
	"testing"

	"nas-go/api/pkg/applog"
)

func captureForensicLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	forensicLog := &bytes.Buffer{}
	applog.Setup(applog.Options{Writer: forensicLog})
	t.Cleanup(func() { applog.Setup(applog.Options{}) })
	return forensicLog
}

func TestFailedRootMutationReachesForensicLogWithStack(t *testing.T) {
	forensicLog := captureForensicLog(t)
	router := newRootsRouter(&serviceStub{err: errors.New("database is down")})

	recorder := doRootsJSON(router, http.MethodDelete, "/storage-roots/2", nil)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", recorder.Code)
	}
	logged := forensicLog.String()
	if !strings.Contains(logged, "storageroots: DeleteStorageRoot failed") || !strings.Contains(logged, "database is down") || !strings.Contains(logged, "goroutine") {
		t.Fatalf("forensic log missing the failure with stack:\n%s", logged)
	}
}
