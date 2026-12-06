package awelist

import (
	"time"

	"github.com/0xmzn/awelist/internal/types"
)

type ListReport struct {
	LastEnrichedAt time.Time
	Links          int
	UniqueKeys     int
	ByStatus       map[types.RepoStatus][]string
	Pending        []string
	URLs           map[string][]string
}

func Report(list types.List, lock *types.Lock) ListReport {
	r := ListReport{
		ByStatus: make(map[types.RepoStatus][]string),
		URLs:     make(map[string][]string),
	}
	var repos map[string]*types.RepoStats
	if lock != nil {
		r.LastEnrichedAt = lock.UpdatedAt
		repos = lock.Repos
	}

	for _, link := range list.Flatten() {
		r.Links++
		key := link.Key()
		urls, seen := r.URLs[key]
		r.URLs[key] = append(urls, link.URL)
		if seen {
			continue
		}

		r.UniqueKeys++
		if stats := repos[key]; stats != nil {
			r.ByStatus[stats.Status] = append(r.ByStatus[stats.Status], key)
		} else {
			r.Pending = append(r.Pending, key)
		}
	}
	return r
}
