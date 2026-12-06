package generator

import (
	"github.com/0xmzn/awelist/internal/types"
	"github.com/gosimple/slug"
)

func Prepare(list types.List, lock *types.Lock) {
	var repos map[string]*types.RepoStats
	if lock != nil {
		repos = lock.Repos
	}

	var walk func(cats []*types.Category)
	walk = func(cats []*types.Category) {
		for _, cat := range cats {
			cat.Slug = slug.Make(cat.Title)
			for _, link := range cat.Links {
				link.RepoMetadata = repos[link.Key()].Metadata()
			}
			walk(cat.Subcategories)
		}
	}
	walk(list)
}
