package backup

import (
	"errors"
	"fmt"
	"time"

	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/api/v1/storagerunreport"
	"nas-go/api/internal/api/v1/trash"
	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagepath"
	"nas-go/api/internal/storagevolume"
	backupengine "nas-go/api/internal/worker/backup"
)

// ErrInvalidDestination flags a backup destination that is empty, relative or
// inside an indexed root (which would make the backup index itself).
var ErrInvalidDestination = errors.New("backup: invalid destination")

// ErrDestinationUnavailable flags a destination folder that does not exist or
// cannot be written, typically because its disk is not connected.
var ErrDestinationUnavailable = errors.New("backup: destination is unavailable")

type Service struct {
	repository  RepositoryInterface
	reports     storagerunreport.ReaderInterface
	jobEnqueuer JobEnqueuer
	clock       func() time.Time
	// listRoots is injectable for tests; production reads the live registry.
	listRoots       func() []backupengine.Root
	isRootAvailable func(rootPath string) bool
	areasProvider   storagepath.AreasProvider
}

// SetAreasProvider sets the source of storage areas checked for overlap on save.
func (s *Service) SetAreasProvider(provider storagepath.AreasProvider) {
	s.areasProvider = provider
}

// SetRunReportReader sets the source of the persisted run reports.
func (s *Service) SetRunReportReader(reader storagerunreport.ReaderInterface) {
	s.reports = reader
}

func (s *Service) now() time.Time {
	if s.clock == nil {
		return time.Now()
	}
	return s.clock()
}

func NewService(repository RepositoryInterface) *Service {
	return &Service{
		repository:      repository,
		clock:           time.Now,
		listRoots:       enabledRoots,
		isRootAvailable: isStorageRootAvailable,
	}
}

func isStorageRootAvailable(rootPath string) bool {
	return roots.IsAvailable(roots.Root{Path: rootPath})
}

func enabledRoots() []backupengine.Root {
	registered := roots.Enabled()
	list := make([]backupengine.Root, 0, len(registered))
	for _, root := range registered {
		list = append(list, backupengine.Root{Label: root.Label, Path: root.Path})
	}
	return list
}

func (s *Service) backedUpRootPaths() []string {
	rootPaths := []string{}
	for _, root := range s.listRoots() {
		if s.isRootAvailable(root.Path) {
			rootPaths = append(rootPaths, root.Path)
		}
	}
	return rootPaths
}

func (s *Service) loadSettings() (SettingsModel, error) {
	document, found, err := s.repository.GetSettingsDocument()
	if err != nil {
		return SettingsModel{}, err
	}
	if !found {
		return defaultSettings(), nil
	}
	return decodeSettings(document)
}

func (s *Service) GetSettings() (SettingsDto, error) {
	settings, err := s.loadSettings()
	if err != nil {
		return SettingsDto{}, err
	}
	return settings.toDto(), nil
}

func (s *Service) UpdateSettings(dto SettingsDto) (SettingsDto, error) {
	if err := dto.checkRanges(); err != nil {
		return SettingsDto{}, err
	}
	settings := dto.toModel()

	if settings.Enabled || settings.DestinationPath != "" {
		if err := s.validateDestinationPath(settings); err != nil {
			return SettingsDto{}, err
		}
	}
	if settings.Enabled {
		if err := storagevolume.Initialize(settings.DestinationPath); err != nil {
			return SettingsDto{}, fmt.Errorf("%w: %v", ErrDestinationUnavailable, err)
		}
	}

	document, err := encodeSettings(settings)
	if err != nil {
		return SettingsDto{}, err
	}
	if err := s.repository.UpsertSettingsDocument(document); err != nil {
		return SettingsDto{}, err
	}
	return settings.toDto(), nil
}

