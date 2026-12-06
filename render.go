package awelist

import (
	"fmt"
	html "html/template"
	"io"
	"slices"
	text "text/template"

	"github.com/gosimple/slug"
)

// RenderOptions is used to select text or HTML output and name the template.
type RenderOptions struct {
	// HTML can be set to use html/template. Text output is used by default.
	HTML bool

	// TemplateName is used in errors and to select a matching named template.
	// If it is empty, "awelist" is used.
	TemplateName string
}

// Render is used to write template output to w. Template text, not a file
// path, must be supplied as source. If lock is nil, repository metadata is
// omitted. The list and lock are not changed. If execution fails after
// output is started, partial output can be written to w.
func Render(w io.Writer, source string, list List, lock *Lock, opts RenderOptions) error {
	name := opts.TemplateName
	if name == "" {
		name = "awelist"
	}
	tmpl, err := newTemplate(opts.HTML, name, source)
	if err != nil {
		return err
	}

	var repos map[string]*RepoStats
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

func renderList(list List, repos map[string]*RepoStats) List {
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
