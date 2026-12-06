package parse

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
)

type shape int

const (
	shapeItemLink shape = iota + 1
	shapeHeadingLink
	shapePrefixLink
	shapeNameLink
)

var shapes = map[shape]struct {
	name   string
	strong bool
}{
	shapeItemLink:    {"item-link", true},
	shapeHeadingLink: {"heading-link", true},
	shapePrefixLink:  {"prefix-link", false},
	shapeNameLink:    {"name-link", true},
}

type candidate struct {
	shape shape
	link  *entry
}

var (
	badgeRe      = regexp.MustCompile(`^\s*(\[!\[[^\]]*\]\([^)]*\)\]\([^)]*\)|!\[[^\]]*\]\([^)]*\))`)
	trailBadgeRe = regexp.MustCompile(`(\[!\[[^\]]*\]\([^)]*\)\]\([^)]*\)|!\[[^\]]*\]\([^)]*\))\s*$`)
	trailAnchor  = regexp.MustCompile(`\s*(\*\*|__)?\[[^\]]*\]\(#[^)]*\)(\*\*|__)?\s*$`)
	htmlTagRe    = regexp.MustCompile(`<[^>]+>`)
	sepRe        = regexp.MustCompile(`^\s*(-|–|—|:|\|)\s*`)
	nameSepRe    = regexp.MustCompile(`^(.+?)(\s*:|\s+[-–—|])\s*(.*)$`)
	labelRe      = regexp.MustCompile(`^(\[[^\]]*\]|[\d./\-–, ]+|[*_][^*_]+[*_]|\(\d[^)]*\))$`)
	gluedRe      = regexp.MustCompile(`^[\p{L}\p{N}]+$`)
	genericText  = regexp.MustCompile(`(?i)^\W*(github|gitlab|docs?|documentation|paper|pdf|code|website|site|link|here|demo|video|slides|source|repo|homepage|official site|npm|download)\W*$`)
	mdInlineLink = regexp.MustCompile(`!?\[(?:[^\[\]]|\[[^\]]*\])*\]\([^)]*\)`)
	wordRe       = regexp.MustCompile(`\p{L}{3,}`)
)

func (p *parser) classify(blocks []*block) {
	for _, b := range blocks {
		switch b.kind {
		case kindItem:
			if l := p.leadingLink(b.node); l != nil {
				b.cand = &candidate{shapeItemLink, l}
			} else {
				b.cand = p.innerLink(b.node)
			}
		case kindHeading:
			if l := p.leadingLink(b.node); l != nil {
				l.Description = strings.TrimSpace(htmlTagRe.ReplaceAllString(l.Description, ""))
				b.cand = &candidate{shapeHeadingLink, l}
			}
		}
	}
}

func (p *parser) leadingLink(b ast.Node) *entry {
	var link *ast.Link
	var wrapper ast.Node
	for c := b.FirstChild(); c != nil && link == nil; c = c.NextSibling() {
		switch c := c.(type) {
		case *ast.Text:
			if strings.TrimFunc(string(c.Segment.Value(p.src)), isDecor) != "" {
				return nil
			}
		case *ast.Image:
		case *ast.Link:
			if isImageLink(c) {
				continue
			}
			link = c
		case *ast.Emphasis:
			if l, ok := c.FirstChild().(*ast.Link); ok && c.ChildCount() == 1 {
				link, wrapper = l, c
			} else {
				return nil
			}
		case *ast.AutoLink:
			if c.AutoLinkType != ast.AutoLinkURL {
				return nil
			}
			ref := p.autoRef(b, c)
			if ref == nil {
				return nil
			}
			lines := b.Lines()
			stop := lines.At(lines.Len() - 1).Stop
			return &entry{Title: ref.text, URL: ref.url, Description: cleanDescription(p.span(ref.end, stop)), Line: p.line(lines.At(0).Start)}
		default:
			return nil
		}
	}
	if link == nil || strings.HasPrefix(string(link.Destination), "#") {
		return nil
	}
	end := p.linkEnd(link)
	if end < 0 {
		return nil
	}
	if wrapper != nil {
		for end < len(p.src) && (p.src[end] == '*' || p.src[end] == '_') {
			end++
		}
	}
	lines := b.Lines()
	stop := lines.At(lines.Len() - 1).Stop
	desc := ""
	if end < stop {
		desc = strings.Join(strings.Fields(string(p.src[end:stop])), " ")
	}
	return &entry{
		Title:       strings.TrimSpace(p.inlineText(link)),
		URL:         string(link.Destination),
		Description: cleanDescription(desc),
		Line:        p.line(lines.At(0).Start),
	}
}

