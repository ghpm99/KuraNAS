package vault

import "time"

func (s *Service) GetStatus(sessionToken string) (StatusDto, error) {
	config, err := s.repository.GetConfig()
	if err != nil {
		return StatusDto{}, err
	}

	status := StatusDto{Configured: config.IsConfigured()}
	if lockedUntil, isLocked := s.guard.LockedUntil(); isLocked {
		status.LockedUntil = &lockedUntil
	}
	if expiresAt, isValid := s.sessions.Peek(sessionToken); isValid {
		status.Unlocked = true
		status.SessionExpiresAt = &expiresAt
	}
	return status, nil
}

// RenewSession validates the session and restarts its idle period.
func (s *Service) RenewSession(sessionToken string) (time.Time, error) {
	expiresAt, isValid := s.sessions.Renew(sessionToken)
	if !isValid {
		return time.Time{}, ErrSessionLocked
	}
	return expiresAt, nil
}

func (s *Service) Lock(sessionToken string) {
	s.sessions.Close(sessionToken)
}

// RegenerateRecoveryCodes replaces the whole recovery set; the old codes stop
// working immediately.
func (s *Service) RegenerateRecoveryCodes() (RecoveryCodesDto, error) {
	plainCodes, models, err := generateRecoveryCodeSet()
	if err != nil {
		return RecoveryCodesDto{}, err
	}
	if err := s.repository.ReplaceRecoveryCodes(models); err != nil {
		return RecoveryCodesDto{}, err
	}
	return RecoveryCodesDto{RecoveryCodes: plainCodes}, nil
}
