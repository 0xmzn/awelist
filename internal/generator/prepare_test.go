package generator

import (
	"testing"

	"github.com/0xmzn/awelist/internal/types"
)

func TestPrepare(t *testing.T) {
	newList := func() types.List {
		return types.List{
			{Title: "Command Line", Subcategories: []*types.Category{
				{Title: "Standard CLI", Links: []*types.Link{
					{URL: "https://github.com/spf13/cobra/"},
					{URL: "https://github.com/gone/gone"},
					{URL: "https://example.com/blog"},
				}},
			}},
		}
	}
	lock := &types.Lock{Repos: map[string]*types.RepoStats{
		"github.com/spf13/cobra": {Status: types.StatusOK, Stars: 42},
		"github.com/gone/gone":   {Status: types.StatusNotFound},
		"example.com/blog":       {Status: types.StatusUnsupported},
	}}

	t.Run("joins stats by normalized url and sets slugs", func(t *testing.T) {
		list := newList()
		Prepare(list, lock)

		sub := list[0].Subcategories[0]
		if list[0].Slug != "command-line" || sub.Slug != "standard-cli" {
			t.Errorf("slugs = %q, %q", list[0].Slug, sub.Slug)
		}
		if m := sub.Links[0].RepoMetadata; m == nil || m.Stars != 42 {
			t.Errorf("cobra metadata = %+v", m)
		}
		if sub.Links[1].RepoMetadata != nil || sub.Links[2].RepoMetadata != nil {
			t.Error("only ok entries should produce metadata")
		}
	})

	t.Run("works without a lock file", func(t *testing.T) {
		list := newList()
		Prepare(list, nil)

		if list[0].Slug != "command-line" {
			t.Errorf("slug = %q", list[0].Slug)
		}
		if list[0].Subcategories[0].Links[0].RepoMetadata != nil {
			t.Error("expected no metadata without a lock file")
		}
	})
}
