package jobs

import (
	"errors"
	"net/http"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service ServiceInterface
}

func NewHandler(service ServiceInterface) *Handler {
	return &Handler{service: service}
}

func (handler *Handler) GetJobByIDHandler(c *gin.Context) {
	jobID := utils.ParseInt(c.Param("id"), c)
	if c.IsAborted() {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_JOB_INVALID_ID")})
		return
	}

	job, err := handler.service.GetJobByID(jobID)
	if err != nil {
		if errors.Is(err, ErrInvalidJobID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_JOB_INVALID_ID")})
			return
		}
		if errors.Is(err, ErrJobNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_JOB_NOT_FOUND")})
			return
		}

		applog.ErrorWithStack("jobs: get by id failed", err, "job_id", jobID, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_GET_JOB")})
		return
	}

	c.JSON(http.StatusOK, job)
}

func (handler *Handler) ListJobsHandler(c *gin.Context) {
	page, pageSize, isPaginationValid := utils.ParsePagination(c, 20)
	if !isPaginationValid {
		return
	}

	filter, invalidMessageKey := parseJobListFilter(c)
	if invalidMessageKey != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage(invalidMessageKey)})
		return
	}

	jobs, err := handler.service.ListJobs(filter, page, pageSize)
	if err != nil {
		applog.ErrorWithStack("jobs: list failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_LIST_JOBS")})
		return
	}

	c.JSON(http.StatusOK, jobs)
}

func (handler *Handler) GetStepsByJobIDHandler(c *gin.Context) {
	jobID := utils.ParseInt(c.Param("id"), c)
	if c.IsAborted() {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_JOB_INVALID_ID")})
		return
	}

	steps, err := handler.service.GetStepsByJobID(jobID)
	if err != nil {
		if errors.Is(err, ErrInvalidJobID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_JOB_INVALID_ID")})
			return
		}
		if errors.Is(err, ErrJobNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_JOB_NOT_FOUND")})
			return
		}

		applog.ErrorWithStack("jobs: get steps failed", err, "job_id", jobID, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_GET_JOB_STEPS")})
		return
	}

	c.JSON(http.StatusOK, steps)
}

func (handler *Handler) CancelJobHandler(c *gin.Context) {
	jobID := utils.ParseInt(c.Param("id"), c)
	if c.IsAborted() {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_JOB_INVALID_ID")})
		return
	}

	err := handler.service.CancelJob(jobID)
	if err != nil {
		if errors.Is(err, ErrInvalidJobID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_JOB_INVALID_ID")})
			return
		}
		if errors.Is(err, ErrJobNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_JOB_NOT_FOUND")})
			return
		}

		applog.ErrorWithStack("jobs: cancel failed", err, "job_id", jobID, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_JOB_CANCEL")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": i18n.GetMessage("ACTION_JOB_CANCEL_SUCCESS")})
}

func (handler *Handler) RetryJobHandler(c *gin.Context) {
	jobID := utils.ParseInt(c.Param("id"), c)
	if c.IsAborted() {
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_JOB_INVALID_ID")})
		return
	}

	newJob, err := handler.service.RetryJob(jobID)
	if err != nil {
		if errors.Is(err, ErrInvalidJobID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_JOB_INVALID_ID")})
			return
		}
		if errors.Is(err, ErrJobNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_JOB_NOT_FOUND")})
			return
		}
		if errors.Is(err, ErrJobNotRetryable) {
			c.JSON(http.StatusConflict, gin.H{"error": i18n.GetMessage("ERROR_JOB_NOT_RETRYABLE")})
			return
		}

		applog.ErrorWithStack("jobs: retry failed", err, "job_id", jobID, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_JOB_RETRY")})
		return
	}

	c.JSON(http.StatusCreated, newJob)
}

func (handler *Handler) GetActiveJobsCountHandler(c *gin.Context) {
	activeJobsCount, err := handler.service.CountActiveJobs()
	if err != nil {
		applog.ErrorWithStack("jobs: count active failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_COUNT_ACTIVE_JOBS")})
		return
	}
	c.JSON(http.StatusOK, activeJobsCount)
}
