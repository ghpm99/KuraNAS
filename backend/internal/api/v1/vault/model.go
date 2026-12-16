package vault

import "time"

type ConfigModel struct {
	TotpSecretCiphertext        []byte
	PendingTotpSecretCiphertext []byte
	PendingCreatedAt            *time.Time
	ConfirmedAt                 *time.Time
	LastUsedStep                int64
}

func (config ConfigModel) IsConfigured() bool {
	return config.ConfirmedAt != nil && len(config.TotpSecretCiphertext) > 0
}

type RecoveryCodeModel struct {
	ID       int
	Salt     []byte
	CodeHash []byte
}

type ItemModel struct {
	ID                int
	ContentCiphertext []byte
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
