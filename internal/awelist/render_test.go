package awelist_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/0xmzn/awelist/internal/awelist"
	"github.com/0xmzn/awelist/internal/types"
)

func TestRender(t *testing.T) {
	originalMetadata := &types.GitRepoMetadata{Stars: 5}
	sub := &types.Category{Title: "Standard CLI", Links: []*types.Link{
		{URL: "https://github.com/spf13/cobra/", RepoMetadata: originalMetadata},
		{URL: "https://github.com/gone/gone"},
		{URL: "https://example.com/blog"},
		{URL: "https://github.com/new/new"},
	}}
	list := types.List{{Title: "Command Line", Slug: "original", Subcategories: []*types.Category{sub}}}
	lock := &types.Lock{Repos: map[string]*types.RepoStats{
		"github.com/spf13/cobra": {Status: types.StatusOK, Stars: 42},
		"github.com/gone/gone":   {Status: types.StatusNotFound},
		"example.com/blog":       {Status: types.StatusUnsupported},
	}}
	const source = `{{range .}}{{.Slug}}{{range .Subcategories}}/{{.Slug}}{{range .Links}} {{with .RepoMetadata}}{{.Stars}}{{else}}-{{end}}{{end}}{{end}}{{end}}`

	for _, tt := range []struct {
		name string
		lock *types.Lock
		want string
	}{
		{name: "with lock", lock: lock, want: "command-line/standard-cli 42 - - -"},
		{name: "without lock", want: "command-line/standard-cli - - - -"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := awelist.Render(&out, source, list, tt.lock, awelist.RenderOptions{}); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("rendered %q; want %q", got, tt.want)
			}
			if list[0].Slug != "original" || sub.Slug != "" || sub.Links[0].RepoMetadata != originalMetadata || originalMetadata.Stars != 5 {
				t.Fatal("rendering modified the input list")
			}
		})
	}
}

func TestRenderTemplateOptions(t *testing.T) {
	list := types.List{{Title: "<Tools>"}}
	const source = `{{define "catalog"}}{{(index . 0).Title}}{{end}}`
	var out bytes.Buffer
	if err := awelist.Render(&out, source, list, nil, awelist.RenderOptions{HTML: true, TemplateName: "catalog"}); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "&lt;Tools&gt;" {
		t.Errorf("rendered %q; want HTML-escaped title", got)
	}
}

func TestRenderExecutionError(t *testing.T) {
	var out bytes.Buffer
	err := awelist.Render(&out, `{{index . 0}}`, nil, nil, awelist.RenderOptions{TemplateName: "catalog"})
	if err == nil || !strings.Contains(err.Error(), "template execution failed: template: catalog:") {
		t.Fatalf("Render() error = %v; want a named template execution error", err)
	}
}
