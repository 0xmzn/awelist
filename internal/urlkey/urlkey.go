package urlkey

import (
	"errors"
	"net/url"
	"strings"
)

const (
	GithubHost = "github.com"
	GitlabHost = "gitlab.com"
)

var githubReservedPaths = map[string]bool{
	"about":       true,
	"apps":        true,
	"collections": true,
	"enterprise":  true,
	"explore":     true,
	"features":    true,
	"login":       true,
	"marketplace": true,
	"orgs":        true,
	"pricing":     true,
	"search":      true,
	"settings":    true,
	"sponsors":    true,
	"topics":      true,
	"trending":    true,
}

var gitlabReservedPaths = map[string]bool{
	"dashboard": true,
	"explore":   true,
	"groups":    true,
	"help":      true,
	"projects":  true,
	"search":    true,
	"stats":     true,
	"users":     true,
}

type Repo struct {
	Host string
	Path string
}

func (r Repo) String() string {
	return r.Host + "/" + r.Path
}

func ParseRepo(raw string) (Repo, bool) {
	u, err := parse(raw)
	if err != nil {
		return Repo{}, false
	}
	segs := segments(u.Path)

	switch u.Host {
	case GithubHost:
		if len(segs) < 2 || githubReservedPaths[segs[0]] {
			return Repo{}, false
		}
		name := strings.TrimSuffix(segs[1], ".git")
		if name == "" {
			return Repo{}, false
		}
		return Repo{Host: GithubHost, Path: segs[0] + "/" + name}, true

	case GitlabHost:
		if i := indexOf(segs, "-"); i >= 0 {
			segs = segs[:i]
		}
		if len(segs) < 2 || gitlabReservedPaths[segs[0]] {
			return Repo{}, false
		}
		segs[len(segs)-1] = strings.TrimSuffix(segs[len(segs)-1], ".git")
		if segs[len(segs)-1] == "" {
			return Repo{}, false
		}
		return Repo{Host: GitlabHost, Path: strings.Join(segs, "/")}, true
	}

	return Repo{}, false
}

func Normalize(raw string) (string, error) {
	u, err := parse(raw)
	if err != nil {
		return "", err
	}
	if repo, ok := ParseRepo(raw); ok {
		return repo.String(), nil
	}

	key := u.Host + strings.TrimRight(u.EscapedPath(), "/")
	if u.Host == GithubHost || u.Host == GitlabHost {
		key = strings.ToLower(key)
	}
	if u.RawQuery != "" {
		key += "?" + u.RawQuery
	}
	return key, nil
}

func parse(raw string) (*url.URL, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, errors.New("empty url")
	}

	if rest, ok := strings.CutPrefix(s, "git@"); ok {
		if host, path, found := strings.Cut(rest, ":"); found {
			s = "https://" + host + "/" + path
		}
	}
	if i := strings.Index(s, "://"); i < 0 || strings.ContainsAny(s[:i], "/?#") {
		s = "https://" + s
	}

	u, err := url.Parse(s)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, errors.New("unsupported scheme: " + u.Scheme)
	}

	host := strings.ToLower(u.Hostname())
	host = strings.TrimPrefix(host, "www.")
	if host == "" {
		return nil, errors.New("missing host")
	}
	if port := u.Port(); port != "" && port != "80" && port != "443" {
		host += ":" + port
	}

	u.Host = host
	u.User = nil
	u.Fragment = ""
	return u, nil
}

func segments(path string) []string {
	var segs []string
	for _, s := range strings.Split(strings.ToLower(path), "/") {
		if s != "" {
			segs = append(segs, s)
		}
	}
	return segs
}

func indexOf(segs []string, target string) int {
	for i, s := range segs {
		if s == target {
			return i
		}
	}
	return -1
}
