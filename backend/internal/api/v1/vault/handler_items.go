package vault

import (
	"net/http"
	"strconv"

	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

const defaultItemsPageSize = 50

func itemIDOf(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		respondWithError(c, ErrInvalidRequest)
		return 0, false
	}
	return id, true
}

func (h *Handler) ListItemsHandler(c *gin.Context) {
	page, pageSize, isPaginationValid := utils.ParsePagination(c, defaultItemsPageSize)
	if !isPaginationValid {
		return
	}

	items, err := h.service.ListItems(c.Query("q"), page, pageSize)
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) GetItemHandler(c *gin.Context) {
	id, isValid := itemIDOf(c)
	if !isValid {
		return
	}

	item, err := h.service.GetItem(id)
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) RevealPasswordHandler(c *gin.Context) {
	id, isValid := itemIDOf(c)
	if !isValid {
		return
	}

	password, err := h.service.RevealPassword(id)
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, password)
}

func (h *Handler) CreateItemHandler(c *gin.Context) {
	var request ItemRequest
	if !bindRequestBody(c, &request) {
		return
	}

	item, err := h.service.CreateItem(request)
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateItemHandler(c *gin.Context) {
	id, isValid := itemIDOf(c)
	if !isValid {
		return
	}
	var request ItemRequest
	if !bindRequestBody(c, &request) {
		return
	}

	item, err := h.service.UpdateItem(id, request)
	if err != nil {
		respondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) DeleteItemHandler(c *gin.Context) {
	id, isValid := itemIDOf(c)
	if !isValid {
		return
	}

	if err := h.service.DeleteItem(id); err != nil {
		respondWithError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
