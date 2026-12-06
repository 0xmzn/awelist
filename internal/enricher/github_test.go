package enricher

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/h2non/gock"
	"github.com/shurcooL/githubv4"
)

func newTestGithubProvider(batchSize int) *GithubProvider {
	return &GithubProvider{
		token:     "test-token",
		gqlClient: githubv4.NewClient(&http.Client{Transport: &gock.Transport{}}),
		batchSize: batchSize,
	}
}

func githubURLs(n int) []string {
	urls := make([]string, n)
	for i := range urls {
		urls[i] = fmt.Sprintf("https://github.com/user/repo-%d", i)
	}
	return urls
}

func mockRepos(n, stars int) {
	data := map[string]any{"rateLimit": map[string]any{"limit": 5000, "remaining": 4000, "resetAt": "2024-01-01T00:00:00Z"}}
	for i := range n {
		data[fmt.Sprintf("r%d", i)] = map[string]any{"stargazerCount": stars, "isArchived": false, "defaultBranchRef": map[string]any{"target": map[string]any{"committedDate": "2024-02-25T12:00:00Z"}}}
	}
	gock.New("https://api.github.com").Post("/graphql").Reply(200).JSON(map[string]any{"data": data})
}

func mockStatus(status int) {
	gock.New("https://api.github.com").Post("/graphql").Reply(status).BodyString("<html>Bad Gateway</html>")
}

func TestGithubProviderCancelsRetry(t *testing.T) {
	defer gock.Off()
	mockStatus(http.StatusBadGateway)
	provider := newTestGithubProvider(100)
	provider.retryDelay = 5 * time.Second
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	start := time.Now()
	result, err := provider.Enrich(ctx, githubURLs(20), func(event Event) {
		if event.Kind == EventRetrying {
			if event.Provider != "GitHub" || event.Count != 20 || event.Err == nil {
				t.Errorf("unexpected retry event: %+v", event)
			}
			cancel()
		}
	})
	if result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("Enrich() = %+v, %v; want no result and context.Canceled", result, err)
	}
	if time.Since(start) >= provider.retryDelay {
		t.Error("cancellation did not interrupt the retry delay")
	}
	if !gock.IsDone() || gock.HasUnmatchedRequest() {
		t.Error("expected the initial request only")
	}
}

