package enricher

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/0xmzn/awelist/internal/types"
	"github.com/0xmzn/awelist/internal/urlkey"
	"github.com/shurcooL/githubv4"
	"golang.org/x/oauth2"
)

const (
	defaultGithubBatchSize  = 100
	defaultGithubRetryDelay = 2 * time.Second
	minGithubRetryBatchSize = 10
	maxGithubFailedBatches  = 3
)

type repoNode struct {
	StargazerCount   githubv4.Int
	IsArchived       githubv4.Boolean
	DefaultBranchRef *defaultBranchRefNode
}

type defaultBranchRefNode struct {
	Target struct {
		Commit struct {
			CommittedDate githubv4.DateTime
		} `graphql:"... on Commit"`
	}
}

type rateLimitInfo struct {
	Limit     githubv4.Int
	Remaining githubv4.Int
	ResetAt   githubv4.DateTime
}

type repoTarget struct {
	url   string
	owner string
	name  string
}

type GithubProvider struct {
	token      string
	gqlClient  *githubv4.Client
	batchSize  int
	retryDelay time.Duration
}

func NewGithubProvider(token string) *GithubProvider {
	src := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	httpClient := oauth2.NewClient(context.Background(), src)

	return &GithubProvider{
		token:      token,
		gqlClient:  githubv4.NewClient(httpClient),
		batchSize:  defaultGithubBatchSize,
		retryDelay: defaultGithubRetryDelay,
	}
}

func (p *GithubProvider) Name() string {
	return "GitHub"
}

func (p *GithubProvider) CanHandle(rawURL string) bool {
	repo, ok := urlkey.ParseRepo(rawURL)
	return ok && repo.Host == urlkey.GithubHost
}

func (p *GithubProvider) Enrich(ctx context.Context, urls []string, onEvent func(Event)) (*ProviderAttemptResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	results := make(map[string]*types.GitRepoMetadata)
	notFound := make(map[string]bool)
	skipped := make(map[string]string)

	if p.token == "" {
		emit(onEvent, Event{Kind: EventMissingCredential, Provider: p.Name(), Credential: "GITHUB_TOKEN"})
		for _, u := range urls {
			skipped[u] = "GITHUB_TOKEN not set"
		}
		return &ProviderAttemptResult{
			Metrics:      types.ProviderMetrics{Provider: p.Name(), Attempted: len(urls), Failed: len(urls)},
			EnrichedUrls: results,
			SkippedUrls:  skipped,
		}, nil
	}

	var targets []repoTarget
	for _, u := range urls {
		owner, name, err := p.parseURL(u)
		if err != nil {
			skipped[u] = err.Error()
			continue
		}
		targets = append(targets, repoTarget{url: u, owner: owner, name: name})
	}

	batches := chunkTargets(targets, p.batchSize)

	var lastRL rateLimitInfo
	var stopErr, lastErr error
	failedBatches := 0

	for i, batch := range batches {
		rl, failed, err := p.enrichWithRetry(ctx, batch, lastRL, results, notFound, skipped, onEvent)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if err != nil {
			stopErr = err
			markSkipped(batches[i:], results, notFound, skipped, err.Error())
			break
		}
		if failed != nil {
			lastErr = failed
		}

		if failed != nil && !anyDone(batch, results, notFound) {
			failedBatches++
		} else {
			failedBatches = 0
		}
		if failedBatches >= maxGithubFailedBatches {
			stopErr = fmt.Errorf("stopped after %d failed batches in a row: %w", failedBatches, lastErr)
			markSkipped(batches[i+1:], results, notFound, skipped, stopErr.Error())
			break
		}

		if rl != (rateLimitInfo{}) {
			lastRL = rl
		}

		if rl != (rateLimitInfo{}) && rl.Remaining <= 0 {
			stopErr = &ErrProviderRateLimit{
				ID:        p.Name(),
				Limit:     int(rl.Limit),
				Remaining: int(rl.Remaining),
				ResetAt:   rl.ResetAt.Time,
			}
			markSkipped(batches[i+1:], results, notFound, skipped, stopErr.Error())
			break
		}
	}

	if stopErr == nil && lastErr != nil {
		stopErr = fmt.Errorf("some repositories were skipped after failed requests: %w", lastErr)
	}

	return &ProviderAttemptResult{
		Metrics: types.ProviderMetrics{
			Provider:   p.Name(),
			Attempted:  len(urls),
			Successful: len(results),
			Failed:     len(notFound) + len(skipped),
		},
		EnrichedUrls: results,
		NotFoundUrls: notFound,
		SkippedUrls:  skipped,
	}, stopErr
}

