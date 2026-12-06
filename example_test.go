package awelist_test

import (
	"context"
	"fmt"

	"github.com/0xmzn/awelist"
)

func ExampleEnricher_EnrichLinks() {
	enricher, err := awelist.NewEnricher("", "")
	if err != nil {
		panic(err)
	}
	urls := []string{"https://github.com/spf13/cobra", "https://example.com/docs"}
	result, err := enricher.EnrichLinks(context.Background(), urls, nil, awelist.EnrichOptions{})
	if err != nil {
		panic(err)
	}
	for _, url := range urls {
		outcome, ok := result.Lookup(url)
		if !ok {
			continue
		}
		if outcome.Failure != "" {
			fmt.Printf("%s: %s\n", url, outcome.Failure)
			continue
		}
		fmt.Printf("%s: %s\n", url, outcome.Stats.Status)
	}
	// Output:
	// https://github.com/spf13/cobra: GITHUB_TOKEN not set
	// https://example.com/docs: unsupported
}
