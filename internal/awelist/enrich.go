package awelist

import (
	"context"
	"fmt"
	"time"

	"github.com/0xmzn/awelist/internal/enricher"
	"github.com/0xmzn/awelist/internal/types"
)

type Enricher struct {
	orchestrator *enricher.Orchestrator
}

func NewEnricher(githubToken, gitlabToken string) (*Enricher, error) {
	gitlab, err := enricher.NewGitlabProvider(gitlabToken)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize GitLab provider: %w", err)
	}
	github := enricher.NewGithubProvider(githubToken)
	return &Enricher{orchestrator: enricher.NewOrchestrator(enricher.NewReconciler(), github, gitlab)}, nil
}

type EnrichOptions struct {
	TTL     time.Duration
	OnEvent func(EnrichEvent)
}

type EnrichResult = enricher.Result
type EnrichEvent = enricher.Event

const (
	EnrichStarted           = enricher.EventStarted
	EnrichProviderStarted   = enricher.EventProviderStarted
	EnrichMissingCredential = enricher.EventMissingCredential
	EnrichRetrying          = enricher.EventRetrying
	EnrichRateLimited       = enricher.EventRateLimited
	EnrichProviderFailed    = enricher.EventProviderFailed
	EnrichCompleted         = enricher.EventCompleted
)

func (e *Enricher) Enrich(ctx context.Context, list types.List, previous *types.Lock, opts EnrichOptions) (*EnrichResult, error) {
	return e.orchestrator.EnrichList(ctx, list, previous, opts.TTL, opts.OnEvent)
}
