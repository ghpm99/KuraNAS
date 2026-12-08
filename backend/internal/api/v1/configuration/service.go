package configuration

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"nas-go/api/internal/config"
	"nas-go/api/internal/roots"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/i18n"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

var ErrInvalidSettingsRequest = errors.New("invalid settings request")

// ErrCapturesPathInsideRoot is returned when the captures save path would land
// inside a storage root (or a subfolder of one). Captures must live outside the
// indexed roots so they — and their in-progress upload staging — are never
// watched/indexed.
var ErrScanIntervalOutOfRange = errors.New("scan interval hours must be between 1 and 168")
var ErrInvalidThemeMode = errors.New("theme mode must be dark, light or system")
var ErrCapturesPathInsideRoot = errors.New("captures path must be outside every storage root")

type Service struct {
	Repository RepositoryInterface

	// envMu guards envRestartRequired, set after a .env write so GET can surface
	// the "restart pending" banner until the process is restarted.
	envMu              sync.Mutex
	envRestartRequired bool
}

func NewService(repository RepositoryInterface) ServiceInterface {
	return &Service{Repository: repository}
}

func (s *Service) withTransaction(fn func(tx *sql.Tx) error) error {
	return database.ExecOptionalTx(s.Repository.GetDbContext(), fn)
}

func (s *Service) GetSettings() (SettingsDto, error) {
	state, availableLocales, err := s.loadState()
	if err != nil {
		return SettingsDto{}, err
	}

	return state.toDto(availableLocales), nil
}

func (s *Service) UpdateSettings(request UpdateSettingsRequest) (SettingsDto, error) {
	availableLocales, err := s.listAvailableLocales()
	if err != nil {
		return SettingsDto{}, err
	}

	if err := validateUpdateRequest(request, availableLocales); err != nil {
		return SettingsDto{}, err
	}

	currentState, _, err := s.loadState()
	if err != nil {
		return SettingsDto{}, err
	}

	defaults := buildDefaultSettings(availableLocales)
	normalized := normalizeState(request.applyTo(currentState), defaults, availableLocales)
	payload, err := json.Marshal(normalized)
	if err != nil {
		return SettingsDto{}, fmt.Errorf("falha ao serializar configuracoes: %w", err)
	}

	if err := s.withTransaction(func(tx *sql.Tx) error {
		return s.Repository.UpsertSettingsDocument(tx, settingsStorageKey, string(payload))
	}); err != nil {
		return SettingsDto{}, fmt.Errorf("falha ao atualizar configuracoes: %w", err)
	}

	if err := applyRuntimeLanguage(normalized.Language.Current); err != nil {
		return SettingsDto{}, fmt.Errorf("falha ao aplicar idioma em runtime: %w", err)
	}
	applyRuntimeCapturesPath(normalized.Captures.SavePath)

	return normalized.toDto(availableLocales), nil
}

func (s *Service) GetTranslationFilePath() (string, error) {
	settings, err := s.GetSettings()
	if err != nil {
		return i18n.GetPathFileTranslateByLang(resolveLocale(config.AppConfig.Lang, nil)), err
	}

	return i18n.GetPathFileTranslateByLang(settings.Language.Current), nil
}

func (s *Service) ApplyRuntimeSettings() error {
	settings, err := s.GetSettings()
	if err != nil {
		return err
	}
	applyRuntimeCapturesPath(settings.Captures.SavePath)
	return applyRuntimeLanguage(settings.Language.Current)
}

// IsAIImageClassificationEnabled reports whether the worker may call AI to
// classify images. It reads only the stored document (a single indexed lookup,
// no translation listing) so it stays cheap enough to consult per file. A
// missing document or missing AI section resolves to the safe default (enabled).
func (s *Service) IsAIImageClassificationEnabled() (bool, error) {
	payload, err := s.Repository.GetSettingsDocument(settingsStorageKey)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return defaultAIImageClassification, nil
		}
		return defaultAIImageClassification, fmt.Errorf("falha ao carregar configuracoes de IA: %w", err)
	}

	var stored settingsState
	if err := json.Unmarshal([]byte(payload), &stored); err != nil {
		return defaultAIImageClassification, fmt.Errorf("falha ao desserializar configuracoes de IA: %w", err)
	}

	return derefBool(stored.AI.ImageClassification, defaultAIImageClassification), nil
}

func (s *Service) loadState() (settingsState, []string, error) {
	availableLocales, err := s.listAvailableLocales()
	if err != nil {
		return settingsState{}, nil, err
	}

	defaults := buildDefaultSettings(availableLocales)
	payload, err := s.Repository.GetSettingsDocument(settingsStorageKey)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return defaults, availableLocales, nil
		}
		return settingsState{}, nil, fmt.Errorf("falha ao carregar configuracoes: %w", err)
	}

	var stored settingsState
	if err := json.Unmarshal([]byte(payload), &stored); err != nil {
		return settingsState{}, nil, fmt.Errorf("falha ao desserializar configuracoes: %w", err)
	}

	return normalizeState(stored, defaults, availableLocales), availableLocales, nil
}

