package jobs

import (
	"errors"
	"testing"
)

type resultEntityResolverSpy struct {
	takeoutImportsByJobID  map[int]int
	ingestDownloadsByJobID map[int]int
	takeoutBatches         [][]int
	ingestBatches          [][]int
	lookupError            error
}

func (spy *resultEntityResolverSpy) GetTakeoutImportIDsByJobIDs(jobIDs []int) (map[int]int, error) {
	spy.takeoutBatches = append(spy.takeoutBatches, jobIDs)
	return spy.takeoutImportsByJobID, spy.lookupError
}

func (spy *resultEntityResolverSpy) GetIngestDownloadIDsByJobIDs(jobIDs []int) (map[int]int, error) {
	spy.ingestBatches = append(spy.ingestBatches, jobIDs)
	return spy.ingestDownloadsByJobID, spy.lookupError
}

func resultTargetOf(t *testing.T, jobModel JobModel, entityIDs resultEntityIDs) (string, string, bool) {
	t.Helper()
	jobDto, err := toJobDto(jobModel, nil, nil, entityIDs)
	if err != nil {
		t.Fatalf("toJobDto: %v", err)
	}
	if jobDto.ResultTargetType == nil || jobDto.ResultTargetID == nil {
		if jobDto.ResultTargetType != nil || jobDto.ResultTargetID != nil {
			t.Fatalf("target type and id must be both set or both nil")
		}
		return "", "", false
	}
	return *jobDto.ResultTargetType, *jobDto.ResultTargetID, true
}

func TestJobResultTargetByJobType(t *testing.T) {
	entityIDs := resultEntityIDs{
		takeoutImportsByJobID:  map[int]int{1: 11},
		ingestDownloadsByJobID: map[int]int{2: 22},
	}
	cases := []struct {
		name         string
		jobModel     JobModel
		expectedType string
		expectedID   string
	}{
		{"takeout import", JobModel{ID: 1, Type: "takeout_import", Scope: []byte(`{}`)}, "takeout_import", "11"},
		{"remote fetch", JobModel{ID: 2, Type: "remote_fetch", Scope: []byte(`{}`)}, "ingest_download", "22"},
		{"capture process", JobModel{ID: 3, Type: "capture_process", Scope: []byte(`{"capture_id":33}`)}, "capture", "33"},
		{"backup run", JobModel{ID: 4, Type: "backup_run"}, "screen", "backup"},
		{"tier migration", JobModel{ID: 5, Type: "tier_migration"}, "screen", "tiering"},
		{"startup scan", JobModel{ID: 6, Type: "startup_scan"}, "screen", "indexing"},
		{"reindex folder", JobModel{ID: 7, Type: "reindex_folder", Scope: []byte(`{"reindex_key":"all"}`)}, "screen", "indexing"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			targetType, targetID, hasTarget := resultTargetOf(t, testCase.jobModel, entityIDs)
			if !hasTarget || targetType != testCase.expectedType || targetID != testCase.expectedID {
				t.Fatalf("expected %s/%s, got %s/%s (has=%v)", testCase.expectedType, testCase.expectedID, targetType, targetID, hasTarget)
			}
		})
	}
}

func TestJobResultTargetIsNilWhenThereIsNoDestination(t *testing.T) {
	cases := []struct {
		name     string
		jobModel JobModel
	}{
		{"fs event", JobModel{ID: 1, Type: "fs_event"}},
		{"upload process", JobModel{ID: 2, Type: "upload_process"}},
		{"email sync", JobModel{ID: 3, Type: "email_sync"}},
		{"takeout import without row", JobModel{ID: 4, Type: "takeout_import"}},
		{"remote fetch without row", JobModel{ID: 5, Type: "remote_fetch"}},
		{"capture without capture id", JobModel{ID: 6, Type: "capture_process", Scope: []byte(`{}`)}},
		{"unknown type", JobModel{ID: 7, Type: "something_else"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, _, hasTarget := resultTargetOf(t, testCase.jobModel, resultEntityIDs{}); hasTarget {
				t.Fatalf("expected no result target")
			}
		})
	}
}

func TestResolveResultEntityIDsQueriesOncePerKindPerPage(t *testing.T) {
	spy := &resultEntityResolverSpy{takeoutImportsByJobID: map[int]int{1: 10, 3: 30}, ingestDownloadsByJobID: map[int]int{2: 20}}
	service := &Service{ResultEntities: spy}

	entityIDs := service.resolveResultEntityIDs([]JobModel{
		{ID: 1, Type: "takeout_import"},
		{ID: 2, Type: "remote_fetch"},
		{ID: 3, Type: "takeout_import"},
		{ID: 4, Type: "backup_run"},
		{ID: 5, Type: "capture_process"},
	})

	if len(spy.takeoutBatches) != 1 || len(spy.takeoutBatches[0]) != 2 {
		t.Fatalf("expected one takeout batch of 2 jobs, got %v", spy.takeoutBatches)
	}
	if len(spy.ingestBatches) != 1 || len(spy.ingestBatches[0]) != 1 {
		t.Fatalf("expected one ingest batch of 1 job, got %v", spy.ingestBatches)
	}
	if entityIDs.takeoutImportsByJobID[3] != 30 || entityIDs.ingestDownloadsByJobID[2] != 20 {
		t.Fatalf("unexpected entity ids: %+v", entityIDs)
	}
}

func TestResolveResultEntityIDsSkipsLookupsWithoutMatchingJobs(t *testing.T) {
	spy := &resultEntityResolverSpy{}
	service := &Service{ResultEntities: spy}

	service.resolveResultEntityIDs([]JobModel{{ID: 1, Type: "backup_run"}, {ID: 2, Type: "capture_process"}})

	if len(spy.takeoutBatches) != 0 || len(spy.ingestBatches) != 0 {
		t.Fatalf("expected no lookups, got %v %v", spy.takeoutBatches, spy.ingestBatches)
	}
}

func TestResolveResultEntityIDsSurvivesLookupFailure(t *testing.T) {
	spy := &resultEntityResolverSpy{lookupError: errors.New("db down")}
	service := &Service{ResultEntities: spy}

	entityIDs := service.resolveResultEntityIDs([]JobModel{{ID: 1, Type: "takeout_import"}})

	if len(entityIDs.takeoutImportsByJobID) != 0 {
		t.Fatalf("expected no ids after failure, got %v", entityIDs.takeoutImportsByJobID)
	}
}

func TestResolveResultEntityIDsWithoutResolverReturnsEmpty(t *testing.T) {
	service := &Service{}
	entityIDs := service.resolveResultEntityIDs([]JobModel{{ID: 1, Type: "takeout_import"}})
	if len(entityIDs.takeoutImportsByJobID) != 0 {
		t.Fatalf("expected empty ids")
	}
}
