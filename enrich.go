package awelist

import (
	"context"
	"fmt"
	"time"

	"github.com/0xmzn/awelist/internal/enricher"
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

type EnrichResult struct {
	Lock    *Lock
	Metrics []ProviderMetrics
	Failed  map[string]string
}

type EnrichOutcome struct {
	Stats   *RepoStats
	Failure string
}

func (r *EnrichResult) Lookup(url string) (EnrichOutcome, bool) {
	key := (&Link{URL: url}).Key()
	var outcome EnrichOutcome
	if r.Lock != nil {
		outcome.Stats = r.Lock.Repos[key]
	}
	failure, failed := r.Failed[key]
	outcome.Failure = failure
	return outcome, outcome.Stats != nil || failed
}

type EnrichEvent = enricher.Event
type EnrichEventKind = enricher.EventKind

const (
	EnrichStarted           = enricher.EventStarted
	EnrichProviderStarted   = enricher.EventProviderStarted
	EnrichMissingCredential = enricher.EventMissingCredential
	EnrichRetrying          = enricher.EventRetrying
	EnrichRateLimited       = enricher.EventRateLimited
	EnrichProviderFailed    = enricher.EventProviderFailed
	EnrichCompleted         = enricher.EventCompleted
)

func (e *Enricher) Enrich(ctx context.Context, list List, previous *Lock, opts EnrichOptions) (*EnrichResult, error) {
	return e.enrichKeys(ctx, list.Keys(), previous, opts)
}

func (e *Enricher) EnrichLinks(ctx context.Context, urls []string, previous *Lock, opts EnrichOptions) (*EnrichResult, error) {
	keys := make([]string, 0, len(urls))
	seen := make(map[string]bool, len(urls))
	for _, url := range urls {
		key := (&Link{URL: url}).Key()
		if !seen[key] {
			keys = append(keys, key)
			seen[key] = true
		}
	}
	return e.enrichKeys(ctx, keys, previous, opts)
}

func (e *Enricher) enrichKeys(ctx context.Context, keys []string, previous *Lock, opts EnrichOptions) (*EnrichResult, error) {
	result, err := e.orchestrator.EnrichKeys(ctx, keys, previous, opts.TTL, opts.OnEvent)
	if err != nil {
		return nil, err
	}
	return &EnrichResult{Lock: result.Lock, Metrics: result.Metrics, Failed: result.Failed}, nil
}
