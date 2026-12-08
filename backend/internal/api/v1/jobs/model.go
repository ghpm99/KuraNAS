package jobs

import "time"

type JobModel struct {
	ID              int
	Type            string
	Priority        string
	Scope           []byte
	Status          string
	CreatedAt       time.Time
	StartedAt       *time.Time
	EndedAt         *time.Time
	CancelRequested bool
	LastError       string
	NextAttemptAt   *time.Time
}

type StepModel struct {
	ID           int
	JobID        int
	Type         string
	Status       string
	DependsOn    []byte
	Attempts     int
	MaxAttempts  int
	LastError    string
	Progress     int
	Payload      []byte
	CreatedAt    time.Time
	StartedAt    *time.Time
	EndedAt      *time.Time
	TimeoutCount int
}

// ActiveJobsCountModel is how many jobs are waiting and how many are running.
type ActiveJobsCountModel struct {
	Queued  int
	Running int
}
