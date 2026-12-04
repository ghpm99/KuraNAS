package tiering

import (
	"errors"
	"nas-go/api/internal/settingrange"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagepath"
	"nas-go/api/internal/storagevolume"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/i18n"
)

type fakeRepo struct {
	document   string
	hasDoc     bool
	upserted   []string
	demotions  []CandidateModel
	promotions []CandidateModel
	setCalls   []struct {
		id   int
		path string
	}
	lastRun    LastRunModel
	hasLastRun bool
	counts     TierCountsModel
	loadErr    error
	files      map[int]TieredFileModel
}

func (f *fakeRepo) GetDbContext() *database.DbContext { return nil }
func (f *fakeRepo) GetSettingsDocument() (string, bool, error) {
	return f.document, f.hasDoc, f.loadErr
}
func (f *fakeRepo) UpsertSettingsDocument(document string) error {
	f.upserted = append(f.upserted, document)
	return nil
}
func (f *fakeRepo) ListDemotionCandidates(minSizeBytes int64, idleBefore time.Time) ([]CandidateModel, error) {
	return f.demotions, nil
}
func (f *fakeRepo) ListPromotionCandidates(usedAfter time.Time) ([]CandidateModel, error) {
	return f.promotions, nil
}
func (f *fakeRepo) SetPhysicalPath(fileID int, physicalPath string) error {
	f.setCalls = append(f.setCalls, struct {
		id   int
		path string
	}{fileID, physicalPath})
	return nil
}
func (f *fakeRepo) GetLastRun() (LastRunModel, bool, error) { return f.lastRun, f.hasLastRun, nil }
func (f *fakeRepo) GetFileById(fileID int) (TieredFileModel, bool, error) {
	file, found := f.files[fileID]
	return file, found, f.loadErr
}
func (f *fakeRepo) GetTierCounts() (TierCountsModel, error) { return f.counts, nil }

func newTestService(repo RepositoryInterface) *Service {
	service := NewService(repo)
	service.listRoots = func() []roots.Root {
		return []roots.Root{{Label: "Casa", Path: "/mnt/dados", Enabled: true}}
	}
	return service
}

func TestGetSettingsDefaultsWhenAbsent(t *testing.T) {
	service := newTestService(&fakeRepo{})

	settings, err := service.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if settings.Enabled || settings.MinAgeDays != 90 || settings.IntervalHours != 24 || settings.MinSizeBytes != 1<<20 {
		t.Fatalf("unexpected defaults: %+v", settings)
	}
}

func TestUpdateSettingsRejectsInvalidPathWithSpecificReason(t *testing.T) {
	repo := &fakeRepo{}
	service := newTestService(repo)
	regularFile := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(regularFile, []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	cases := []struct {
		name     string
		dto      SettingsDto
		expected error
	}{
		{"empty", SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24, Enabled: true, ColdDirPath: ""}, storagepath.ErrPathEmpty},
		{"relative", SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24, Enabled: true, ColdDirPath: "relativo"}, storagepath.ErrPathRelative},
		{"missing", SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24, Enabled: true, ColdDirPath: "/mnt/dados/inexistente"}, storagepath.ErrPathMissing},
		{"not a directory", SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24, Enabled: true, ColdDirPath: regularFile}, storagepath.ErrPathNotDirectory},
		{"relative while disabled", SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24, Enabled: false, ColdDirPath: "relativo"}, storagepath.ErrPathRelative},
		{"inside an indexed root while disabled", SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24, Enabled: false, ColdDirPath: "/mnt/dados/pasta"}, ErrInvalidColdDir},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := service.UpdateSettings(testCase.dto); !errors.Is(err, testCase.expected) {
				t.Fatalf("expected %v, got %v", testCase.expected, err)
			}
		})
	}
	if len(repo.upserted) != 0 {
		t.Fatal("invalid settings must not be persisted")
	}
}