func cleanDescription(desc string) string {
	for {
		d := badgeRe.ReplaceAllString(desc, "")
		if d == desc {
			break
		}
		desc = d
	}
	desc = sepRe.ReplaceAllString(desc, "")
	for {
		d := strings.TrimSpace(trailAnchor.ReplaceAllString(trailBadgeRe.ReplaceAllString(desc, ""), ""))
		if d == desc {
			break
		}
		desc = d
	}
	return desc
}

func (p *parser) linkEnd(l *ast.Link) int {
	start := lastStop(l)
	if start < 0 {
		return -1
	}
	i := strings.IndexByte(string(p.src[start:]), ']')
	if i < 0 {
		return -1
	}
	j := start + i + 1
	if j < len(p.src) && p.src[j] == '[' {
		k := strings.IndexByte(string(p.src[j:]), ']')
		if k < 0 {
			return -1
		}
		return j + k + 1
	}
	if j < len(p.src) && p.src[j] == '(' {
		depth := 0
		k := j
		for ; k < len(p.src); k++ {
			switch p.src[k] {
			case '\\':
				k++
			case '(':
				depth++
			case ')':
				depth--
				if depth == 0 {
					return k + 1
				}
			}
		}
		return k
	}
	return j
}

func lastStop(n ast.Node) int {
	stop := -1
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && entering && t.Segment.Stop > stop {
			stop = t.Segment.Stop
		}
		return ast.WalkContinue, nil
	})
	return stop
}

func isImageLink(l *ast.Link) bool {
	_, ok := l.FirstChild().(*ast.Image)
	return ok && l.ChildCount() == 1
}

type linkRef struct {
	text, url  string
	start, end int
	auto       bool
}

func (p *parser) span(from, to int) string {
	if from >= to {
		return ""
	}
	return strings.Join(strings.Fields(string(p.src[from:to])), " ")
}

func (p *parser) autoRef(b ast.Node, a *ast.AutoLink) *linkRef {
	label := a.Label(p.src)
	lines := b.Lines()
	from := lines.At(0).Start
	i := bytes.Index(p.src[from:], label)
	if i < 0 {
		return nil
	}
	start, end := from+i, from+i+len(label)
	if start > 0 && p.src[start-1] == '<' && end < len(p.src) && p.src[end] == '>' {
		start--
		end++
	}
	return &linkRef{text: string(label), url: string(a.URL(p.src)), start: start, end: end, auto: true}
}

func (p *parser) linkRefOf(l *ast.Link, wrapper bool) *linkRef {
	first := -1
	ast.Walk(l, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if t, ok := c.(*ast.Text); ok && entering && first < 0 {
			first = t.Segment.Start
		}
		return ast.WalkContinue, nil
	})
	end := p.linkEnd(l)
	if first < 0 || end < 0 {
		return nil
	}
	start := bytes.LastIndexByte(p.src[:first], '[')
	if start < 0 {
		return nil
	}
	if wrapper {
		for start > 0 && (p.src[start-1] == '*' || p.src[start-1] == '_') {
			start--
		}
		for end < len(p.src) && (p.src[end] == '*' || p.src[end] == '_') {
			end++
		}
	}
	return &linkRef{text: strings.TrimSpace(p.inlineText(l)), url: string(l.Destination), start: start, end: end}
}

func (p *parser) firstInnerLink(b ast.Node) *linkRef {
	for c := b.FirstChild(); c != nil; c = c.NextSibling() {
		switch c := c.(type) {
		case *ast.Link:
			if isImageLink(c) {
				continue
			}
			if strings.HasPrefix(string(c.Destination), "#") {
				return nil
			}
			return p.linkRefOf(c, false)
		case *ast.AutoLink:
			if c.AutoLinkType != ast.AutoLinkURL {
				return nil
			}
			return p.autoRef(b, c)
		case *ast.Emphasis:
			if l, ok := c.FirstChild().(*ast.Link); ok && c.ChildCount() == 1 {
				if strings.HasPrefix(string(l.Destination), "#") {
					return nil
				}
				return p.linkRefOf(l, true)
			}
			if hasLink(c) {
				return nil
			}
		}
	}
	return nil
}

