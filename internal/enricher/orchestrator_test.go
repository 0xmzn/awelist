package enricher

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/0xmzn/awelist/internal/types"
)

func newLink(url string) *types.Link {
	return &types.Link{URL: url, Title: "Test"}
}

func githubOnly(u string) bool { return strings.HasPrefix(u, "github.com/") }

func TestOrchestrator_EnrichList(t *testing.T) {
	reconciler := NewReconciler()

	t.Run("routes keys to providers and writes stats", func(t *testing.T) {
		list := types.List{
			{Links: []*types.Link{newLink("https://github.com/User/Repo"), newLink("https://gitlab.com/user/repo")}},
		}

		gh := &mockProvider{
			name:          "github",
			canHandleFunc: githubOnly,
			enrichFunc: func(keys []string) (*ProviderAttemptResult, error) {
				return &ProviderAttemptResult{
					EnrichedUrls: map[string]*types.GitRepoMetadata{"github.com/user/repo": {Stars: 10}},
				}, nil
			},
		}
		gl := &mockProvider{
			name:          "gitlab",
			canHandleFunc: func(u string) bool { return strings.HasPrefix(u, "gitlab.com/") },
			enrichFunc: func(keys []string) (*ProviderAttemptResult, error) {
				return &ProviderAttemptResult{
					EnrichedUrls: map[string]*types.GitRepoMetadata{"gitlab.com/user/repo": {Stars: 20}},
				}, nil
			},
		}

		res, err := NewOrchestrator(reconciler, gh, gl).EnrichList(t.Context(), list, nil, 24*time.Hour, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if s := res.Lock.Repos["github.com/user/repo"]; s == nil || s.Status != types.StatusOK || s.Stars != 10 {
			t.Errorf("github entry = %+v", s)
		}
		if s := res.Lock.Repos["gitlab.com/user/repo"]; s == nil || s.Status != types.StatusOK || s.Stars != 20 {
			t.Errorf("gitlab entry = %+v", s)
		}
		if res.Lock.Version != types.LockVersion {
			t.Errorf("version = %d, want %d", res.Lock.Version, types.LockVersion)
		}
	})

	t.Run("fetches a url shared by several links once", func(t *testing.T) {
		list := types.List{
			{Title: "A", Links: []*types.Link{newLink("https://github.com/dup/repo")}},
			{Title: "B", Links: []*types.Link{newLink("http://www.github.com/Dup/Repo.git")}},
		}

		var got []string
		p := &mockProvider{
			name:          "github",
			canHandleFunc: githubOnly,
			enrichFunc: func(keys []string) (*ProviderAttemptResult, error) {
				got = keys
				return &ProviderAttemptResult{
					EnrichedUrls: map[string]*types.GitRepoMetadata{"github.com/dup/repo": {Stars: 7}},
				}, nil
			},
		}

		res, _ := NewOrchestrator(reconciler, p).EnrichList(t.Context(), list, nil, 24*time.Hour, nil)

		if len(got) != 1 || got[0] != "github.com/dup/repo" {
			t.Errorf("provider got %v, want [github.com/dup/repo]", got)
		}
		if len(res.Lock.Repos) != 1 {
			t.Errorf("expected 1 entry, got %v", res.Lock.Repos)
		}
	})

	t.Run("marks unhandled links as unsupported", func(t *testing.T) {
		list := types.List{{Links: []*types.Link{newLink("https://www.Meetup.com/GoBerlin/"), newLink("https://meetup.com/GoBerlin")}}}

		p := &mockProvider{name: "github", canHandleFunc: githubOnly}
		res, _ := NewOrchestrator(reconciler, p).EnrichList(t.Context(), list, nil, 24*time.Hour, nil)

		s := res.Lock.Repos["meetup.com/GoBerlin"]
		if s == nil || s.Status != types.StatusUnsupported {
			t.Errorf("entry = %+v, repos = %v", s, res.Lock.Repos)
		}
		if len(res.Lock.Repos) != 1 {
			t.Errorf("expected 1 entry, got %d", len(res.Lock.Repos))
		}
	})

	t.Run("records not found repositories", func(t *testing.T) {
		list := types.List{{Links: []*types.Link{newLink("https://github.com/gone/gone")}}}

		p := &mockProvider{
			name:          "github",
			canHandleFunc: githubOnly,
			enrichFunc: func(keys []string) (*ProviderAttemptResult, error) {
				return &ProviderAttemptResult{NotFoundUrls: map[string]bool{"github.com/gone/gone": true}}, nil
			},
		}
		res, _ := NewOrchestrator(reconciler, p).EnrichList(t.Context(), list, nil, 24*time.Hour, nil)

		s := res.Lock.Repos["github.com/gone/gone"]
		if s == nil || s.Status != types.StatusNotFound || s.EnrichedAt.IsZero() {
			t.Errorf("entry = %+v", s)
		}
	})

	t.Run("does not write temporary failures", func(t *testing.T) {
		list := types.List{{Links: []*types.Link{newLink("https://github.com/a/a"), newLink("https://github.com/b/b")}}}

		p := &mockProvider{
			name:          "github",
			canHandleFunc: githubOnly,
			enrichFunc: func(keys []string) (*ProviderAttemptResult, error) {
				return &ProviderAttemptResult{
					EnrichedUrls: map[string]*types.GitRepoMetadata{"github.com/a/a": {Stars: 5}},
					SkippedUrls:  map[string]string{"github.com/b/b": "rate limited"},
				}, &ErrProviderRateLimit{ID: "github"}
			},
		}
		var events []Event
		res, err := NewOrchestrator(reconciler, p).EnrichList(t.Context(), list, nil, 24*time.Hour, func(event Event) {
			events = append(events, event)
		})
		if err != nil {
			t.Fatalf("orchestrator should swallow provider errors, got %v", err)
		}
		if len(events) != 4 || events[0].Kind != EventStarted || events[0].Count != 2 ||
			events[1].Kind != EventProviderStarted || events[1].Provider != "github" || events[1].Count != 2 ||
			events[2].Kind != EventRateLimited || events[3].Kind != EventCompleted {
			t.Fatalf("unexpected events: %+v", events)
		}
		var rateLimitErr *ErrProviderRateLimit
		if !errors.As(events[2].Err, &rateLimitErr) || events[2].Provider != "github" {
			t.Errorf("expected rate limit details, got %+v", events[2])
		}

		if res.Lock.Repos["github.com/a/a"] == nil {
			t.Error("expected data received before the failure to be kept")
		}
		if _, ok := res.Lock.Repos["github.com/b/b"]; ok {
			t.Error("temporary failure must not be written to the lock")
		}
		if res.Failed["github.com/b/b"] != "rate limited" {
			t.Errorf("failed = %v", res.Failed)
		}
	})

	t.Run("treats keys missing from the provider result as failed", func(t *testing.T) {
		list := types.List{{Links: []*types.Link{newLink("https://github.com/a/a")}}}

		p := &mockProvider{
			name:          "github",
			canHandleFunc: githubOnly,
			enrichFunc: func(keys []string) (*ProviderAttemptResult, error) {
				return nil, errors.New("boom")
			},
		}
		res, _ := NewOrchestrator(reconciler, p).EnrichList(t.Context(), list, nil, 24*time.Hour, nil)

		if res.Failed["github.com/a/a"] != "boom" {
			t.Errorf("failed = %v", res.Failed)
		}
	})

	t.Run("keeps stale stats when a refresh fails", func(t *testing.T) {
		list := types.List{{Links: []*types.Link{newLink("https://github.com/a/a")}}}
		old := &types.RepoStats{Status: types.StatusOK, Stars: 3, EnrichedAt: time.Now().Add(-48 * time.Hour)}
		prev := &types.Lock{Version: types.LockVersion, Repos: map[string]*types.RepoStats{"github.com/a/a": old}}

		p := &mockProvider{
			name:          "github",
			canHandleFunc: githubOnly,
			enrichFunc: func(keys []string) (*ProviderAttemptResult, error) {
				return &ProviderAttemptResult{SkippedUrls: map[string]string{"github.com/a/a": "502"}}, nil
			},
		}
		res, _ := NewOrchestrator(reconciler, p).EnrichList(t.Context(), list, prev, 24*time.Hour, nil)

		if res.Lock.Repos["github.com/a/a"] != old {
			t.Errorf("expected stale entry to be kept, got %+v", res.Lock.Repos["github.com/a/a"])
		}
	})

	t.Run("skips fresh entries and prunes removed links", func(t *testing.T) {
		list := types.List{{Links: []*types.Link{newLink("https://github.com/a/a")}}}
		prev := &types.Lock{Version: types.LockVersion, Repos: map[string]*types.RepoStats{
			"github.com/a/a":       {Status: types.StatusOK, EnrichedAt: time.Now()},
			"github.com/gone/gone": {Status: types.StatusOK, EnrichedAt: time.Now()},
		}}

		called := false
		p := &mockProvider{
			name:          "github",
			canHandleFunc: githubOnly,
			enrichFunc: func(keys []string) (*ProviderAttemptResult, error) {
				called = true
				return &ProviderAttemptResult{}, nil
			},
		}
		res, _ := NewOrchestrator(reconciler, p).EnrichList(t.Context(), list, prev, 24*time.Hour, nil)

		if called {
			t.Error("provider should not be called when every entry is fresh")
		}
		if _, ok := res.Lock.Repos["github.com/gone/gone"]; ok {
			t.Error("entry for removed link should be pruned")
		}
		if res.Lock.Repos["github.com/a/a"] == nil {
			t.Error("fresh entry should be kept")
		}
	})

	t.Run("traverses deep category trees", func(t *testing.T) {
		list := types.List{
			{Title: "Root", Subcategories: []*types.Category{
				{Title: "Nested", Links: []*types.Link{newLink("https://github.com/deep/repo")}},
			}},
		}

		p := &mockProvider{
			name:          "github",
			canHandleFunc: githubOnly,
			enrichFunc: func(keys []string) (*ProviderAttemptResult, error) {
				return &ProviderAttemptResult{
					EnrichedUrls: map[string]*types.GitRepoMetadata{"github.com/deep/repo": {Stars: 123}},
				}, nil
			},
		}
		res, _ := NewOrchestrator(reconciler, p).EnrichList(t.Context(), list, nil, 24*time.Hour, nil)

		if s := res.Lock.Repos["github.com/deep/repo"]; s == nil || s.Stars != 123 {
			t.Errorf("entry = %+v", s)
		}
	})
}

type mockProvider struct {
	name          string
	canHandleFunc func(string) bool
	enrichFunc    func([]string) (*ProviderAttemptResult, error)
}

func (m *mockProvider) Name() string            { return m.name }
func (m *mockProvider) CanHandle(u string) bool { return m.canHandleFunc(u) }
func (m *mockProvider) Enrich(_ context.Context, urls []string, _ func(Event)) (*ProviderAttemptResult, error) {
	if m.enrichFunc != nil {
		return m.enrichFunc(urls)
	}
	return &ProviderAttemptResult{}, nil
}
