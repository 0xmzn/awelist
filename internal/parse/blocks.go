package parse

import "github.com/yuin/goldmark/ast"

type blockKind int

const (
	kindHeading blockKind = iota
	kindItem
	kindParagraph
	kindQuote
	kindListStart
)

type block struct {
	kind  blockKind
	node  ast.Node
	level int
	depth int
	list  int
	toc   bool
	line  int
	cand  *candidate
}

func (p *parser) flatten(doc ast.Node) []*block {
	var out []*block
	lists := 0
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		switch n := n.(type) {
		case *ast.Heading:
			out = append(out, &block{kind: kindHeading, node: n, level: n.Level, line: p.nodeLine(n)})
		case *ast.Paragraph:
			out = append(out, &block{kind: kindParagraph, node: n, line: p.nodeLine(n)})
		case *ast.Blockquote:
			if para, ok := n.FirstChild().(*ast.Paragraph); ok {
				out = append(out, &block{kind: kindQuote, node: para, line: p.nodeLine(para)})
			}
		case *ast.List:
			lists++
			toc := isTOC(n)
			out = append(out, &block{kind: kindListStart, node: n, list: lists, toc: toc})
			out = p.items(n, 0, lists, toc, out)
		}
	}
	return out
}

func (p *parser) items(l *ast.List, depth, id int, toc bool, out []*block) []*block {
	for item := l.FirstChild(); item != nil; item = item.NextSibling() {
		for c := item.FirstChild(); c != nil; c = c.NextSibling() {
			switch c := c.(type) {
			case *ast.List:
				out = p.items(c, depth+1, id, toc, out)
			case *ast.Paragraph, *ast.TextBlock:
				out = append(out, &block{kind: kindItem, node: c, depth: depth, list: id, toc: toc, line: p.nodeLine(c)})
			}
		}
	}
	return out
}

func (p *parser) nodeLine(n ast.Node) int {
	if lines := n.Lines(); lines.Len() > 0 {
		return p.line(lines.At(0).Start)
	}
	return 0
}
