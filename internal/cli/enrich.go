package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	opts := awelist.EnrichOptions{TTL: c.TTL, OnEvent: printEnrichEvent}
	res, err := deps.Enricher.Enrich(ctx, list, lock, opts)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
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

func printEnrichEvent(event awelist.EnrichEvent) {
	switch event.Kind {
	case awelist.EnrichStarted:
		fmt.Printf("Attempting to enrich %d links\n", event.Count)
	case awelist.EnrichProviderStarted:
		fmt.Printf("Attempting to enrich %d links via %s\n", event.Count, event.Provider)
	case awelist.EnrichMissingCredential:
		fmt.Fprintf(os.Stderr, "warning: %s not set, skipping %s enrichment\n", event.Credential, event.Provider)
	case awelist.EnrichRetrying:
		fmt.Fprintf(os.Stderr, "warning: %s request for %d repositories failed, retrying in smaller batches: %v\n", event.Provider, event.Count, event.Err)
	case awelist.EnrichRateLimited:
		fmt.Fprintf(os.Stderr, "warning: %s rate limit reached: %v\n", event.Provider, event.Err)
	case awelist.EnrichProviderFailed:
		fmt.Fprintf(os.Stderr, "warning: %s enrichment failed: %v\n", event.Provider, event.Err)
	case awelist.EnrichCompleted:
		fmt.Println("Enrichment complete.")
	}
}
