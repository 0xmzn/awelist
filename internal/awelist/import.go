package awelist

import (
	"errors"

	"github.com/0xmzn/awelist/internal/parse"
	"github.com/0xmzn/awelist/internal/types"
)

var ErrNoEntries = errors.New("no entries found")

type ImportResult struct {
	List          types.List
	Title         string
	LinkCount     int
	CategoryCount int
	Diagnostics   parse.Diagnostics
}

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

func countCategories(categories types.List) int {
	count := len(categories)
	for _, category := range categories {
		count += countCategories(category.Subcategories)
	}
	return count
}
