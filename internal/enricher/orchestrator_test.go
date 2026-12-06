package enricher

import (
	"errors"
	"testing"
	"time"

	"github.com/0xmzn/awelist/internal/types"
)

func newLink(url string) *types.Link {
	return &types.Link{URL: url, Title: "Test"}
}

func TestOrchestrator_EnrichList(t *testing.T) {
	reconciler := NewReconciler()

	t.Run("successfully routes links to correct providers", func(t *testing.T) {
		urlGH := "https://github.com/user/repo"
		urlGL := "https://gitlab.com/user/repo"

		yamlList := types.List{
			{Links: []*types.Link{newLink(urlGH), newLink(urlGL)}},
		}

		ghProvider := &mockProvider{
			name:          "github",
			canHandleFunc: func(u string) bool { return u == urlGH },
			enrichFunc: func(urls []string) (*ProviderAttemptResult, error) {
				return &ProviderAttemptResult{
					EnrichedUrls: map[string]*types.GitRepoMetadata{urlGH: {Stars: 10}},
				}, nil
			},
		}

		glProvider := &mockProvider{
			name:          "gitlab",
			canHandleFunc: func(u string) bool { return u == urlGL },
			enrichFunc: func(urls []string) (*ProviderAttemptResult, error) {
				return &ProviderAttemptResult{
					EnrichedUrls: map[string]*types.GitRepoMetadata{urlGL: {Stars: 20}},
				}, nil
			},
		}

		orch := NewOrchestrator(reconciler, ghProvider, glProvider)
		_, _, _, err := orch.EnrichList(yamlList, nil, 24*time.Hour)

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if yamlList[0].Links[0].RepoMetadata.Stars != 10 {
			t.Errorf("GitHub link stars mismatch: got %d", yamlList[0].Links[0].RepoMetadata.Stars)
		}
		if yamlList[0].Links[1].RepoMetadata.Stars != 20 {
			t.Errorf("GitLab link stars mismatch: got %d", yamlList[0].Links[1].RepoMetadata.Stars)
		}
	})

	t.Run("handles provider rate limit without stopping", func(t *testing.T) {
		url := "https://github.com/limit/me"
		yamlList := types.List{{Links: []*types.Link{newLink(url)}}}

		p := &mockProvider{
			name:          "github",
			canHandleFunc: func(u string) bool { return true },
			enrichFunc: func(urls []string) (*ProviderAttemptResult, error) {
				return &ProviderAttemptResult{EnrichedUrls: nil}, errors.New("limit reached")
			},
		}

		orch := NewOrchestrator(reconciler, p)
		_, _, _, err := orch.EnrichList(yamlList, nil, 24*time.Hour)

		if err != nil {
			t.Errorf("Orchestrator should swallow rate limit errors, but returned: %v", err)
		}
	})

	t.Run("preserves data received before a failure", func(t *testing.T) {
		url1 := "https://ok.com"
		url2 := "https://fail.com"
		yamlList := types.List{{Links: []*types.Link{newLink(url1), newLink(url2)}}}

		p := &mockProvider{
			name:          "mixed",
			canHandleFunc: func(u string) bool { return true },
			enrichFunc: func(urls []string) (*ProviderAttemptResult, error) {
				res := &ProviderAttemptResult{
					EnrichedUrls: map[string]*types.GitRepoMetadata{url1: {Stars: 5}},
				}
				return res, errors.New("something went wrong")
			},
		}

		orch := NewOrchestrator(reconciler, p)
		orch.EnrichList(yamlList, nil, 24*time.Hour)

		if yamlList[0].Links[0].RepoMetadata == nil {
			t.Error("expected link1 to have metadata despite subsequent error")
		}
		if yamlList[0].Links[1].RepoMetadata != nil {
			t.Error("expected link2 to be empty as it wasn't in EnrichedUrls")
		}
	})

	t.Run("traverses deep category trees", func(t *testing.T) {
		url := "https://deep.com"
		yamlList := types.List{
			{
				Title: "Root",
				Subcategories: []*types.Category{
					{Title: "Nested", Links: []*types.Link{newLink(url)}},
				},
			},
		}

		p := &mockProvider{
			name:          "any",
			canHandleFunc: func(u string) bool { return true },
			enrichFunc: func(urls []string) (*ProviderAttemptResult, error) {
				return &ProviderAttemptResult{
					EnrichedUrls: map[string]*types.GitRepoMetadata{url: {Stars: 123}},
				}, nil
			},
		}

		orch := NewOrchestrator(reconciler, p)
		orch.EnrichList(yamlList, nil, 24*time.Hour)

		meta := yamlList[0].Subcategories[0].Links[0].RepoMetadata
		if meta == nil || meta.Stars != 123 {
			t.Errorf("failed to enrich deeply nested link, got: %+v", meta)
		}
	})

	t.Run("enriches every link that shares a url", func(t *testing.T) {
		url := "https://github.com/dup/repo"
		first, second := newLink(url), newLink(url)
		yamlList := types.List{
			{Title: "A", Links: []*types.Link{first}},
			{Title: "B", Links: []*types.Link{second}},
		}

		var gotURLs []string
		p := &mockProvider{
			name:          "github",
			canHandleFunc: func(u string) bool { return true },
			enrichFunc: func(urls []string) (*ProviderAttemptResult, error) {
				gotURLs = urls
				return &ProviderAttemptResult{
					EnrichedUrls: map[string]*types.GitRepoMetadata{url: {Stars: 7}},
				}, nil
			},
		}

		orch := NewOrchestrator(reconciler, p)
		orch.EnrichList(yamlList, nil, 24*time.Hour)

		if len(gotURLs) != 1 {
			t.Errorf("expected provider to receive the url once, got %v", gotURLs)
		}
		for i, l := range []*types.Link{first, second} {
			if l.RepoMetadata == nil || l.RepoMetadata.Stars != 7 {
				t.Errorf("link %d: expected metadata with 7 stars, got %+v", i, l.RepoMetadata)
			}
		}
	})

	t.Run("reports a duplicated unhandled url once", func(t *testing.T) {
		url := "https://unsupported.com"
		yamlList := types.List{{Links: []*types.Link{newLink(url), newLink(url)}}}

		p := &mockProvider{
			name:          "github-only",
			canHandleFunc: func(u string) bool { return false },
		}

		orch := NewOrchestrator(reconciler, p)
		_, _, unhandled, _ := orch.EnrichList(yamlList, nil, 24*time.Hour)

		if len(unhandled) != 1 {
			t.Errorf("expected 1 unhandled url, got %v", unhandled)
		}
	})

	t.Run("ignores urls with no matching provider", func(t *testing.T) {
		yamlList := types.List{{Links: []*types.Link{newLink("https://unsupported.com")}}}

		p := &mockProvider{
			name:          "github-only",
			canHandleFunc: func(u string) bool { return false },
		}

		orch := NewOrchestrator(reconciler, p)
		_, _, _, err := orch.EnrichList(yamlList, nil, 24*time.Hour)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if yamlList[0].Links[0].RepoMetadata != nil {
			t.Error("metadata should remain nil for unsupported URLs")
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
func (m *mockProvider) Enrich(urls []string) (*ProviderAttemptResult, error) {
	if m.enrichFunc != nil {
		return m.enrichFunc(urls)
	}
	return &ProviderAttemptResult{}, nil
}
