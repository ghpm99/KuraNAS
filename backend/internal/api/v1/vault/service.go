package vault

import "time"

type Service struct {
	repository RepositoryInterface
	sealer     Sealer
	sessions   *SessionStore
	guard      *AttemptGuard
	notifier   Notifier
	now        func() time.Time
}

func NewService(repository RepositoryInterface, sealer Sealer) *Service {
	return NewServiceWithClock(repository, sealer, time.Now)
}

func NewServiceWithClock(repository RepositoryInterface, sealer Sealer, now func() time.Time) *Service {
	return &Service{
		repository: repository,
		sealer:     sealer,
		sessions:   NewSessionStore(now),
		guard:      NewAttemptGuard(now),
		now:        now,
	}
}

func (s *Service) SetNotifier(notifier Notifier) {
	s.notifier = notifier
}
