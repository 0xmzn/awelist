package enricher

import "github.com/0xmzn/awelist/internal/types"

type Provider interface {
	Name() string
	CanHandle(url string) bool

	Enrich(urls []string) (*ProviderAttemptResult, error)
}

type ProviderAttemptResult struct {
	Metrics      types.ProviderMetrics
	EnrichedUrls map[string]*types.GitRepoMetadata
	NotFoundUrls map[string]bool
	SkippedUrls  map[string]string
}
