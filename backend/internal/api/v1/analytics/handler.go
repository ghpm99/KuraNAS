package analytics

import (
	"errors"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const duplicatesTypeImage = "image"

const defaultDuplicateGroupsPageSize = 20

type Handler struct {
	service ServiceInterface
}

func NewHandler(service ServiceInterface) *Handler {
	return &Handler{service: service}
}

func (handler *Handler) respond(c *gin.Context, payload any, err error) {
	if err != nil {
		if errors.Is(err, ErrInvalidPeriod) {
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_ANALYTICS_INVALID_PERIOD")})
			return
		}
		if errors.Is(err, ErrStorageCapacityUnavailable) {
			applog.ErrorWithStack("analytics: storage capacity unavailable", err, "path", c.FullPath(), "ip", c.ClientIP())
			c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_ANALYTICS_STORAGE_CAPACITY")})
			return
		}
		applog.ErrorWithStack("analytics: query failed", err, "path", c.FullPath(), "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_ANALYTICS_LOAD")})
		return
	}
	c.JSON(http.StatusOK, payload)
}

func parseLimit(c *gin.Context, def, max int) int {
	value, err := strconv.Atoi(c.Query("limit"))
	if err != nil || value <= 0 {
		return def
	}
	if value > max {
		return max
	}
	return value
}

func (handler *Handler) GetStorageHandler(c *gin.Context) {
	result, err := handler.service.GetStorage(c.DefaultQuery("period", "7d"))
	handler.respond(c, result, err)
}

func (handler *Handler) GetTimeSeriesHandler(c *gin.Context) {
	result, err := handler.service.GetTimeSeries(c.DefaultQuery("period", "7d"))
	handler.respond(c, result, err)
}

func (handler *Handler) GetTypesHandler(c *gin.Context) {
	result, err := handler.service.GetTypes()
	handler.respond(c, result, err)
}

func (handler *Handler) GetExtensionsHandler(c *gin.Context) {
	result, err := handler.service.GetExtensions(parseLimit(c, 12, 100))
	handler.respond(c, result, err)
}

func (handler *Handler) GetRecentFilesHandler(c *gin.Context) {
	result, err := handler.service.GetRecentFiles(parseLimit(c, 50, 200))
	handler.respond(c, result, err)
}

func (handler *Handler) GetTopFoldersHandler(c *gin.Context) {
	result, err := handler.service.GetTopFolders(parseLimit(c, 20, 100))
	handler.respond(c, result, err)
}

func (handler *Handler) GetHotFoldersHandler(c *gin.Context) {
	result, err := handler.service.GetHotFolders(c.DefaultQuery("period", "7d"), parseLimit(c, 3, 50))
	handler.respond(c, result, err)
}

func (handler *Handler) GetDuplicatesHandler(c *gin.Context) {
	switch c.Query("type") {
	case "":
		result, err := handler.service.GetDuplicatesSummary()
		handler.respond(c, result, err)
	case duplicatesTypeImage:
		result, err := handler.service.GetImageDuplicatesSummary()
		handler.respond(c, result, err)
	default:
		handler.respondInvalidDuplicatesType(c)
	}
}

func (handler *Handler) GetDuplicateGroupsHandler(c *gin.Context) {
	if c.Query("page") != "" {
		handler.respondDuplicateGroupsPage(c)
		return
	}
	limit := parseLimit(c, 20, 100)
	switch c.Query("type") {
	case "":
		result, err := handler.service.GetDuplicateGroups(limit)
		handler.respond(c, result, err)
	case duplicatesTypeImage:
		result, err := handler.service.GetImageDuplicateGroups(limit)
		handler.respond(c, result, err)
	default:
		handler.respondInvalidDuplicatesType(c)
	}
}

func (handler *Handler) respondDuplicateGroupsPage(c *gin.Context) {
	page, pageSize, isPaginationValid := utils.ParsePagination(c, defaultDuplicateGroupsPageSize)
	if !isPaginationValid {
		return
	}
	category, isCategoryValid := ParseDuplicateCategory(c.Query("type"))
	if !isCategoryValid {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_ANALYTICS_INVALID_DUPLICATE_GROUPS_TYPE")})
		return
	}
	result, err := handler.service.GetDuplicateGroupsPage(category, page, pageSize)
	handler.respond(c, result, err)
}

func (handler *Handler) respondInvalidDuplicatesType(c *gin.Context) {
	c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_ANALYTICS_INVALID_DUPLICATES_TYPE")})
}

func (handler *Handler) GetLibraryHandler(c *gin.Context) {
	result, err := handler.service.GetLibrary()
	handler.respond(c, result, err)
}

func (handler *Handler) GetProcessingHandler(c *gin.Context) {
	result, err := handler.service.GetProcessing()
	handler.respond(c, result, err)
}

func (handler *Handler) GetHealthHandler(c *gin.Context) {
	result, err := handler.service.GetHealth()
	handler.respond(c, result, err)
}

func (handler *Handler) GetAIUsageHandler(c *gin.Context) {
	result, err := handler.service.GetAIUsage(c.DefaultQuery("period", "7d"))
	handler.respond(c, result, err)
}

func (handler *Handler) GetTrashHandler(c *gin.Context) {
	result, err := handler.service.GetTrash()
	handler.respond(c, result, err)
}

func (handler *Handler) GetInsightsHandler(c *gin.Context) {
	result, err := handler.service.GetInsights(c.DefaultQuery("period", "7d"))
	handler.respond(c, gin.H{"insights": result}, err)
}
