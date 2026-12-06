package awelist

import (
	"github.com/0xmzn/awelist/internal/parse"
	"github.com/0xmzn/awelist/internal/types"
)

type (
	List            = types.List
	Category        = types.Category
	Link            = types.Link
	Lock            = types.Lock
	RepoStatus      = types.RepoStatus
	RepoStats       = types.RepoStats
	GitRepoMetadata = types.GitRepoMetadata
	ProviderMetrics = types.ProviderMetrics
	Diagnostics     = parse.Diagnostics
	DiagnosticEntry = parse.Entry
)

const (
	LockVersion       = types.LockVersion
	StatusOK          = types.StatusOK
	StatusNotFound    = types.StatusNotFound
	StatusUnsupported = types.StatusUnsupported
)
