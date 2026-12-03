package analytics

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"nas-go/api/internal/roots"
	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

type capacityReaderFake struct {
	totalBytes int64
	freeBytes  int64
	err        error
}

func (fake capacityReaderFake) ReadCapacity() (int64, int64, error) {
	return fake.totalBytes, fake.freeBytes, fake.err
}

func newCapacityReaderWithVolumes(rootPaths []string, volumesByPath map[string]VolumeCapacity) StorageCapacityReader {
	return &enabledRootsCapacityReader{
		listEnabledRootPaths: func() []string { return rootPaths },
		readVolume: func(path string) (VolumeCapacity, error) {
			volume, isReadable := volumesByPath[path]
			if !isReadable {
				return VolumeCapacity{}, errors.New("statfs failed")
			}
			return volume, nil
		},
	}
}

func TestCapacityCountsSharedVolumeOnce(t *testing.T) {
	sharedVolume := VolumeCapacity{VolumeID: "dev:1", TotalBytes: 1000, FreeBytes: 300}
	reader := newCapacityReaderWithVolumes(
		[]string{"/a", "/b"},
		map[string]VolumeCapacity{"/a": sharedVolume, "/b": sharedVolume},
	)

	totalBytes, freeBytes, err := reader.ReadCapacity()
	if err != nil || totalBytes != 1000 || freeBytes != 300 {
		t.Fatalf("got %d/%d/%v, want 1000/300/nil", totalBytes, freeBytes, err)
	}
}

func TestCapacitySumsDistinctVolumes(t *testing.T) {
	reader := newCapacityReaderWithVolumes(
		[]string{"/a", "/b"},
		map[string]VolumeCapacity{
			"/a": {VolumeID: "dev:1", TotalBytes: 1000, FreeBytes: 300},
			"/b": {VolumeID: "dev:2", TotalBytes: 500, FreeBytes: 100},
		},
	)

	totalBytes, freeBytes, err := reader.ReadCapacity()
	if err != nil || totalBytes != 1500 || freeBytes != 400 {
		t.Fatalf("got %d/%d/%v, want 1500/400/nil", totalBytes, freeBytes, err)
	}
}

func TestCapacitySkipsUnreadableRoot(t *testing.T) {
	reader := newCapacityReaderWithVolumes(
		[]string{"/a", "/missing", "/b"},
		map[string]VolumeCapacity{
			"/a": {VolumeID: "dev:1", TotalBytes: 1000, FreeBytes: 300},
			"/b": {VolumeID: "dev:2", TotalBytes: 500, FreeBytes: 100},
		},
	)

	totalBytes, freeBytes, err := reader.ReadCapacity()
	if err != nil || totalBytes != 1500 || freeBytes != 400 {
		t.Fatalf("got %d/%d/%v, want 1500/400/nil", totalBytes, freeBytes, err)
	}
}

func TestCapacityFailsWhenEveryRootIsUnreadable(t *testing.T) {
	reader := newCapacityReaderWithVolumes([]string{"/missing"}, map[string]VolumeCapacity{})

	_, _, err := reader.ReadCapacity()
	if !errors.Is(err, ErrStorageCapacityUnavailable) {
		t.Fatalf("expected ErrStorageCapacityUnavailable, got %v", err)
	}
}

func TestCapacityFailsWithoutEnabledRoots(t *testing.T) {
	reader := newCapacityReaderWithVolumes(nil, nil)

	_, _, err := reader.ReadCapacity()
	if !errors.Is(err, ErrStorageCapacityUnavailable) {
		t.Fatalf("expected ErrStorageCapacityUnavailable, got %v", err)
	}
}

func TestServiceGetStoragePropagatesCapacityError(t *testing.T) {
	service := &Service{Repository: &repositoryStub{}, Capacity: capacityReaderFake{err: ErrStorageCapacityUnavailable}}

	if _, err := service.GetStorage("7d"); !errors.Is(err, ErrStorageCapacityUnavailable) {
		t.Fatalf("expected ErrStorageCapacityUnavailable, got %v", err)
	}
}

func TestHandlerStorageCapacityUnavailableReturns500WithTranslatedMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := &serviceStub{err: ErrStorageCapacityUnavailable}
	handler := NewHandler(stub)
	router := gin.New()
	router.GET("/analytics/storage", handler.GetStorageHandler)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/analytics/storage", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recorder.Code)
	}
	expectedBody := `{"error":"` + i18n.GetMessage("ERROR_ANALYTICS_STORAGE_CAPACITY") + `"}`
	if recorder.Body.String() != expectedBody {
		t.Fatalf("expected %s, got %s", expectedBody, recorder.Body.String())
	}
}

func TestListEnabledRootPathsIgnoresDisabledRoots(t *testing.T) {
	t.Cleanup(roots.Reset)
	roots.Set([]roots.Root{
		{ID: 1, Path: "/enabled", Label: "A", Enabled: true},
		{ID: 2, Path: "/disabled", Label: "B", Enabled: false},
	})

	paths := listEnabledRootPaths()

	if len(paths) != 1 || paths[0] != "/enabled" {
		t.Fatalf("expected only /enabled, got %v", paths)
	}
}
