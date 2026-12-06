package enricher

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/0xmzn/awelist/internal/types"
)

type Orchestrator struct {
	providers  []Provider
	reconciler Reconciler
}

func NewOrchestrator(reconciler Reconciler, providers ...Provider) *Orchestrator {
	return &Orchestrator{
		providers:  providers,
		reconciler: reconciler,
	}
}

type Result struct {
	Lock    *types.Lock
	Metrics []types.ProviderMetrics
	Failed  map[string]string
}

func (o *Orchestrator) EnrichList(list types.List, prev *types.Lock, ttl time.Duration) (*Result, error) {
	prevRepos := map[string]*types.RepoStats{}
	if prev != nil {
		prevRepos = prev.Repos
	}

	repos, pending := o.reconciler.Reconcile(list.Keys(), prevRepos, ttl)
	fmt.Printf("Attempting to enrich %d links\n", len(pending))

	byProvider := make(map[Provider][]string)
	for _, key := range pending {
		handled := false
		for _, p := range o.providers {
			if p.CanHandle(key) {
				byProvider[p] = append(byProvider[p], key)
				handled = true
				break
			}
		}
		if !handled {
			repos[key] = &types.RepoStats{Status: types.StatusUnsupported}
		}
	}

	res := &Result{Failed: make(map[string]string)}

	for _, p := range o.providers {
		keys := byProvider[p]
		if len(keys) == 0 {
			continue
		}
		fmt.Printf("Attempting to enrich %d links via %s\n", len(keys), p.Name())

		results, err := p.Enrich(keys)

		var ratelimitErr *ErrProviderRateLimit
		if errors.As(err, &ratelimitErr) {
			fmt.Fprintf(os.Stderr, "warning: %s rate limit reached: %v\n", p.Name(), err)
		} else if err != nil {
			fmt.Fprintf(os.Stderr, "warning: %s enrichment failed: %v\n", p.Name(), err)
		}

		if results == nil {
			results = &ProviderAttemptResult{}
		}
		res.Metrics = append(res.Metrics, results.Metrics)

		now := time.Now()
		for _, key := range keys {
			if meta, ok := results.EnrichedUrls[key]; ok && meta != nil {
				repos[key] = &types.RepoStats{
					Status:     types.StatusOK,
					Stars:      meta.Stars,
					IsArchived: meta.IsArchived,
					LastUpdate: meta.LastUpdate,
					EnrichedAt: meta.EnrichedAt,
				}
				continue
			}
			if results.NotFoundUrls[key] {
				repos[key] = &types.RepoStats{Status: types.StatusNotFound, EnrichedAt: now}
				continue
			}

			reason, ok := results.SkippedUrls[key]
			if !ok {
				reason = "not attempted"
				if err != nil {
					reason = err.Error()
				}
			}
			res.Failed[key] = reason
			if old, ok := prevRepos[key]; ok && old.Status != types.StatusUnsupported {
				repos[key] = old
			}
		}
	}

	fmt.Println("Enrichment complete.")
	res.Lock = &types.Lock{
		Version:   types.LockVersion,
		UpdatedAt: time.Now(),
		Repos:     repos,
	}
	return res, nil
}
