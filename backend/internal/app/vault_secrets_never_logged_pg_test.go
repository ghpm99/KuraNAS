package app

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/internal/api/v1/vault"
	"nas-go/api/internal/config"
	"nas-go/api/internal/testutil"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/crypto"
	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const (
	vaultFlowItemPassword        = "Zx9-primeira-senha-do-item"
	vaultFlowEditedItemPassword  = "Qw7-segunda-senha-do-item"
	vaultFlowFirstWrongCode      = "918273"
	vaultFlowSecondWrongCode     = "645019"
	vaultFlowWrongRecoveryCode   = "zzzz-yyyy"
	vaultFlowSourceAddress       = "127.0.0.1:51000"
	vaultFlowSourceIPInTheNotice = "127.0.0.1"
)

type vaultFlowClock struct {
	current time.Time
}

func (c *vaultFlowClock) Now() time.Time          { return c.current }
func (c *vaultFlowClock) Advance(d time.Duration) { c.current = c.current.Add(d) }

type vaultFlowClient struct {
	t      *testing.T
	router *gin.Engine
}

func (c *vaultFlowClient) call(method string, path string, body any, sessionToken string) (int, map[string]any) {
	c.t.Helper()
	var payload io.Reader
	if body != nil {
		encoded, _ := json.Marshal(body)
		payload = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, "/api/v1/vault"+path, payload)
	request.RemoteAddr = vaultFlowSourceAddress
	request.Header.Set("Content-Type", "application/json")
	if sessionToken != "" {
		request.Header.Set(vault.SessionHeader, sessionToken)
	}
	recorder := httptest.NewRecorder()
	c.router.ServeHTTP(recorder, request)

	var decoded map[string]any
	if recorder.Body.Len() > 0 {
		_ = json.Unmarshal(recorder.Body.Bytes(), &decoded)
	}
	return recorder.Code, decoded
}

func (c *vaultFlowClient) expect(expectedStatus int, method string, path string, body any, sessionToken string) map[string]any {
	c.t.Helper()
	status, decoded := c.call(method, path, body, sessionToken)
	if status != expectedStatus {
		c.t.Fatalf("%s %s: expected %d, got %d", method, path, expectedStatus, status)
	}
	return decoded
}

