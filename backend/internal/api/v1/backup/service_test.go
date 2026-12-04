package backup

import (
	"errors"
	"nas-go/api/internal/settingrange"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/trash"
	"nas-go/api/internal/storagepath"
	"nas-go/api/internal/storagevolume"
	backupengine "nas-go/api/internal/worker/backup"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/i18n"
)

type fakeRepo struct {
	document   string
	hasDoc     bool
	upserted   []string
	pending    int
	lastRun    LastRunModel
	hasLastRun bool
	stamps     []string
	loadErr    error
	coldFiles  []backupengine.ColdFile

	pendingRootPaths []string
}

func (f *fakeRepo) GetDbContext() *database.DbContext { return nil }
func (f *fakeRepo) GetSettingsDocument() (string, bool, error) {
	return f.document, f.hasDoc, f.loadErr
}
func (f *fakeRepo) UpsertSettingsDocument(document string) error {
	f.upserted = append(f.upserted, document)
	return nil
}
func (f *fakeRepo) CountPendingFiles(rootPaths []string) (int, error) {
	f.pendingRootPaths = rootPaths
	return f.pending, nil
}
func (f *fakeRepo) GetLastRun() (LastRunModel, bool, error) {
	return f.lastRun, f.hasLastRun, nil
}
func (f *fakeRepo) StampLastBackup(path string, at time.Time) error {
	f.stamps = append(f.stamps, path)
	return nil
}

func (f *fakeRepo) ListColdFiles() ([]backupengine.ColdFile, error) {
	return f.coldFiles, nil
}

func newTestService(repo RepositoryInterface) *Service {
	service := NewService(repo)
	service.listRoots = func() []backupengine.Root {
		return []backupengine.Root{{Label: "Casa", Path: "/mnt/dados"}}
	}
	return service
}

func TestGetSettingsDefaultsWhenAbsent(t *testing.T) {
	service := newTestService(&fakeRepo{})

	settings, err := service.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if settings.Enabled || settings.RetentionDays != 30 || settings.IntervalHours != 24 {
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
		{"empty", SettingsDto{RetentionDays: 30, IntervalHours: 24, Enabled: true, DestinationPath: ""}, storagepath.ErrPathEmpty},
		{"relative", SettingsDto{RetentionDays: 30, IntervalHours: 24, Enabled: true, DestinationPath: "relativo"}, storagepath.ErrPathRelative},
		{"missing", SettingsDto{RetentionDays: 30, IntervalHours: 24, Enabled: true, DestinationPath: "/mnt/dados/inexistente"}, storagepath.ErrPathMissing},
		{"not a directory", SettingsDto{RetentionDays: 30, IntervalHours: 24, Enabled: true, DestinationPath: regularFile}, storagepath.ErrPathNotDirectory},
		{"relative while disabled", SettingsDto{RetentionDays: 30, IntervalHours: 24, Enabled: false, DestinationPath: "relativo"}, storagepath.ErrPathRelative},
		{"inside an indexed root while disabled", SettingsDto{RetentionDays: 30, IntervalHours: 24, Enabled: false, DestinationPath: "/mnt/dados/pasta"}, ErrInvalidDestination},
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
			{Kind: storagepath.AreaColdTier, Path: otherAreaPath},
			{Kind: storagepath.AreaBackupDestination, Path: ownPath},
		}, nil
	})

	cases := []struct {
		name         string
		candidate    string
		expectedKind storagepath.AreaKind
	}{
		{"inside a root", filepath.Join(rootPath, "inner"), storagepath.AreaStorageRoot},
		{"containing a root", base, storagepath.AreaStorageRoot},
		{"equal to the cold tier", otherAreaPath, storagepath.AreaColdTier},
		{"inside the cold tier", filepath.Join(otherAreaPath, "inner"), storagepath.AreaColdTier},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := service.UpdateSettings(SettingsDto{RetentionDays: 30, IntervalHours: 24, Enabled: true, DestinationPath: testCase.candidate})

			var overlap *storagepath.OverlapError
			if !errors.As(err, &overlap) || overlap.Area.Kind != testCase.expectedKind {
				t.Fatalf("expected overlap with %s, got %v", testCase.expectedKind, err)
			}
		})
	}
	if len(repo.upserted) != 0 {
		t.Fatal("conflicting settings must not be persisted")
	}

	if _, err := service.UpdateSettings(SettingsDto{RetentionDays: 30, IntervalHours: 24, Enabled: true, DestinationPath: ownPath}); err != nil {
		t.Fatalf("the feature's own previous path must not conflict with itself: %v", err)
	}
}

func TestUpdateSettingsPersistsValidConfig(t *testing.T) {
	repo := &fakeRepo{}
	service := newTestService(repo)

	destination := t.TempDir()
	settings, err := service.UpdateSettings(SettingsDto{
		Enabled:         true,
		DestinationPath: destination,
		RetentionDays:   30,
		IntervalHours:   24,
	})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if settings.RetentionDays != 30 || settings.IntervalHours != 24 {
		t.Fatalf("submitted values not persisted: %+v", settings)
	}
	if len(repo.upserted) != 1 {
		t.Fatalf("expected 1 upsert, got %d", len(repo.upserted))
	}

	if !storagevolume.IsPresent(destination) {
		t.Fatal("saving enabled settings must write the volume marker")
	}
	if _, err := service.UpdateSettings(SettingsDto{RetentionDays: 30, IntervalHours: 24, Enabled: false}); err != nil {
		t.Fatalf("disable: %v", err)
	}
}

