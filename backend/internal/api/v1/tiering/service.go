package tiering

import (
	"errors"
	"fmt"
	"log"
	"time"

	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/api/v1/storagerunreport"
	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagepath"
	"nas-go/api/internal/storagevolume"
	tieringengine "nas-go/api/internal/worker/tiering"
	"nas-go/api/pkg/diskspace"
)

// ErrInvalidColdDir flags a cold directory that is empty, relative or inside an
// indexed root (which would make the scanner index the cold copies).
var ErrInvalidColdDir = errors.New("tiering: invalid cold directory")

// ErrColdDirUnavailable flags a cold directory that does not exist or cannot be
// written, typically because the cold disk is not connected.
var ErrColdDirUnavailable = errors.New("tiering: cold directory is unavailable")

type Service struct {
	repository     RepositoryInterface
	reports        storagerunreport.ReaderInterface
	clock          func() time.Time
	listRoots      func() []roots.Root
	promote        func(promotion tieringengine.Promotion, setPhysical tieringengine.SetPhysicalPath) error
	availableBytes func(path string) (int64, error)
	areasProvider  storagepath.AreasProvider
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
		repository:     repository,
		clock:          time.Now,
		listRoots:      roots.Enabled,
		promote:        tieringengine.Promote,
		availableBytes: diskspace.AvailableBytesAt,
	}
}

func (s *Service) rootPaths() []string {
	registered := s.listRoots()
	paths := make([]string, 0, len(registered))
	for _, root := range registered {
		paths = append(paths, root.Path)
	}
	return paths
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

	if settings.Enabled || settings.ColdDirPath != "" {
		if err := s.validateColdDirPath(settings); err != nil {
			return SettingsDto{}, err
		}
	}
	if settings.Enabled {
		if err := storagevolume.Initialize(settings.ColdDirPath); err != nil {
			return SettingsDto{}, fmt.Errorf("%w: %v", ErrColdDirUnavailable, err)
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

func (s *Service) validateColdDirPath(settings SettingsModel) error {
	cleanPath, err := checkColdDirFolder(settings)
	if err != nil {
		return err
	}
	if err := storagepath.CheckNoOverlap(cleanPath, s.areasProvider, storagepath.AreaColdTier); err != nil {
		return err
	}
	if err := tieringengine.ValidateColdDir(cleanPath, s.rootPaths()); err != nil {
		return ErrInvalidColdDir
	}
	return nil
}

func checkColdDirFolder(settings SettingsModel) (string, error) {
	if settings.Enabled {
		return storagepath.CheckFolder(settings.ColdDirPath)
	}
	return storagepath.CheckAbsolute(settings.ColdDirPath)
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

// LastRunReport returns the persisted outcome of the latest tier migration,
// with failure reasons translated.
func (s *Service) LastRunReport() (storagerunreport.LastRunReportDto, error) {
	if s.reports == nil {
		return storagerunreport.NewLastRunReportDto(storagerunreport.ReportModel{}, false), nil
	}
	report, isFound, err := s.reports.GetLastByKind(storagerunreport.RunKindTiering)
	if err != nil {
		return storagerunreport.LastRunReportDto{}, err
	}
	return storagerunreport.NewLastRunReportDto(report, isFound), nil
}

func (s *Service) Usage() (TierUsageDto, error) {
	counts, err := s.repository.GetTierCounts()
	if err != nil {
		return TierUsageDto{}, err
	}
	return counts.toDto(), nil
}

func (s *Service) SetPhysicalPath(fileID int, physicalPath string) error {
	return s.repository.SetPhysicalPath(fileID, physicalPath)
}

// MigrationPlan resolves the persisted settings into one pass of work. The
// cutoff is symmetric: hot files idle since the cutoff are demoted, cold files
// used again since the cutoff are promoted, so a file can never be in both.
func (s *Service) MigrationPlan(now time.Time) (bool, string, []tieringengine.Promotion, []tieringengine.Demotion, error) {
	settings, err := s.loadSettings()
	if err != nil {
		return false, "", nil, nil, err
	}
	if !settings.Enabled || settings.ColdDirPath == "" {
		return false, "", nil, nil, nil
	}
	if err := tieringengine.ValidateColdDir(settings.ColdDirPath, s.rootPaths()); err != nil {
		return false, "", nil, nil, err
	}

	cutoff := now.Add(-time.Duration(settings.MinAgeDays) * 24 * time.Hour)

	promotionCandidates, err := s.repository.ListPromotionCandidates(cutoff)
	if err != nil {
		return false, "", nil, nil, err
	}
	promotions := make([]tieringengine.Promotion, 0, len(promotionCandidates))
	for _, candidate := range promotionCandidates {
		if !hasAvailableRoot(candidate.LogicalPath) {
			continue
		}
		promotions = append(promotions, tieringengine.Promotion{
			FileID:   candidate.FileID,
			HotPath:  candidate.LogicalPath,
			ColdPath: candidate.PhysicalPath,
		})
	}

	demotionCandidates, err := s.repository.ListDemotionCandidates(settings.MinSizeBytes, cutoff)
	if err != nil {
		return false, "", nil, nil, err
	}
	demotions := make([]tieringengine.Demotion, 0, len(demotionCandidates))
	for _, candidate := range demotionCandidates {
		coldPath, ok := s.coldPathFor(settings.ColdDirPath, candidate.LogicalPath)
		if !ok {
			continue
		}
		demotions = append(demotions, tieringengine.Demotion{
			FileID:   candidate.FileID,
			HotPath:  candidate.LogicalPath,
			ColdPath: coldPath,
		})
	}

	return true, settings.ColdDirPath, promotions, demotions, nil
}

func hasAvailableRoot(logicalPath string) bool {
	if _, available := roots.AvailableOwnerOf(logicalPath); available {
		return true
	}
	log.Printf("[tiering] skipping %q: its storage root is unavailable\n", logicalPath)
	return false
}

// coldPathFor maps a logical path to its cold location, skipping (with a log)
// any file that no longer belongs to an enabled root — we never migrate bytes
// we cannot map back deterministically.
func (s *Service) coldPathFor(coldDir string, logicalPath string) (string, bool) {
	owner, found := roots.OwnerOf(logicalPath)
	if !found {
		log.Printf("[tiering] skipping %q: not under any enabled root\n", logicalPath)
		return "", false
	}
	if !roots.IsAvailable(owner) {
		log.Printf("[tiering] skipping %q: root %q is unavailable\n", logicalPath, owner.Path)
		return "", false
	}
	coldPath, err := tieringengine.ColdPathFor(coldDir, owner.Label, owner.Path, logicalPath)
	if err != nil {
		log.Printf("[tiering] skipping %q: %v\n", logicalPath, err)
		return "", false
	}
	return coldPath, true
}

// NextRunDue tells the scheduler whether to enqueue a tier_migration now: the
// feature is on and configured, no run is in flight, and the last run is older
// than the configured interval.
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
