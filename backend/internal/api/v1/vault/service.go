package vault

import "time"

type Service struct {
	repository RepositoryInterface
	sealer     Sealer
	sessions   *SessionStore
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
		now:        now,
	}
}