func (s *Service) listAvailableLocales() ([]string, error) {
	translationsPath := i18n.ResolveTranslationsPath()
	entries, err := os.ReadDir(translationsPath)
	if err != nil {
		return nil, fmt.Errorf("falha ao listar traducoes disponiveis: %w", err)
	}

	locales := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		locales = append(locales, strings.TrimSuffix(entry.Name(), ".json"))
	}

	if len(locales) == 0 {
		locales = append(locales, defaultLocale)
	}

	sort.Strings(locales)
	return locales, nil
}

func validateThemeMode(themeMode string) error {
	if themeMode == "" {
		return nil
	}
	if _, ok := allowedThemeModes[themeMode]; !ok {
		return newSettingsFieldError(fieldAppearanceThemeMode, "ERROR_INVALID_THEME_MODE", themeMode, ErrInvalidThemeMode)
	}
	return nil
}

func validateUpdateRequest(request UpdateSettingsRequest, availableLocales []string) error {
	if err := validateAppearanceGroup(request.Appearance); err != nil {
		return err
	}
	if err := validatePlayersGroup(request.Players); err != nil {
		return err
	}
	if err := validateLanguageGroup(request.Language, availableLocales); err != nil {
		return err
	}
	if request.Indexing != nil {
		if err := validateScanIntervalHours(request.Indexing.ScanIntervalHours); err != nil {
			return err
		}
	}
	if request.Captures != nil {
		return validateCapturesPath(request.Captures.SavePath)
	}
	return nil
}

func validateAppearanceGroup(appearance *AppearanceSettingsRequest) error {
	if appearance == nil {
		return nil
	}
	if _, ok := allowedAccentColors[appearance.AccentColor]; !ok {
		return newSettingsFieldError(fieldAppearanceAccentColor, "ERROR_SETTINGS_ACCENT_COLOR_INVALID", appearance.AccentColor, ErrInvalidSettingsRequest)
	}
	return validateThemeMode(appearance.ThemeMode)
}

func validatePlayersGroup(players *PlayerSettingsRequest) error {
	if players == nil {
		return nil
	}
	if _, ok := allowedSlideshowSeconds[players.ImageSlideshowSeconds]; !ok {
		return newSettingsFieldError(fieldPlayersSlideshowSeconds, "ERROR_SETTINGS_SLIDESHOW_SECONDS_INVALID", strconv.Itoa(players.ImageSlideshowSeconds), ErrInvalidSettingsRequest)
	}
	return nil
}

func validateLanguageGroup(language *LanguageSettingsRequest, availableLocales []string) error {
	if language == nil {
		return nil
	}
	if resolveLocale(language.Current, availableLocales) != strings.TrimSpace(language.Current) {
		return newSettingsFieldError(fieldLanguageCurrent, "ERROR_SETTINGS_LANGUAGE_UNAVAILABLE", strings.TrimSpace(language.Current), ErrInvalidSettingsRequest)
	}
	return nil
}

func validateScanIntervalHours(hours *int) error {
	if hours == nil || isScanIntervalHoursInRange(*hours) {
		return nil
	}
	return newSettingsFieldError(fieldIndexingScanIntervalHours, "ERROR_SCAN_INTERVAL_OUT_OF_RANGE", strconv.Itoa(*hours), ErrScanIntervalOutOfRange)
}

// validateCapturesPath enforces that a non-empty captures save path is absolute
// and lives OUTSIDE every storage root (an empty path is normalized to the
// default later). Rejecting in-root paths is the whole point of the setting: a
// captures folder inside a root would be watched/indexed, and the in-progress
// upload would be re-indexed on every chunk.
func validateCapturesPath(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}

	clean := filepath.Clean(trimmed)
	if !filepath.IsAbs(clean) {
		return newSettingsFieldError(fieldCapturesSavePath, "ERROR_SETTINGS_CAPTURES_PATH_NOT_ABSOLUTE", trimmed, ErrInvalidSettingsRequest)
	}
	if _, inside := roots.OwnerOf(clean); inside {
		return newSettingsFieldError(fieldCapturesSavePath, "ERROR_CAPTURES_PATH_INSIDE_ROOT", clean, ErrCapturesPathInsideRoot)
	}

	return nil
}

func applyRuntimeLanguage(locale string) error {
	config.AppConfig.Lang = locale
	return i18n.LoadTranslations()
}
