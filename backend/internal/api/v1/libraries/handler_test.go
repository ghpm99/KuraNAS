package libraries

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

type handlerServiceMock struct {
	getLibrariesFn func() ([]LibraryDto, error)
	checkFn        func(category LibraryCategory, path string) error
	updateFn       func(category LibraryCategory, dto UpdateLibraryDto) (LibraryDto, error)
}

func (m *handlerServiceMock) GetLibraries() ([]LibraryDto, error) {
	if m.getLibrariesFn != nil {
		return m.getLibrariesFn()
	}
	return []LibraryDto{}, nil
}

func (m *handlerServiceMock) GetLibraryByCategory(category LibraryCategory) (LibraryDto, error) {
	return LibraryDto{}, nil
}

func (m *handlerServiceMock) UpdateLibrary(category LibraryCategory, dto UpdateLibraryDto) (LibraryDto, error) {
	if m.updateFn != nil {
		return m.updateFn(category, dto)
	}
	return LibraryDto{Category: string(category), Path: dto.Path}, nil
}

func (m *handlerServiceMock) CheckLibraryPath(category LibraryCategory, path string) error {
	if m.checkFn != nil {
		return m.checkFn(category, path)
	}
	return nil
}

func (m *handlerServiceMock) ResolveLibraries() error {
	return nil
}

func newLibrariesContext(method string, url string, body *bytes.Buffer) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)

	if body == nil {
		body = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, url, body)
	req.Header.Set("Content-Type", "application/json")
	ctx.Request = req
	return ctx, rec
}