func TestUpdateSettingsRejectsOverlapWithOtherAreasInBothDirections(t *testing.T) {
	base := t.TempDir()
	rootPath := filepath.Join(base, "root")
	otherAreaPath := filepath.Join(base, "other")
	ownPath := filepath.Join(base, "own")
	for _, directory := range []string{rootPath, otherAreaPath, ownPath, filepath.Join(rootPath, "inner"), filepath.Join(otherAreaPath, "inner")} {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	repo := &fakeRepo{}
	service := newTestService(repo)
	service.SetAreasProvider(func() ([]storagepath.Area, error) {
		return []storagepath.Area{
			{Kind: storagepath.AreaStorageRoot, Path: rootPath, Label: "Casa"},
			{Kind: storagepath.AreaBackupDestination, Path: otherAreaPath},
			{Kind: storagepath.AreaColdTier, Path: ownPath},
		}, nil
	})

	cases := []struct {
		name         string
		candidate    string
		expectedKind storagepath.AreaKind
	}{
		{"inside a root", filepath.Join(rootPath, "inner"), storagepath.AreaStorageRoot},
		{"containing a root", base, storagepath.AreaStorageRoot},
		{"equal to the backup destination", otherAreaPath, storagepath.AreaBackupDestination},
		{"inside the backup destination", filepath.Join(otherAreaPath, "inner"), storagepath.AreaBackupDestination},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := service.UpdateSettings(SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24, Enabled: true, ColdDirPath: testCase.candidate})

			var overlap *storagepath.OverlapError
			if !errors.As(err, &overlap) || overlap.Area.Kind != testCase.expectedKind {
				t.Fatalf("expected overlap with %s, got %v", testCase.expectedKind, err)
			}
		})
	}
	if len(repo.upserted) != 0 {
		t.Fatal("conflicting settings must not be persisted")
	}

	if _, err := service.UpdateSettings(SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24, Enabled: true, ColdDirPath: ownPath}); err != nil {
		t.Fatalf("the feature's own previous path must not conflict with itself: %v", err)
	}
}

func TestUpdateSettingsPersistsValidConfig(t *testing.T) {
	repo := &fakeRepo{}
	service := newTestService(repo)

	coldDir := t.TempDir()
	settings, err := service.UpdateSettings(SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24, Enabled: true, ColdDirPath: coldDir})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if settings.MinAgeDays != 90 || settings.IntervalHours != 24 {
		t.Fatalf("submitted values not persisted: %+v", settings)
	}
	if len(repo.upserted) != 1 {
		t.Fatalf("expected 1 upsert, got %d", len(repo.upserted))
	}
	if !storagevolume.IsPresent(coldDir) {
		t.Fatal("saving enabled settings must write the volume marker")
	}
	if _, err := service.UpdateSettings(SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24, Enabled: false}); err != nil {
		t.Fatalf("disable: %v", err)
	}
}

func TestUpdateSettingsRejectsMissingColdDirWithoutCreatingIt(t *testing.T) {
	repo := &fakeRepo{}
	service := newTestService(repo)
	missingColdDir := filepath.Join(t.TempDir(), "unmounted")

	_, err := service.UpdateSettings(SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24, Enabled: true, ColdDirPath: missingColdDir})

	if !errors.Is(err, storagepath.ErrPathMissing) {
		t.Fatalf("expected storagepath.ErrPathMissing, got %v", err)
	}
	if _, statErr := os.Stat(missingColdDir); !os.IsNotExist(statErr) {
		t.Fatal("the cold dir must not be created")
	}
	if len(repo.upserted) != 0 {
		t.Fatal("nothing may be persisted")
	}
}

func TestStatusAndUsage(t *testing.T) {
	started := time.Now().Add(-time.Hour)
	repo := &fakeRepo{
		document:   `{"enabled":true,"cold_dir_path":"/mnt/cold"}`,
		hasDoc:     true,
		hasLastRun: true,
		lastRun:    LastRunModel{JobID: 3, Status: "completed", CreatedAt: started, StartedAt: &started},
		counts:     TierCountsModel{HotFiles: 10, HotBytes: 1000, ColdFiles: 4, ColdBytes: 400},
	}
	service := newTestService(repo)

	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !status.Enabled || !status.HasRun || status.Status != "completed" || status.StartedAt == nil || status.JobID == nil || *status.JobID != 3 {
		t.Fatalf("unexpected status: %+v", status)
	}

	usage, err := service.Usage()
	if err != nil || usage.HotFiles != 10 || usage.ColdBytes != 400 {
		t.Fatalf("unexpected usage: %+v %v", usage, err)
	}
}

