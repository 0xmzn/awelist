package awelist_test

import (
	"errors"
	"testing"

	"github.com/0xmzn/awelist/internal/awelist"
)

func TestImportMarkdown(t *testing.T) {
	src := []byte(`# Example

## Contents
- [Tools](#tools)

## Tools
- [One](https://example.com/one)

### Nested
- [Two](https://example.com/two)
`)
	got, err := awelist.ImportMarkdown(src)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Example" || got.CategoryCount != 2 || got.LinkCount != 2 {
		t.Fatalf("unexpected import result: %+v", got)
	}
	if len(got.List) != 1 || got.List[0].Title != "Tools" || len(got.List[0].Subcategories) != 1 {
		t.Fatalf("expected the Tools category and one nested category: %+v", got.List)
	}
	diagnostics := got.Diagnostics
	if diagnostics.Shapes["item-link"] != 2 || diagnostics.Skipped["section:contents"] != 1 || len(diagnostics.Entries) != 2 {
		t.Fatalf("unexpected import diagnostics: %+v", diagnostics)
	}
	if entry := diagnostics.Entries[1]; entry.Line != 10 || entry.Link != got.List[0].Subcategories[0].Links[0] {
		t.Fatalf("diagnostic should identify the nested link and its source line: %+v", entry)
	}
}

func TestImportMarkdownNoEntries(t *testing.T) {
	got, err := awelist.ImportMarkdown([]byte("# Empty list\n\nJust prose.\n"))
	if !errors.Is(err, awelist.ErrNoEntries) {
		t.Fatalf("ImportMarkdown() error = %v; want ErrNoEntries", err)
	}
	if got.Title != "Empty list" || got.LinkCount != 0 || got.CategoryCount != 0 {
		t.Fatalf("unexpected import result: %+v", got)
	}
}
