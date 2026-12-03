package diary

import (
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"nas-go/api/pkg/utils"
)

func TestDiaryParsePaginationToDtoAndDurationBranch(t *testing.T) {
	now := time.Now()
	pagination := utils.PaginationResponse[DiaryModel]{
		Items: []DiaryModel{
			{
				ID:        1,
				Name:      "closed",
				StartTime: now.Add(-2 * time.Hour),
				EndTime:   sql.NullTime{Valid: true, Time: now.Add(-1 * time.Hour)},
			},
			{
				ID:        2,
				Name:      "open",
				StartTime: now.Add(-10 * time.Minute),
				EndTime:   sql.NullTime{Valid: false},
			},
		},
		Pagination: utils.Pagination{Page: 1, PageSize: 10},
	}

	dtoPage, err := ParsePaginationToDto(&pagination)
	if err != nil {
		t.Fatalf("expected ParsePaginationToDto success, got %v", err)
	}
	if len(dtoPage.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(dtoPage.Items))
	}
	if dtoPage.Items[0].Duration <= 0 || dtoPage.Items[1].Duration <= 0 {
		t.Fatalf("expected positive duration for both items")
	}
}

func TestDiaryItemExposesEndedAtNextToTheLegacyEndTime(t *testing.T) {
	startTime := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	endTime := time.Date(2026, 12, 3, 10, 30, 0, 0, time.UTC)
	cases := map[string]struct {
		model           DiaryModel
		expectedEndedAt any
	}{
		"in progress": {DiaryModel{ID: 1, Name: "a", StartTime: startTime}, nil},
		"ended": {
			DiaryModel{ID: 2, Name: "b", StartTime: startTime, EndTime: sql.NullTime{Time: endTime, Valid: true}},
			"2026-12-03T10:30:00Z",
		},
	}
	for caseName, testCase := range cases {
		t.Run(caseName, func(t *testing.T) {
			diaryDto, err := testCase.model.ToDto()
			if err != nil {
				t.Fatalf("to dto: %v", err)
			}
			encodedItem, err := json.Marshal(diaryDto)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decodedItem map[string]any
			if err := json.Unmarshal(encodedItem, &decodedItem); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			endedAt, hasEndedAt := decodedItem["ended_at"]
			if !hasEndedAt {
				t.Fatalf("ended_at missing from %s", encodedItem)
			}
			if endedAt != testCase.expectedEndedAt {
				t.Fatalf("ended_at = %v, want %v", endedAt, testCase.expectedEndedAt)
			}
			if _, hasLegacyEndTime := decodedItem["end_time"].(map[string]any); !hasLegacyEndTime {
				t.Fatalf("legacy end_time object missing from %s", encodedItem)
			}
		})
	}
}
