package cli

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/0xmzn/awelist/internal/awelist"
	"github.com/0xmzn/awelist/internal/store"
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
	printSummary(awelist.Report(list, res.Lock))

	if len(res.Failed) > 0 {
		fmt.Printf("\n%d repositories could not be enriched this run. Run 'awelist report' for details.\n", len(res.Failed))
	}
	return nil
}