func (s *Service) validateDestinationPath(settings SettingsModel) error {
	cleanPath, err := checkDestinationFolder(settings)
	if err != nil {
		return err
	}
	if err := storagepath.CheckNoOverlap(cleanPath, s.areasProvider, storagepath.AreaBackupDestination); err != nil {
		return err
	}
	if err := backupengine.ValidateDestination(cleanPath, s.listRoots()); err != nil {
		return ErrInvalidDestination
	}
	return nil
}

func checkDestinationFolder(settings SettingsModel) (string, error) {
	if settings.Enabled {
		return storagepath.CheckFolder(settings.DestinationPath)
	}
	return storagepath.CheckAbsolute(settings.DestinationPath)
}

func (s *Service) Status() (StatusDto, error) {
	settings, err := s.loadSettings()
	if err != nil {
		return StatusDto{}, err
	}

	status := StatusDto{Enabled: settings.Enabled}

	lastRun, found, err := s.repository.GetLastRun()
	if err != nil {
		return StatusDto{}, err
	}
	status.NextRunAt = settings.NextRunAt(lastRunPointer(lastRun, found), s.now())
	if found {
		status.HasRun = true
		status.Status = lastRun.Status
		status.JobID = &lastRun.JobID
		status.StartedAt = lastRun.StartedAt
		status.EndedAt = lastRun.EndedAt
		status.LastError = jobs.JobFailureReason(lastRun.LastError, nil)
	}
	return status, nil
}

func lastRunPointer(lastRun LastRunModel, isFound bool) *LastRunModel {
	if !isFound {
		return nil
	}
	return &lastRun
}

// LastRunReport returns the persisted outcome of the latest backup run, with
// failure reasons translated.
func (s *Service) LastRunReport() (storagerunreport.LastRunReportDto, error) {
	if s.reports == nil {
		return storagerunreport.NewLastRunReportDto(storagerunreport.ReportModel{}, false), nil
	}
	report, isFound, err := s.reports.GetLastByKind(storagerunreport.RunKindBackup)
	if err != nil {
		return storagerunreport.LastRunReportDto{}, err
	}
	return storagerunreport.NewLastRunReportDto(report, isFound), nil
}

func (s *Service) Pending() (PendingDto, error) {
	pending, err := s.repository.CountPendingFiles(s.backedUpRootPaths())
	if err != nil {
		return PendingDto{}, err
	}
	return PendingDto{PendingFiles: pending}, nil
}

// RunOptions resolves the persisted settings into engine options for the
// backup_run step. The trash dir is always excluded from the copy.
func (s *Service) RunOptions() (bool, backupengine.Options, error) {
	settings, err := s.loadSettings()
	if err != nil {
		return false, backupengine.Options{}, err
	}
	if !settings.Enabled || settings.DestinationPath == "" {
		return false, backupengine.Options{}, nil
	}

	rootList := s.listRoots()
	if err := backupengine.ValidateDestination(settings.DestinationPath, rootList); err != nil {
		return false, backupengine.Options{}, err
	}

	coldFiles, err := s.repository.ListColdFiles()
	if err != nil {
		return false, backupengine.Options{}, err
	}

	return true, backupengine.Options{
		Roots:         rootList,
		ColdFiles:     coldFiles,
		Destination:   settings.DestinationPath,
		RetentionDays: settings.RetentionDays,
		SkipDirNames:  []string{trash.DirName},
		Stamp:         s.repository.StampLastBackup,
	}, nil
}

// NextRunDue tells the scheduler whether to enqueue a backup_run now: the
// feature is on, no run is in flight, and the last run is older than the
// configured interval.
func (s *Service) NextRunDue(now time.Time) (bool, error) {
	settings, err := s.loadSettings()
	if err != nil {
		return false, err
	}

	lastRun, found, err := s.repository.GetLastRun()
	if err != nil {
		return false, err
	}
	if found && (lastRun.Status == "queued" || lastRun.Status == "running") {
		return false, nil
	}

	nextRunAt := settings.NextRunAt(lastRunPointer(lastRun, found), now)
	return nextRunAt != nil && !now.Before(*nextRunAt), nil
}
