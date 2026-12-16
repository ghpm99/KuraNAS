package vault

import (
	"bytes"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"image/png"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const (
	totpIssuer          = "KuraNAS"
	totpAccountName     = "Cofre"
	totpPeriodSeconds   = 30
	totpDigits          = otp.DigitsSix
	totpToleranceSteps  = 1
	totpSecretSizeBytes = 20
	qrImageSizePixels   = 256
)

var totpValidateOptions = totp.ValidateOpts{
	Period:    totpPeriodSeconds,
	Digits:    totpDigits,
	Algorithm: otp.AlgorithmSHA1,
}

func generateTotpKey() (*otp.Key, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      totpIssuer,
		AccountName: totpAccountName,
		Period:      totpPeriodSeconds,
		SecretSize:  totpSecretSizeBytes,
		Digits:      totpDigits,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return nil, fmt.Errorf("vault: generate totp key: %w", err)
	}
	return key, nil
}

func renderQrPngBase64(key *otp.Key) (string, error) {
	qrImage, err := key.Image(qrImageSizePixels, qrImageSizePixels)
	if err != nil {
		return "", fmt.Errorf("vault: render qr code: %w", err)
	}

	var encodedPng bytes.Buffer
	if err := png.Encode(&encodedPng, qrImage); err != nil {
		return "", fmt.Errorf("vault: encode qr code: %w", err)
	}
	return base64.StdEncoding.EncodeToString(encodedPng.Bytes()), nil
}

func totpStepAt(moment time.Time) int64 {
	return moment.Unix() / totpPeriodSeconds
}

// matchTotpStep returns the time step whose code equals the given one, looking
// at the current step and totpToleranceSteps on each side.
func matchTotpStep(secret string, code string, moment time.Time) (step int64, isMatch bool) {
	currentStep := totpStepAt(moment)
	for offset := int64(-totpToleranceSteps); offset <= totpToleranceSteps; offset++ {
		candidateStep := currentStep + offset
		expectedCode, err := totp.GenerateCodeCustom(secret, time.Unix(candidateStep*totpPeriodSeconds, 0), totpValidateOptions)
		if err != nil {
			return 0, false
		}
		if subtle.ConstantTimeCompare([]byte(expectedCode), []byte(code)) == 1 {
			return candidateStep, true
		}
	}
	return 0, false
}
