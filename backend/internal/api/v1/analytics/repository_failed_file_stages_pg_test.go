package analytics

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func failedStageLabels(failedFileStages []FailedFileStageModel) []string {
	labels := make([]string, 0, len(failedFileStages))
	for _, failedFileStage := range failedFileStages {
		labels = append(labels, fmt.Sprintf("%s:%d", failedFileStage.Stage, failedFileStage.FileID))
	}
	return labels
}

func TestPostgres_FailedFileStagesListsOnlyCurrentFailures(t *testing.T) {
	repo := newProcessingFailuresRepository(t)
	seedProcessingFailures(t, repo)

	failedFileStages, err := repo.GetFailedFileStages("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"document_text:3", "metadata:4", "thumbnail:1"}
	if got := failedStageLabels(failedFileStages); !slices.Equal(got, expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func TestPostgres_FailedFileStagesFiltersByStage(t *testing.T) {
	repo := newProcessingFailuresRepository(t)
	seedProcessingFailures(t, repo)

	failedFileStages, err := repo.GetFailedFileStages(ProcessingStageThumbnail)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := failedStageLabels(failedFileStages); !slices.Equal(got, []string{"thumbnail:1"}) {
		t.Fatalf("unexpected result: %v", got)
	}
}

func TestPostgres_FailedFileStagesIgnoresNonFailedSteps(t *testing.T) {
	repo := newProcessingFailuresRepository(t)
	fileID := insertProcessingFile(t, repo, "ok.jpg")
	jobID := insertProcessingJob(t, repo, "")
	insertProcessingStep(t, repo, stepFixture{jobID, "thumbnail", "completed", filePayload(fileID), time.Minute})
	insertProcessingStep(t, repo, stepFixture{jobID, "metadata", "queued", filePayload(fileID), 2 * time.Minute})

	failedFileStages, err := repo.GetFailedFileStages("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(failedFileStages) != 0 {
		t.Fatalf("expected none, got %v", failedFileStages)
	}
}
