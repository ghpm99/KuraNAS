package jobs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nas-go/api/internal/roots"
	"nas-go/api/internal/worker/job"
	"nas-go/api/pkg/i18n"
)

func TestJobTypeLabelExistsForEveryJobType(t *testing.T) {
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("load translations: %v", err)
	}
	for _, jobType := range job.AllJobTypes() {
		key := "JOB_TYPE_" + strings.ToUpper(string(jobType))
		label := JobTypeLabel(string(jobType))
		if label == key || label == string(jobType) || label == "" {
			t.Fatalf("job type %s has no translated label (got %q)", jobType, label)
		}
	}
}

func TestJobTypeLabelFallsBackToGenericLabel(t *testing.T) {
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("load translations: %v", err)
	}
	label := JobTypeLabel("something_new")
	if label == "something_new" || label == unknownJobTypeLabelKey || label == "" {
		t.Fatalf("expected generic translated label, got %q", label)
	}
}

func TestJobTypeLabelKeysExistInBothLocales(t *testing.T) {
	for _, locale := range []string{"pt-BR", "en-US"} {
		catalog := readCatalog(t, locale)
		keys := []string{unknownJobTypeLabelKey}
		for _, jobType := range job.AllJobTypes() {
			keys = append(keys, "JOB_TYPE_"+strings.ToUpper(string(jobType)))
		}
		for _, key := range keys {
			if catalog[key] == "" {
				t.Fatalf("locale %s is missing key %s", locale, key)
			}
		}
	}
}

func TestAllJobTypesAreValid(t *testing.T) {
	for _, jobType := range job.AllJobTypes() {
		if !jobType.IsValid() {
			t.Fatalf("%s listed but not valid", jobType)
		}
	}
}

func TestIsJobRetryableMatrix(t *testing.T) {
	cases := []struct {
		name     string
		jobType  job.JobType
		status   job.JobStatus
		expected bool
	}{
		{"failed reindex", job.JobTypeReindexFolder, job.JobStatusFailed, true},
		{"failed backup", job.JobTypeBackupRun, job.JobStatusFailed, true},
		{"failed capture", job.JobTypeCaptureProcess, job.JobStatusFailed, true},
		{"failed remote fetch", job.JobTypeRemoteFetch, job.JobStatusFailed, false},
		{"failed takeout", job.JobTypeTakeoutImport, job.JobStatusFailed, false},
		{"completed reindex", job.JobTypeReindexFolder, job.JobStatusCompleted, false},
		{"partial fail reindex", job.JobTypeReindexFolder, job.JobStatusPartialFail, false},
		{"running backup", job.JobTypeBackupRun, job.JobStatusRunning, false},
		{"failed unknown type", job.JobType("bogus"), job.JobStatusFailed, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := isJobRetryable(string(testCase.jobType), string(testCase.status)); got != testCase.expected {
				t.Fatalf("expected %v, got %v", testCase.expected, got)
			}
		})
	}
}

func TestJobTargetLabel(t *testing.T) {
	roots.Set([]roots.Root{{ID: 1, Path: "/data", Label: "data", Enabled: true}})
	t.Cleanup(roots.Reset)

	cases := []struct {
		name     string
		scope    JobScopeDto
		expected string
	}{
		{"remote fetch url", JobScopeDto{"url": "https://example.com/v", "target": "/data/x"}, "https://example.com/v"},
		{"takeout file name", JobScopeDto{"file_name": "takeout-1.zip", "upload_id": "abc"}, "takeout-1.zip"},
		{"ollama model", JobScopeDto{"model": "llama3"}, "llama3"},
		{"absolute path made relative", JobScopeDto{"path": "/data/fotos/a.jpg"}, "/fotos/a.jpg"},
		{"unregistered root uses last segment", JobScopeDto{"root": "/data/fotos"}, "fotos"},
		{"upload paths first", JobScopeDto{"paths": []any{"/data/up/a.png", "/data/up/b.png"}}, "/up/a.png"},
		{"sentinel path", JobScopeDto{"path": "image_metadata_reconcile"}, ""},
		{"capture id only", JobScopeDto{"capture_id": 4}, ""},
		{"empty scope", JobScopeDto{}, ""},
		{"nil scope", nil, ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := jobTargetLabel(testCase.scope, nil); got != testCase.expected {
				t.Fatalf("expected %q, got %q", testCase.expected, got)
			}
		})
	}
}

func TestToJobDtoFillsPresentationFields(t *testing.T) {
	roots.Set([]roots.Root{{ID: 1, Path: "/data", Label: "data", Enabled: true}})
	t.Cleanup(roots.Reset)
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("load translations: %v", err)
	}

	dto, err := toJobDto(JobModel{ID: 1, Type: "fs_event", Status: "failed", Scope: []byte(`{"path":"/data/a/b.txt"}`)}, nil, nil, resultEntityIDs{})
	if err != nil {
		t.Fatalf("toJobDto: %v", err)
	}
	if dto.TypeLabel == "" || dto.TypeLabel == "fs_event" || dto.TargetLabel != "/a/b.txt" || !dto.Retryable {
		t.Fatalf("unexpected presentation fields: %+v", dto)
	}
}

func readCatalog(t *testing.T, locale string) map[string]string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "translations", locale+".json"))
	if err != nil {
		t.Fatalf("read %s catalog: %v", locale, err)
	}
	catalog := map[string]string{}
	if err := json.Unmarshal(content, &catalog); err != nil {
		t.Fatalf("decode %s catalog: %v", locale, err)
	}
	return catalog
}

func TestStepTypeLabelExistsForEveryStepType(t *testing.T) {
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("load translations: %v", err)
	}
	for _, stepType := range job.AllStepTypes() {
		key := "JOB_STEP_TYPE_" + strings.ToUpper(string(stepType))
		label := StepTypeLabel(string(stepType))
		if label == key || label == string(stepType) || label == "" {
			t.Fatalf("step type %s has no translated label (got %q)", stepType, label)
		}
	}
}

func TestStepTypeLabelFallsBackToGenericLabel(t *testing.T) {
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatalf("load translations: %v", err)
	}
	label := StepTypeLabel("something_new")
	if label == "something_new" || label == unknownStepTypeLabelKey || label == "" {
		t.Fatalf("expected generic translated label, got %q", label)
	}
}

func TestStepTypeLabelKeysExistInBothLocales(t *testing.T) {
	for _, locale := range []string{"pt-BR", "en-US"} {
		catalog := readCatalog(t, locale)
		keys := []string{unknownStepTypeLabelKey}
		for _, stepType := range job.AllStepTypes() {
			keys = append(keys, "JOB_STEP_TYPE_"+strings.ToUpper(string(stepType)))
		}
		for _, key := range keys {
			if catalog[key] == "" {
				t.Fatalf("locale %s is missing key %s", locale, key)
			}
		}
	}
}
