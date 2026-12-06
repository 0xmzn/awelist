package urlkey

import "testing"

func TestParseRepo(t *testing.T) {
	tests := []struct {
		raw    string
		want   Repo
		wantOK bool
	}{
		{"https://github.com/spf13/cobra", Repo{GithubHost, "spf13/cobra"}, true},
		{"http://github.com/spf13/cobra", Repo{GithubHost, "spf13/cobra"}, true},
		{"https://www.github.com/spf13/cobra", Repo{GithubHost, "spf13/cobra"}, true},
		{"github.com/uber-go/zap", Repo{GithubHost, "uber-go/zap"}, true},
		{"  https://github.com/uber-go/zap  ", Repo{GithubHost, "uber-go/zap"}, true},
		{"https://github.com/bradfitz/gomemcache/", Repo{GithubHost, "bradfitz/gomemcache"}, true},
		{"https://github.com/Tochemey/GoAkt", Repo{GithubHost, "tochemey/goakt"}, true},
		{"https://github.com/uber-go/zap.git", Repo{GithubHost, "uber-go/zap"}, true},
		{"git@github.com:uber-go/zap.git", Repo{GithubHost, "uber-go/zap"}, true},
		{"https://github.com/spf13/cobra#readme", Repo{GithubHost, "spf13/cobra"}, true},
		{"https://github.com/spf13/cobra?tab=readme-ov-file", Repo{GithubHost, "spf13/cobra"}, true},
		{"https://github.com/pancsta/asyncmachine-go/tree/main/pkg/machine", Repo{GithubHost, "pancsta/asyncmachine-go"}, true},
		{"https://github.com/cockroachdb/cockroach/blob/master/docs/style.md", Repo{GithubHost, "cockroachdb/cockroach"}, true},
		{"https://github.com/golang/go/wiki/Projects", Repo{GithubHost, "golang/go"}, true},
		{"https://github.com/go-openapi", Repo{}, false},
		{"https://github.com/marketplace/actions/go-test-coverage", Repo{}, false},
		{"https://github.com/topics/go", Repo{}, false},
		{"https://github.com/", Repo{}, false},

		{"https://gitlab.com/gitlab-org/cli", Repo{GitlabHost, "gitlab-org/cli"}, true},
		{"https://gitlab.com/tozd/go/fun", Repo{GitlabHost, "tozd/go/fun"}, true},
		{"https://gitlab.com/skilstak/code/go/uniq", Repo{GitlabHost, "skilstak/code/go/uniq"}, true},
		{"https://gitlab.com/tozd/go/fun/-/tree/main/x", Repo{GitlabHost, "tozd/go/fun"}, true},
		{"https://gitlab.com/gitlab-org/cli.git", Repo{GitlabHost, "gitlab-org/cli"}, true},
		{"git@gitlab.com:gitlab-org/cli.git", Repo{GitlabHost, "gitlab-org/cli"}, true},
		{"https://gitlab.com/AdrienK/Go-Yapla/", Repo{GitlabHost, "adrienk/go-yapla"}, true},
		{"https://gitlab.com/explore/projects", Repo{}, false},
		{"https://gitlab.com/gitlab-org", Repo{}, false},
		{"https://docs.gitlab.com/ee/development/go_guide/", Repo{}, false},

		{"https://codeberg.org/foo/bar", Repo{}, false},
		{"https://gist.github.com/foo/abc", Repo{}, false},
		{"ftp://github.com/foo/bar", Repo{}, false},
		{"", Repo{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, ok := ParseRepo(tt.raw)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("ParseRepo(%q) = %+v, %v; want %+v, %v", tt.raw, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{"https://github.com/Spf13/Cobra/", "github.com/spf13/cobra", false},
		{"http://www.github.com/spf13/cobra.git", "github.com/spf13/cobra", false},
		{"https://github.com/pancsta/asyncmachine-go/tree/main/pkg/machine", "github.com/pancsta/asyncmachine-go", false},
		{"https://gitlab.com/tozd/go/fun/-/blob/main/README.md", "gitlab.com/tozd/go/fun", false},
		{"https://github.com/Go-OpenAPI", "github.com/go-openapi", false},

		{"https://www.Meetup.com/GolangBerlin/", "meetup.com/GolangBerlin", false},
		{"https://example.com/Path/Page#section", "example.com/Path/Page", false},
		{"https://example.com/watch?v=abc", "example.com/watch?v=abc", false},
		{"https://example.com:443/x", "example.com/x", false},
		{"https://example.com:8080/x", "example.com:8080/x", false},
		{"https://user:pass@example.com/x", "example.com/x", false},
		{"example.com/redirect?to=https://other.com", "example.com/redirect?to=https://other.com", false},
		{"https://example.com", "example.com", false},

		{"", "", true},
		{"ftp://example.com/x", "", true},
		{"https://", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := Normalize(tt.raw)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("Normalize(%q) = %q, %v; want %q, wantErr=%v", tt.raw, got, err, tt.want, tt.wantErr)
			}
		})
	}
}
