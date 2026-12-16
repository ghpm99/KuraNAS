package vault

import (
	"fmt"
	"time"
)

const pendingSetupLifetime = 10 * time.Minute

// StartSetup generates a new pending TOTP secret. When the vault is already
// configured it requires an open session (reconfiguration).
func (s *Service) StartSetup(sessionToken string) (SetupDto, error) {
	config, err := s.repository.GetConfig()
	if err != nil {
		return SetupDto{}, err
	}
	if err := s.ensureSetupAllowed(config, sessionToken); err != nil {
		return SetupDto{}, err
	}

	key, err := generateTotpKey()
	if err != nil {
		return SetupDto{}, err
	}
	qrPngBase64, err := renderQrPngBase64(key)
	if err != nil {
		return SetupDto{}, err
	}

	sealedSecret, err := s.sealer.Seal([]byte(key.Secret()))
	if err != nil {
		return SetupDto{}, fmt.Errorf("vault: seal totp secret: %w", err)
	}
	if err := s.repository.SavePendingSecret(sealedSecret, s.now()); err != nil {
		return SetupDto{}, err
	}

	return SetupDto{Secret: key.Secret(), OtpauthURL: key.URL(), QrPngBase64: qrPngBase64}, nil
}

// ConfirmSetup activates the pending secret when the code matches it, returns
// the recovery codes (the only time they are readable) and opens a session.
func (s *Service) ConfirmSetup(sessionToken string, code string, sourceIP string) (ConfirmSetupDto, error) {
	config, err := s.repository.GetConfig()
	if err != nil {
		return ConfirmSetupDto{}, err
	}
	if err := s.ensureSetupAllowed(config, sessionToken); err != nil {
		return ConfirmSetupDto{}, err
	}

	if lockedUntil, isLocked := s.guard.LockedUntil(); isLocked {
		return ConfirmSetupDto{}, &LockedOutError{LockedUntil: lockedUntil}
	}

	pendingSecret, err := s.openPendingSecret(config)
	if err != nil {
		return ConfirmSetupDto{}, err
	}

	matchedStep, isMatch := matchTotpStep(pendingSecret, code, s.now())
	if !isMatch {
		return ConfirmSetupDto{}, s.rejectCode(sourceIP)
	}
	s.guard.Reset()

	plainCodes, recoveryModels, err := generateRecoveryCodeSet()
	if err != nil {
		return ConfirmSetupDto{}, err
	}
	if err := s.repository.ActivatePendingSecret(s.now(), matchedStep, recoveryModels); err != nil {
		return ConfirmSetupDto{}, err
	}

	token, expiresAt, err := s.sessions.Open()
	if err != nil {
		return ConfirmSetupDto{}, err
	}
	return ConfirmSetupDto{RecoveryCodes: plainCodes, SessionToken: token, SessionExpiresAt: expiresAt}, nil
}

func (s *Service) ensureSetupAllowed(config ConfigModel, sessionToken string) error {
	if !config.IsConfigured() {
		return nil
	}
	if _, isValid := s.sessions.Renew(sessionToken); isValid {
		return nil
	}
	return ErrAlreadyConfigured
}

func (s *Service) openPendingSecret(config ConfigModel) (string, error) {
	if len(config.PendingTotpSecretCiphertext) == 0 || config.PendingCreatedAt == nil {
		return "", ErrNoPendingSetup
	}
	if s.now().Sub(*config.PendingCreatedAt) > pendingSetupLifetime {
		return "", ErrNoPendingSetup
	}

	secret, err := s.sealer.Open(config.PendingTotpSecretCiphertext)
	if err != nil {
		return "", fmt.Errorf("vault: open pending totp secret: %w", err)
	}
	return string(secret), nil
}
