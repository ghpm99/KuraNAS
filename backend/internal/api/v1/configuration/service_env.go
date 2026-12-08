package configuration

import (
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"nas-go/api/internal/config"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var (
	// ErrInvalidEnvKey is returned when a change targets a key outside the
	// editable catalog (we never write arbitrary keys to the .env file).
	ErrInvalidEnvKey = errors.New("invalid env key")
	// ErrInvalidEnvValue is returned when a value fails its kind/shape check
	// (bad int, non true/false bool, malformed origins, bad token key).
	ErrInvalidEnvValue = errors.New("invalid env value")
	// ErrEnvConfirmationRequired is returned when a dangerous key is changed
	// without the explicit confirmation flag.
	ErrEnvConfirmationRequired = errors.New("confirmation required for dangerous env change")
)

// EnvFieldError is the validation failure of a single .env field. MessageKey is
// the i18n key of the user-facing reason; Value is the offending input and is
// empty for secret fields, which are never echoed. It wraps ErrInvalidEnvValue.
type EnvFieldError struct {
	Key        string
	MessageKey string
	Value      string
}

func (e *EnvFieldError) Error() string {
	return fmt.Sprintf("%s: %s: %s", ErrInvalidEnvValue, e.Key, e.MessageKey)
}

func (e *EnvFieldError) Unwrap() error {
	return ErrInvalidEnvValue
}

func newEnvFieldError(field envField, value string, messageKey string) *EnvFieldError {
	fieldError := &EnvFieldError{Key: field.Key, MessageKey: messageKey}
	if field.Kind != envKindSecret {
		fieldError.Value = value
	}
	return fieldError
}

type envKind string

const (
	envKindString envKind = "string"
	envKindInt    envKind = "int"
	envKindBool   envKind = "bool"
	envKindSecret envKind = "secret"
)

const (
	envGroupGeneral  = "general"
	envGroupDatabase = "database"
	envGroupAccess   = "access"
	envGroupEmail    = "email"
	envGroupAI       = "ai"
	envGroupWorkers  = "workers"
)

// envField describes one editable .env variable. Default is the effective value
// the running binary falls back to when the key is absent (mirrors the fallbacks
// in config.InitializeConfig), so the wizard shows what is actually in force.
// Dangerous marks keys that can lock the operator out (DB_*, CORS) or invalidate
// data (EMAIL_TOKEN_KEY) and therefore require explicit confirmation.
type envField struct {
	Key       string
	Group     string
	Kind      envKind
	Default   string
	Dangerous bool
}

var envCatalog = []envField{
	{Key: "LANGUAGE", Group: envGroupGeneral, Kind: envKindString},
	{Key: "ENABLE_WORKERS", Group: envGroupGeneral, Kind: envKindBool, Default: "false"},
	{Key: "WEBDAV_ENABLED", Group: envGroupGeneral, Kind: envKindBool, Default: "false"},
	{Key: "ENTRY_POINT", Group: envGroupGeneral, Kind: envKindString},
	{Key: "ENV", Group: envGroupGeneral, Kind: envKindString},
	{Key: "YTDLP_PATH", Group: envGroupGeneral, Kind: envKindString},
	{Key: "YTDLP_CHECK_HOURS", Group: envGroupGeneral, Kind: envKindInt, Default: "24"},
	{Key: "INGEST_FETCH_TIMEOUT_MINUTES", Group: envGroupGeneral, Kind: envKindInt, Default: "360"},
	{Key: "LOG_LEVEL", Group: envGroupGeneral, Kind: envKindString},
	{Key: "LOG_MAX_SIZE_MB", Group: envGroupGeneral, Kind: envKindInt, Default: "50"},

	{Key: "DB_HOST", Group: envGroupDatabase, Kind: envKindString, Dangerous: true},
	{Key: "DB_PORT", Group: envGroupDatabase, Kind: envKindString, Dangerous: true},
	{Key: "DB_USER", Group: envGroupDatabase, Kind: envKindString, Dangerous: true},
	{Key: "DB_NAME", Group: envGroupDatabase, Kind: envKindString, Dangerous: true},
	{Key: "DB_PASSWORD", Group: envGroupDatabase, Kind: envKindSecret, Dangerous: true},

	{Key: "ALLOWED_ORIGINS", Group: envGroupAccess, Kind: envKindString, Dangerous: true},

	{Key: "EMAIL_GOOGLE_CLIENT_ID", Group: envGroupEmail, Kind: envKindString},
	{Key: "EMAIL_MS_CLIENT_ID", Group: envGroupEmail, Kind: envKindString},
	{Key: "EMAIL_SYNC_INTERVAL_MINUTES", Group: envGroupEmail, Kind: envKindInt, Default: "10"},
	{Key: "EMAIL_RETENTION_DAYS", Group: envGroupEmail, Kind: envKindInt, Default: "30"},
	{Key: "EMAIL_MAX_MESSAGES_PER_ACCOUNT", Group: envGroupEmail, Kind: envKindInt, Default: "100"},
	{Key: "EMAIL_TOKEN_KEY", Group: envGroupEmail, Kind: envKindSecret, Dangerous: true},
	{Key: "EMAIL_GOOGLE_CLIENT_SECRET", Group: envGroupEmail, Kind: envKindSecret},

	{Key: "AI_OPENAI_API_KEY", Group: envGroupAI, Kind: envKindSecret},
	{Key: "AI_ANTHROPIC_API_KEY", Group: envGroupAI, Kind: envKindSecret},

	{Key: "WORKER_CONCURRENCY_CHECKSUM", Group: envGroupWorkers, Kind: envKindInt, Default: "3"},
	{Key: "WORKER_CONCURRENCY_METADATA", Group: envGroupWorkers, Kind: envKindInt, Default: "3"},
	{Key: "WORKER_CONCURRENCY_THUMBNAIL", Group: envGroupWorkers, Kind: envKindInt, Default: "2"},
	{Key: "WORKER_RETRY_BACKOFF_MS", Group: envGroupWorkers, Kind: envKindInt, Default: "500"},
	{Key: "WORKER_SCHEDULER_POLL_MS", Group: envGroupWorkers, Kind: envKindInt, Default: "2000"},
	{Key: "WORKER_MAX_CONCURRENT_JOBS", Group: envGroupWorkers, Kind: envKindInt, Default: "4"},
	{Key: "WORKER_STEP_TIMEOUT_SECONDS", Group: envGroupWorkers, Kind: envKindInt, Default: "120"},
	{Key: "WORKER_HEARTBEAT_SECONDS", Group: envGroupWorkers, Kind: envKindInt, Default: "60"},
}

var envCatalogByKey = func() map[string]envField {
	index := make(map[string]envField, len(envCatalog))
	for _, field := range envCatalog {
		index[field.Key] = field
	}
	return index
}()

// pingDatabaseFn opens a short-lived connection with the candidate DSN and pings
// it. Indirected through a var so tests can validate behavior without a server.
var pingDatabaseFn = pingDatabase

// envFilePathFn resolves the .env location. Indirected so tests can point it at a
// temp file.
var envFilePathFn = func() string {
	return config.GetBuildConfig("EnvFilePath")
}

func (s *Service) GetEnvConfig() (EnvConfigDto, error) {
	values, err := readEnvFile()
	if err != nil {
		return EnvConfigDto{}, err
	}

	return s.buildEnvConfig(values), nil
}

func (s *Service) buildEnvConfig(values map[string]string) EnvConfigDto {
	fields := make([]EnvFieldDto, 0, len(envCatalog))
	for _, field := range envCatalog {
		raw, present := values[field.Key]
		dto := EnvFieldDto{
			Key:       field.Key,
			Group:     field.Group,
			Kind:      string(field.Kind),
			Dangerous: field.Dangerous,
		}
		if field.Kind == envKindSecret {
			dto.Configured = present && strings.TrimSpace(raw) != ""
		} else {
			value := raw
			if !present || value == "" {
				value = field.Default
			}
			dto.Value = value
			dto.Configured = value != ""
		}
		fields = append(fields, dto)
	}

	return EnvConfigDto{
		Fields:          fields,
		RestartRequired: s.envRestartPending(),
	}
}

func (s *Service) UpdateEnvConfig(request UpdateEnvConfigRequest) (EnvConfigDto, error) {
	availableLocales, err := s.localesForEnvChanges(request.Changes)
	if err != nil {
		return EnvConfigDto{}, err
	}

	sanitized, err := sanitizeEnvChanges(request.Changes, availableLocales)
	if err != nil {
		return EnvConfigDto{}, err
	}

	if len(sanitized) == 0 {
		return s.GetEnvConfig()
	}

	if changesIncludeDangerous(sanitized) && !request.Confirmed {
		return EnvConfigDto{}, ErrEnvConfirmationRequired
	}

	current, err := readEnvFile()
	if err != nil {
		return EnvConfigDto{}, err
	}

	for key, value := range sanitized {
		current[key] = value
	}

	backupPath, err := writeEnvFile(current)
	if err != nil {
		return EnvConfigDto{}, err
	}

	s.markEnvRestartPending()

	envConfig := s.buildEnvConfig(current)
	envConfig.BackupPath = backupPath
	return envConfig, nil
}

func (s *Service) localesForEnvChanges(changes map[string]string) ([]string, error) {
	if _, changesLanguage := changes["LANGUAGE"]; !changesLanguage {
		return nil, nil
	}
	return s.listAvailableLocales()
}

func (s *Service) TestDatabaseConnection(request TestDatabaseRequest) error {
	host := strings.TrimSpace(request.Host)
	port := strings.TrimSpace(request.Port)
	user := strings.TrimSpace(request.User)
	name := strings.TrimSpace(request.Name)
	if host == "" || port == "" || user == "" || name == "" {
		return fmt.Errorf("%w: database fields are required", ErrInvalidEnvValue)
	}

	password := request.Password
	if password == "" {
		values, err := readEnvFile()
		if err != nil {
			return err
		}
		password = values["DB_PASSWORD"]
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=disable",
		host, port, user, name, password)

	return pingDatabaseFn(dsn)
}

func (s *Service) TestPath(request TestPathRequest) error {
	if strings.TrimSpace(request.Path) == "" {
		return fmt.Errorf("%w: path is required", ErrInvalidEnvValue)
	}

	if !isExistingAbsoluteDirectory(request.Path) {
		return fmt.Errorf("%w: path is not an existing absolute directory", ErrInvalidEnvValue)
	}

	return nil
}

func isExistingAbsoluteDirectory(path string) bool {
	clean := filepath.Clean(strings.TrimSpace(path))
	if !filepath.IsAbs(clean) {
		return false
	}
	info, err := os.Stat(clean)
	return err == nil && info.IsDir()
}

func isExistingAbsoluteRegularFile(path string) bool {
	clean := filepath.Clean(strings.TrimSpace(path))
	if !filepath.IsAbs(clean) {
		return false
	}
	info, err := os.Stat(clean)
	return err == nil && info.Mode().IsRegular()
}

func isKeepCurrentSecret(field envField, value string) bool {
	return field.Kind == envKindSecret && strings.TrimSpace(value) == ""
}

// sanitizeEnvChanges drops no-op secret entries, rejects unknown keys and
// validates each value against its catalog kind. Returns the keys to persist.
// availableLocales is the set of locales the server can serve, used to validate
// LANGUAGE.
func sanitizeEnvChanges(changes map[string]string, availableLocales []string) (map[string]string, error) {
	sanitized := make(map[string]string, len(changes))
	for key, value := range changes {
		field, ok := envCatalogByKey[key]
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrInvalidEnvKey, key)
		}

		if isKeepCurrentSecret(field, value) {
			continue
		}

		if err := validateEnvValue(field, value, availableLocales); err != nil {
			return nil, err
		}

		sanitized[key] = value
	}

	return sanitized, nil
}

