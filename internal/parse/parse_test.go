package parse

import (
	"bytes"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/0xmzn/awelist/internal/generator"
	"github.com/0xmzn/awelist/internal/store"
	"github.com/0xmzn/awelist/internal/types"
	"github.com/goccy/go-yaml"
)

type cat = types.Category
type link = types.Link

func links(l ...*link) []*link { return l }

func TestMarkdown(t *testing.T) {
	tests := []struct {
		name string
		md   string
		want types.List
	}{
		{
			name: "list items with leading links",
			md: `# Awesome X

## Tools
Things that help.

- [One](https://one.dev) - First tool.
- [Two](https://two.dev) — Second tool.
- [Three](https://three.dev): Third tool.
- **[Four](https://four.dev)** | Fourth tool.
- 🔥 [Five](https://five.dev) ![stars](https://img.shields.io/x) - Fifth tool.

### Nested
- [Six](https://six.dev)
`,
			want: types.List{
				{Title: "Tools", Description: "Things that help.", Links: links(
					&link{Title: "One", URL: "https://one.dev", Description: "First tool."},
					&link{Title: "Two", URL: "https://two.dev", Description: "Second tool."},
					&link{Title: "Three", URL: "https://three.dev", Description: "Third tool."},
					&link{Title: "Four", URL: "https://four.dev", Description: "Fourth tool."},
					&link{Title: "Five", URL: "https://five.dev", Description: "Fifth tool."},
				), Subcategories: []*cat{
					{Title: "Nested", Links: links(&link{Title: "Six", URL: "https://six.dev"})},
				}},
			},
		},
		{
			name: "toc and meta sections are skipped",
			md: `# Awesome X

## Contents
- [Tools](#tools)

## Tools
- [One](https://one.dev) - First.
**[⬆ back to top](#contents)**

## Contributing
- [Guide](contributing.md)

## License
[CC0](https://creativecommons.org/publicdomain/zero/1.0)
`,
			want: types.List{
				{Title: "Tools", Links: links(&link{Title: "One", URL: "https://one.dev", Description: "First."})},
			},
		},
		{
			name: "underlined toc heading ends at the next heading",
			md: `Table of Contents
=================
* [Tools](#tools)

## Tools
- [One](https://one.dev) - First.
`,
			want: types.List{
				{Title: "Tools", Links: links(&link{Title: "One", URL: "https://one.dev", Description: "First."})},
			},
		},
		{
			name: "category description keeps anchor links but drops anchor-only paragraphs",
			md: `# Awesome X

## Maps
See also [Trees](#trees) for more.

- [One](https://one.dev) - First.

## Trees
[⬆ back to top](#contents)

- [Two](https://two.dev) - Second.
`,
			want: types.List{
				{Title: "Maps", Description: "See also [Trees](#trees) for more.", Links: links(&link{Title: "One", URL: "https://one.dev", Description: "First."})},
				{Title: "Trees", Links: links(&link{Title: "Two", URL: "https://two.dev", Description: "Second."})},
			},
		},
		{
			name: "reference links, parentheses in urls and destinations split across lines",
			md: `# Awesome X

## Tools
- [Registry][reg] - Stores images.
- [Wikipedia](https://en.wikipedia.org/wiki/Ledger_(software)) - Entry about Ledger.
- [Split](https://split.dev/path
) - Wrapped.

[reg]: https://registry.dev
`,
			want: types.List{
				{Title: "Tools", Links: links(
					&link{Title: "Registry", URL: "https://registry.dev", Description: "Stores images."},
					&link{Title: "Wikipedia", URL: "https://en.wikipedia.org/wiki/Ledger_(software)", Description: "Entry about Ledger."},
					&link{Title: "Split", URL: "https://split.dev/path", Description: "Wrapped."},
				)},
			},
		},
		{
			name: "headings that start with a link are entries",
			md: `# Awesome Books

**Starter**
----

### [Book One](https://one.dev) *Free* <a href="https://x"><img src="b.png"></a>

<img src="cover.png">

A book about one.

Installs: 10 | Stars: 5

### [Book Two](https://two.dev)

> A book about two.
`,
			want: types.List{
				{Title: "Starter", Links: links(
					&link{Title: "Book One", URL: "https://one.dev", Description: "*Free* A book about one."},
					&link{Title: "Book Two", URL: "https://two.dev", Description: "A book about two."},
				)},
			},
		},
		{
			name: "heading entries without a category go into one named after the list",
			md: `# maintenance-modules

### [fixpack](https://github.com/x/fixpack) by [x](https://npm.dev/~x)

Cleans up package.json.

` + "```\nnpm i fixpack\n```" + `

## bash scripts

` + "```\nalias patch=x\n```",
			want: types.List{
				{Title: "maintenance-modules", Links: links(
					&link{Title: "fixpack", URL: "https://github.com/x/fixpack", Description: "by [x](https://npm.dev/~x) Cleans up package.json."},
				)},
			},
		},
		{
			name: "plain headings at the entry level start sibling categories",
			md: `# Awesome Apps

## Web
### [Ghost](https://ghost.dev)
> Blogging.

### Desktop
### [Blender](https://blender.dev)
> 3D.
`,
			want: types.List{
				{Title: "Web", Links: links(&link{Title: "Ghost", URL: "https://ghost.dev", Description: "Blogging."})},
				{Title: "Desktop", Links: links(&link{Title: "Blender", URL: "https://blender.dev", Description: "3D."})},
			},
		},
		{
			name: "empty categories are dropped and a single wrapper is removed",
			md: `# Awesome X

## Libraries

### Acronyms
- CPC: Cost Per Click

### Tools
- [One](https://one.dev) - First.
`,
			want: types.List{
				{Title: "Tools", Links: links(&link{Title: "One", URL: "https://one.dev", Description: "First."})},
			},
		},
		{
			name: "bare urls and names followed by a link",
			md: `# Awesome X

## Places
* Product Hunt - https://www.producthunt.com/
* Show HN - https://news.ycombinator.com/showhn.html
- https://twitter.com/GameDevTalks/
- Flaticon - The largest database of icons. ([Website](https://flaticon.com))
- React DFP - [GitHub](https://github.com/x/react-dfp) | [Docs](http://react-dfp.ml/) - React library.
- Jquery[UI](https://github.com/x/ui) - Rich UI components.
- Fast R-CNN, ICCV 2015 [[Paper]](http://arxiv.org/pdf/1504.08083)
`,
			want: types.List{
				{Title: "Places", Links: links(
					&link{Title: "Product Hunt", URL: "https://www.producthunt.com/"},
					&link{Title: "Show HN", URL: "https://news.ycombinator.com/showhn.html"},
					&link{Title: "https://twitter.com/GameDevTalks/", URL: "https://twitter.com/GameDevTalks/"},
					&link{Title: "Flaticon", URL: "https://flaticon.com", Description: "The largest database of icons. ([Website](https://flaticon.com))"},
					&link{Title: "React DFP", URL: "https://github.com/x/react-dfp", Description: "[Docs](http://react-dfp.ml/) - React library."},
					&link{Title: "JqueryUI", URL: "https://github.com/x/ui", Description: "Rich UI components."},
					&link{Title: "Fast R-CNN, ICCV 2015", URL: "http://arxiv.org/pdf/1504.08083"},
				)},
			},
		},
		{
			name: "labels before links are kept when they are the section style",
			md: `# Awesome Talks

## Talks
- [2016] [Overwatch Sound](https://youtu.be/a): Scott Lawlor (Blizzard)
- [2012 - Nordic Game] [Juice It](https://youtu.be/b): Martin Jonasson
- 37 - [Deduplicate an Array](https://tips.dev/37)
- _2019-12-02_ [Web Components and AOM](https://a11y.dev/aom)
`,
			want: types.List{
				{Title: "Talks", Links: links(
					&link{Title: "Overwatch Sound", URL: "https://youtu.be/a", Description: "[2016] Scott Lawlor (Blizzard)"},
					&link{Title: "Juice It", URL: "https://youtu.be/b", Description: "[2012 - Nordic Game] Martin Jonasson"},
					&link{Title: "Deduplicate an Array", URL: "https://tips.dev/37", Description: "37"},
					&link{Title: "Web Components and AOM", URL: "https://a11y.dev/aom", Description: "_2019-12-02_"},
				)},
			},
		},
		{
			name: "prose and attributions are not entries",
			md: `# Awesome X

## Tools
- [One](https://one.dev) - First.
- [Two](https://two.dev) - Second.
- Also, [Quora](https://quora.com), [Reddit](https://reddit.com), you know the drill.
- SuperUser: [version 2](https://su.dev/2), [version 3](https://su.dev/3)
- “Billing is hard.” ([source](https://quote.dev))
- _Test Driven Neural Networks_ by [Matthew Kirk](https://twitter.com/mjkirk)
- ` + "`SHA256`" + ` (Bitcoin / **[BTC](http://coinbin.org/btc)**)
- **GNU Parallel** - Runs jobs. [Here](https://example.dev) are some scripts.
- 🎉 - [Permissive License](https://en.wikipedia.org/wiki/Permissive_software_license)
`,
			want: types.List{
				{Title: "Tools", Links: links(
					&link{Title: "One", URL: "https://one.dev", Description: "First."},
					&link{Title: "Two", URL: "https://two.dev", Description: "Second."},
				)},
			},
		},
		{
			name: "lists before the first heading are ignored",
			md: `# Awesome X

- [What is an awesome list?](https://github.com/sindresorhus/awesome)

## Tools
- [One](https://one.dev)
`,
			want: types.List{
				{Title: "Tools", Links: links(&link{Title: "One", URL: "https://one.dev"})},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Markdown([]byte(tt.md)).List
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got:\n%s\nwant:\n%s", dump(t, got), dump(t, tt.want))
			}
		})
	}
}

