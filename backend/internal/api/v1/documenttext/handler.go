package documenttext

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

const (
	defaultSearchPageSize = 20
	minQueryLength        = 2
	maxQueryLength        = 200
)

type Handler struct {
	service ServiceInterface
}

func NewHandler(service ServiceInterface) *Handler {
	return &Handler{service: service}
}

func parseSearchQuery(c *gin.Context) (string, bool) {
	query := strings.TrimSpace(c.Query("q"))
	queryLength := utf8.RuneCountInString(query)
	if queryLength < minQueryLength || queryLength > maxQueryLength {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return "", false
	}
	return query, true
}

func (handler *Handler) CountSearchDocumentsHandler(c *gin.Context) {
	if handler.service == nil {
		respondDocumentServerError(c, "documenttext: service unavailable", errDocumentServiceUnavailable, "ERROR_DOCUMENT_SEARCH_FAILED")
		return
	}

	query, isQueryValid := parseSearchQuery(c)
	if !isQueryValid {
		return
	}
	filter, folderID, filterErrorKey := parseDocumentFilter(c)
	if filterErrorKey != "" {
		respondDocumentBadRequest(c, filterErrorKey)
		return
	}

	count, err := handler.service.CountSearchDocuments(DocumentSearchCountParams{Query: query, Filter: filter, FolderID: folderID})
	if errors.Is(err, ErrFolderNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_FILE_NOT_FOUND")})
		return
	}
	if err != nil {
		respondDocumentServerError(c, "documenttext: search count failed", err, "ERROR_DOCUMENT_SEARCH_FAILED")
		return
	}
	c.JSON(http.StatusOK, count)
}

func (handler *Handler) SearchDocumentsHandler(c *gin.Context) {
	if handler.service == nil {
		respondDocumentServerError(c, "documenttext: service unavailable", errDocumentServiceUnavailable, "ERROR_DOCUMENT_SEARCH_FAILED")
		return
	}

	query, isQueryValid := parseSearchQuery(c)
	if !isQueryValid {
		return
	}

	filter, folderID, filterErrorKey := parseDocumentFilter(c)
	if filterErrorKey != "" {
		respondDocumentBadRequest(c, filterErrorKey)
		return
	}
	if !isSearchSortValid(c.Query("sort")) {
		respondDocumentBadRequest(c, "ERROR_DOCUMENT_INVALID_SORT")
		return
	}
	if !isSearchOrderValid(c.Query("order")) {
		respondDocumentBadRequest(c, "ERROR_DOCUMENT_INVALID_ORDER")
		return
	}
	page, pageSize, isPaginationValid := utils.ParsePagination(c, defaultSearchPageSize)
	if !isPaginationValid {
		return
	}

	response, err := handler.service.SearchDocuments(DocumentSearchParams{
		Query:    query,
		Filter:   filter,
		FolderID: folderID,
		Page:     page,
		PageSize: pageSize,
	})
	if errors.Is(err, ErrFolderNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_FILE_NOT_FOUND")})
		return
	}
	if err != nil {
		respondDocumentServerError(c, "documenttext: search failed", err, "ERROR_DOCUMENT_SEARCH_FAILED")
		return
	}

	c.JSON(http.StatusOK, response)
}

func (handler *Handler) GetIndexStateHandler(c *gin.Context) {
	fileID, isValidID := parseFileID(c)
	if !isValidID {
		return
	}

	indexState, err := handler.service.GetIndexState(fileID)
	if errors.Is(err, ErrDocumentNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_DOCUMENT_NOT_FOUND")})
		return
	}
	if err != nil {
		respondDocumentServerError(c, "documenttext: index state failed", err, "ERROR_DOCUMENT_INDEX_STATE_FAILED", "file_id", fileID)
		return
	}

	c.JSON(http.StatusOK, indexState)
}

func (handler *Handler) GetDocumentTextHandler(c *gin.Context) {
	fileID, isValidID := parseFileID(c)
	if !isValidID {
		return
	}

	documentText, err := handler.service.GetDocumentText(fileID)
	if errors.Is(err, ErrDocumentNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_DOCUMENT_NOT_FOUND")})
		return
	}
	if err != nil {
		respondDocumentServerError(c, "documenttext: document text failed", err, "ERROR_DOCUMENT_TEXT_FAILED", "file_id", fileID)
		return
	}

	c.JSON(http.StatusOK, documentText)
}

func (handler *Handler) ReindexDocumentHandler(c *gin.Context) {
	fileID, isValidID := parseFileID(c)
	if !isValidID {
		return
	}

	jobID, err := handler.service.ReindexDocument(fileID)
	if errors.Is(err, ErrDocumentNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_DOCUMENT_NOT_FOUND")})
		return
	}
	if errors.Is(err, ErrDocumentTextIndexingDisabled) {
		c.JSON(http.StatusConflict, gin.H{"error": i18n.GetMessage("ERROR_DOCUMENT_TEXT_INDEXING_DISABLED")})
		return
	}
	if err != nil {
		respondDocumentServerError(c, "documenttext: reindex failed", err, "ERROR_DOCUMENT_REINDEX_FAILED", "file_id", fileID)
		return
	}

	c.JSON(http.StatusAccepted, ReindexJobDto{JobID: jobID})
}

func parseFileID(c *gin.Context) (int, bool) {
	fileID, err := strconv.Atoi(c.Param("file_id"))
	if err != nil || fileID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return 0, false
	}
	return fileID, true
}
