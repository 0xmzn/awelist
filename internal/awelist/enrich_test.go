package awelist_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/0xmzn/awelist/internal/awelist"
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
