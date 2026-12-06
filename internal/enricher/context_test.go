package enricher

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/shurcooL/githubv4"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestProvidersForwardCancellationToRequests(t *testing.T) {
	for _, tt := range []struct {
		name     string
		url      string
		provider func(*testing.T, *http.Client) Provider
	}{
		{
			name: "GitHub",
			url:  "https://github.com/user/repo",
			provider: func(_ *testing.T, client *http.Client) Provider {
				p := newTestGithubProvider(10)
				p.gqlClient = githubv4.NewClient(client)
				return p
			},
		},
		{
			name: "GitLab",
			url:  "https://gitlab.com/user/repo",
			provider: func(t *testing.T, client *http.Client) Provider {
				c, err := gitlab.NewClient("test-token", gitlab.WithHTTPClient(client))
				if err != nil {
					t.Fatal(err)
				}
				return &GitlabProvider{token: "test-token", client: c}
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			calls := 0
			client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				cancel()
				if !errors.Is(req.Context().Err(), context.Canceled) {
					t.Errorf("HTTP request context was not canceled: %v", req.Context().Err())
					return nil, errors.New("request did not inherit cancellation")
				}
				return nil, req.Context().Err()
			})}
			res, err := tt.provider(t, client).Enrich(ctx, []string{tt.url, tt.url}, nil)
			if res != nil || !errors.Is(err, context.Canceled) || calls != 1 {
				t.Fatalf("Enrich() = %+v, %v, %d requests; want nil, context.Canceled, 1 request", res, err, calls)
			}
		})
	}
}
