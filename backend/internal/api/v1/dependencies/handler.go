package dependencies

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service ServiceInterface
}

func NewHandler(service ServiceInterface) *Handler {
	return &Handler{service: service}
}

func (handler *Handler) ListDependenciesHandler(c *gin.Context) {
	c.JSON(http.StatusOK, handler.service.List(c.Request.Context()))
}
