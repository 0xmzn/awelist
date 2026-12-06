package parse

import (
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
)

func (p *parser) inlineText(n ast.Node) string {
	var b strings.Builder
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch c := c.(type) {
		case *ast.Image:
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			b.Write(c.Segment.Value(p.src))
			if c.SoftLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(c.Value)
		case *ast.CodeSpan:
			b.WriteByte('`')
			for t := c.FirstChild(); t != nil; t = t.NextSibling() {
				if tt, ok := t.(*ast.Text); ok {
					b.Write(tt.Segment.Value(p.src))
				}
			}
			b.WriteByte('`')
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

func (p *parser) raw(n ast.Node) string {
	lines := n.Lines()
	parts := make([]string, 0, lines.Len())
	for i := 0; i < lines.Len(); i++ {
		s := lines.At(i)
		parts = append(parts, strings.TrimSpace(string(s.Value(p.src))))
	}
	return strings.Join(parts, " ")
}

func (p *parser) onlyAnchorLinks(n ast.Node) bool {
	return hasAnchorLink(n) && strings.TrimSpace(trailAnchor.ReplaceAllString(p.raw(n), "")) == ""
}

func hasAnchorLink(n ast.Node) bool {
	found := false
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if l, ok := c.(*ast.Link); ok && entering && strings.HasPrefix(string(l.Destination), "#") {
			found = true
		}
		return ast.WalkContinue, nil
	})
	return found
}

func isTOC(l *ast.List) bool {
	total, anchors := 0, 0
	ast.Walk(l, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if lk, ok := c.(*ast.Link); ok && entering {
			total++
			if strings.HasPrefix(string(lk.Destination), "#") {
				anchors++
			}
		}
		return ast.WalkContinue, nil
	})
	return total > 0 && anchors*2 > total
}

func isDecor(r rune) bool {
	return unicode.IsSpace(r) || unicode.Is(unicode.So, r) || unicode.Is(unicode.Sk, r) || r == '\uFE0F' || r == '\u200D'
}

func cleanHeading(s string) string {
	return strings.TrimSpace(strings.TrimLeftFunc(s, isDecor))
}

func stripWrap(s string) string {
	for _, w := range []string{"**", "__", "*", "_"} {
		if len(s) > 2*len(w) && strings.HasPrefix(s, w) && strings.HasSuffix(s, w) {
			return s[len(w) : len(s)-len(w)]
		}
	}
	return s
}
