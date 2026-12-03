package jobs

import (
	"strings"

	"nas-go/api/internal/worker/job"
	"nas-go/api/pkg/i18n"
)

const (
	genericJobFailureKey  = "JOB_FAILED_REASON"
	unknownStepFailureKey = "JOB_STEP_FAILED_UNKNOWN"
	stepFailureKeyPrefix  = "JOB_STEP_FAILED_"
	failedStepStatus      = "failed"
)

func stepFailureReason(stepType string, rawLastError string) string {
	if rawLastError == "" {
		return ""
	}
	if !job.StepType(stepType).IsValid() {
		return i18n.GetMessage(unknownStepFailureKey)
	}
	return i18n.GetMessage(stepFailureKeyPrefix + strings.ToUpper(stepType))
}

func jobFailureReason(rawLastError string, stepModels []StepModel) string {
	if rawLastError == "" {
		return ""
	}
	for _, stepModel := range stepModels {
		if stepModel.Status == failedStepStatus && stepModel.LastError != "" {
			return stepFailureReason(stepModel.Type, stepModel.LastError)
		}
	}
	return i18n.GetMessage(genericJobFailureKey)
}