func TestMigrationPlanDisabledWithoutConfig(t *testing.T) {
	service := newTestService(&fakeRepo{})

	enabled, _, _, _, err := service.MigrationPlan(time.Now())
	if err != nil || enabled {
		t.Fatalf("expected disabled, got enabled=%v err=%v", enabled, err)
	}
}

func TestMigrationPlanBuildsColdPaths(t *testing.T) {
	mountedRoot := t.TempDir()
	if err := storagevolume.InitializeRoot(mountedRoot); err != nil {
		t.Fatal(err)
	}
	roots.Set([]roots.Root{{Label: "Casa", Path: mountedRoot, Enabled: true}})
	defer roots.Reset()

	repo := &fakeRepo{
		document: `{"enabled":true,"cold_dir_path":"/mnt/cold","min_age_days":30}`,
		hasDoc:   true,
		demotions: []CandidateModel{
			{FileID: 1, LogicalPath: mountedRoot + "/Documentos/a.txt", Size: 5 << 20},
			{FileID: 2, LogicalPath: "/elsewhere/b.txt", Size: 9 << 20},
		},
		promotions: []CandidateModel{
			{FileID: 7, LogicalPath: mountedRoot + "/c.txt", PhysicalPath: "/mnt/cold/Casa/c.txt"},
		},
	}
	service := newTestService(repo)

	enabled, coldDir, promotions, demotions, err := service.MigrationPlan(time.Now())
	if err != nil || !enabled {
		t.Fatalf("expected enabled plan, got %v %v", enabled, err)
	}
	if coldDir != "/mnt/cold" {
		t.Fatalf("unexpected coldDir %q", coldDir)
	}
	if len(demotions) != 1 || demotions[0].FileID != 1 {
		t.Fatalf("file outside a root must be skipped: %+v", demotions)
	}
	if demotions[0].ColdPath != "/mnt/cold/Casa/Documentos/a.txt" {
		t.Fatalf("unexpected cold path %q", demotions[0].ColdPath)
	}
	if len(promotions) != 1 || promotions[0].ColdPath != "/mnt/cold/Casa/c.txt" {
		t.Fatalf("unexpected promotions: %+v", promotions)
	}
}

func TestMigrationPlanSkipsFilesOfUnavailableRoot(t *testing.T) {
	unmountedRoot := t.TempDir()
	roots.Set([]roots.Root{{Label: "Externo", Path: unmountedRoot, Enabled: true}})
	defer roots.Reset()

	repo := &fakeRepo{
		document: `{"enabled":true,"cold_dir_path":"/mnt/cold","min_age_days":30}`,
		hasDoc:   true,
		demotions: []CandidateModel{
			{FileID: 1, LogicalPath: unmountedRoot + "/a.txt", Size: 5 << 20},
		},
		promotions: []CandidateModel{
			{FileID: 7, LogicalPath: unmountedRoot + "/c.txt", PhysicalPath: "/mnt/cold/Externo/c.txt"},
		},
	}
	service := newTestService(repo)

	enabled, _, promotions, demotions, err := service.MigrationPlan(time.Now())
	if err != nil || !enabled {
		t.Fatalf("expected enabled plan, got %v %v", enabled, err)
	}
	if len(promotions) != 0 || len(demotions) != 0 {
		t.Fatalf("unavailable root must yield no work: %+v %+v", promotions, demotions)
	}
}

