package awelist_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xmzn/awelist/internal/awelist"
	"github.com/0xmzn/awelist/internal/store"
	"github.com/0xmzn/awelist/internal/types"
	"github.com/goccy/go-yaml"
)

func TestMarkdownRoundTrip(t *testing.T) {
	files := store.New(filepath.Join("..", "..", "awelist.yaml"), "")
	list, err := files.LoadListFile()
	if err != nil {
		t.Fatal(err)
	}
	want, err := files.LoadListFile()
	if err != nil {
		t.Fatal(err)
	}
	normalizeDescriptions(want)
	wantYAML, err := yaml.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}

	templates := []string{
		filepath.Join("..", "..", "templates", "readme.template"),
		filepath.Join("..", "parse", "testdata", "lint.template"),
		filepath.Join("..", "parse", "testdata", "emdash.template"),
		filepath.Join("..", "parse", "testdata", "bold-colon.template"),
	}
	for _, path := range templates {
		t.Run(filepath.Base(path), func(t *testing.T) {
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if err := awelist.Render(&buf, string(source), list, nil, awelist.RenderOptions{}); err != nil {
				t.Fatal(err)
			}
			got, err := awelist.ImportMarkdown(buf.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			gotYAML, err := yaml.Marshal(got.List)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(gotYAML, wantYAML) {
				t.Errorf("round trip differs (%d vs %d links)", got.LinkCount, want.TotalCount())
			}
		})
	}
}

func normalizeDescriptions(list types.List) {
	for _, category := range list {
		category.Description = strings.Join(strings.Fields(category.Description), " ")
		for _, link := range category.Links {
			link.Description = strings.Join(strings.Fields(link.Description), " ")
		}
		normalizeDescriptions(category.Subcategories)
	}
}
