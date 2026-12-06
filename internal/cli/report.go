package cli

import (
	"fmt"
	"slices"

	"github.com/0xmzn/awelist/internal/awelist"
	"github.com/0xmzn/awelist/internal/types"
)

type ReportCmd struct{}

func (cmd *ReportCmd) Run(deps *Dependencies) error {
	list, err := deps.Store.LoadListFile()
	if err != nil {
		return err
	}

	lock, err := deps.Store.LoadLockFile()
	if err != nil {
		return fmt.Errorf("could not load lock file. run 'awelist enrich'")
	}

	r := awelist.Report(list, lock)
	fmt.Printf("Last enriched at: %s\n", r.LastEnrichedAt.Format("2006-01-02 15:04:05"))
	printSummary(r)
	printSection("Unsupported links", r.ByStatus[types.StatusUnsupported], r.URLs)
	printSection("Not found (deleted, renamed, or private)", r.ByStatus[types.StatusNotFound], r.URLs)
	printSection("Not enriched yet (run 'awelist enrich' again)", r.Pending, r.URLs)

	return nil
}

func printSummary(r awelist.ListReport) {
	fmt.Printf("\nSummary: %d links (%d unique) | %d ok | %d not found | %d unsupported | %d not enriched\n",
		r.Links, r.UniqueKeys,
		len(r.ByStatus[types.StatusOK]),
		len(r.ByStatus[types.StatusNotFound]),
		len(r.ByStatus[types.StatusUnsupported]),
		len(r.Pending))
}

func printSection(title string, keys []string, urls map[string][]string) {
	if len(keys) == 0 {
		return
	}

	var lines []string
	for _, key := range keys {
		lines = append(lines, urls[key]...)
	}
	slices.Sort(lines)
	lines = slices.Compact(lines)

	fmt.Printf("\n%s:\n", title)
	for _, u := range lines {
		fmt.Printf("  - %s\n", u)
	}
}
