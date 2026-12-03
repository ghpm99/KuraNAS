package job

import "testing"

func TestJobDomainValidation(t *testing.T) {
	if !JobTypeStartupScan.IsValid() {
		t.Fatalf("expected JobTypeStartupScan to be valid")
	}
	if !JobTypeTakeoutImport.IsValid() {
		t.Fatalf("expected JobTypeTakeoutImport to be valid")
	}
	if JobType("invalid").IsValid() {
		t.Fatalf("expected invalid job type to be rejected")
	}

	if !StepTypeChecksum.IsValid() {
		t.Fatalf("expected StepTypeChecksum to be valid")
	}
	if !StepTypeTakeoutExtract.IsValid() {
		t.Fatalf("expected StepTypeTakeoutExtract to be valid")
	}
	if StepType("invalid").IsValid() {
		t.Fatalf("expected invalid step type to be rejected")
	}

	if !JobTypeImageMetadataReconcile.IsValid() || !JobTypeAudioMetadataReconcile.IsValid() || !JobTypeImageClassifyBackfill.IsValid() {
		t.Fatalf("expected image job types to be valid")
	}
	if !JobTypeVideoMetadataReconcile.IsValid() || !StepTypeVideoMetadataReconcile.IsValid() {
		t.Fatalf("expected video metadata reconcile job and step types to be valid")
	}
	if !StepTypeImageClassifyBatch.IsValid() || !StepTypeImageMetadataReconcile.IsValid() {
		t.Fatalf("expected image step types to be valid")
	}

	if !JobStatusRunning.IsValid() {
		t.Fatalf("expected JobStatusRunning to be valid")
	}
	if JobStatus("invalid").IsValid() {
		t.Fatalf("expected invalid job status to be rejected")
	}

	if !StepStatusSkipped.IsValid() {
		t.Fatalf("expected StepStatusSkipped to be valid")
	}
	if StepStatus("invalid").IsValid() {
		t.Fatalf("expected invalid step status to be rejected")
	}
}

func TestJobPriorityWeight(t *testing.T) {
	if JobPriorityHigh.Weight() <= JobPriorityNormal.Weight() {
		t.Fatalf("expected high priority to have greater weight than normal")
	}
	if JobPriorityNormal.Weight() <= JobPriorityLow.Weight() {
		t.Fatalf("expected normal priority to have greater weight than low")
	}
	if JobPriority("invalid").Weight() != 0 {
		t.Fatalf("expected invalid priority to have zero weight")
	}
}

func TestJobScopeAndStepTerminalHelpers(t *testing.T) {
	scope := JobScope{}
	if !scope.IsEmpty() {
		t.Fatalf("expected empty scope")
	}

	fileID := 10
	scope.FileID = &fileID
	if scope.IsEmpty() {
		t.Fatalf("expected non-empty scope when file id is set")
	}

	step := Step{Status: StepStatusCompleted}
	if !step.IsTerminal() {
		t.Fatalf("expected completed step to be terminal")
	}

	step.Status = StepStatusRunning
	if step.IsTerminal() {
		t.Fatalf("expected running step to be non-terminal")
	}
}

func TestJobStatusIsTerminal(t *testing.T) {
	cases := map[JobStatus]bool{
		JobStatusQueued:      false,
		JobStatusRunning:     false,
		JobStatusPartialFail: true,
		JobStatusFailed:      true,
		JobStatusCompleted:   true,
		JobStatusCanceled:    true,
		JobStatus("unknown"): false,
	}
	for status, expectedTerminal := range cases {
		if status.IsTerminal() != expectedTerminal {
			t.Fatalf("status %q: expected terminal=%v", status, expectedTerminal)
		}
	}
}

func TestJobTypeIsRetryable(t *testing.T) {
	notRetryable := map[JobType]bool{
		JobTypeTakeoutImport: true, JobTypeRemoteFetch: true, JobTypeOllamaPull: true,
		JobTypeAIPlaylistCluster: true, JobTypeEmailSync: true, JobTypeVideoPlaylistRebuild: true,
	}
	for _, jobType := range AllJobTypes() {
		if got := jobType.IsRetryable(); got == notRetryable[jobType] {
			t.Fatalf("job type %s retryable=%v", jobType, got)
		}
	}
}
