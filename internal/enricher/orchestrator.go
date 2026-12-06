package enricher

import (
	"context"
	"errors"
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

func (o *Orchestrator) EnrichList(ctx context.Context, list types.List, prev *types.Lock, ttl time.Duration, onEvent func(Event)) (*Result, error) {
	return o.EnrichKeys(ctx, list.Keys(), prev, ttl, onEvent)
}

func (o *Orchestrator) EnrichKeys(ctx context.Context, keys []string, prev *types.Lock, ttl time.Duration, onEvent func(Event)) (*Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	prevRepos := map[string]*types.RepoStats{}
	if prev != nil {
		prevRepos = prev.Repos
	}

	repos, pending := o.reconciler.Reconcile(keys, prevRepos, ttl)
	emit(onEvent, Event{Kind: EventStarted, Count: len(pending)})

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
		emit(onEvent, Event{Kind: EventProviderStarted, Provider: p.Name(), Count: len(keys)})
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		results, err := p.Enrich(ctx, keys, onEvent)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}

		var ratelimitErr *ErrProviderRateLimit
		if errors.As(err, &ratelimitErr) {
			emit(onEvent, Event{Kind: EventRateLimited, Provider: p.Name(), Err: err})
		} else if err != nil {
			emit(onEvent, Event{Kind: EventProviderFailed, Provider: p.Name(), Err: err})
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
			if old := prevRepos[key]; old != nil && old.Status != types.StatusUnsupported {
				repos[key] = old
			}
		}
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	res.Lock = &types.Lock{
		Version:   types.LockVersion,
		UpdatedAt: time.Now(),
		Repos:     repos,
	}
	emit(onEvent, Event{Kind: EventCompleted})
	return res, nil
}