func TestUpdateSettingsRejectsMissingDestinationWithoutCreatingIt(t *testing.T) {
	repo := &fakeRepo{}
	service := newTestService(repo)
	missingDestination := filepath.Join(t.TempDir(), "unmounted")

	_, err := service.UpdateSettings(SettingsDto{RetentionDays: 30, IntervalHours: 24, Enabled: true, DestinationPath: missingDestination})

	if !errors.Is(err, storagepath.ErrPathMissing) {
		t.Fatalf("expected storagepath.ErrPathMissing, got %v", err)
	}
	if _, statErr := os.Stat(missingDestination); !os.IsNotExist(statErr) {
		t.Fatal("the destination must not be created")
	}
	if len(repo.upserted) != 0 {
		t.Fatal("nothing may be persisted")
	}
}

func TestStatusAndPending(t *testing.T) {
	started := time.Now().Add(-time.Hour)
	repo := &fakeRepo{
		document:   `{"enabled":true,"destination_path":"/mnt/backup"}`,
		hasDoc:     true,
		pending:    12,
		hasLastRun: true,
		lastRun:    LastRunModel{JobID: 3, Status: "completed", CreatedAt: started, StartedAt: &started},
	}
	service := newTestService(repo)

	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !status.Enabled || !status.HasRun || status.Status != "completed" || status.StartedAt == nil || status.JobID == nil || *status.JobID != 3 {
		t.Fatalf("unexpected status: %+v", status)
	}

	pending, err := service.Pending()
	if err != nil || pending.PendingFiles != 12 {
		t.Fatalf("unexpected pending: %+v %v", pending, err)
	}
}

func TestRunOptionsDisabledWithoutConfig(t *testing.T) {
	service := newTestService(&fakeRepo{})

	enabled, _, err := service.RunOptions()
	if err != nil || enabled {
		t.Fatalf("expected disabled, got enabled=%v err=%v", enabled, err)
	}
}

func TestRunOptionsBuildsEngineOptions(t *testing.T) {
	repo := &fakeRepo{
		document: `{"enabled":true,"destination_path":"/mnt/backup","retention_days":7}`,
		hasDoc:   true,
	}
	service := newTestService(repo)

	enabled, opts, err := service.RunOptions()
	if err != nil || !enabled {
		t.Fatalf("expected enabled, got %v %v", enabled, err)
	}
	if opts.Destination != "/mnt/backup" || opts.RetentionDays != 7 || len(opts.Roots) != 1 {
		t.Fatalf("unexpected options: %+v", opts)
	}
	if len(opts.SkipDirNames) != 1 || opts.SkipDirNames[0] != trash.DirName {
		t.Fatalf("trash dir must be excluded: %v", opts.SkipDirNames)
	}

	if err := opts.Stamp("/mnt/dados/a.txt", time.Now()); err != nil {
		t.Fatalf("stamp: %v", err)
	}
	if len(repo.stamps) != 1 || repo.stamps[0] != "/mnt/dados/a.txt" {
		t.Fatalf("stamp not wired to repository: %v", repo.stamps)
	}
}

func TestRunOptionsCarriesColdFiles(t *testing.T) {
	coldFiles := []backupengine.ColdFile{{LogicalPath: "/mnt/dados/a.mkv", PhysicalPath: "/mnt/frio/a.mkv"}}
	repo := &fakeRepo{
		document:  `{"enabled":true,"destination_path":"/mnt/backup"}`,
		hasDoc:    true,
		coldFiles: coldFiles,
	}

	_, opts, err := newTestService(repo).RunOptions()
	if err != nil {
		t.Fatalf("RunOptions: %v", err)
	}
	if len(opts.ColdFiles) != 1 || opts.ColdFiles[0] != coldFiles[0] {
		t.Fatalf("cold files not forwarded to the engine: %+v", opts.ColdFiles)
	}
}

func TestNextRunDue(t *testing.T) {
	now := time.Now()
	enabledDoc := `{"enabled":true,"destination_path":"/mnt/backup","interval_hours":24}`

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

	_, retentionErr := service.UpdateSettings(SettingsDto{RetentionDays: 0, IntervalHours: 24})
	_, intervalErr := service.UpdateSettings(SettingsDto{RetentionDays: 30, IntervalHours: -3})

	var rangeError *settingrange.RangeError
	if !errors.As(retentionErr, &rangeError) || rangeError.Field != "retention_days" {
		t.Fatalf("expected retention_days range error, got %v", retentionErr)
	}
	if !errors.As(intervalErr, &rangeError) || rangeError.Field != "interval_hours" {
		t.Fatalf("expected interval_hours range error, got %v", intervalErr)
	}
	if len(repo.upserted) != 0 {
		t.Fatalf("invalid settings must not be persisted, got %d upserts", len(repo.upserted))
	}
}

func TestPendingCountsOnlyEnabledAvailableRoots(t *testing.T) {
	repo := &fakeRepo{pending: 7}
	service := NewService(repo)
	service.listRoots = func() []backupengine.Root {
		return []backupengine.Root{{Label: "Casa", Path: "/mnt/dados"}, {Label: "Externo", Path: "/mnt/externo"}}
	}
	service.isRootAvailable = func(rootPath string) bool { return rootPath == "/mnt/dados" }

	pending, err := service.Pending()

	if err != nil || pending.PendingFiles != 7 {
		t.Fatalf("pending=%+v err=%v", pending, err)
	}
	if len(repo.pendingRootPaths) != 1 || repo.pendingRootPaths[0] != "/mnt/dados" {
		t.Fatalf("expected only the available root, got %v", repo.pendingRootPaths)
	}
}
