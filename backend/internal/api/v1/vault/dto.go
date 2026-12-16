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
