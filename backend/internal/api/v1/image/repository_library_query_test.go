package image

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

var unboundPlaceholderPattern = regexp.MustCompile(`@[0-9]`)

func TestBuildLibraryListQueryKeysetBindsOnlyPlaceholders(t *testing.T) {
	takenAt := time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
	takenFrom := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	query, arguments, err := buildLibraryListQuery(LibraryListQuery{
		Filter: LibraryFilter{
			NameQuery:   "50%_off'; DROP TABLE home_file;--",
			Categories:  []ClassificationCategory{ClassificationCategoryPhoto},
			OnlyStarred: true,
			Formats:     []string{".jpg"},
			TakenFrom:   &takenFrom,
			Camera:      "Canon EOS",
			Folder:      "/photos",
		},
		Sort:   LibrarySortTakenAt,
		Order:  LibrarySortOrderDesc,
		Cursor: &LibraryCursor{TakenAt: &takenAt, FileID: 5},
		Limit:  61,
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	if strings.Contains(query, "DROP TABLE") || unboundPlaceholderPattern.MatchString(query) {
		t.Fatalf("user text or unresolved placeholder leaked into SQL: %s", query)
	}
	for _, expected := range []string{"< ($8::timestamptz, $9)", "ORDER BY COALESCE(im.taken_at, '-infinity'::timestamptz) DESC, im.file_id DESC", "LIMIT $10", "hf.starred", "hf.deleted_at IS NULL"} {
		if !strings.Contains(query, expected) {
			t.Fatalf("expected %q in query:\n%s", expected, query)
		}
	}
	if strings.Contains(query, "OFFSET") {
		t.Fatalf("keyset query must not use OFFSET:\n%s", query)
	}
	if len(arguments) != 10 {
		t.Fatalf("expected 10 arguments, got %d: %v", len(arguments), arguments)
	}
	if arguments[1] != `%50\%\_off'; drop table home\_file;--%` {
		t.Fatalf("unexpected name pattern %v", arguments[1])
	}
}

func TestBuildLibraryListQueryOffsetOrderings(t *testing.T) {
	testCases := []struct {
		sort          LibrarySort
		order         LibrarySortOrder
		expectedOrder string
	}{
		{LibrarySortTakenAt, LibrarySortOrderAsc, "ORDER BY im.taken_at ASC NULLS LAST, im.file_id ASC"},
		{LibrarySortName, LibrarySortOrderAsc, "ORDER BY hf.name ASC, hf.id DESC"},
		{LibrarySortName, LibrarySortOrderDesc, "ORDER BY hf.name DESC, hf.id DESC"},
		{LibrarySortSize, LibrarySortOrderAsc, "ORDER BY hf.size ASC, hf.id DESC"},
		{LibrarySortSize, LibrarySortOrderDesc, "ORDER BY hf.size DESC, hf.id DESC"},
		{LibrarySortAddedAt, LibrarySortOrderDesc, "ORDER BY hf.created_at DESC, hf.id DESC"},
		{LibrarySortAddedAt, LibrarySortOrderAsc, "ORDER BY hf.created_at ASC, hf.id ASC"},
	}
	for _, testCase := range testCases {
		query, arguments, err := buildLibraryListQuery(LibraryListQuery{Sort: testCase.sort, Order: testCase.order, Limit: 10, Offset: 20})
		if err != nil {
			t.Fatalf("build: %v", err)
		}
		if !strings.Contains(query, testCase.expectedOrder) || !strings.Contains(query, "LIMIT $2 OFFSET $3") {
			t.Fatalf("unexpected query for %s/%s:\n%s", testCase.sort, testCase.order, query)
		}
		if len(arguments) != 3 || arguments[1] != 10 || arguments[2] != 20 {
			t.Fatalf("unexpected arguments %v", arguments)
		}
	}
}

func TestBuildLibraryListQueryUndatedCursorAndSeek(t *testing.T) {
	seekBefore := time.Date(2019, 5, 1, 0, 0, 0, 0, time.UTC)
	query, arguments, err := buildLibraryListQuery(LibraryListQuery{
		Sort:        LibrarySortTakenAt,
		Order:       LibrarySortOrderDesc,
		Cursor:      &LibraryCursor{FileID: 3},
		TakenBefore: &seekBefore,
		Limit:       5,
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	for _, expected := range []string{"< $2::timestamptz)", "< ($3::timestamptz, $4)", "LIMIT $5"} {
		if !strings.Contains(query, expected) {
			t.Fatalf("expected %q in query:\n%s", expected, query)
		}
	}
	if len(arguments) != 5 || arguments[2] != "-infinity" {
		t.Fatalf("unexpected arguments %v", arguments)
	}
}

func TestBuildLibraryListQueryRejectsUnknownSort(t *testing.T) {
	if _, _, err := buildLibraryListQuery(LibraryListQuery{Sort: "bogus", Order: LibrarySortOrderAsc}); err == nil {
		t.Fatal("expected error for unsupported sort")
	}
}

func TestBuildLibraryCountAndTimelineQueries(t *testing.T) {
	takenTo := time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
	filter := LibraryFilter{TakenTo: &takenTo}

	countQuery, countArguments := buildLibraryCountQuery(filter)
	if !strings.Contains(countQuery, "count(*)") || !strings.Contains(countQuery, "im.taken_at <= $2") || len(countArguments) != 2 {
		t.Fatalf("unexpected count query: %s %v", countQuery, countArguments)
	}

	timelineQuery, timelineArguments := buildLibraryTimelineQuery(filter)
	for _, expected := range []string{"GROUP BY 1, 2", "ORDER BY 1 DESC, 2 DESC", "im.taken_at IS NOT NULL", "im.taken_at <= $2"} {
		if !strings.Contains(timelineQuery, expected) {
			t.Fatalf("expected %q in timeline query:\n%s", expected, timelineQuery)
		}
	}
	if len(timelineArguments) != 2 {
		t.Fatalf("unexpected timeline arguments %v", timelineArguments)
	}
}

func TestBuildLibraryListQueryNewerThanListsOldestFirstAfterThePivot(t *testing.T) {
	takenAt := time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
	query, arguments, err := buildLibraryListQuery(LibraryListQuery{
		Sort:      LibrarySortTakenAt,
		Order:     LibrarySortOrderDesc,
		NewerThan: &LibraryCursor{TakenAt: &takenAt, FileID: 9},
		Limit:     4,
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	for _, expected := range []string{"> ($2::timestamptz, $3)", "ASC, im.file_id ASC", "LIMIT $4"} {
		if !strings.Contains(query, expected) {
			t.Fatalf("expected %q in query:\n%s", expected, query)
		}
	}
	if strings.Contains(query, "DESC") || len(arguments) != 4 || arguments[2] != 9 {
		t.Fatalf("unexpected query or arguments %v:\n%s", arguments, query)
	}
}

func TestBuildLibraryTextFilterShapes(t *testing.T) {
	testCases := []struct {
		label             string
		filter            LibraryFilter
		expectedFragments []string
		expectedArguments int
	}{
		{"name only", LibraryFilter{NameQuery: "car"}, []string{"kuranas_fold(hf.name) LIKE kuranas_fold($2)"}, 2},
		{"content only", LibraryFilter{ContentQuery: "car"}, []string{"kuranas_fold(im.ai_search_text) LIKE kuranas_fold($2)"}, 2},
		{"name or content uses union", LibraryFilter{NameQuery: "car", ContentQuery: "car"}, []string{"UNION", "kuranas_fold(name_match.name) LIKE kuranas_fold($2)", "kuranas_fold(content_match.ai_search_text) LIKE kuranas_fold($3)"}, 3},
		{"name and content", LibraryFilter{NameQuery: "car", ContentQuery: "red", MustMatchNameAndContent: true}, []string{"kuranas_fold(hf.name) LIKE kuranas_fold($2)", "kuranas_fold(im.ai_search_text) LIKE kuranas_fold($3)"}, 3},
	}
	for _, testCase := range testCases {
		query, arguments := buildLibraryCountQuery(testCase.filter)
		for _, fragment := range testCase.expectedFragments {
			if !strings.Contains(query, fragment) {
				t.Fatalf("%s: expected %q in query:\n%s", testCase.label, fragment, query)
			}
		}
		if len(arguments) != testCase.expectedArguments || unboundPlaceholderPattern.MatchString(query) {
			t.Fatalf("%s: unexpected arguments %v in query:\n%s", testCase.label, arguments, query)
		}
	}
}

func TestBuildLibraryFacetQueriesIgnoreTheirOwnFilter(t *testing.T) {
	filter := LibraryFilter{Camera: "Canon EOS", Formats: []string{".jpg"}, OnlyStarred: true}

	cameraQuery, cameraArguments := buildLibraryCameraFacetQuery(filter)
	for _, expected := range []string{"GROUP BY 1", "ORDER BY 2 DESC", "<> ''", "hf.format = ANY($2)", "LIMIT $3"} {
		if !strings.Contains(cameraQuery, expected) {
			t.Fatalf("expected %q in camera facet query:\n%s", expected, cameraQuery)
		}
	}
	if strings.Contains(cameraQuery, "NULLIF(im.model, '')) = $") {
		t.Fatalf("camera facet query must not filter by camera:\n%s", cameraQuery)
	}
	if len(cameraArguments) != 3 {
		t.Fatalf("unexpected camera arguments %v", cameraArguments)
	}

	formatQuery, formatArguments := buildLibraryFormatFacetQuery(filter)
	if !strings.Contains(formatQuery, "GROUP BY 1") || !strings.Contains(formatQuery, "NULLIF(im.model, '')) = $2") {
		t.Fatalf("unexpected format facet query:\n%s", formatQuery)
	}
	if strings.Contains(formatQuery, "hf.format = ANY($2)") || len(formatArguments) != 2 {
		t.Fatalf("format facet query must not filter by format:\n%s %v", formatQuery, formatArguments)
	}
}
