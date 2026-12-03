package engine

import (
	"errors"
	"testing"

	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/worker/job"
)

func TestBuildRetryPlanClonesOriginalPlan(t *testing.T) {
	failedJob := jobs.JobModel{ID: 4, Type: "reindex_folder", Priority: "normal", Scope: []byte(`{"reindex_key":"root:2"}`)}
	failedSteps := []jobs.StepModel{
		{ID: 10, Type: "scan_filesystem", MaxAttempts: 1, Payload: []byte(`{"path":"/a"}`), Status: "completed"},
		{ID: 11, Type: "diff_against_db", MaxAttempts: 2, DependsOn: []byte(`[10]`), Payload: []byte(`{"path":"/a"}`), Status: "failed"},
	}

	plan, err := buildRetryPlan(failedJob, failedSteps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.Type != job.JobTypeReindexFolder || plan.Priority != job.JobPriorityNormal || plan.Scope.ReindexKey != "root:2" {
		t.Fatalf("plan header differs from original: %+v", plan)
	}
	if err := plan.Validate(); err != nil {
		t.Fatalf("plan must be valid: %v", err)
	}
	if len(plan.Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(plan.Steps))
	}
	diffStep := plan.Steps[1]
	if diffStep.Type != job.StepTypeDiffAgainstDB || diffStep.MaxAttempts != 2 || string(diffStep.Payload) != `{"path":"/a"}` {
		t.Fatalf("diff step differs from original: %+v", diffStep)
	}
	if len(diffStep.DependsOn) != 1 || diffStep.DependsOn[0] != plan.Steps[0].Key {
		t.Fatalf("dependency must point at the cloned scan step: %+v", diffStep.DependsOn)
	}
}

func TestBuildRetryPlanRejectsDependencyOutsideJob(t *testing.T) {
	_, err := buildRetryPlan(
		jobs.JobModel{Type: "backup_run", Priority: "low", Scope: []byte(`{}`)},
		[]jobs.StepModel{{ID: 1, Type: "backup_run", DependsOn: []byte(`[99]`)}},
	)
	if !errors.Is(err, errRetryUnknownStepDeps) {
		t.Fatalf("expected errRetryUnknownStepDeps, got %v", err)
	}
}

func TestBuildRetryPlanKeepsFileScope(t *testing.T) {
	plan, err := buildRetryPlan(
		jobs.JobModel{Type: "upload_process", Priority: "high", Scope: []byte(`{"file_id":7,"path":"/x"}`)},
		[]jobs.StepModel{{ID: 1, Type: "metadata", MaxAttempts: 3}},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.Scope.FileID == nil || *plan.Scope.FileID != 7 || plan.Scope.Path != "/x" {
		t.Fatalf("scope lost: %+v", plan.Scope)
	}
}

func TestBuildRetryPlanKeepsScopeKeysOutsideJobScope(t *testing.T) {
	plan, err := buildRetryPlan(
		jobs.JobModel{Type: "capture_process", Priority: "high", Scope: []byte(`{"capture_id":21}`)},
		[]jobs.StepModel{{ID: 1, Type: "capture_promote", MaxAttempts: 1}},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	storedScope, err := plan.scopeForStorage()
	if err != nil || string(storedScope) != `{"capture_id":21}` {
		t.Fatalf("capture_id must survive the clone, got %s err=%v", storedScope, err)
	}
}