func TestMarkdownTitleAndDiagnostics(t *testing.T) {
	md := `# Awesome X [![Awesome](https://awesome.re/badge.svg)](https://awesome.re)

## Contents
- [Tools](#tools)

## Tools
- [One](https://one.dev) - First.
- Two - https://two.dev
- Not an entry
`
	res := Markdown([]byte(md))
	if res.Title != "Awesome X" {
		t.Errorf("title = %q", res.Title)
	}
	wantEntries := []struct {
		title string
		line  int
		shape string
	}{{"One", 7, "item-link"}, {"Two", 8, "name-link"}}
	if len(res.Diagnostics.Entries) != len(wantEntries) {
		t.Fatalf("entries = %d, want %d", len(res.Diagnostics.Entries), len(wantEntries))
	}
	for i, w := range wantEntries {
		e := res.Diagnostics.Entries[i]
		if e.Link.Title != w.title || e.Line != w.line || e.Shape != w.shape {
			t.Errorf("entry %d = %q line %d %s; want %q line %d %s", i, e.Link.Title, e.Line, e.Shape, w.title, w.line, w.shape)
		}
	}
	if e := res.Diagnostics.Entries[0]; e.Link != res.List[0].Links[0] {
		t.Error("diagnostics entry should point at the link in the list")
	}
	if res.Diagnostics.Skipped["section:contents"] != 1 || res.Diagnostics.Skipped["item-without-leading-link"] != 1 {
		t.Errorf("skipped = %v", res.Diagnostics.Skipped)
	}
	if res.Diagnostics.Shapes["item-link"] != 1 || res.Diagnostics.Shapes["name-link"] != 1 {
		t.Errorf("shapes = %v", res.Diagnostics.Shapes)
	}
}

