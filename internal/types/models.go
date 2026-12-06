package types

import (
	"strings"
	"time"

	"github.com/0xmzn/awelist/internal/urlkey"
)

type GitRepoMetadata struct {
	Stars      int
	IsArchived bool
	LastUpdate time.Time
	EnrichedAt time.Time
}

type Link struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	URL         string `yaml:"url"`

	RepoMetadata *GitRepoMetadata `yaml:"-"`
}

func (l *Link) Key() string {
	if key, err := urlkey.Normalize(l.URL); err == nil {
		return key
	}
	return strings.TrimSpace(l.URL)
}

type Category struct {
	Title         string      `yaml:"title"`
	Description   string      `yaml:"description,omitempty"`
	Slug          string      `yaml:"-"`
	Links         []*Link     `yaml:"links,omitempty"`
	Subcategories []*Category `yaml:"subcategories,omitempty"`
}

type List []*Category

const LockVersion = 1

type RepoStatus string

const (
	StatusOK          RepoStatus = "ok"
	StatusNotFound    RepoStatus = "not_found"
	StatusUnsupported RepoStatus = "unsupported"
)

type RepoStats struct {
	Status     RepoStatus `json:"status"`
	Stars      int        `json:"stars,omitzero"`
	IsArchived bool       `json:"is_archived,omitzero"`
	LastUpdate time.Time  `json:"last_update,omitzero"`
	EnrichedAt time.Time  `json:"enriched_at,omitzero"`
}

func (s *RepoStats) Metadata() *GitRepoMetadata {
	if s == nil || s.Status != StatusOK {
		return nil
	}
	return &GitRepoMetadata{
		Stars:      s.Stars,
		IsArchived: s.IsArchived,
		LastUpdate: s.LastUpdate,
		EnrichedAt: s.EnrichedAt,
	}
}

type Lock struct {
	Version   int                   `json:"version"`
	UpdatedAt time.Time             `json:"updated_at"`
	Repos     map[string]*RepoStats `json:"repos"`
}

type ProviderMetrics struct {
	Provider   string
	Attempted  int
	Successful int
	Failed     int
}
