package awelist_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/0xmzn/awelist/internal/awelist"
	"github.com/0xmzn/awelist/internal/types"
)

func TestReportGroupsNormalizedKeys(t *testing.T) {
	rootURL := "https://github.com/Owner/Repo"
	subURL := "https://github.com/owner/repo/tree/main/docs"
	notFoundURL := "https://github.com/owner/deleted"
	unsupportedURL := "https://example.com/Docs"
	pendingURL := "https://github.com/owner/pending"
	list := types.List{{
		Links: []*types.Link{{URL: rootURL}},
		Subcategories: []*types.Category{{
			Links: []*types.Link{{URL: subURL}, {URL: notFoundURL}, {URL: unsupportedURL}, {URL: pendingURL}},
		}},
	}}
	updatedAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	lock := &types.Lock{
		UpdatedAt: updatedAt,
		Repos: map[string]*types.RepoStats{
			"github.com/owner/repo":    {Status: types.StatusOK},
			"github.com/owner/deleted": {Status: types.StatusNotFound},
			"example.com/Docs":         {Status: types.StatusUnsupported},
			"github.com/owner/stale":   {Status: types.StatusOK},
		},
	}

	want := awelist.ListReport{
		LastEnrichedAt: updatedAt,
		Links:          5,
		UniqueKeys:     4,
		ByStatus: map[types.RepoStatus][]string{
			types.StatusOK:          {"github.com/owner/repo"},
			types.StatusNotFound:    {"github.com/owner/deleted"},
			types.StatusUnsupported: {"example.com/Docs"},
		},
		Pending: []string{"github.com/owner/pending"},
		URLs: map[string][]string{
			"github.com/owner/repo":    {rootURL, subURL},
			"github.com/owner/deleted": {notFoundURL},
			"example.com/Docs":         {unsupportedURL},
			"github.com/owner/pending": {pendingURL},
		},
	}
	if got := awelist.Report(list, lock); !reflect.DeepEqual(got, want) {
		t.Fatalf("Report() = %+v; want %+v", got, want)
	}
}

func TestReportWithoutLockDoesNotModifyList(t *testing.T) {
	root := &types.Link{URL: "https://github.com/owner/root"}
	child := &types.Link{URL: "https://github.com/owner/child"}
	other := &types.Link{URL: "https://github.com/owner/other"}
	shared := []*types.Link{root, other}
	list := types.List{{
		Links:         shared[:1],
		Subcategories: []*types.Category{{Links: []*types.Link{child}}},
	}, {Links: shared[1:]}}

	got := awelist.Report(list, nil)
	want := []string{"github.com/owner/root", "github.com/owner/child", "github.com/owner/other"}
	if !reflect.DeepEqual(got.Pending, want) || got.Links != 3 || got.UniqueKeys != 3 || len(got.ByStatus) != 0 || !got.LastEnrichedAt.IsZero() {
		t.Fatalf("Report() = %+v; want three pending keys in list order and no enrichment", got)
	}
	if shared[1] != other {
		t.Fatalf("Report() modified the list: got %v, want %v", shared[1], other)
	}
}
