# `awelist`: A CLI Tool and Go Package for Managing Awesome Lists

`awelist` provides both a Go CLI and a Go package for maintaining and publishing "[Awesome Lists](https://github.com/sindresorhus/awesome)." It fetches metadata for listed projects and generates a formatted output file.

The initial proposal that led to this tool is [here](https://github.com/avelino/awesome-go/issues/5662).

-----

## Features

  * Define your list content in a structured YAML file (`awelist.yaml`).
  * Fetch metadata like GitHub stars, archived status, and last commit date for each project.
  * Use Go templates to generate whatever output you need.
  * Add new links or categories from the command line without editing YAML by hand.
  * Import an existing awesome list README into `awelist.yaml`.

-----

## CLI

### Installation

#### Using `go install`

```bash
go install github.com/0xmzn/awelist/cmd/awelist@latest
```

#### Build from source

1. Clone the repository:

```bash
git clone https://github.com/0xmzn/awelist.git
cd awelist
```

2. Build the tool:

```bash
go mod tidy
go build ./cmd/awelist
```

### Usage

The CLI has five main commands: `import`, `add`, `enrich`, `generate` and `report`.

```
Usage: awelist <command> [flags]

A CLI tool for managing awesome lists

Flags:
  -h, --help                   Show context-sensitive help.
      --file="awelist.yaml"    Path to awelist.yaml.
      --lock="awelist.lock"
                               Path to awelist.lock.

Commands:
  add link        Add a new link to a category.
  add category    Add a new subcategory to a category.
  enrich          Enrich YAML file. on success, awelist.lock file will be
                  created.
  generate        Generate file from template. uses dry data if
                  awelist.lock does not exist.
  import          Create awelist.yaml from an existing awesome list README.
  report          Show details from the last enrichment.

Run "awelist <command> --help" for more information on a command.
```

#### Import an existing list

The `import` command reads an awesome list README and writes its categories and links to `awelist.yaml`.

```bash
awelist import README.md
curl -s https://raw.githubusercontent.com/avelino/awesome-go/main/README.md | awelist import -
```

It refuses to overwrite an existing `awelist.yaml` unless you pass `--force`. `--json` prints a summary (title, number of categories and links, entry styles found, skipped sections) to stdout.

The parser understands the common awesome list layouts: list items starting with a link (`- [Name](url) - Description.`), headings that are links followed by a description paragraph, and items where a name or a short label comes before the link. Tables of contents, contributing, and license sections are skipped. Tables aren't supported yet.

#### Add a new link or category

The `add` command appends new items to your list.

##### Adding a link

```bash
awelist add link --title "Zap" --description "Blazing fast, structured, leveled logging in Go." --url "github.com/uber-go/zap" "Logging"
```

`"Logging"` is the target category. Case and formatting don't matter (awelist normalizes them), but the category itself needs to exist in your list.

##### Adding a category

```bash
awelist add category --title "Logging" --description "All things logging" "Utilites"
```

To add a category to the top-level list, use `.` as the path:

```bash
awelist add category --title "Logging" --description "All things logging" .
```

#### Enrich the list with metadata

The `enrich` command fetches metadata for each repository and writes it to `awelist.lock`. See [awelist.lock](awelist.lock) for an example.

```bash
awelist enrich
```
By default, awelist reads from `awelist.yaml` in the current directory. Use the `--file` global flag to specify a different file.

Cached enrichments go stale after 24 hours. Change this with `--ttl`:

```bash
awelist enrich --ttl 48h
```

Only stale or new repositories are fetched. Repositories that fail temporarily (missing token, rate limit, network errors) aren't written to the lock file, so the next `enrich` retries them.

##### Supported providers

Awelist supports two providers:

| Provider | Detected URLs | Metadata Fetched |
| :--- | :--- | :--- |
| **GitHub** | `github.com/*` | Stars, archived status, last commit date |
| **GitLab** | `gitlab.com/*` | Stars, archived status, last commit date |

Links that don't match a supported provider are recorded as `unsupported`.

##### API keys

Awelist reads API keys from environment variables. You only need a key for the provider you're using.

- GitHub: `GITHUB_TOKEN`
- GitLab: `GITLAB_TOKEN`

#### Show the state of the last enrichment

```bash
awelist report
```

`report` lists unsupported links, repositories that weren't found (deleted, renamed or private), and links that haven't been enriched yet.

#### Generate a new `README.md`

The `generate` command renders a template from `awelist.yaml`, adding repository stats from `awelist.lock`. If the lock file doesn't exist, it renders without stats and makes no remote calls.
```bash
awelist generate my-template.md > README.md
```

See [templates/readme.template](templates/readme.template) for an example template.

-----

## Go package

The same functionality is available as a Go API. The package can be imported from `github.com/0xmzn/awelist`.

```bash
go get github.com/0xmzn/awelist
```

### Example

Repository metadata can be requested for a slice of URLs with `EnrichLinks`
or for an `awelist.List` with `Enrich`.

In this example, metadata is requested for one GitHub repository.
`GITHUB_TOKEN` must be set to a GitHub token before the example is run.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/0xmzn/awelist"
)