func validateEnvValue(field envField, value string, availableLocales []string) error {
	switch field.Kind {
	case envKindInt:
		parsed, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || parsed <= 0 {
			return newEnvFieldError(field, value, "ERROR_ENV_POSITIVE_INTEGER")
		}
	case envKindBool:
		if value != "true" && value != "false" {
			return newEnvFieldError(field, value, "ERROR_ENV_BOOLEAN")
		}
	case envKindSecret:
		if field.Key == "EMAIL_TOKEN_KEY" {
			return validateTokenKey(field, value)
		}
	case envKindString:
		return validateStringField(field, value, availableLocales)
	}

	return nil
}

func validateStringField(field envField, value string, availableLocales []string) error {
	switch field.Key {
	case "ALLOWED_ORIGINS":
		return validateAllowedOrigins(field, value)
	case "LANGUAGE":
		return validateLanguage(field, value, availableLocales)
	case "DB_PORT":
		return validateDatabasePort(field, value)
	case "ENTRY_POINT":
		return validateEntryPoint(field, value)
	case "YTDLP_PATH":
		return validateYtDlpPath(field, value)
	}
	return nil
}

func validateLanguage(field envField, value string, availableLocales []string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	for _, locale := range availableLocales {
		if locale == trimmed {
			return nil
		}
	}
	return newEnvFieldError(field, trimmed, "ERROR_ENV_LANGUAGE_UNAVAILABLE")
}

