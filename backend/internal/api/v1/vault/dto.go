package vault

import "time"

type SetupDto struct {
	Secret      string `json:"secret"`
	OtpauthURL  string `json:"otpauth_url"`
	QrPngBase64 string `json:"qr_png_base64"`
}

type SessionDto struct {
	SessionToken     string    `json:"session_token"`
	SessionExpiresAt time.Time `json:"session_expires_at"`
}

type ConfirmSetupDto struct {
	RecoveryCodes    []string  `json:"recovery_codes"`
	SessionToken     string    `json:"session_token"`
	SessionExpiresAt time.Time `json:"session_expires_at"`
}

type ConfirmSetupRequest struct {
	Code string `json:"code"`
}

type UnlockRequest struct {
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

type StatusDto struct {
	Configured       bool       `json:"configured"`
	Unlocked         bool       `json:"unlocked"`
	LockedUntil      *time.Time `json:"locked_until"`
	SessionExpiresAt *time.Time `json:"session_expires_at"`
}

type RecoveryCodesDto struct {
	RecoveryCodes []string `json:"recovery_codes"`
}
