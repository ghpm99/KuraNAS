package analytics

import (
	"errors"
	"reflect"
	"testing"
)

type retryLauncherFake struct {
	jobID                int
	err                  error
	calls                int
	capturedRequested    string
	capturedFileIDsStage map[string][]int
}

func (fake *retryLauncherFake) LaunchProcessingRetry(requestedStage string, fileIDsByStage map[string][]int) (int, error) {
	fake.calls++
	fake.capturedRequested = requestedStage
	fake.capturedFileIDsStage = fileIDsByStage
	return fake.jobID, fake.err
}

func TestServiceRetryFailedProcessingWithoutFailuresEnqueuesNothing(t *testing.T) {
	launcher := &retryLauncherFake{jobID: 9}
	service := NewServiceWithProcessingRetry(&repositoryStub{}, nil, nil, launcher)

	retry, err := service.RetryFailedProcessing("")

	if err != nil || retry.JobID != nil {
		t.Fatalf("expected nil job id and no error, got %+v %v", retry, err)
	}
	if launcher.calls != 0 {
		t.Fatalf("launcher must not be called, got %d calls", launcher.calls)
	}
}

func TestServiceRetryFailedProcessingEnqueuesFailedFilesByStage(t *testing.T) {
	launcher := &retryLauncherFake{jobID: 42}
	repository := &repositoryStub{failedFileStages: []FailedFileStageModel{
		{FileID: 1, Stage: ProcessingStageMetadata},
		{FileID: 2, Stage: ProcessingStageMetadata},
		{FileID: 2, Stage: ProcessingStageThumbnail},
	}}
	service := NewServiceWithProcessingRetry(repository, nil, nil, launcher)

	retry, err := service.RetryFailedProcessing("")

	if err != nil || retry.JobID == nil || *retry.JobID != 42 {
		t.Fatalf("unexpected result %+v %v", retry, err)
	}
	expected := map[string][]int{"metadata": {1, 2}, "thumbnail": {2}}
	if !reflect.DeepEqual(launcher.capturedFileIDsStage, expected) {
		t.Fatalf("expected %v, got %v", expected, launcher.capturedFileIDsStage)
	}
}

func TestServiceRetryFailedProcessingPassesStageFilter(t *testing.T) {
	launcher := &retryLauncherFake{jobID: 1}
	repository := &repositoryStub{failedFileStages: []FailedFileStageModel{{FileID: 5, Stage: ProcessingStageThumbnail}}}
	service := NewServiceWithProcessingRetry(repository, nil, nil, launcher)

	if _, err := service.RetryFailedProcessing(ProcessingStageThumbnail); err != nil {
		t.Fatal(err)
	}
	if repository.capturedRetryStage != ProcessingStageThumbnail || launcher.capturedRequested != "thumbnail" {
		t.Fatalf("stage not propagated: %q %q", repository.capturedRetryStage, launcher.capturedRequested)
	}
}

func TestServiceRetryFailedProcessingRejectsInvalidStage(t *testing.T) {
	launcher := &retryLauncherFake{}
	service := NewServiceWithProcessingRetry(&repositoryStub{}, nil, nil, launcher)

	_, err := service.RetryFailedProcessing("bogus")

	if !errors.Is(err, ErrInvalidProcessingStage) || launcher.calls != 0 {
		t.Fatalf("expected validation error without launch, got %v (%d calls)", err, launcher.calls)
	}
}

func TestServiceRetryFailedProcessingPropagatesLauncherError(t *testing.T) {
	launchErr := errors.New("queue down")
	repository := &repositoryStub{failedFileStages: []FailedFileStageModel{{FileID: 1, Stage: ProcessingStageChecksum}}}
	service := NewServiceWithProcessingRetry(repository, nil, nil, &retryLauncherFake{err: launchErr})

	retry, err := service.RetryFailedProcessing("")

	if !errors.Is(err, launchErr) || retry.JobID != nil {
		t.Fatalf("expected launcher error, got %+v %v", retry, err)
	}
}

func TestServiceRetryFailedProcessingWithoutLauncherFails(t *testing.T) {
	service := NewService(&repositoryStub{}, nil, nil)

	if _, err := service.RetryFailedProcessing(""); !errors.Is(err, ErrProcessingRetryUnavailable) {
		t.Fatalf("expected unavailable error, got %v", err)
	}
}

func (stub *repositoryStub) GetFailedFileStages(stage ProcessingStage) ([]FailedFileStageModel, error) {
	stub.capturedRetryStage = stage
	return stub.failedFileStages, stub.err
}