func validateDatabasePort(field envField, value string) error {
	port, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || port < 1 || port > 65535 {
		return newEnvFieldError(field, value, "ERROR_ENV_PORT_OUT_OF_RANGE")
	}
	return nil
}

func validateEntryPoint(field envField, value string) error {
	if !isExistingAbsoluteDirectory(value) {
		return newEnvFieldError(field, strings.TrimSpace(value), "ERROR_ENV_DIRECTORY_NOT_FOUND")
	}
	return nil
}

func validateYtDlpPath(field envField, value string) error {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	if !isExistingAbsoluteRegularFile(value) {
		return newEnvFieldError(field, strings.TrimSpace(value), "ERROR_ENV_FILE_NOT_FOUND")
	}
	return nil
}

// validateTokenKey enforces the EMAIL_TOKEN_KEY contract: base64 decoding to
// exactly 32 bytes (AES-256). A wrong length silently breaks token decryption.
func validateTokenKey(field envField, value string) error {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
	if err != nil || len(decoded) != 32 {
		return newEnvFieldError(field, value, "ERROR_ENV_TOKEN_KEY_INVALID")
	}
	return nil
}

func validateAllowedOrigins(field envField, value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return newEnvFieldError(field, value, "ERROR_ENV_ORIGINS_REQUIRED")
	}
	for _, origin := range strings.Split(trimmed, ",") {
		origin = strings.TrimSpace(origin)
		if origin == "*" {
			continue
		}
		if !strings.HasPrefix(origin, "http://") && !strings.HasPrefix(origin, "https://") {
			return newEnvFieldError(field, value, "ERROR_ENV_ORIGINS_INVALID_SCHEME")
		}
	}
	return nil
}

