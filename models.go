package awelist

import (
	"github.com/0xmzn/awelist/internal/parse"
	"github.com/0xmzn/awelist/internal/types"
)

type (
	// List is a category tree. Each category can contain links and subcategories.
	List = types.List
	// Category is a named group of links and subcategories.
	Category = types.Category
	// Link is an entry with a title, a description, and a URL.
	Link = types.Link
	// Lock is a snapshot of repository stats. Entries are indexed by normalized URL.
	Lock = types.Lock
	// RepoStatus is the result of a repository check. A failed lookup is reported separately.
	RepoStatus = types.RepoStatus
	// RepoStats contains the status and any available repository metadata.
	// LastUpdate is the last commit on the default branch for GitHub and the
	// last activity for GitLab. If no date is available, LastUpdate is zero.
	RepoStats       = types.RepoStats
	GitRepoMetadata = types.GitRepoMetadata
	ProviderMetrics = types.ProviderMetrics
	// Diagnostics contains entry shapes, source lines, and counts of skipped input.
	Diagnostics     = parse.Diagnostics
	DiagnosticEntry = parse.Entry
)

const (
	// LockVersion is the current format version for a [Lock].
	LockVersion = types.LockVersion
	// StatusOK is recorded when repository metadata is available.
	StatusOK = types.StatusOK
	// StatusNotFound is recorded when the repository cannot be resolved with
	// the supplied credentials. It is not proof that the original link is broken.
	StatusNotFound = types.StatusNotFound
	// StatusUnsupported is recorded when no provider supports the URL.
	StatusUnsupported = types.StatusUnsupported
)
