package cli

import (
	"fmt"
	"slices"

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

	fmt.Printf("Last enriched at: %s\n", lock.UpdatedAt.Format("2006-01-02 15:04:05"))
	printSummary(list, lock)

	s := summarize(list, lock)
	printSection("Unsupported links", s.byStatus[types.StatusUnsupported], s.urls)
	printSection("Not found (deleted, renamed, or private)", s.byStatus[types.StatusNotFound], s.urls)
	printSection("Not enriched yet (run 'awelist enrich' again)", s.pending, s.urls)

	return nil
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