func TestGetLibrariesHandlerSuccess(t *testing.T) {
	handler := NewHandler(&handlerServiceMock{
		getLibrariesFn: func() ([]LibraryDto, error) {
			return []LibraryDto{{Category: "images", Path: "/data/Imagens"}}, nil
		},
	}, nil)
	ctx, rec := newLibrariesContext(http.MethodGet, "/libraries", nil)

	handler.GetLibrariesHandler(ctx)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestGetLibrariesHandlerError(t *testing.T) {
	handler := NewHandler(&handlerServiceMock{
		getLibrariesFn: func() ([]LibraryDto, error) {
			return nil, errors.New("fetch failed")
		},
	}, nil)
	ctx, rec := newLibrariesContext(http.MethodGet, "/libraries", nil)

	handler.GetLibrariesHandler(ctx)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestUpdateLibraryHandlerSuccess(t *testing.T) {
	handler := NewHandler(&handlerServiceMock{
		updateFn: func(category LibraryCategory, dto UpdateLibraryDto) (LibraryDto, error) {
			if category != LibraryCategoryImages {
				t.Fatalf("expected images category, got %s", category)
			}
			if dto.Path != "/data/Imagens" {
				t.Fatalf("expected path to be passed through")
			}
			return LibraryDto{Category: "images", Path: dto.Path}, nil
		},
	}, nil)

	ctx, rec := newLibrariesContext(http.MethodPut, "/libraries/images", bytes.NewBufferString(`{"path":"/data/Imagens"}`))
	ctx.Params = gin.Params{{Key: "category", Value: "images"}}

	handler.UpdateLibraryHandler(ctx)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestUpdateLibraryHandlerInvalidCategory(t *testing.T) {
	handler := NewHandler(&handlerServiceMock{}, nil)
	ctx, rec := newLibrariesContext(http.MethodPut, "/libraries/unknown", bytes.NewBufferString(`{"path":"/data/unknown"}`))
	ctx.Params = gin.Params{{Key: "category", Value: "unknown"}}

	handler.UpdateLibraryHandler(ctx)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUpdateLibraryHandlerInvalidPath(t *testing.T) {
	handler := NewHandler(&handlerServiceMock{
		updateFn: func(category LibraryCategory, dto UpdateLibraryDto) (LibraryDto, error) {
			return LibraryDto{}, ErrPathOutsideRoots
		},
	}, nil)

	ctx, rec := newLibrariesContext(http.MethodPut, "/libraries/images", bytes.NewBufferString(`{"path":"/outside"}`))
	ctx.Params = gin.Params{{Key: "category", Value: "images"}}

	handler.UpdateLibraryHandler(ctx)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUpdateLibraryHandlerInvalidJSON(t *testing.T) {
	handler := NewHandler(&handlerServiceMock{}, nil)
	ctx, rec := newLibrariesContext(http.MethodPut, "/libraries/images", bytes.NewBufferString(`{`))
	ctx.Params = gin.Params{{Key: "category", Value: "images"}}

	handler.UpdateLibraryHandler(ctx)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUpdateLibraryHandlerUnexpectedError(t *testing.T) {
	handler := NewHandler(&handlerServiceMock{
		updateFn: func(category LibraryCategory, dto UpdateLibraryDto) (LibraryDto, error) {
			return LibraryDto{}, errors.New("boom")
		},
	}, nil)

	ctx, rec := newLibrariesContext(http.MethodPut, "/libraries/images", bytes.NewBufferString(`{"path":"/data/Imagens"}`))
	ctx.Params = gin.Params{{Key: "category", Value: "images"}}

	handler.UpdateLibraryHandler(ctx)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestGetLibrariesHandlerErrorUsesLibrariesLoadMessage(t *testing.T) {
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("load translations: %v", err)
	}
	handler := NewHandler(&handlerServiceMock{
		getLibrariesFn: func() ([]LibraryDto, error) {
			return nil, errors.New("fetch failed")
		},
	}, nil)
	ctx, rec := newLibrariesContext(http.MethodGet, "/libraries", nil)

	handler.GetLibrariesHandler(ctx)

	expectedBody := `{"error":"` + i18n.GetMessage("SETTINGS_LIBRARIES_LOAD_ERROR") + `"}`
	if rec.Code != http.StatusInternalServerError || rec.Body.String() != expectedBody {
		t.Fatalf("expected 500 %s, got %d %s", expectedBody, rec.Code, rec.Body.String())
	}
}

func checkLibraryPathRequest(t *testing.T, service *handlerServiceMock, category string, body string) *httptest.ResponseRecorder {
	t.Helper()
	handler := NewHandler(service, nil)
	ctx, rec := newLibrariesContext(http.MethodPost, "/libraries/"+category+"/check", bytes.NewBufferString(body))
	ctx.Params = gin.Params{{Key: "category", Value: category}}
	handler.CheckLibraryPathHandler(ctx)
	return rec
}

func TestCheckLibraryPathHandlerUsablePathPassesRequestBodyToService(t *testing.T) {
	var receivedCategory LibraryCategory
	var receivedPath string
	service := &handlerServiceMock{
		checkFn: func(category LibraryCategory, path string) error {
			receivedCategory = category
			receivedPath = path
			return nil
		},
	}

	rec := checkLibraryPathRequest(t, service, "images", `{"path":"/data/Imagens"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if receivedCategory != LibraryCategoryImages || receivedPath != "/data/Imagens" {
		t.Fatalf("service received category %q path %q", receivedCategory, receivedPath)
	}
	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("invalid response body: %v", err)
	}
	if response["ok"] != true || response["message"] != i18n.GetMessage("LIBRARY_PATH_USABLE") {
		t.Fatalf("unexpected body %v", response)
	}
}

func TestCheckLibraryPathHandlerRefusedPathsAnswer200WithReason(t *testing.T) {
	cases := map[string]struct {
		serviceError    error
		expectedMessage string
	}{
		"outside roots": {ErrPathOutsideRoots, i18n.GetMessage("LIBRARY_PATH_OUTSIDE_ROOTS")},
		"not exists":    {ErrPathNotExists, i18n.GetMessage("LIBRARY_PATH_NOT_EXISTS")},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			service := &handlerServiceMock{
				checkFn: func(category LibraryCategory, path string) error { return testCase.serviceError },
			}

			rec := checkLibraryPathRequest(t, service, "images", `{"path":"/x"}`)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d", rec.Code)
			}
			var response map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatalf("invalid response body: %v", err)
			}
			if response["ok"] != false || response["message"] != testCase.expectedMessage {
				t.Fatalf("unexpected body %v", response)
			}
		})
	}
}

func TestCheckLibraryPathHandlerInvalidCategory(t *testing.T) {
	rec := checkLibraryPathRequest(t, &handlerServiceMock{}, "unknown", `{"path":"/x"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	expected := `{"error":"` + i18n.Translate("LIBRARY_INVALID_CATEGORY", "unknown") + `"}`
	if rec.Body.String() != expected {
		t.Fatalf("expected %s, got %s", expected, rec.Body.String())
	}
}

func TestCheckLibraryPathHandlerInvalidJSON(t *testing.T) {
	rec := checkLibraryPathRequest(t, &handlerServiceMock{}, "images", `{`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	expected := `{"error":"` + i18n.GetMessage("ERROR_INVALID_REQUEST") + `"}`
	if rec.Body.String() != expected {
		t.Fatalf("expected %s, got %s", expected, rec.Body.String())
	}
}

func TestCheckLibraryPathHandlerUnexpectedError(t *testing.T) {
	service := &handlerServiceMock{
		checkFn: func(category LibraryCategory, path string) error { return errors.New("disk failure") },
	}

	rec := checkLibraryPathRequest(t, service, "images", `{"path":"/x"}`)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	expected := `{"error":"` + i18n.GetMessage("STORAGE_PATH_CHECK_FAILED") + `"}`
	if rec.Body.String() != expected {
		t.Fatalf("expected %s, got %s", expected, rec.Body.String())
	}
}
