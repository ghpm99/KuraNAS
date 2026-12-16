package vault

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"sort"
	"sync"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/pkg/crypto"
	"nas-go/api/pkg/database"

	"github.com/pquerna/otp/totp"
)

type fakeClock struct {
	mutex   sync.Mutex
	current time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{current: time.Date(2026, 12, 16, 12, 0, 10, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.current
}

func (c *fakeClock) Advance(duration time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.current = c.current.Add(duration)
}

type memoryRepository struct {
	mutex         sync.Mutex
	config        ConfigModel
	recoveryCodes []RecoveryCodeModel
	usedCodeIDs   map[int]bool
	items         map[int]ItemModel
	nextCodeID    int
	nextItemID    int
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{usedCodeIDs: map[int]bool{}, items: map[int]ItemModel{}}
}

func (r *memoryRepository) GetDbContext() *database.DbContext { return nil }

func (r *memoryRepository) GetConfig() (ConfigModel, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.config, nil
}

func (r *memoryRepository) SavePendingSecret(secretCiphertext []byte, createdAt time.Time) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.config.PendingTotpSecretCiphertext = secretCiphertext
	r.config.PendingCreatedAt = &createdAt
	return nil
}

func (r *memoryRepository) ActivatePendingSecret(confirmedAt time.Time, usedStep int64, recoveryCodes []RecoveryCodeModel) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if len(r.config.PendingTotpSecretCiphertext) == 0 {
		return sql.ErrNoRows
	}
	r.config.TotpSecretCiphertext = r.config.PendingTotpSecretCiphertext
	r.config.PendingTotpSecretCiphertext = nil
	r.config.PendingCreatedAt = nil
	r.config.ConfirmedAt = &confirmedAt
	r.config.LastUsedStep = usedStep
	r.replaceCodesLocked(recoveryCodes)
	return nil
}

func (r *memoryRepository) AdvanceLastUsedStep(step int64) (bool, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.config.LastUsedStep >= step {
		return false, nil
	}
	r.config.LastUsedStep = step
	return true, nil
}

func (r *memoryRepository) ReplaceRecoveryCodes(recoveryCodes []RecoveryCodeModel) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.replaceCodesLocked(recoveryCodes)
	return nil
}

func (r *memoryRepository) replaceCodesLocked(recoveryCodes []RecoveryCodeModel) {
	r.recoveryCodes = nil
	r.usedCodeIDs = map[int]bool{}
	for _, recoveryCode := range recoveryCodes {
		r.nextCodeID++
		recoveryCode.ID = r.nextCodeID
		r.recoveryCodes = append(r.recoveryCodes, recoveryCode)
	}
}

func (r *memoryRepository) ListUnusedRecoveryCodes() ([]RecoveryCodeModel, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	var unused []RecoveryCodeModel
	for _, recoveryCode := range r.recoveryCodes {
		if !r.usedCodeIDs[recoveryCode.ID] {
			unused = append(unused, recoveryCode)
		}
	}
	return unused, nil
}

func (r *memoryRepository) MarkRecoveryCodeUsed(id int, usedAt time.Time) (bool, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.usedCodeIDs[id] {
		return false, nil
	}
	r.usedCodeIDs[id] = true
	return true, nil
}

func (r *memoryRepository) InsertItem(contentCiphertext []byte, createdAt time.Time) (ItemModel, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.nextItemID++
	item := ItemModel{ID: r.nextItemID, ContentCiphertext: contentCiphertext, CreatedAt: createdAt, UpdatedAt: createdAt}
	r.items[item.ID] = item
	return item, nil
}

func (r *memoryRepository) GetItem(id int) (ItemModel, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	item, exists := r.items[id]
	if !exists {
		return ItemModel{}, sql.ErrNoRows
	}
	return item, nil
}

func (r *memoryRepository) ListItems() ([]ItemModel, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	var items []ItemModel
	for _, item := range r.items {
		items = append(items, item)
	}
	sort.Slice(items, func(first, second int) bool { return items[first].ID > items[second].ID })
	return items, nil
}

func (r *memoryRepository) UpdateItem(id int, contentCiphertext []byte, updatedAt time.Time) (ItemModel, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	item, exists := r.items[id]
	if !exists {
		return ItemModel{}, sql.ErrNoRows
	}
	item.ContentCiphertext = contentCiphertext
	item.UpdatedAt = updatedAt
	r.items[id] = item
	return item, nil
}

func (r *memoryRepository) DeleteItem(id int) (bool, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	_, exists := r.items[id]
	delete(r.items, id)
	return exists, nil
}

func newTestSealer(t *testing.T) *crypto.AESGCM {
	t.Helper()
	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		t.Fatal(err)
	}
	sealer, err := crypto.NewAESGCM(base64.StdEncoding.EncodeToString(keyBytes))
	if err != nil {
		t.Fatal(err)
	}
	return sealer
}

func authenticatorCode(t *testing.T, secret string, moment time.Time) string {
	t.Helper()
	code, err := totp.GenerateCodeCustom(secret, moment, totpValidateOptions)
	if err != nil {
		t.Fatal(err)
	}
	return code
}

const testSourceIP = "192.168.0.50"

type recordingNotifier struct {
	mutex    sync.Mutex
	received []notifications.CreateNotificationDto
}

func (n *recordingNotifier) GroupOrCreate(dto notifications.CreateNotificationDto) (notifications.NotificationDto, error) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	n.received = append(n.received, dto)
	return notifications.NotificationDto{}, nil
}
