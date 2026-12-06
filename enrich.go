package awelist

import (
	"context"
	"fmt"
	"time"

	"github.com/0xmzn/awelist/internal/enricher"
)

// Enricher is configured for GitHub and GitLab with [NewEnricher].
type Enricher struct {
	orchestrator *enricher.Orchestrator
}

// NewEnricher is used to configure an [Enricher] with the supplied tokens.
// If a token is empty, checks for that provider are skipped. Each skipped
// repository check is recorded as a failure, not as [StatusNotFound].
func NewEnricher(githubToken, gitlabToken string) (*Enricher, error) {
	gitlab, err := enricher.NewGitlabProvider(gitlabToken)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize GitLab provider: %w", err)
	}
	github := enricher.NewGithubProvider(githubToken)
	return &Enricher{orchestrator: enricher.NewOrchestrator(enricher.NewReconciler(), github, gitlab)}, nil
}

// EnrichOptions is used to set cache age and receive progress events.
type EnrichOptions struct {
	// TTL is the maximum age at which a cached result is reused without a check.
	// A positive duration must be set to reuse recent results.
	TTL time.Duration

	// OnEvent can be set to receive progress and warnings during the check.
	// The function is called synchronously. If it is nil, no events are sent.
	OnEvent func(EnrichEvent)
}

// EnrichResult contains the results from one enrichment run. Entries in
// Lock.Repos and Failed are indexed by normalized URL. For an original URL,
// the outcome can be read with [EnrichResult.Lookup].
type EnrichResult struct {
	Lock    *Lock
	Metrics []ProviderMetrics
	Failed  map[string]string
}

// EnrichOutcome contains the available stats and failure details for one URL.
// If a refresh failed, both fields can be set: Stats contains the cached
// stats, and Failure contains the cause of the failed check.
type EnrichOutcome struct {
	Stats   *RepoStats
	Failure string
}

// Lookup is used to read the outcome for the supplied URL. The URL is
// normalized by the same rules as the input URLs. False is returned if
// neither stats nor a failure was recorded for the normalized URL.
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

// EnrichEvent is a progress or warning event sent during an enrichment run.
type EnrichEvent = enricher.Event

// EnrichEventKind identifies the progress step or the type of warning.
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

// Enrich is used to check the links in a [List], including links in
// subcategories. The list is not changed. Cache and error handling are
// the same as in [Enricher.EnrichLinks].
func (e *Enricher) Enrich(ctx context.Context, list List, previous *Lock, opts EnrichOptions) (*EnrichResult, error) {
	return e.enrichKeys(ctx, list.Keys(), previous, opts)
}

// EnrichLinks is used to check repository URLs without a category tree.
// URLs with the same normalized key are checked once.
//
// A previous [Lock] can be supplied for cache reuse. If previous is nil,
// no cache is used. No lock file is required or written.
//
// Provider failures are recorded in the result with any successful checks.
// If context cancellation or a deadline is detected, a context error and
// no result are returned.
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
