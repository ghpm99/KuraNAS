package jobs

import (
	"path/filepath"
	"strings"

	"nas-go/api/internal/roots"
	"nas-go/api/internal/worker/job"
	"nas-go/api/pkg/i18n"
)

const unknownJobTypeLabelKey = "JOB_TYPE_UNKNOWN"
const unknownStepTypeLabelKey = "JOB_STEP_TYPE_UNKNOWN"

// JobTypeLabel returns the translated label of a job type, or the generic task label for an unknown type.
func JobTypeLabel(jobType string) string {
	parsedType := job.JobType(jobType)
	if !parsedType.IsValid() {
		return i18n.GetMessage(unknownJobTypeLabelKey)
	}
	return i18n.GetMessage("JOB_TYPE_" + strings.ToUpper(jobType))
}

// StepTypeLabel returns the translated label of a job step type, or the generic step label for an unknown type.
func StepTypeLabel(stepType string) string {
	if !job.StepType(stepType).IsValid() {
		return i18n.GetMessage(unknownStepTypeLabelKey)
	}
	return i18n.GetMessage("JOB_STEP_TYPE_" + strings.ToUpper(stepType))
}

func isJobRetryable(jobType string, status string) bool {
	return job.JobStatus(status) == job.JobStatusFailed && job.JobType(jobType).IsRetryable()
}

func jobTargetLabel(scope JobScopeDto, folderPaths map[int]string) string {
	if reindexKey := scopeText(scope, "reindex_key"); reindexKey != "" {
		return reindexTargetLabel(reindexKey, folderPaths)
	}
	if rootPath := scopeText(scope, "root"); filepath.IsAbs(rootPath) {
		return rootLabelOrLastSegment(rootPath)
	}
	for _, textKey := range []string{"url", "file_name", "model"} {
		if text := scopeText(scope, textKey); text != "" {
			return text
		}
	}
	for _, pathKey := range []string{"path"} {
		if label := relativePathLabel(scopeText(scope, pathKey)); label != "" {
			return label
		}
	}
	return firstUploadPathLabel(scope)
}

func scopeText(scope JobScopeDto, key string) string {
	text, isText := scope[key].(string)
	if !isText {
		return ""
	}
	return strings.TrimSpace(text)
}

func firstUploadPathLabel(scope JobScopeDto) string {
	uploadPaths, isList := scope["paths"].([]any)
	if !isList || len(uploadPaths) == 0 {
		return ""
	}
	firstPath, isText := uploadPaths[0].(string)
	if !isText {
		return ""
	}
	return relativePathLabel(firstPath)
}

func relativePathLabel(path string) string {
	if !filepath.IsAbs(path) {
		return ""
	}
	return roots.ToRelativePath(path)
}
