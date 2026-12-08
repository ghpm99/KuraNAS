package jobs

import "time"

type JobScopeDto map[string]any

type JobProgressDto struct {
	TotalSteps     int `json:"total_steps"`
	CompletedSteps int `json:"completed_steps"`
	RunningSteps   int `json:"running_steps"`
	FailedSteps    int `json:"failed_steps"`
	SkippedSteps   int `json:"skipped_steps"`
	CanceledSteps  int `json:"canceled_steps"`
	Progress       int `json:"progress"`
}

type JobDto struct {
	ID              int            `json:"id"`
	Type            string         `json:"type"`
	TypeLabel       string         `json:"type_label"`
	Priority        string         `json:"priority"`
	Scope           JobScopeDto    `json:"scope,omitempty"`
	TargetLabel     string         `json:"target_label"`
	Retryable       bool           `json:"retryable"`
	Status          string         `json:"status"`
	Progress        JobProgressDto `json:"progress"`
	CreatedAt       time.Time      `json:"created_at"`
	StartedAt       *time.Time     `json:"started_at,omitempty"`
	EndedAt         *time.Time     `json:"ended_at,omitempty"`
	CancelRequested bool           `json:"cancel_requested"`
	LastError       string         `json:"last_error,omitempty"`

	ResultTargetType *string `json:"result_target_type"`
	ResultTargetID   *string `json:"result_target_id"`
}

type StepDto struct {
	ID          int        `json:"id"`
	JobID       int        `json:"job_id"`
	Type        string     `json:"type"`
	TypeLabel   string     `json:"type_label"`
	Status      string     `json:"status"`
	DependsOn   []int      `json:"depends_on,omitempty"`
	Attempts    int        `json:"attempts"`
	MaxAttempts int        `json:"max_attempts"`
	LastError   string     `json:"last_error,omitempty"`
	Progress    int        `json:"progress"`
	Payload     any        `json:"payload,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	EndedAt     *time.Time `json:"ended_at,omitempty"`
}

// ActiveJobsCountDto answers GET /jobs/active-count: the jobs still in
// progress (waiting or running), so a screen can show it without listing jobs.
type ActiveJobsCountDto struct {
	Queued  int `json:"queued"`
	Running int `json:"running"`
	Total   int `json:"total"`
}
