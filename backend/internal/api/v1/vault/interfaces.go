package vault

import (
	"time"

	"nas-go/api/pkg/database"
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

type ServiceInterface interface {
	StartSetup(sessionToken string) (SetupDto, error)
	ConfirmSetup(sessionToken string, code string) (ConfirmSetupDto, error)
}
