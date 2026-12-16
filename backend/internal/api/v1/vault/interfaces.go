package vault

import (
	"time"

	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/pkg/database"
	"nas-go/api/pkg/utils"
)

type RepositoryInterface interface {
	GetDbContext() *database.DbContext
	GetConfig() (ConfigModel, error)
	SavePendingSecret(secretCiphertext []byte, createdAt time.Time) error
	ActivatePendingSecret(confirmedAt time.Time, usedStep int64, recoveryCodes []RecoveryCodeModel) error
	AdvanceLastUsedStep(step int64) (isAdvanced bool, err error)
	ReplaceRecoveryCodes(recoveryCodes []RecoveryCodeModel) error
	ListUnusedRecoveryCodes() ([]RecoveryCodeModel, error)
	MarkRecoveryCodeUsed(id int, usedAt time.Time) (isMarked bool, err error)
	InsertItem(contentCiphertext []byte, createdAt time.Time) (ItemModel, error)
	GetItem(id int) (ItemModel, error)
	ListItems() ([]ItemModel, error)
	UpdateItem(id int, contentCiphertext []byte, updatedAt time.Time) (ItemModel, error)
	DeleteItem(id int) (isDeleted bool, err error)
}

type Sealer interface {
	Seal(plaintext []byte) ([]byte, error)
	Open(sealed []byte) ([]byte, error)
}

type Notifier interface {
	GroupOrCreate(dto notifications.CreateNotificationDto) (notifications.NotificationDto, error)
}

type ServiceInterface interface {
	GetStatus(sessionToken string) (StatusDto, error)
	StartSetup(sessionToken string) (SetupDto, error)
	ConfirmSetup(sessionToken string, code string, sourceIP string) (ConfirmSetupDto, error)
	Unlock(request UnlockRequest, sourceIP string) (SessionDto, error)
	RenewSession(sessionToken string) (time.Time, error)
	Lock(sessionToken string)
	RegenerateRecoveryCodes() (RecoveryCodesDto, error)
	ListItems(query string, page int, pageSize int) (utils.PaginationResponse[ItemDto], error)
	GetItem(id int) (ItemDto, error)
	RevealPassword(id int) (ItemPasswordDto, error)
	CreateItem(request ItemRequest) (ItemDto, error)
	UpdateItem(id int, request ItemRequest) (ItemDto, error)
	DeleteItem(id int) error
}
