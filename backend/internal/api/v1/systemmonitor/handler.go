package systemmonitor

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

const defaultIncidentPageSize = 30

type Handler struct {
	service ServiceInterface
}

func NewHandler(service ServiceInterface) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetStatusHandler(c *gin.Context) {
	status, err := h.service.GetStatus()
	if err != nil {
		respondLoadFailure(c, "status", err)
		return
	}
	c.JSON(http.StatusOK, status)
}

func (h *Handler) ListIncidentsHandler(c *gin.Context) {
	page, pageSize, isPaginationValid := utils.ParsePagination(c, defaultIncidentPageSize)
	if !isPaginationValid {
		return
	}
	startedFrom, startedBefore, isPeriodValid := parsePeriod(c)
	filter := IncidentFilter{
		Kind:          IncidentKind(c.Query("kind")),
		Severity:      Severity(c.Query("severity")),
		StartedFrom:   startedFrom,
		StartedBefore: startedBefore,
	}
	if !isPeriodValid || !isKnownFilter(filter) {
		respondInvalidRequest(c)
		return
	}
	incidents, err := h.service.ListIncidents(filter, page, pageSize)
	if err != nil {
		respondLoadFailure(c, "incidents", err)
		return
	}
	c.JSON(http.StatusOK, incidents)
}

func (h *Handler) GetIncidentHandler(c *gin.Context) {
	incidentID, isValid := parseIncidentID(c)
	if !isValid {
		return
	}
	incident, err := h.service.GetIncident(incidentID)
	if errors.Is(err, ErrIncidentNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_SYSTEM_MONITOR_INCIDENT_NOT_FOUND")})
		return
	}
	if err != nil {
		respondLoadFailure(c, "incident", err)
		return
	}
	c.JSON(http.StatusOK, incident)
}

func (h *Handler) ListEvidenceHandler(c *gin.Context) {
	incidentID, isValid := parseIncidentID(c)
	if !isValid {
		return
	}
	evidence, err := h.service.ListEvidence(incidentID)
	if err != nil {
		respondLoadFailure(c, "evidence", err)
		return
	}
	c.JSON(http.StatusOK, evidence)
}

func (h *Handler) GetSummaryHandler(c *gin.Context) {
	startedFrom, startedBefore, isPeriodValid := parsePeriod(c)
	if !isPeriodValid {
		respondInvalidRequest(c)
		return
	}
	summary, err := h.service.GetSummary(startedFrom, startedBefore)
	if err != nil {
		respondLoadFailure(c, "summary", err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func isKnownFilter(filter IncidentFilter) bool {
	_, isKnownKind := kindLabelKeys[filter.Kind]
	_, isKnownSeverity := severityLabelKeys[filter.Severity]
	return (filter.Kind == "" || isKnownKind) && (filter.Severity == "" || isKnownSeverity)
}

func parsePeriod(c *gin.Context) (startedFrom *time.Time, startedBefore *time.Time, isValid bool) {
	startedFrom, isFromValid := parseOptionalInstant(c.Query("from"))
	startedBefore, isBeforeValid := parseOptionalInstant(c.Query("to"))
	return startedFrom, startedBefore, isFromValid && isBeforeValid
}

func parseOptionalInstant(rawInstant string) (*time.Time, bool) {
	if rawInstant == "" {
		return nil, true
	}
	instant, err := time.Parse(time.RFC3339, rawInstant)
	if err != nil {
		return nil, false
	}
	return &instant, true
}

func parseIncidentID(c *gin.Context) (int, bool) {
	incidentID, err := strconv.Atoi(c.Param("id"))
	if err != nil || incidentID <= 0 {
		respondInvalidRequest(c)
		return 0, false
	}
	return incidentID, true
}

func respondInvalidRequest(c *gin.Context) {
	c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
}

func respondLoadFailure(c *gin.Context, resource string, err error) {
	applog.ErrorWithStack("system monitor: load failed", err, "resource", resource, "ip", c.ClientIP())
	c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_SYSTEM_MONITOR_LOAD_FAILED")})
}
