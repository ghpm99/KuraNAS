package engine

import (
	"encoding/json"
	"testing"

	"nas-go/api/internal/worker/job"
)

func TestBuildProcessingRetryPlanHasExactlyTheFailedStepsPerFile(t *testing.T) {
	plan, err := buildProcessingRetryPlan("processing_retry:", map[string][]int{
		"thumbnail":     {2},
		"metadata":      {1, 2},
		"document_text": {3},
	})
	if err != nil {
		t.Fatal(err)
	}

	if plan.Type != job.JobTypeProcessingRetry || plan.Scope.ReindexKey != "processing_retry:" {
		t.Fatalf("unexpected plan header: %+v", plan)
	}
	expectedSteps := []struct {
		key      string
		stepType job.StepType
		fileID   int
	}{
		{"document_text_index_3", job.StepTypeDocumentTextIndex, 3},
		{"metadata_1", job.StepTypeMetadata, 1},
		{"metadata_2", job.StepTypeMetadata, 2},
		{"thumbnail_2", job.StepTypeThumbnail, 2},
	}
	if len(plan.Steps) != len(expectedSteps) {
		t.Fatalf("expected %d steps, got %+v", len(expectedSteps), plan.Steps)
	}
	for index, expected := range expectedSteps {
		step := plan.Steps[index]
		var payload StepFilePayload
		if err := json.Unmarshal(step.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if step.Key != expected.key || step.Type != expected.stepType || payload.FileID != expected.fileID {
			t.Fatalf("step %d: expected %+v, got key=%s type=%s file=%d", index, expected, step.Key, step.Type, payload.FileID)
		}
	}
	if err := plan.Validate(); err != nil {
		t.Fatalf("plan must be valid: %v", err)
	}
}

func TestBuildProcessingRetryPlanAIStageQueuesOneClassifyStep(t *testing.T) {
	plan, err := buildProcessingRetryPlan("processing_retry:ai", map[string][]int{"ai": {1, 2, 3}})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Steps) != 1 || plan.Steps[0].Type != job.StepTypeImageClassifyBatch {
		t.Fatalf("unexpected steps: %+v", plan.Steps)
	}
}

func TestBuildProcessingRetryPlanRejectsUnknownStage(t *testing.T) {
	if _, err := buildProcessingRetryPlan("processing_retry:", map[string][]int{"bogus": {1}}); err == nil {
		t.Fatal("expected error")
	}
}