func main() {
	urls := []string{"https://github.com/spf13/cobra"}
	enricher, err := awelist.NewEnricher(os.Getenv("GITHUB_TOKEN"), "")
	if err != nil {
		log.Fatal(err)
	}
	result, err := enricher.EnrichLinks(context.Background(), urls, nil, awelist.EnrichOptions{})
	if err != nil {
		log.Fatal(err)
	}
	for _, url := range urls {
		outcome, ok := result.Lookup(url)
		if !ok {
			continue
		}
		if outcome.Failure != "" {
			fmt.Printf("%s: check failed: %s\n", url, outcome.Failure)
			continue
		}
		if stats := outcome.Stats; stats != nil {
			fmt.Printf("%s: %s (archived: %t, last commit: %v)\n", url, stats.Status, stats.IsArchived, stats.LastUpdate)
		}
	}
}
```

The outcome is read with `Lookup` using the original URL. If `Failure` is
set, the check failed. Otherwise, the repository status is read from
`Stats.Status`:

- `StatusOK`: Metadata was obtained. If no date was available, `LastUpdate`
  is zero.
- `StatusNotFound`: The repository could not be resolved with the supplied
  credentials.
- `StatusUnsupported`: The URL is not supported by any provider.

If the previous result's `Lock` is supplied, cached results can be reused up
to the age set by `EnrichOptions.TTL`. If a refresh fails, both cached stats
and a failure can be returned. The `Failure` field must be checked before
the stats are used as current data.

More details are provided in the [Go API reference](https://pkg.go.dev/github.com/0xmzn/awelist).

-----

## The lock file (`awelist.lock`)

The lock file holds repository stats only, with no list structure, keyed by **normalized URL**. Stats from several lists can be combined by merging their `repos` maps.

```json
{
  "version": 1,
  "updated_at": "2026-12-06T14:14:26Z",
  "repos": {
    "github.com/spf13/cobra": {
      "status": "ok",
      "stars": 44971,
      "last_update": "2026-07-11T00:43:07Z",
      "enriched_at": "2026-12-06T14:10:34Z"
    },
    "github.com/arceus-7/chroma16": {
      "status": "not_found",
      "enriched_at": "2026-12-06T14:11:11Z"
    },
    "apitest.dev": {
      "status": "unsupported"
    }
  }
}
```

| Field | Description |
| :--- | :--- |
| `version` | Format version. Lock files from other versions are ignored and rebuilt by `enrich`. |
| `repos` | Map from normalized URL to the stats below. Contains exactly the links in `awelist.yaml`; entries for removed links are dropped. |
| `status` | `ok`, `not_found`, or `unsupported`. |
| `stars`, `is_archived`, `last_update` | Repository stats (`ok` only). Omitted when zero or false. |
| `enriched_at` | When the entry was last fetched (`ok` and `not_found`). |

### URL normalization

Keys are built from the link URL:

| Link | Key |
| :--- | :--- |
| `https://github.com/Spf13/Cobra/`, `git@github.com:spf13/cobra.git` | `github.com/spf13/cobra` |
| `https://github.com/owner/repo/tree/main/pkg` | `github.com/owner/repo` |
| `https://gitlab.com/group/sub/project/-/tree/main` | `gitlab.com/group/sub/project` |
| `https://www.Example.com/Some/Page/#intro` | `example.com/Some/Page` |

GitHub and GitLab keys are lowercased and reduced to the repository path. Keys for other sites keep the path and query string as-is; only the host is lowercased, and the scheme, `www.`, fragment and trailing slash are removed.

-----

## Data structure for templating

Templates run against the list from `awelist.yaml`, with a few extra fields filled in by `generate`.

### Category fields

| Field | Description | Go Template Access |
| :--- | :--- | :--- |
| `Title` | The name of the category. | `{{ .Title }}` |
| `Description` | An optional, brief description. | `{{ .Description }}` |
| `Slug` | A URL-friendly version of the Title (e.g., `logging`). | `{{ .Slug }}` |
| `Links` | An optional list of links. | `{{ range .Links }}` |
| `Subcategories` | An optional list of nested categories. | `{{ range .Subcategories }}` |

### Link fields

| Field | Description | Go Template Access |
| :--- | :--- | :--- |
| `Title` | The name of the project. | `{{ .Title }}` |
| `Description` | A short description. | `{{ .Description }}` |
| `URL` | The project's URL. | `{{ .URL }}` |
| `RepoMetadata` | Repository stats, or nil if the link has no `ok` entry in the lock file. | `{{ if .RepoMetadata }}` |
| `RepoMetadata.Stars` | The number of stars. | `{{ .RepoMetadata.Stars }}` |
| `RepoMetadata.IsArchived` | Whether the repository is archived. | `{{ .RepoMetadata.IsArchived }}` |
| `RepoMetadata.LastUpdate` | The date of the last commit on the default branch. | `{{ .RepoMetadata.LastUpdate }}` |
| `RepoMetadata.EnrichedAt` | When the stats were fetched. | `{{ .RepoMetadata.EnrichedAt }}` |

### Example `awelist.yaml`

```yaml
- title: Command Line
  subcategories:
  - title: Standard CLI
    description: Libraries for building standard or basic Command Line applications.
    links:
    - title: cobra
      description: Commander for modern Go CLI interactions.
      url: https://github.com/spf13/cobra
    - title: pflag
      description: Drop-in replacement for Go's flag package, implementing POSIX/GNU-style --flags.
      url: https://github.com/spf13/pflag
```

-----

## Contributing & releases

Changes go through pull requests and are **squash-merged**, so each PR becomes a single commit on `master`.

PR titles must follow [Conventional Commits](https://www.conventionalcommits.org/) (a CI check enforces this), because the PR title becomes the commit message, and commit messages become the changelog:

```
feat: add export command           → Features
fix(enrich): handle duplicate urls → Bug Fixes
feat!: rename config file          → ⚠ BREAKING CHANGES
```

Releases are automated with [release-please](https://github.com/googleapis/release-please). It keeps a release PR open that updates [CHANGELOG.md](CHANGELOG.md) and bumps the version; merging that PR tags the release and publishes it on GitHub.
