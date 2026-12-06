package cli

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/0xmzn/awelist/internal/store"
	"github.com/0xmzn/awelist/internal/types"
)

type EnrichCmd struct {
	TTL time.Duration `kong:"long='ttl',help='How long before a cached enrichment is considered stale.',default='24h'"`
}

func (c *EnrichCmd) Run(deps *Dependencies) error {
	list, err := deps.Store.LoadListFile()
	if err != nil {
		return err
	}

	lock, err := deps.Store.LoadLockFile()
	switch {
	case errors.Is(err, os.ErrNotExist):
		fmt.Println("no lock file found, performing full enrichment")
	case errors.Is(err, store.ErrLockVersion):
		fmt.Println("lock file uses an older format, performing full enrichment")
	case err != nil:
		return err
	}

	res, err := deps.Enricher.EnrichList(list, lock, c.TTL)
	if err != nil {
		return err
	}

	if err = deps.Store.WriteLockFile(res.Lock); err != nil {
		return err
	}

	fmt.Println()
	for _, m := range res.Metrics {
		fmt.Printf("  - %s | Attempted: %d | Succeeded: %d | Failed: %d\n",
			m.Provider, m.Attempted, m.Successful, m.Failed)
	}
	printSummary(list, res.Lock)

	if len(res.Failed) > 0 {
		fmt.Printf("\n%d repositories could not be enriched this run. Run 'awelist report' for details.\n", len(res.Failed))
	}
	return nil
}

type summary struct {
	links    int
	keys     int
	byStatus map[types.RepoStatus][]string
	pending  []string
	urls     map[string][]string
}

func summarize(list types.List, lock *types.Lock) summary {
	s := summary{
		byStatus: make(map[types.RepoStatus][]string),
		urls:     make(map[string][]string),
	}

	for _, link := range list.Flatten() {
		s.links++
		key := link.Key()
		s.urls[key] = append(s.urls[key], link.URL)
	}

	for _, key := range list.Keys() {
		s.keys++
		stats, ok := lock.Repos[key]
		if !ok {
			s.pending = append(s.pending, key)
			continue
		}
		s.byStatus[stats.Status] = append(s.byStatus[stats.Status], key)
	}
	return s
}

func printSummary(list types.List, lock *types.Lock) {
	s := summarize(list, lock)
	fmt.Printf("\nSummary: %d links (%d unique) | %d ok | %d not found | %d unsupported | %d not enriched\n",
		s.links, s.keys,
		len(s.byStatus[types.StatusOK]),
		len(s.byStatus[types.StatusNotFound]),
		len(s.byStatus[types.StatusUnsupported]),
		len(s.pending))
}
