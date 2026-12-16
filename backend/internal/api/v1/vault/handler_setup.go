package vault

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) SetupHandler(c *gin.Context) {
	setup, err := h.service.StartSetup(sessionTokenOf(c))
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, setup)
}

func (h *Handler) ConfirmSetupHandler(c *gin.Context) {
	var request ConfirmSetupRequest
	if !bindRequestBody(c, &request) {
		return
	}

	confirmation, err := h.service.ConfirmSetup(sessionTokenOf(c), request.Code, c.ClientIP())
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, confirmation)
}
