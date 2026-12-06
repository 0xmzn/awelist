package enricher

import (
	"time"

	"github.com/0xmzn/awelist/internal/types"
)

type Reconciler struct {
}

func NewReconciler() Reconciler {
	return Reconciler{}
}

func (r *Reconciler) Reconcile(keys []string, prev map[string]*types.RepoStats, ttl time.Duration) (fresh map[string]*types.RepoStats, pending []string) {
	fresh = make(map[string]*types.RepoStats)

	for _, key := range keys {
		stats := prev[key]
		if stats != nil && stats.Status != types.StatusUnsupported && time.Since(stats.EnrichedAt) <= ttl {
			fresh[key] = stats
			continue
		}
		pending = append(pending, key)
	}

	return fresh, pending
}