func TestGithubProvider_Enrich(t *testing.T) {
	t.Run("Successfully enrich multiple repos in a single batch", func(t *testing.T) {
		defer gock.Off()

		gock.New("https://api.github.com").
			Post("/graphql").
			Reply(200).
			JSON(map[string]any{
				"data": map[string]any{
					"rateLimit": map[string]any{"limit": 5000, "remaining": 4998, "resetAt": "2024-01-01T00:00:00Z"},
					"r0":        map[string]any{"stargazerCount": 150, "isArchived": false, "defaultBranchRef": map[string]any{"target": map[string]any{"committedDate": "2024-02-25T12:00:00Z"}}},
					"r1":        map[string]any{"stargazerCount": 42, "isArchived": false, "defaultBranchRef": map[string]any{"target": map[string]any{"committedDate": "2024-02-20T08:00:00Z"}}},
				},
			})

		provider := newTestGithubProvider(50)

		urls := []string{
			"https://github.com/user/repo-a",
			"https://github.com/user/repo-b",
		}

		results, err := provider.Enrich(t.Context(), urls, nil)
		if err != nil {
			t.Fatalf("Enrich returned unexpected error: %v", err)
		}

		if results.Metrics.Attempted != 2 || results.Metrics.Successful != 2 || results.Metrics.Failed != 0 {
			t.Errorf("unexpected metrics: %+v", results.Metrics)
		}

		meta := results.EnrichedUrls[urls[0]]
		if meta == nil || meta.Stars != 150 || meta.IsArchived {
			t.Fatalf("unexpected metadata for repo-a: %+v", meta)
		}
		if meta.LastUpdate.IsZero() || meta.EnrichedAt.IsZero() {
			t.Error("expected LastUpdate and EnrichedAt to be set for repo-a")
		}

		meta = results.EnrichedUrls[urls[1]]
		if meta == nil || meta.Stars != 42 {
			t.Errorf("unexpected metadata for repo-b: %+v", meta)
		}
	})

	t.Run("Splits requests into multiple batches", func(t *testing.T) {
		defer gock.Off()

		gock.New("https://api.github.com").
			Post("/graphql").
			Reply(200).
			JSON(map[string]any{
				"data": map[string]any{
					"rateLimit": map[string]any{"limit": 5000, "remaining": 4999, "resetAt": "2024-01-01T00:00:00Z"},
					"r0":        map[string]any{"stargazerCount": 150, "isArchived": false, "defaultBranchRef": map[string]any{"target": map[string]any{"committedDate": "2024-02-25T12:00:00Z"}}},
				},
			})

		gock.New("https://api.github.com").
			Post("/graphql").
			Reply(200).
			JSON(map[string]any{
				"data": map[string]any{
					"rateLimit": map[string]any{"limit": 5000, "remaining": 4998, "resetAt": "2024-01-01T00:00:00Z"},
					"r0":        map[string]any{"stargazerCount": 42, "isArchived": false, "defaultBranchRef": map[string]any{"target": map[string]any{"committedDate": "2024-02-20T08:00:00Z"}}},
				},
			})

		provider := newTestGithubProvider(1)

		urls := []string{
			"https://github.com/user/repo-a",
			"https://github.com/user/repo-b",
		}

		results, err := provider.Enrich(t.Context(), urls, nil)
		if err != nil {
			t.Fatalf("Enrich returned unexpected error: %v", err)
		}

		if results.Metrics.Successful != 2 {
			t.Errorf("expected 2 successful, got %d", results.Metrics.Successful)
		}
		if results.EnrichedUrls[urls[0]] == nil || results.EnrichedUrls[urls[0]].Stars != 150 {
			t.Errorf("unexpected result for repo-a: %+v", results.EnrichedUrls[urls[0]])
		}
		if results.EnrichedUrls[urls[1]] == nil || results.EnrichedUrls[urls[1]].Stars != 42 {
			t.Errorf("unexpected result for repo-b: %+v", results.EnrichedUrls[urls[1]])
		}
	})

	t.Run("Marks unresolved repositories as skipped", func(t *testing.T) {
		defer gock.Off()

		gock.New("https://api.github.com").
			Post("/graphql").
			Reply(200).
			JSON(map[string]any{
				"data": map[string]any{
					"rateLimit": map[string]any{"limit": 5000, "remaining": 4999, "resetAt": "2024-01-01T00:00:00Z"},
					"r0":        nil,
					"r1":        map[string]any{"stargazerCount": 42, "isArchived": false, "defaultBranchRef": map[string]any{"target": map[string]any{"committedDate": "2024-02-20T08:00:00Z"}}},
				},
				"errors": []map[string]any{
					{"message": "Could not resolve to a Repository with the name 'user/repo-missing'.", "type": "NOT_FOUND", "path": []string{"r0"}},
				},
			})

		provider := newTestGithubProvider(50)

		urls := []string{
			"https://github.com/user/repo-missing",
			"https://github.com/user/repo-b",
		}

		results, err := provider.Enrich(t.Context(), urls, nil)
		if err != nil {
			t.Fatalf("Enrich returned unexpected error: %v", err)
		}

		if results.Metrics.Successful != 1 || results.Metrics.Failed != 1 {
			t.Errorf("unexpected metrics: %+v", results.Metrics)
		}
		if !results.NotFoundUrls[urls[0]] {
			t.Errorf("expected %s to be not found, got notFound=%v", urls[0], results.NotFoundUrls)
		}
		if results.EnrichedUrls[urls[1]] == nil || results.EnrichedUrls[urls[1]].Stars != 42 {
			t.Errorf("unexpected result for %s: %+v", urls[1], results.EnrichedUrls[urls[1]])
		}
	})

	t.Run("Stops proactively when rate limit is exhausted", func(t *testing.T) {
		defer gock.Off()

		gock.New("https://api.github.com").
			Post("/graphql").
			Reply(200).
			JSON(map[string]any{
				"data": map[string]any{
					"rateLimit": map[string]any{"limit": 5000, "remaining": 0, "resetAt": "2024-01-01T00:00:00Z"},
					"r0":        map[string]any{"stargazerCount": 150, "isArchived": false, "defaultBranchRef": map[string]any{"target": map[string]any{"committedDate": "2024-02-25T12:00:00Z"}}},
				},
			})

		provider := newTestGithubProvider(1)

		urls := []string{
			"https://github.com/user/repo-a",
			"https://github.com/user/repo-b",
		}

		results, err := provider.Enrich(t.Context(), urls, nil)

		var rateLimitErr *ErrProviderRateLimit
		if !errors.As(err, &rateLimitErr) {
			t.Fatalf("expected *ErrProviderRateLimit, got %T: %v", err, err)
		}

		if results.EnrichedUrls[urls[0]] == nil || results.EnrichedUrls[urls[0]].Stars != 150 {
			t.Errorf("expected repo-a to be enriched, got %+v", results.EnrichedUrls[urls[0]])
		}
		if _, ok := results.SkippedUrls[urls[1]]; !ok {
			t.Errorf("expected repo-b to be skipped due to rate limit, got skipped=%v", results.SkippedUrls)
		}
	})

	t.Run("Handles reactive rate limit errors", func(t *testing.T) {
		defer gock.Off()

		gock.New("https://api.github.com").
			Post("/graphql").
			Reply(200).
			JSON(map[string]any{
				"data": nil,
				"errors": []map[string]any{
					{"message": "API rate limit exceeded for installation ID 123."},
				},
			})

		provider := newTestGithubProvider(50)

		urls := []string{"https://github.com/user/repo-a"}

		results, err := provider.Enrich(t.Context(), urls, nil)

		var rateLimitErr *ErrProviderRateLimit
		if !errors.As(err, &rateLimitErr) {
			t.Fatalf("expected *ErrProviderRateLimit, got %T: %v", err, err)
		}
		if _, ok := results.SkippedUrls[urls[0]]; !ok {
			t.Errorf("expected %s to be skipped, got skipped=%v", urls[0], results.SkippedUrls)
		}
	})

	t.Run("Returns ErrProviderAuth on 401", func(t *testing.T) {
		defer gock.Off()

		gock.New("https://api.github.com").
			Post("/graphql").
			Reply(401).
			JSON(map[string]string{"message": "Bad credentials"})

		provider := newTestGithubProvider(50)

		urls := []string{"https://github.com/user/repo-a"}

		results, err := provider.Enrich(t.Context(), urls, nil)

		var authErr *ErrProviderAuth
		if !errors.As(err, &authErr) {
			t.Fatalf("expected *ErrProviderAuth, got %T: %v", err, err)
		}
		if _, ok := results.SkippedUrls[urls[0]]; !ok {
			t.Errorf("expected %s to be skipped, got skipped=%v", urls[0], results.SkippedUrls)
		}
	})
	t.Run("Retries a failed batch in halves", func(t *testing.T) {
		defer gock.Off()
		mockStatus(502)
		mockRepos(10, 7)
		mockRepos(10, 8)

		urls := githubURLs(20)
		results, err := newTestGithubProvider(100).Enrich(t.Context(), urls, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(results.EnrichedUrls) != 20 || len(results.SkippedUrls) != 0 {
			t.Fatalf("enriched %d, skipped %v", len(results.EnrichedUrls), results.SkippedUrls)
		}
		if results.EnrichedUrls[urls[0]].Stars != 7 || results.EnrichedUrls[urls[19]].Stars != 8 {
			t.Errorf("halves mapped to the wrong repos: %d, %d", results.EnrichedUrls[urls[0]].Stars, results.EnrichedUrls[urls[19]].Stars)
		}
		if !gock.IsDone() {
			t.Error("expected all mocked requests to be used")
		}
	})

	t.Run("Skips a batch that keeps failing and continues with the next", func(t *testing.T) {
		defer gock.Off()
		mockStatus(502)
		mockRepos(5, 3)

		urls := githubURLs(10)
		results, err := newTestGithubProvider(5).Enrich(t.Context(), urls, nil)
		if err == nil || !strings.Contains(err.Error(), "skipped after failed requests") {
			t.Fatalf("expected a non-fatal error, got %v", err)
		}
		var rateErr *ErrProviderRateLimit
		var authErr *ErrProviderAuth
		if errors.As(err, &rateErr) || errors.As(err, &authErr) {
			t.Fatalf("expected a transient error, got %T", err)
		}
		for _, u := range urls[:5] {
			if _, ok := results.SkippedUrls[u]; !ok {
				t.Errorf("%s should be skipped", u)
			}
		}
		for _, u := range urls[5:] {
			if results.EnrichedUrls[u] == nil {
				t.Errorf("%s should be enriched", u)
			}
		}
		if results.Metrics.Successful != 5 || results.Metrics.Failed != 5 {
			t.Errorf("unexpected metrics: %+v", results.Metrics)
		}
	})

	t.Run("Keeps the half that succeeded", func(t *testing.T) {
		defer gock.Off()
		mockStatus(502)
		mockRepos(10, 1)
		mockStatus(504)

		urls := githubURLs(20)
		results, _ := newTestGithubProvider(100).Enrich(t.Context(), urls, nil)
		if len(results.EnrichedUrls) != 10 || len(results.SkippedUrls) != 10 {
			t.Fatalf("enriched %d, skipped %d", len(results.EnrichedUrls), len(results.SkippedUrls))
		}
		for _, u := range urls[:10] {
			if _, ok := results.SkippedUrls[u]; ok {
				t.Errorf("%s was enriched but is also marked skipped", u)
			}
		}
	})

	t.Run("Stops after several failed batches in a row", func(t *testing.T) {
		defer gock.Off()
		for range maxGithubFailedBatches {
			mockStatus(502)
		}

		urls := githubURLs(10 * (maxGithubFailedBatches + 2))
		results, err := newTestGithubProvider(10).Enrich(t.Context(), urls, nil)
		if err == nil || !strings.Contains(err.Error(), "in a row") {
			t.Fatalf("expected the run to stop, got %v", err)
		}
		if len(results.SkippedUrls) != len(urls) {
			t.Errorf("skipped %d of %d", len(results.SkippedUrls), len(urls))
		}
		if !gock.IsDone() || gock.HasUnmatchedRequest() {
			t.Error("expected exactly one request per failed batch and none after stopping")
		}
	})

	t.Run("Stops on authentication errors during a retry", func(t *testing.T) {
		defer gock.Off()
		mockStatus(502)
		mockRepos(10, 1)
		gock.New("https://api.github.com").Post("/graphql").Reply(401).JSON(map[string]string{"message": "Bad credentials"})

		urls := githubURLs(40)
		results, err := newTestGithubProvider(20).Enrich(t.Context(), urls, nil)
		var authErr *ErrProviderAuth
		if !errors.As(err, &authErr) {
			t.Fatalf("expected *ErrProviderAuth, got %T: %v", err, err)
		}
		if len(results.EnrichedUrls) != 10 || len(results.SkippedUrls) != 30 {
			t.Errorf("enriched %d, skipped %d", len(results.EnrichedUrls), len(results.SkippedUrls))
		}
	})
}