func authenticatorCodeAt(t *testing.T, secret string, moment time.Time) string {
	t.Helper()
	code, err := totp.GenerateCodeCustom(secret, moment, totp.ValidateOpts{Period: 30, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
	if err != nil {
		t.Fatal(err)
	}
	return code
}

func tableRowsAsText(t *testing.T, database *sql.DB, query string, args ...any) string {
	t.Helper()
	rows, err := database.Query(query, args...)
	if err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	defer rows.Close()

	var captured strings.Builder
	for rows.Next() {
		var rowText string
		if scanErr := rows.Scan(&rowText); scanErr != nil {
			t.Fatal(scanErr)
		}
		captured.WriteString(rowText + "\n")
	}
	return captured.String()
}

func TestVaultFullFlowNeverWritesSecretsToAnyLog_Postgres(t *testing.T) {
	previousConfig := config.AppConfig
	t.Cleanup(func() { config.AppConfig = previousConfig })
	config.AppConfig.Lang = "en-US"
	if err := i18n.LoadTranslations(); err != nil {
		t.Fatal(err)
	}
	dbContext := testutil.NewPostgresDB(t, "kuranas_vault_flow_it")
	database := dbContext.GetDatabase()
	if _, err := database.Exec(`DELETE FROM vault_item`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`DELETE FROM vault_recovery_code`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`UPDATE vault_config SET totp_secret_ciphertext = NULL, pending_totp_secret_ciphertext = NULL, pending_created_at = NULL, confirmed_at = NULL, last_used_step = 0`); err != nil {
		t.Fatal(err)
	}

	var logTableWatermark, notificationWatermark int
	if err := database.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM log`).Scan(&logTableWatermark); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM notifications`).Scan(&notificationWatermark); err != nil {
		t.Fatal(err)
	}

	logDirectory := filepath.Join(t.TempDir(), "log")
	if err := os.MkdirAll(logDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	logFilePath := filepath.Join(logDirectory, "kuranas-flow.log")
	logFile, err := os.Create(logFilePath)
	if err != nil {
		t.Fatal(err)
	}
	applog.Setup(applog.Options{Writer: logFile, Level: slog.LevelDebug, AddSource: true})
	t.Cleanup(func() {
		applog.Setup(applog.Options{Writer: os.Stdout, Level: slog.LevelInfo})
		logFile.Close()
	})

	var ginOutput bytes.Buffer
	previousWriter := gin.DefaultWriter
	gin.DefaultWriter = &ginOutput
	t.Cleanup(func() { gin.DefaultWriter = previousWriter })

	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		t.Fatal(err)
	}
	vaultKey := base64.StdEncoding.EncodeToString(keyBytes)
	cipher, err := crypto.NewAESGCM(vaultKey)
	if err != nil {
		t.Fatal(err)
	}

	clock := &vaultFlowClock{current: time.Now().UTC().Truncate(time.Second)}
	repository := vault.NewRepository(dbContext)
	service := vault.NewServiceWithClock(repository, cipher, clock.Now)
	service.SetNotifier(notifications.NewService(notifications.NewRepository(dbContext)))
	router := SetUpRouter()
	RegisterVaultRoutes(router.Group("/api/v1"), &AppContext{Vault: &VaultContext{Handler: vault.NewHandler(service), Service: service, Repository: repository}})
	client := &vaultFlowClient{t: t, router: router}

	setup := client.expect(http.StatusOK, http.MethodPost, "/setup", nil, "")
	totpSecret := setup["secret"].(string)
	firstCode := authenticatorCodeAt(t, totpSecret, clock.Now())
	confirmation := client.expect(http.StatusCreated, http.MethodPost, "/setup/confirm", map[string]string{"code": firstCode}, "")
	firstToken := confirmation["session_token"].(string)
	recoveryCodes := confirmation["recovery_codes"].([]any)
	if len(recoveryCodes) != 10 {
		t.Fatalf("expected 10 recovery codes, got %d", len(recoveryCodes))
	}

	client.expect(http.StatusNoContent, http.MethodPost, "/lock", nil, firstToken)
	client.expect(http.StatusUnauthorized, http.MethodPost, "/unlock", map[string]string{"code": vaultFlowFirstWrongCode}, "")
	client.expect(http.StatusUnauthorized, http.MethodPost, "/unlock", map[string]string{"recovery_code": vaultFlowWrongRecoveryCode}, "")
	clock.Advance(time.Minute)
	secondCode := authenticatorCodeAt(t, totpSecret, clock.Now())
	unlocked := client.expect(http.StatusOK, http.MethodPost, "/unlock", map[string]string{"code": secondCode}, "")
	secondToken := unlocked["session_token"].(string)

	created := client.expect(http.StatusCreated, http.MethodPost, "/items", map[string]string{
		"title": "Banco", "username": "dono", "password": vaultFlowItemPassword, "url": "https://banco.example.com", "notes": "n",
	}, secondToken)
	itemPath := "/items/" + jsonNumberText(created["id"])
	revealed := client.expect(http.StatusOK, http.MethodGet, itemPath+"/password", nil, secondToken)
	if revealed["password"] != vaultFlowItemPassword {
		t.Fatalf("unexpected revealed password")
	}
	client.expect(http.StatusOK, http.MethodPut, itemPath, map[string]string{"title": "Banco", "password": vaultFlowEditedItemPassword}, secondToken)
	client.expect(http.StatusOK, http.MethodGet, "/items?q=banco", nil, secondToken)
	client.expect(http.StatusNoContent, http.MethodDelete, itemPath, nil, secondToken)
	regenerated := client.expect(http.StatusCreated, http.MethodPost, "/recovery-codes", nil, secondToken)
	client.expect(http.StatusNoContent, http.MethodPost, "/lock", nil, secondToken)

	for attempt := 0; attempt < 4; attempt++ {
		client.expect(http.StatusUnauthorized, http.MethodPost, "/unlock", map[string]string{"code": vaultFlowSecondWrongCode}, "")
	}
	lockout := client.expect(http.StatusTooManyRequests, http.MethodPost, "/unlock", map[string]string{"code": vaultFlowSecondWrongCode}, "")
	if lockout["locked_until"] == nil {
		t.Fatalf("expected locked_until in the lockout response: %v", lockout)
	}

	clock.Advance(6 * time.Minute)
	freshRecoveryCode := regenerated["recovery_codes"].([]any)[0].(string)
	recovered := client.expect(http.StatusOK, http.MethodPost, "/unlock", map[string]string{"recovery_code": freshRecoveryCode}, "")
	thirdToken := recovered["session_token"].(string)

	forbiddenValues := map[string]string{
		"password":         vaultFlowItemPassword,
		"edited password":  vaultFlowEditedItemPassword,
		"totp secret":      totpSecret,
		"first code":       firstCode,
		"second code":      secondCode,
		"wrong code one":   vaultFlowFirstWrongCode,
		"wrong code two":   vaultFlowSecondWrongCode,
		"wrong recovery":   vaultFlowWrongRecoveryCode,
		"first token":      firstToken,
		"second token":     secondToken,
		"third token":      thirdToken,
		"vault key":        vaultKey,
		"fresh recovery":   freshRecoveryCode,
		"original recover": recoveryCodes[0].(string),
	}
	for index, regeneratedCode := range regenerated["recovery_codes"].([]any) {
		forbiddenValues["regenerated recovery "+jsonNumberText(float64(index))] = regeneratedCode.(string)
	}
	for index, originalCode := range recoveryCodes {
		forbiddenValues["original recovery "+jsonNumberText(float64(index))] = originalCode.(string)
	}

	logFileContent, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatal(err)
	}
	logTableContent := tableRowsAsText(t, database, `SELECT l::text FROM log l WHERE id > $1`, logTableWatermark)
	notificationContent := tableRowsAsText(t, database, `SELECT n::text FROM notifications n WHERE id > $1`, notificationWatermark)

	capturedSinks := map[string]string{
		"applog file":   string(logFileContent),
		"gin output":    ginOutput.String(),
		"log table":     logTableContent,
		"notifications": notificationContent,
	}
	for sinkName, sinkContent := range capturedSinks {
		for valueName, secret := range forbiddenValues {
			if strings.Contains(sinkContent, secret) {
				t.Errorf("%s leaked the %s", sinkName, valueName)
			}
		}
	}

	if !strings.Contains(notificationContent, vaultFlowSourceIPInTheNotice) {
		t.Fatalf("expected the lockout notification with the source ip, got %q", notificationContent)
	}
	if strings.Count(notificationContent, "\n") != 1 {
		t.Fatalf("expected exactly one notification, got %q", notificationContent)
	}
	t.Logf("lockout notification row: %s", strings.TrimSpace(notificationContent))
	if ginOutput.Len() == 0 {
		t.Fatal("the request logger captured nothing, the check would be vacuous")
	}
}

func jsonNumberText(number any) string {
	encoded, _ := json.Marshal(number)
	return string(encoded)
}
