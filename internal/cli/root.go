package cli

import "github.com/alecthomas/kong"

type CLI struct {
	ListFile string `name:"file" help:"Path to awelist.yaml." default:"awelist.yaml" type:"path"`
	LockFile string `name:"lock" help:"Path to awelist.lock." default:"awelist.lock" type:"path"`

	Add      AddCmd      `kong:"cmd,help='Add item to list.'"`
	Enrich   EnrichCmd   `kong:"cmd,help='Enrich YAML file. on success, awelist.lock file will be created.'"`
	Generate GenerateCmd `kong:"cmd,help='Generate file from template. uses dry data if awelist.lock does not exist.'"`
	Import   ImportCmd   `kong:"cmd,help='Create awelist.yaml from an existing awesome list README.'"`
	Report   ReportCmd   `kong:"cmd,help='Show details from the last enrichment.'"`
}

func Parse(args []string) (*kong.Context, *CLI) {
	var cli CLI

	ctx := kong.Parse(
		&cli,
		kong.Name("awelist"),
		kong.Description("A CLI tool for managing awesome lists"),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
		}),
	)

	return ctx, &cli
}