func TestSetPhysicalPathDelegates(t *testing.T) {
	repo := &fakeRepo{}
	service := newTestService(repo)

	if err := service.SetPhysicalPath(5, "/mnt/cold/x"); err != nil {
		t.Fatalf("SetPhysicalPath: %v", err)
	}
	if len(repo.setCalls) != 1 || repo.setCalls[0].id != 5 || repo.setCalls[0].path != "/mnt/cold/x" {
		t.Fatalf("not delegated: %+v", repo.setCalls)
	}
}

func TestNextRunDue(t *testing.T) {
	now := time.Now()
	enabledDoc := `{"enabled":true,"cold_dir_path":"/mnt/cold","interval_hours":24}`

	cases := []struct {
		name string
		repo *fakeRepo
		want bool
	}{
		{"disabled feature", &fakeRepo{}, false},
		{"never ran", &fakeRepo{document: enabledDoc, hasDoc: true}, true},
		{"run in flight", &fakeRepo{document: enabledDoc, hasDoc: true, hasLastRun: true,
			lastRun: LastRunModel{Status: "running", CreatedAt: now.Add(-48 * time.Hour)}}, false},
		{"recent run", &fakeRepo{document: enabledDoc, hasDoc: true, hasLastRun: true,
			lastRun: LastRunModel{Status: "completed", CreatedAt: now.Add(-time.Hour)}}, false},
		{"stale run", &fakeRepo{document: enabledDoc, hasDoc: true, hasLastRun: true,
			lastRun: LastRunModel{Status: "completed", CreatedAt: now.Add(-25 * time.Hour)}}, true},
	}

	for _, testCase := range cases {
		service := newTestService(testCase.repo)
		due, err := service.NextRunDue(now)
		if err != nil {
			t.Fatalf("%s: %v", testCase.name, err)
		}
		if due != testCase.want {
			t.Fatalf("%s: expected due=%v, got %v", testCase.name, testCase.want, due)
		}
	}
}

func TestStatusTranslatesRawLastError(t *testing.T) {
	rawError := "open /srv/data: permission denied"
	repo := &fakeRepo{
		document:   `{"enabled":true}`,
		hasDoc:     true,
		hasLastRun: true,
		lastRun:    LastRunModel{JobID: 4, Status: "failed", LastError: rawError},
	}

	status, err := newTestService(repo).Status()
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if status.LastError != i18n.GetMessage("JOB_FAILED_REASON") || strings.Contains(status.LastError, rawError) {
		t.Fatalf("expected translated reason, got %q", status.LastError)
	}
}

func TestStatusKeepsEmptyLastErrorEmpty(t *testing.T) {
	repo := &fakeRepo{
		document:   `{"enabled":true}`,
		hasDoc:     true,
		hasLastRun: true,
		lastRun:    LastRunModel{JobID: 5, Status: "completed"},
	}

	status, err := newTestService(repo).Status()
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if status.LastError != "" {
		t.Fatalf("expected empty last error, got %q", status.LastError)
	}
}

func TestUpdateSettingsRejectsOutOfRangeNumbersNamingTheField(t *testing.T) {
	repo := &fakeRepo{}
	service := newTestService(repo)
	valid := SettingsDto{MinAgeDays: 90, MinSizeBytes: 1048576, IntervalHours: 24}

	testCases := []struct {
		label         string
		mutate        func(dto *SettingsDto)
		expectedField string
	}{
		{"zero age", func(dto *SettingsDto) { dto.MinAgeDays = 0 }, "min_age_days"},
		{"negative size", func(dto *SettingsDto) { dto.MinSizeBytes = -1 }, "min_size_bytes"},
		{"interval above a month", func(dto *SettingsDto) { dto.IntervalHours = 721 }, "interval_hours"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.label, func(t *testing.T) {
			candidate := valid
			testCase.mutate(&candidate)
			_, err := service.UpdateSettings(candidate)
			var rangeError *settingrange.RangeError
			if !errors.As(err, &rangeError) || rangeError.Field != testCase.expectedField {
				t.Fatalf("expected range error on %s, got %v", testCase.expectedField, err)
			}
		})
	}
	if len(repo.upserted) != 0 {
		t.Fatalf("invalid settings must not be persisted, got %d upserts", len(repo.upserted))
	}
}
