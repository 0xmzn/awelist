package parse

import (
	"regexp"
	"strings"
)

var (
	tocHeading  = regexp.MustCompile(`(?i)^(table of contents|contents|index|toc)$`)
	skipHeading = regexp.MustCompile(`(?i)^(table of contents|contents|index|toc|contributing|contribution|contributors|license|licence|code of conduct|sponsors?|credits|footnotes)$`)
)

type frame struct {
	level      int
	entryLevel int
	cat        *section
}

type builder struct {
	*parser
	stack    []frame
	skip     int
	pending  *entry
	implicit *section
	listCat  *section
}

func (p *parser) build(blocks []*block) {
	b := &builder{parser: p}
	for _, blk := range blocks {
		switch blk.kind {
		case kindHeading:
			b.heading(blk)
		case kindParagraph:
			b.paragraph(blk)
		case kindQuote:
			if b.pending != nil && b.skip == 0 {
				b.takePending(blk)
			}
		case kindListStart:
			b.listStart(blk)
		case kindItem:
			if b.listCat == nil {
				continue
			}
			if blk.cand != nil {
				b.add(b.listCat, blk.cand)
			} else {
				p.res.Skipped["item-without-leading-link"]++
			}
		}
	}
}

func (b *builder) add(cat *section, c *candidate) {
	b.cands[cat] = append(b.cands[cat], c)
}

func (b *builder) top() *section {
	if len(b.stack) == 0 {
		return nil
	}
	return b.stack[len(b.stack)-1].cat
}

func (b *builder) current() *section {
	if c := b.top(); c != nil {
		return c
	}
	if b.implicit == nil {
		b.implicit = b.newCategory(b.res.Title, nil)
	}
	return b.implicit
}

func (b *builder) newCategory(title string, parent *section) *section {
	cat := &section{Title: title}
	if parent == nil {
		b.res.Categories = append(b.res.Categories, cat)
	} else {
		parent.Subcategories = append(parent.Subcategories, cat)
	}
	b.order = append(b.order, cat)
	return cat
}

func (b *builder) heading(blk *block) {
	b.pending = nil
	title := cleanHeading(b.inlineText(blk.node))
	if b.skip > 0 && blk.level > b.skip {
		return
	}
	b.skip = 0
	if blk.cand != nil && b.res.Title != "" {
		b.add(b.current(), blk.cand)
		if len(b.stack) > 0 {
			b.stack[len(b.stack)-1].entryLevel = blk.level
		}
		b.pending = blk.cand.link
		return
	}
	if blk.level == 1 && b.res.Title == "" && !skipHeading.MatchString(title) {
		b.res.Title = title
		return
	}
	if skipHeading.MatchString(title) {
		b.skip = blk.level
		if tocHeading.MatchString(title) {
			b.skip = 7
		}
		b.res.Skipped["section:"+strings.ToLower(title)]++
		return
	}
	level, entryLevel := blk.level, 0
	if len(b.stack) > 0 {
		t := b.stack[len(b.stack)-1]
		if t.entryLevel == blk.level && t.level < blk.level {
			level, entryLevel = t.level, t.entryLevel
		}
	}
	for len(b.stack) > 0 && b.stack[len(b.stack)-1].level >= level {
		b.stack = b.stack[:len(b.stack)-1]
	}
	cat := b.newCategory(title, b.top())
	b.stack = append(b.stack, frame{level, entryLevel, cat})
}

func (b *builder) paragraph(blk *block) {
	if b.pending != nil && b.skip == 0 {
		b.takePending(blk)
		return
	}
	cat := b.top()
	if b.skip > 0 || cat == nil {
		return
	}
	if len(b.cands[cat]) == 0 && len(cat.Subcategories) == 0 && cat.Description == "" && !b.onlyAnchorLinks(blk.node) {
		cat.Description = stripWrap(strings.TrimSpace(b.raw(blk.node)))
	}
}

func (b *builder) takePending(blk *block) {
	text := strings.TrimSpace(b.raw(blk.node))
	if text == "" || strings.HasPrefix(text, "<") {
		return
	}
	if b.pending.Description == "" {
		b.pending.Description = text
	} else {
		b.pending.Description += " " + text
	}
	b.pending = nil
}

func (b *builder) listStart(blk *block) {
	b.listCat = nil
	switch {
	case b.skip > 0:
		b.res.Skipped["list-in-skipped-section"]++
	case blk.toc:
		b.res.Skipped["toc-list"]++
	case len(b.stack) == 0:
		b.res.Skipped["list-before-heading"]++
	default:
		b.listCat = b.top()
	}
}

func (p *parser) resolve() {
	for _, cat := range p.order {
		cs := p.cands[cat]
		counts := map[shape]int{}
		for _, c := range cs {
			counts[c.shape]++
			p.res.Shapes[shapes[c.shape].name]++
		}
		for _, c := range cs {
			if shapes[c.shape].strong || 2*counts[c.shape] > len(cs) {
				c.link.Shape = shapes[c.shape].name
				cat.Links = append(cat.Links, c.link)
			} else {
				p.res.Skipped["weak-"+shapes[c.shape].name]++
			}
		}
	}
}
