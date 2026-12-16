package app

import (
	"context"
	"net/http"
	"testing"

	"nas-go/api/internal/api/v1/dependencies"
	ollamamgmt "nas-go/api/internal/api/v1/ollama"

	"github.com/gin-gonic/gin"
)

type fakeOllamaService struct {
	ollamamgmt.ServiceInterface
	status ollamamgmt.StatusDto
}

func (service fakeOllamaService) GetStatus(context.Context) ollamamgmt.StatusDto {
	return service.status
}

func TestOllamaProbeReportsReachableDaemonAsInstalled(t *testing.T) {
	probe := ollamaProbe{service: fakeOllamaService{status: ollamamgmt.StatusDto{Reachable: true, Version: "0.5.1"}}}

	detection := probe.Detect(context.Background())

	if probe.Name() != dependencies.NameOllama || !detection.IsInstalled || detection.Version != "0.5.1" {
		t.Errorf("detection = %+v", detection)
	}
}

func TestOllamaProbeWithoutServiceIsNotInstalled(t *testing.T) {
	if detection := (ollamaProbe{}).Detect(context.Background()); detection.IsInstalled {
		t.Errorf("detection = %+v", detection)
	}
}

func TestYtDlpProbeWithoutServiceIsNotInstalled(t *testing.T) {
	probe := ytDlpProbe{}

	if detection := probe.Detect(context.Background()); detection.IsInstalled || probe.Name() != dependencies.NameYtDlp {
		t.Errorf("detection = %+v", detection)
	}
}

func TestNewDependenciesContextToleratesMissingContexts(t *testing.T) {
	context := newDependenciesContext(nil, nil, nil)

	if context.Handler == nil || len(context.Service.List(t.Context())) != 4 {
		t.Error("expected handler and four dependencies")
	}
}

func TestRegisterConfigRoutesRegistersDependencies(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	appContext := &AppContext{
		Configuration: newConfigurationContext(nil, nil),
		Dependencies:  newDependenciesContext(nil, nil, nil),
	}

	RegisterConfigRoutes(router.Group("/api/v1"), appContext)

	for _, route := range router.Routes() {
		if route.Method == http.MethodGet && route.Path == "/api/v1/configuration/dependencies" {
			return
		}
	}
	t.Error("GET /api/v1/configuration/dependencies not registered")
}
