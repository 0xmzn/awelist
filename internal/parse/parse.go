package parse

import (
	"sort"

	"github.com/0xmzn/awelist/internal/types"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

type Result struct {
	Title       string
	List        types.List
	Diagnostics Diagnostics
}

type Diagnostics struct {
	Skipped map[string]int
	Shapes  map[string]int
	Entries []Entry
}

type Entry struct {
	Link  *types.Link
	Line  int
	Shape string
}

type entry struct {
	Title       string
	Description string
	URL         string
	Line        int
	Shape       string
}

type section struct {
	Title         string
	Description   string
	Links         []*entry
	Subcategories []*section
}

type result struct {
	Title      string
	Categories []*section
	Skipped    map[string]int
	Shapes     map[string]int
}

type parser struct {
	src      []byte
	res      *result
	cands    map[*section][]*candidate
	order    []*section
	newlines []int
}

func Markdown(src []byte) *Result {
	doc := goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser().Parse(text.NewReader(src))
	p := &parser{
		src:   src,
		res:   &result{Skipped: map[string]int{}, Shapes: map[string]int{}},
		cands: map[*section][]*candidate{},
	}
	blocks := p.flatten(doc)
	p.classify(blocks)
	p.build(blocks)
	p.resolve()
	p.cleanup()

	out := &Result{
		Title: p.res.Title,
		Diagnostics: Diagnostics{
			Skipped: p.res.Skipped,
			Shapes:  p.res.Shapes,
		},
	}
	out.List = out.convert(p.res.Categories)
	return out
}

func (r *Result) convert(sections []*section) []*types.Category {
	var cats []*types.Category
	for _, s := range sections {
		cat := &types.Category{Title: s.Title, Description: s.Description}
		for _, e := range s.Links {
			link := &types.Link{Title: e.Title, Description: e.Description, URL: e.URL}
			cat.Links = append(cat.Links, link)
			r.Diagnostics.Entries = append(r.Diagnostics.Entries, Entry{Link: link, Line: e.Line, Shape: e.Shape})
		}
		cat.Subcategories = r.convert(s.Subcategories)
		cats = append(cats, cat)
	}
	return cats
}

func (p *parser) cleanup() {
	cats := p.res.Categories
	for len(cats) == 1 && len(cats[0].Links) == 0 && len(cats[0].Subcategories) > 0 {
		cats = cats[0].Subcategories
	}
	p.res.Categories = prune(cats)
}

func prune(cats []*section) []*section {
	var out []*section
	for _, c := range cats {
		c.Subcategories = prune(c.Subcategories)
		if len(c.Links) > 0 || len(c.Subcategories) > 0 {
			out = append(out, c)
		}
	}
	return out
}

func (p *parser) line(off int) int {
	if p.newlines == nil {
		p.newlines = []int{}
		for i, b := range p.src {
			if b == '\n' {
				p.newlines = append(p.newlines, i)
			}
		}
	}
	return sort.SearchInts(p.newlines, off) + 1
}