func TestMarkdownRoundTrip(t *testing.T) {
	want, err := store.New(filepath.Join("..", "..", "awelist.yaml"), "").LoadListFile()
	if err != nil {
		t.Fatal(err)
	}
	normalize(want)

	templates := []string{
		filepath.Join("..", "..", "templates", "readme.template"),
		filepath.Join("testdata", "lint.template"),
		filepath.Join("testdata", "emdash.template"),
		filepath.Join("testdata", "bold-colon.template"),
	}
	for _, tmpl := range templates {
		t.Run(filepath.Base(tmpl), func(t *testing.T) {
			list, err := store.New(filepath.Join("..", "..", "awelist.yaml"), "").LoadListFile()
			if err != nil {
				t.Fatal(err)
			}
			generator.Prepare(list, nil)
			var buf bytes.Buffer
			if err := generator.GenerateOutput(&buf, tmpl, false, list); err != nil {
				t.Fatal(err)
			}
			got := Markdown(buf.Bytes()).List
			if a, b := dump(t, got), dump(t, want); a != b {
				t.Errorf("round trip differs (%d vs %d links)", got.TotalCount(), want.TotalCount())
			}
		})
	}
}

func normalize(cats []*types.Category) {
	for _, c := range cats {
		c.Description = strings.Join(strings.Fields(c.Description), " ")
		for _, l := range c.Links {
			l.Description = strings.Join(strings.Fields(l.Description), " ")
		}
		normalize(c.Subcategories)
	}
}

func dump(t *testing.T, v any) string {
	t.Helper()
	b, err := yaml.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
