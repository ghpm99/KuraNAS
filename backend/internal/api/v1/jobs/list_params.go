package jobs

import (
	"nas-go/api/internal/worker/job"

	"github.com/gin-gonic/gin"
)

const (
	jobSortCreatedAt = "created_at"
	jobOrderAsc      = "asc"
	jobOrderDesc     = "desc"
)

func parseJobListFilter(c *gin.Context) (JobFilter, string) {
	filter := JobFilter{}

	if status := c.Query("status"); status != "" {
		if !job.JobStatus(status).IsValid() {
			return JobFilter{}, "ERROR_JOB_INVALID_STATUS"
		}
		filter.Status.Set(status)
	}
	if jobType := c.Query("type"); jobType != "" {
		if !job.JobType(jobType).IsValid() {
			return JobFilter{}, "ERROR_JOB_INVALID_TYPE"
		}
		filter.Type.Set(jobType)
	}
	if priority := c.Query("priority"); priority != "" {
		if !job.JobPriority(priority).IsValid() {
			return JobFilter{}, "ERROR_JOB_INVALID_PRIORITY"
		}
		filter.Priority.Set(priority)
	}

	sort := c.Query("sort")
	if sort != "" && sort != jobSortCreatedAt {
		return JobFilter{}, "ERROR_JOB_INVALID_SORT"
	}
	order := c.Query("order")
	if order != "" && order != jobOrderAsc && order != jobOrderDesc {
		return JobFilter{}, "ERROR_JOB_INVALID_ORDER"
	}

	filter.IsChronological = sort == jobSortCreatedAt
	filter.IsAscending = filter.IsChronological && order == jobOrderAsc

	return filter, ""
}
