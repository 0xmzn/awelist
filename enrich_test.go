package awelist_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/0xmzn/awelist"
	"github.com/0xmzn/awelist/internal/types"
)

func TestEnrichReportsMissingCredentials(t *testing.T) {
	e, err := awelist.NewEnricher("", "")
	if err != nil {
		t.Fatal(err)
	}
	list := types.List{{Links: []*types.Link{
		{URL: "https://github.com/user/repo"},
		{URL: "https://gitlab.com/user/repo"},
		{URL: "https://example.com"},
	}}}
	var warnings []awelist.EnrichEvent
	result, err := e.Enrich(t.Context(), list, nil, awelist.EnrichOptions{OnEvent: func(e awelist.EnrichEvent) {
		if e.Kind == awelist.EnrichMissingCredential {
			warnings = append(warnings, e)
		}
	}})
	if err != nil {
		t.Fatal(err)
	}
	wantWarnings := []awelist.EnrichEvent{
		{Kind: awelist.EnrichMissingCredential, Provider: "GitHub", Credential: "GITHUB_TOKEN"},
		{Kind: awelist.EnrichMissingCredential, Provider: "GitLab", Credential: "GITLAB_TOKEN"},
	}
	if !reflect.DeepEqual(warnings, wantWarnings) {
		t.Errorf("warnings = %+v; want %+v", warnings, wantWarnings)
	}
	stats := result.Lock.Repos["example.com"]
	if len(result.Metrics) != 2 || len(result.Failed) != 2 || len(result.Lock.Repos) != 1 || stats == nil || stats.Status != types.StatusUnsupported {
		t.Errorf("unexpected enrichment result: %+v, lock: %+v", result, result.Lock)
	}
}

func TestEnrichLinksLookup(t *testing.T) {
	e, err := awelist.NewEnricher("", "")
	if err != nil {
		t.Fatal(err)
	}
	urls := []string{
		"https://github.com/Owner/Repo",
		"http://www.github.com/owner/repo/tree/main",
		"https://github.com/owner/missing",
		"https://github.com/owner/new",
		"https://example.com/docs",
	}
	stale := &awelist.RepoStats{Status: awelist.StatusOK, Stars: 8, EnrichedAt: time.Now().Add(-48 * time.Hour)}
	prev := &awelist.Lock{Version: awelist.LockVersion, Repos: map[string]*awelist.RepoStats{
		"github.com/owner/repo":    stale,
		"github.com/owner/missing": {Status: awelist.StatusNotFound, EnrichedAt: time.Now()},
	}}
	opts := awelist.EnrichOptions{TTL: 24 * time.Hour}
	result, err := e.EnrichLinks(t.Context(), urls, prev, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Metrics) != 1 || result.Metrics[0].Attempted != 2 {
		t.Fatalf("expected two GitHub lookups after deduplication and cache reuse, got %+v", result.Metrics)
	}

	want := []awelist.EnrichOutcome{
		{Stats: stale, Failure: "GITHUB_TOKEN not set"},
		{Stats: stale, Failure: "GITHUB_TOKEN not set"},
		{Stats: prev.Repos["github.com/owner/missing"]},
		{Failure: "GITHUB_TOKEN not set"},
		{Stats: &awelist.RepoStats{Status: awelist.StatusUnsupported}},
	}
	list := awelist.List{{}}
	for i, url := range urls {
		got, ok := result.Lookup(url)
		if !ok || !reflect.DeepEqual(got, want[i]) {
			t.Errorf("Lookup(%q) = %+v, %v; want %+v, true", url, got, ok, want[i])
		}
		list[0].Links = append(list[0].Links, &awelist.Link{URL: url})
	}
	if _, ok := result.Lookup("https://example.com/unknown"); ok {
		t.Error("an unrequested key should not have an outcome")
	}
	tree, err := e.Enrich(t.Context(), list, prev, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tree.Lock.Repos, result.Lock.Repos) || !reflect.DeepEqual(tree.Failed, result.Failed) || !reflect.DeepEqual(tree.Metrics, result.Metrics) {
		t.Errorf("tree and flat enrichment differ: %+v vs %+v", tree, result)
	}
}

func TestEnrichCancellationReturnsNoLock(t *testing.T) {
	e, err := awelist.NewEnricher("", "")
	if err != nil {
		t.Fatal(err)
	}
	list := types.List{{Links: []*types.Link{{URL: "https://github.com/user/repo"}, {URL: "https://gitlab.com/user/repo"}}}}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result, err := e.Enrich(ctx, list, nil, awelist.EnrichOptions{OnEvent: func(e awelist.EnrichEvent) {
		if e.Provider == "GitLab" || e.Kind == awelist.EnrichCompleted {
			t.Errorf("unexpected event after cancellation: %+v", e)
		}
		if e.Kind == awelist.EnrichMissingCredential && e.Provider == "GitHub" {
			cancel()
		}
	}})
	if !errors.Is(err, context.Canceled) || result != nil {
		t.Fatalf("Enrich() = %+v, %v; want no result and context.Canceled", result, err)
	}
}
