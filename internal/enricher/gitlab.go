package enricher

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/0xmzn/awelist/internal/types"
	"github.com/0xmzn/awelist/internal/urlkey"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

type GitlabProvider struct {
	token  string
	client *gitlab.Client
}

func NewGitlabProvider(token string) (*GitlabProvider, error) {
	c, err := gitlab.NewClient(token)
	if err != nil {
		return nil, err
	}
	return &GitlabProvider{
		token:  token,
		client: c,
	}, nil
}

func (p *GitlabProvider) Name() string {
	return "GitLab"
}

func (p *GitlabProvider) CanHandle(rawURL string) bool {
	repo, ok := urlkey.ParseRepo(rawURL)
	return ok && repo.Host == urlkey.GitlabHost
}

func (p *GitlabProvider) Enrich(ctx context.Context, urls []string, onEvent func(Event)) (*ProviderAttemptResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	results := make(map[string]*types.GitRepoMetadata)
	notFound := make(map[string]bool)
	skipped := make(map[string]string)

	if p.token == "" {
		emit(onEvent, Event{Kind: EventMissingCredential, Provider: p.Name(), Credential: "GITLAB_TOKEN"})
		for _, u := range urls {
			skipped[u] = "GITLAB_TOKEN not set"
		}
		return &ProviderAttemptResult{
			Metrics:      types.ProviderMetrics{Provider: p.Name(), Attempted: len(urls), Failed: len(urls)},
			EnrichedUrls: results,
			SkippedUrls:  skipped,
		}, nil
	}

	totalLinkCount := len(urls)
	successfulLinks := 0
	failedLinks := 0

	for _, u := range urls {
		meta, err := p.enrichSingle(ctx, u)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if err != nil {
			failedLinks++
			var rateLimitErr *ErrProviderRateLimit
			if errors.As(err, &rateLimitErr) {
				skipped[u] = rateLimitErr.Error()

				return &ProviderAttemptResult{
					Metrics: types.ProviderMetrics{
						Provider:   p.Name(),
						Attempted:  totalLinkCount,
						Successful: successfulLinks,
						Failed:     failedLinks,
					},
					EnrichedUrls: results,
					NotFoundUrls: notFound,
					SkippedUrls:  skipped,
				}, rateLimitErr
			}

			if errors.Is(err, ErrRepoNotFound) {
				notFound[u] = true
				continue
			}
			skipped[u] = err.Error()
			continue
		}
		successfulLinks++
		results[u] = meta
	}

	return &ProviderAttemptResult{
		Metrics: types.ProviderMetrics{
			Provider:   p.Name(),
			Attempted:  totalLinkCount,
			Successful: successfulLinks,
			Failed:     failedLinks,
		},
		EnrichedUrls: results,
		NotFoundUrls: notFound,
		SkippedUrls:  skipped,
	}, nil
}

func (p *GitlabProvider) enrichSingle(ctx context.Context, u string) (*types.GitRepoMetadata, error) {
	projectPath, err := p.getPath(u)
	if err != nil {
		return nil, err
	}

	project, resp, err := p.client.Projects.GetProject(projectPath, nil, gitlab.WithContext(ctx))

	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
			limitStr := resp.Header.Get("RateLimit-Limit")
			remainingStr := resp.Header.Get("RateLimit-Remaining")
			resetStr := resp.Header.Get("RateLimit-Reset")

			limit, _ := strconv.Atoi(limitStr)
			remaining, _ := strconv.Atoi(remainingStr)
			resetEpoch, _ := strconv.ParseInt(resetStr, 10, 64)

			return nil, &ErrProviderRateLimit{
				ID:        p.Name(),
				Limit:     limit,
				Remaining: remaining,
				ResetAt:   time.Unix(resetEpoch, 0),
			}
		}
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return nil, ErrRepoNotFound
		}
		return nil, err
	}

	meta := p.extractMetadataFromProject(project)
	return &meta, nil
}

func (p *GitlabProvider) extractMetadataFromProject(project *gitlab.Project) types.GitRepoMetadata {
	var lastUpdate time.Time
	if project.LastActivityAt != nil {
		lastUpdate = *project.LastActivityAt
	}

	return types.GitRepoMetadata{
		Stars:      int(project.StarCount),
		IsArchived: project.Archived,
		LastUpdate: lastUpdate,
		EnrichedAt: time.Now(),
	}
}

func (p *GitlabProvider) getPath(rawURL string) (string, error) {
	repo, ok := urlkey.ParseRepo(rawURL)
	if !ok || repo.Host != urlkey.GitlabHost {
		return "", fmt.Errorf("not a GitLab repository URL")
	}
	return repo.Path, nil
}