func (p *GithubProvider) enrichWithRetry(ctx context.Context, batch []repoTarget, lastRL rateLimitInfo, results map[string]*types.GitRepoMetadata, notFound map[string]bool, skipped map[string]string, onEvent func(Event)) (rateLimitInfo, error, error) {
	if err := ctx.Err(); err != nil {
		return rateLimitInfo{}, nil, err
	}
	rl, err := p.enrichBatch(ctx, batch, lastRL, results, notFound)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return rateLimitInfo{}, nil, ctxErr
	}
	if err == nil {
		return rl, nil, nil
	}

	var authErr *ErrProviderAuth
	var rateErr *ErrProviderRateLimit
	if errors.As(err, &authErr) || errors.As(err, &rateErr) {
		return rateLimitInfo{}, nil, err
	}

	if len(batch) <= minGithubRetryBatchSize {
		markSkipped([][]repoTarget{batch}, results, notFound, skipped, err.Error())
		return rateLimitInfo{}, err, nil
	}

	emit(onEvent, Event{Kind: EventRetrying, Provider: p.Name(), Count: len(batch), Err: err})
	half := len(batch) / 2
	var failed error
	for _, part := range [][]repoTarget{batch[:half], batch[half:]} {
		if err := waitForRetry(ctx, p.retryDelay); err != nil {
			return rateLimitInfo{}, nil, err
		}
		partRL, partFailed, fatal := p.enrichWithRetry(ctx, part, lastRL, results, notFound, skipped, onEvent)
		if fatal != nil {
			return rateLimitInfo{}, nil, fatal
		}
		if partFailed != nil {
			failed = partFailed
		}
		if partRL != (rateLimitInfo{}) {
			rl, lastRL = partRL, partRL
		}
	}
	return rl, failed, nil
}

func waitForRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}
	return ctx.Err()
}

func anyDone(batch []repoTarget, results map[string]*types.GitRepoMetadata, notFound map[string]bool) bool {
	for _, t := range batch {
		if results[t.url] != nil || notFound[t.url] {
			return true
		}
	}
	return false
}

func (p *GithubProvider) enrichBatch(ctx context.Context, batch []repoTarget, lastRL rateLimitInfo, results map[string]*types.GitRepoMetadata, notFound map[string]bool) (rateLimitInfo, error) {
	queryPtr := reflect.New(buildQueryType(len(batch)))

	variables := make(map[string]any, len(batch)*2)
	for i, t := range batch {
		variables[fmt.Sprintf("o%d", i)] = githubv4.String(t.owner)
		variables[fmt.Sprintf("n%d", i)] = githubv4.String(t.name)
	}

	err := p.gqlClient.Query(ctx, queryPtr.Interface(), variables)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "401") {
			return rateLimitInfo{}, &ErrProviderAuth{ID: p.Name(), Reason: "invalid or missing token"}
		}
		if strings.Contains(strings.ToLower(msg), "rate limit") {
			return rateLimitInfo{}, &ErrProviderRateLimit{
				ID:        p.Name(),
				Limit:     int(lastRL.Limit),
				Remaining: int(lastRL.Remaining),
				ResetAt:   lastRL.ResetAt.Time,
			}
		}
	}

	qv := queryPtr.Elem()
	rl := qv.FieldByName("RateLimit").Interface().(rateLimitInfo)

	if err != nil && rl.Limit == 0 {
		return rateLimitInfo{}, fmt.Errorf("graphql query failed: %w", err)
	}

	for i, t := range batch {
		repo := qv.FieldByName(fmt.Sprintf("R%d", i)).Interface().(*repoNode)
		if repo == nil {
			notFound[t.url] = true
			continue
		}

		var lastUpdate time.Time
		if repo.DefaultBranchRef != nil {
			lastUpdate = repo.DefaultBranchRef.Target.Commit.CommittedDate.Time
		}

		results[t.url] = &types.GitRepoMetadata{
			Stars:      int(repo.StargazerCount),
			IsArchived: bool(repo.IsArchived),
			LastUpdate: lastUpdate,
			EnrichedAt: time.Now(),
		}
	}

	return rl, nil
}

func buildQueryType(n int) reflect.Type {
	fields := []reflect.StructField{
		{Name: "RateLimit", Type: reflect.TypeOf(rateLimitInfo{})},
	}
	for i := range n {
		fields = append(fields, reflect.StructField{
			Name: fmt.Sprintf("R%d", i),
			Type: reflect.TypeOf((*repoNode)(nil)),
			Tag:  reflect.StructTag(fmt.Sprintf(`graphql:"r%d: repository(owner: $o%d, name: $n%d)"`, i, i, i)),
		})
	}
	return reflect.StructOf(fields)
}

func chunkTargets(targets []repoTarget, size int) [][]repoTarget {
	var batches [][]repoTarget
	for i := 0; i < len(targets); i += size {
		batches = append(batches, targets[i:min(i+size, len(targets))])
	}
	return batches
}

func markSkipped(batches [][]repoTarget, results map[string]*types.GitRepoMetadata, notFound map[string]bool, skipped map[string]string, reason string) {
	for _, batch := range batches {
		for _, t := range batch {
			if results[t.url] != nil || notFound[t.url] {
				continue
			}
			if _, ok := skipped[t.url]; !ok {
				skipped[t.url] = reason
			}
		}
	}
}

func (p *GithubProvider) parseURL(rawURL string) (owner, repo string, err error) {
	r, ok := urlkey.ParseRepo(rawURL)
	if !ok || r.Host != urlkey.GithubHost {
		return "", "", fmt.Errorf("not a GitHub repository URL")
	}

	owner, repo, _ = strings.Cut(r.Path, "/")
	return owner, repo, nil
}
