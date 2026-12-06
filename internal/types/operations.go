package types

func (l List) TotalCount() int {
	count := 0
	for _, c := range l {
		count += c.countRecursive()
	}
	return count
}

func (l List) Flatten() []*Link {
	var links []*Link
	for _, c := range l {
		links = c.collectRecursive(links)
	}
	return links
}

func (c *Category) countRecursive() int {
	n := len(c.Links)
	for _, sub := range c.Subcategories {
		n += sub.countRecursive()
	}
	return n
}

func (c *Category) collectRecursive(links []*Link) []*Link {
	links = append(links, c.Links...)
	for _, sub := range c.Subcategories {
		links = sub.collectRecursive(links)
	}
	return links
}

func (l List) Keys() []string {
	var keys []string
	seen := make(map[string]bool)
	for _, link := range l.Flatten() {
		key := link.Key()
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	return keys
}
