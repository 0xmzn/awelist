package enricher

import (
	"slices"
	"testing"
	"time"

	"github.com/0xmzn/awelist/internal/types"
)

func TestReconciler_Reconcile(t *testing.T) {
	reconciler := NewReconciler()
	now := time.Now()

	tests := []struct {
		name        string
		keys        []string
		prev        map[string]*types.RepoStats
		wantPending []string
		wantFresh   []string
	}{
		{
			name:        "All new keys (empty lock file)",
			keys:        []string{"github.com/a/a", "github.com/b/b"},
			prev:        nil,
			wantPending: []string{"github.com/a/a", "github.com/b/b"},
		},
		{
			name: "Fresh ok entry is kept",
			keys: []string{"github.com/a/a"},
			prev: map[string]*types.RepoStats{
				"github.com/a/a": {Status: types.StatusOK, EnrichedAt: now.Add(-time.Hour)},
			},
			wantFresh: []string{"github.com/a/a"},
		},
		{
			name: "Fresh not_found entry is kept",
			keys: []string{"github.com/gone/gone"},
			prev: map[string]*types.RepoStats{
				"github.com/gone/gone": {Status: types.StatusNotFound, EnrichedAt: now.Add(-time.Hour)},
			},
			wantFresh: []string{"github.com/gone/gone"},
		},
		{
			name: "Stale entry is pending",
			keys: []string{"github.com/old/old"},
			prev: map[string]*types.RepoStats{
				"github.com/old/old": {Status: types.StatusOK, EnrichedAt: now.Add(-25 * time.Hour)},
			},
			wantPending: []string{"github.com/old/old"},
		},
		{
			name: "Unsupported entry is always re-routed",
			keys: []string{"example.com/x"},
			prev: map[string]*types.RepoStats{
				"example.com/x": {Status: types.StatusUnsupported},
			},
			wantPending: []string{"example.com/x"},
		},
		{
			name: "Entries for removed links are pruned",
			keys: []string{"github.com/a/a"},
			prev: map[string]*types.RepoStats{
				"github.com/a/a":       {Status: types.StatusOK, EnrichedAt: now},
				"github.com/gone/gone": {Status: types.StatusOK, EnrichedAt: now},
			},
			wantFresh: []string{"github.com/a/a"},
		},
		{
			name: "Mixed keeps key order for pending",
			keys: []string{"github.com/new/1", "github.com/fresh/f", "github.com/stale/s", "github.com/new/2"},
			prev: map[string]*types.RepoStats{
				"github.com/fresh/f": {Status: types.StatusOK, EnrichedAt: now},
				"github.com/stale/s": {Status: types.StatusOK, EnrichedAt: now.Add(-48 * time.Hour)},
			},
			wantPending: []string{"github.com/new/1", "github.com/stale/s", "github.com/new/2"},
			wantFresh:   []string{"github.com/fresh/f"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fresh, pending := reconciler.Reconcile(tt.keys, tt.prev, 24*time.Hour)

			if !slices.Equal(pending, tt.wantPending) {
				t.Errorf("pending = %v, want %v", pending, tt.wantPending)
			}

			var gotFresh []string
			for k := range fresh {
				gotFresh = append(gotFresh, k)
			}
			slices.Sort(gotFresh)
			want := slices.Clone(tt.wantFresh)
			slices.Sort(want)
			if !slices.Equal(gotFresh, want) {
				t.Errorf("fresh = %v, want %v", gotFresh, want)
			}
		})
	}
}