func hasLink(n ast.Node) bool {
	found := false
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		switch c.(type) {
		case *ast.Link, *ast.AutoLink:
			found = true
		}
		return ast.WalkContinue, nil
	})
	return found
}

func (p *parser) innerLink(b ast.Node) *candidate {
	ref := p.firstInnerLink(b)
	if ref == nil {
		return nil
	}
	lines := b.Lines()
	from, stop := lines.At(0).Start, lines.At(lines.Len()-1).Stop
	prefix := p.span(from, ref.start)
	rest := p.span(ref.end, stop)
	line := p.line(from)
	if !plausiblePrefix(prefix) {
		return nil
	}
	if ref.start > from && !isSpace(p.src[ref.start-1]) && gluedRe.MatchString(prefix) && !ref.auto {
		return &candidate{shapeNameLink, &entry{Title: prefix + ref.text, URL: ref.url, Description: cleanDescription(rest), Line: line}}
	}
	generic := ref.auto || genericText.MatchString(ref.text)
	trailing := !wordRe.MatchString(mdInlineLink.ReplaceAllString(rest, ""))
	isLabel := labelRe.MatchString(strings.TrimRight(prefix, " -–—:|"))
	if m := nameSepRe.FindStringSubmatch(prefix); m != nil && !isLabel && !labelRe.MatchString(strings.TrimSpace(m[1])) {
		name := stripWrap(strings.TrimSpace(m[1]))
		if !plausibleName(name) {
			return nil
		}
		if strings.TrimSpace(m[3]) == "" {
			if !generic {
				return p.prefixLink(prefix, ref, rest, line)
			}
			return &candidate{shapeNameLink, &entry{Title: name, URL: ref.url, Description: cleanDescription(rest), Line: line}}
		}
		if !trailing {
			return nil
		}
		full := p.span(from, stop)
		if !strings.HasPrefix(full, m[1]+m[2]) {
			return nil
		}
		return &candidate{shapeNameLink, &entry{Title: name, URL: ref.url, Description: strings.TrimSpace(full[len(m[1])+len(m[2]):]), Line: line}}
	}
	if generic {
		name := stripWrap(strings.TrimSpace(strings.TrimRight(prefix, " -–—:|([")))
		if !trailing || !balanced(strings.TrimRight(prefix, " ([")) || labelRe.MatchString(name) || !plausibleName(name) {
			return nil
		}
		return &candidate{shapeNameLink, &entry{Title: name, URL: ref.url, Description: cleanDescription(rest), Line: line}}
	}
	if isLabel || len([]rune(prefix)) <= 40 {
		return p.prefixLink(prefix, ref, rest, line)
	}
	return nil
}

func (p *parser) prefixLink(prefix string, ref *linkRef, rest string, line int) *candidate {
	if !balanced(prefix) {
		return nil
	}
	desc := strings.TrimSpace(strings.TrimRight(prefix, " -–—:|") + " " + cleanDescription(rest))
	return &candidate{shapePrefixLink, &entry{Title: ref.text, URL: ref.url, Description: desc, Line: line}}
}

var (
	quoteStart = regexp.MustCompile(`^["“‘«]`)
	byEnd      = regexp.MustCompile(`(?i)\bby:?$`)
)

func plausiblePrefix(prefix string) bool {
	return !quoteStart.MatchString(prefix) && !byEnd.MatchString(strings.TrimSpace(prefix))
}

func balanced(s string) bool {
	return strings.Count(s, "(") == strings.Count(s, ")") && strings.Count(s, "[") == strings.Count(s, "]")
}

func plausibleName(name string) bool {
	if !wordRe.MatchString(name) {
		return false
	}
	return strings.Count(name, "_")%2 == 0 && strings.Count(name, "*")%2 == 0
}

func isSpace(b byte) bool { return b == ' ' || b == '\t' || b == '\n' }
