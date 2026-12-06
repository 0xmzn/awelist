package awelist

import (
	"fmt"
	html "html/template"
	"io"
	"slices"
	text "text/template"

	"github.com/0xmzn/awelist/internal/types"
	"github.com/gosimple/slug"
)

type RenderOptions struct {
	HTML         bool
	TemplateName string
}

func Render(w io.Writer, source string, list types.List, lock *types.Lock, opts RenderOptions) error {
	name := opts.TemplateName
	if name == "" {
		name = "awelist"
	}
	tmpl, err := newTemplate(opts.HTML, name, source)
	if err != nil {
		return err
	}

	var repos map[string]*types.RepoStats
	if lock != nil {
		repos = lock.Repos
	}
	if err := tmpl.Execute(w, renderList(list, repos)); err != nil {
		return fmt.Errorf("template execution failed: %w", err)
	}

	return nil
}

type templateExecutor interface {
	Execute(wr io.Writer, data any) error
}

func newTemplate(isHTML bool, name string, content string) (templateExecutor, error) {
	if isHTML {
		return html.New(name).Parse(content)
	}
	return text.New(name).Parse(content)
}

func renderList(list types.List, repos map[string]*types.RepoStats) types.List {
	out := slices.Clone(list)
	for i, cat := range list {
		copyCat := *cat
		copyCat.Slug = slug.Make(cat.Title)
		copyCat.Links = slices.Clone(cat.Links)
		for j, link := range cat.Links {
			copyLink := *link
			copyLink.RepoMetadata = repos[link.Key()].Metadata()
			copyCat.Links[j] = &copyLink
		}
		copyCat.Subcategories = renderList(cat.Subcategories, repos)
		out[i] = &copyCat
	}
	return out
}
