package app

import (
	"sync"
	"time"

	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/ai/providers/claudecli"
)

type unwrappableProvider interface {
	Unwrap() ai.Provider
}

type claudeCLIQuotaHolder struct {
	mutex    sync.RWMutex
	provider *claudecli.Provider
}

func (holder *claudeCLIQuotaHolder) Set(provider *claudecli.Provider) {
	holder.mutex.Lock()
	defer holder.mutex.Unlock()
	holder.provider = provider
}

func (holder *claudeCLIQuotaHolder) UnavailableUntil() (time.Time, bool) {
	holder.mutex.RLock()
	defer holder.mutex.RUnlock()
	if holder.provider == nil {
		return time.Time{}, false
	}
	return holder.provider.UnavailableUntil()
}

func findClaudeCLIProvider(provider ai.Provider) *claudecli.Provider {
	for provider != nil {
		if claudeProvider, isClaudeCLI := provider.(*claudecli.Provider); isClaudeCLI {
			return claudeProvider
		}
		wrapper, isWrapper := provider.(unwrappableProvider)
		if !isWrapper {
			return nil
		}
		provider = wrapper.Unwrap()
	}
	return nil
}
