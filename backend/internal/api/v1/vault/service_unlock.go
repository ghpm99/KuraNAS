package vault

import (
	"fmt"
	"time"

	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
)

// Unlock verifies a TOTP code or a recovery code and opens a vault session.
// Consecutive invalid codes lock the unlock for every client.
func (s *Service) Unlock(request UnlockRequest, sourceIP string) (SessionDto, error) {
	if (request.Code == "") == (request.RecoveryCode == "") {
		return SessionDto{}, ErrInvalidRequest
	}

	config, err := s.repository.GetConfig()
	if err != nil {
		return SessionDto{}, err
	}
	if !config.IsConfigured() {
		return SessionDto{}, ErrNotConfigured
	}
	if lockedUntil, isLocked := s.guard.LockedUntil(); isLocked {
		return SessionDto{}, &LockedOutError{LockedUntil: lockedUntil}
	}

	isAccepted, err := s.isCodeAccepted(config, request)
	if err != nil {
		return SessionDto{}, err
	}
	if !isAccepted {
		return SessionDto{}, s.rejectCode(sourceIP)
	}

	s.guard.Reset()
	token, expiresAt, err := s.sessions.Open()
	if err != nil {
		return SessionDto{}, err
	}
	return SessionDto{SessionToken: token, SessionExpiresAt: expiresAt}, nil
}

func (s *Service) isCodeAccepted(config ConfigModel, request UnlockRequest) (bool, error) {
	if request.RecoveryCode != "" {
		return s.consumeRecoveryCode(request.RecoveryCode)
	}
	return s.consumeTotpCode(config, request.Code)
}

func (s *Service) consumeTotpCode(config ConfigModel, code string) (bool, error) {
	secret, err := s.sealer.Open(config.TotpSecretCiphertext)
	if err != nil {
		return false, fmt.Errorf("vault: open totp secret: %w", err)
	}

	matchedStep, isMatch := matchTotpStep(string(secret), code, s.now())
	if !isMatch || matchedStep <= config.LastUsedStep {
		return false, nil
	}
	return s.repository.AdvanceLastUsedStep(matchedStep)
}

func (s *Service) consumeRecoveryCode(code string) (bool, error) {
	unusedCodes, err := s.repository.ListUnusedRecoveryCodes()
	if err != nil {
		return false, err
	}

	for _, candidate := range unusedCodes {
		if isRecoveryCodeMatch(candidate, code) {
			return s.repository.MarkRecoveryCodeUsed(candidate.ID, s.now())
		}
	}
	return false, nil
}

func (s *Service) rejectCode(sourceIP string) error {
	remainingAttempts, lockedUntil, isLockedNow := s.guard.RegisterFailure()
	if !isLockedNow {
		return &InvalidCodeError{RemainingAttempts: remainingAttempts}
	}

	s.notifyLockout(sourceIP)
	return &LockedOutError{LockedUntil: lockedUntil}
}

func (s *Service) notifyLockout(sourceIP string) {
	if s.notifier == nil {
		return
	}

	_, err := s.notifier.GroupOrCreate(notifications.CreateNotificationDto{
		Type:  string(notifications.NotificationTypeWarning),
		Title: i18n.GetMessage("VAULT_FAILED_ATTEMPTS_NOTIF_TITLE"),
		Message: i18n.Translate("VAULT_FAILED_ATTEMPTS_NOTIF_MESSAGE",
			maxConsecutiveFailures, sourceIP, int(lockoutDuration/time.Minute)),
	})
	if err != nil {
		applog.Warn("vault: could not raise failed attempts notification", "error", err.Error())
	}
}
