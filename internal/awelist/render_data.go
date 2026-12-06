package awelist

import (
	"slices"

	"github.com/0xmzn/awelist/internal/types"
	"github.com/gosimple/slug"
)

func renderList(list types.List, repos map[string]*types.RepoStats) types.List {
	out := slices.Clone(list)
	for i, cat := range list {
		copyCat := *cat
		copyCat.Slug = slug.Make(cat.Title)
		copyCat.Links = slices.Clone(cat.Links)
		for j, link := range cat.Links {
			copyLink := *link
			copyLink.RepoMetadata = repos[link.Key()].Metadata()
			copyCat.Links[j] = &copyLink
		}
		copyCat.Subcategories = renderList(cat.Subcategories, repos)
		out[i] = &copyCat
	}
	return out
}
