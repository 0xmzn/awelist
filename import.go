package awelist

import (
	"errors"

	"github.com/0xmzn/awelist/internal/parse"
)

// ErrNoEntries is returned when no link entries are found in the Markdown.
var ErrNoEntries = errors.New("no entries found")

// ImportResult contains the list, counts, and diagnostics from a Markdown import.
type ImportResult struct {
	List          List
	Title         string
	LinkCount     int
	CategoryCount int
	Diagnostics   Diagnostics
}

// ImportMarkdown is used to build a list from Markdown source. Parse
// diagnostics, such as source line numbers, are included in the result.
// If no links are found, the result is returned with [ErrNoEntries].
func ImportMarkdown(src []byte) (ImportResult, error) {
	parsed := parse.Markdown(src)
	result := ImportResult{
		List:          parsed.List,
		Title:         parsed.Title,
		LinkCount:     parsed.List.TotalCount(),
		CategoryCount: countCategories(parsed.List),
		Diagnostics:   parsed.Diagnostics,
	}
	if result.LinkCount == 0 {
		return result, ErrNoEntries
	}
	return result, nil
}

func countCategories(categories List) int {
	count := len(categories)
	for _, category := range categories {
		count += countCategories(category.Subcategories)
	}
	return count
}
