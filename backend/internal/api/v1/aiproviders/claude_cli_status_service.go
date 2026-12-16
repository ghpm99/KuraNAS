package aiproviders

import (
	"database/sql"
	"errors"
	"time"
)

// QuotaBlockReader reports the quota block currently in force on the active
// Claude CLI provider of the AI chain.
type QuotaBlockReader func() (time.Time, bool)

// ClaudeCLIStatus is the current situation of the Claude CLI provider.
type ClaudeCLIStatus struct {
	Enabled          bool               `json:"enabled"`
	Available        bool               `json:"available"`
	UnavailableUntil *time.Time         `json:"unavailable_until,omitempty"`
	LastTest         *ClaudeCLILastTest `json:"last_test,omitempty"`
}

type ClaudeCLIStatusServiceInterface interface {
	Status() (ClaudeCLIStatus, error)
}

type ClaudeCLIStatusService struct {
	repository RepositoryInterface
	quotaBlock QuotaBlockReader
	lastTests  LastTestReader
}

type LastTestReader interface {
	LastTest() (ClaudeCLILastTest, bool)
}

func NewClaudeCLIStatusService(repository RepositoryInterface, quotaBlock QuotaBlockReader, lastTests LastTestReader) *ClaudeCLIStatusService {
	return &ClaudeCLIStatusService{repository: repository, quotaBlock: quotaBlock, lastTests: lastTests}
}

func (service *ClaudeCLIStatusService) Status() (ClaudeCLIStatus, error) {
	model, err := service.repository.GetByName(ProviderClaudeCLI)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return ClaudeCLIStatus{}, err
	}
	status := ClaudeCLIStatus{Enabled: model.Enabled}
	if lastTest, hasLastTest := service.lastTests.LastTest(); hasLastTest {
		status.LastTest = &lastTest
	}
	if until, isBlocked := service.activeQuotaBlock(); status.Enabled && isBlocked {
		status.UnavailableUntil = &until
	}
	status.Available = status.Enabled && status.UnavailableUntil == nil
	return status, nil
}

func (service *ClaudeCLIStatusService) activeQuotaBlock() (time.Time, bool) {
	if service.quotaBlock == nil {
		return time.Time{}, false
	}
	return service.quotaBlock()
}