func changesIncludeDangerous(changes map[string]string) bool {
	for key := range changes {
		if field, ok := envCatalogByKey[key]; ok && field.Dangerous {
			return true
		}
	}
	return false
}

// readEnvFile parses the current .env into a map. A missing file is not an error
// (first run): it yields an empty map the wizard can populate.
func readEnvFile() (map[string]string, error) {
	path := envFilePathFn()
	values, err := godotenv.Read(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("falha ao ler arquivo .env: %w", err)
	}
	return values, nil
}

// writeEnvFile backs up the existing .env to a timestamped .bak and then replaces
// it atomically (temp file in the same directory, fsync, rename), so a crash
// mid-write never leaves a truncated .env. Returns the backup path, empty when
// there was no previous file.
func writeEnvFile(values map[string]string) (string, error) {
	path := envFilePathFn()
	backupPath, err := backupEnvFile(path)
	if err != nil {
		return "", err
	}
	content, err := godotenv.Marshal(values)
	if err != nil {
		return "", fmt.Errorf("falha ao serializar .env: %w", err)
	}
	if err := replaceFileAtomically(path, []byte(content+"\n")); err != nil {
		return "", fmt.Errorf("falha ao gravar arquivo .env: %w", err)
	}
	return backupPath, nil
}

func replaceFileAtomically(path string, content []byte) error {
	tempFile, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tempPath := tempFile.Name()
	if err := writeAndSync(tempFile, content); err != nil {
		os.Remove(tempPath)
		return err
	}
	if err := os.Chmod(tempPath, 0o600); err != nil {
		os.Remove(tempPath)
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		os.Remove(tempPath)
		return err
	}
	return nil
}

func writeAndSync(file *os.File, content []byte) error {
	if _, err := file.Write(content); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func backupEnvFile(path string) (string, error) {
	original, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("falha ao ler .env para backup: %w", err)
	}
	backupPath, err := createUniqueBackupFile(path, original)
	if err != nil {
		return "", fmt.Errorf("falha ao criar backup do .env: %w", err)
	}
	return backupPath, nil
}

func createUniqueBackupFile(path string, content []byte) (string, error) {
	stamp := time.Now().Format("20060102-150405.000")
	for attempt := 0; ; attempt++ {
		backupPath := fmt.Sprintf("%s.%s.bak", path, stamp)
		if attempt > 0 {
			backupPath = fmt.Sprintf("%s.%s-%d.bak", path, stamp, attempt)
		}
		backupFile, err := os.OpenFile(backupPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if err := writeAndSync(backupFile, content); err != nil {
			os.Remove(backupPath)
			return "", err
		}
		return backupPath, nil
	}
}

func (s *Service) markEnvRestartPending() {
	s.envMu.Lock()
	defer s.envMu.Unlock()
	s.envRestartRequired = true
}

func (s *Service) envRestartPending() bool {
	s.envMu.Lock()
	defer s.envMu.Unlock()
	return s.envRestartRequired
}

func pingDatabase(dsn string) error {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidEnvValue, err)
	}
	defer db.Close()

	db.SetConnMaxLifetime(5 * time.Second)
	if err := db.Ping(); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidEnvValue, err)
	}
	return nil
}
