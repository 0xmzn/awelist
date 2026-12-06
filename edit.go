package awelist

import (
	"fmt"

	"github.com/gosimple/slug"
)

// AddLink is used to add a link to an existing category. The list is changed
// in place. The path must contain the category titles from the root to the
// target. A duplicate normalized title or exact URL is rejected.
func AddLink(list *List, path []string, link Link) error {
	if len(path) == 0 {
		return fmt.Errorf("path cannot be empty when adding a link")
	}

	cat, err := findCategory(*list, path)
	if err != nil {
		return err
	}

	for _, l := range cat.Links {
		if slug.Make(l.Title) == slug.Make(link.Title) {
			return fmt.Errorf("link with title %q already exists in %q", link.Title, cat.Title)
		}
		if l.URL == link.URL {
			return fmt.Errorf("link with url %q already exists in %q", link.URL, cat.Title)
		}
	}

	cat.Links = append(cat.Links, &link)
	return nil
}

// AddCategory is used to add a category to a list. The list is changed in
// place. For a root category, an empty path or a path containing only "."
// must be supplied. For a nested category, the titles from the root to the
// parent must be supplied in order. A duplicate normalized title under
// the same parent or at the root is rejected.
func AddCategory(list *List, path []string, newCat Category) error {
	if len(path) == 0 || (len(path) == 1 && path[0] == ".") {
		for _, c := range *list {
			if slug.Make(c.Title) == slug.Make(newCat.Title) {
				return fmt.Errorf("category %q already exists at root", newCat.Title)
			}
		}
		*list = append(*list, &newCat)
		return nil
	}

	parent, err := findCategory(*list, path)
	if err != nil {
		return err
	}

	for _, sub := range parent.Subcategories {
		if slug.Make(sub.Title) == slug.Make(newCat.Title) {
			return fmt.Errorf("subcategory %q already exists under %q", newCat.Title, parent.Title)
		}
	}

	parent.Subcategories = append(parent.Subcategories, &newCat)
	return nil
}

func findCategory(list List, path []string) (*Category, error) {
	targetSlug := slug.Make(path[0])
	var found *Category

	for _, c := range list {
		if slug.Make(c.Title) == targetSlug {
			found = c
			break
		}
	}

	if found == nil {
		return nil, fmt.Errorf("category %q not found", path[0])
	}

	if len(path) == 1 {
		return found, nil
	}

	return findCategory(found.Subcategories, path[1:])
}
