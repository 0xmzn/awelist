package awelist

import "time"

type ListReport struct {
	LastEnrichedAt time.Time
	Links          int
	UniqueKeys     int
	ByStatus       map[RepoStatus][]string
	Pending        []string
	URLs           map[string][]string
}

func Report(list List, lock *Lock) ListReport {
	r := ListReport{
		ByStatus: make(map[RepoStatus][]string),
		URLs:     make(map[string][]string),
	}
	var repos map[string]*RepoStats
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
