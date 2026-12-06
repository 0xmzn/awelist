package main

import (
	"fmt"
	"os"

	"github.com/0xmzn/awelist/internal/awelist"
	"github.com/0xmzn/awelist/internal/cli"
	"github.com/0xmzn/awelist/internal/store"
)

func main() {
	ctx, app := cli.Parse(os.Args[1:])

	ghToken := os.Getenv("GITHUB_TOKEN")
	glToken := os.Getenv("GITLAB_TOKEN")

	store := store.New(app.ListFile, app.LockFile)

	enricher, err := awelist.NewEnricher(ghToken, glToken)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	deps := &cli.Dependencies{
		Store:    store,
		Enricher: enricher,
	}

	err = ctx.Run(deps)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
