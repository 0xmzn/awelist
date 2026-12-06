package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xmzn/awelist/internal/store"
)

const readme = `# Awesome Test

## Contents
- [Tools](#tools)

## Tools
- [One](https://github.com/a/one) - First tool.
- [Two](https://two.dev) - Second tool.

### Nested
- [Three](https://gitlab.com/b/three)
`

func newImport(t *testing.T) (dir string, deps *Dependencies) {
	t.Helper()
	dir = t.TempDir()
	return dir, &Dependencies{Store: store.New(filepath.Join(dir, "awelist.yaml"), filepath.Join(dir, "awelist.lock"))}
}

func TestImportCmd(t *testing.T) {
	t.Run("writes the list file from a readme", func(t *testing.T) {
		dir, deps := newImport(t)
		src := filepath.Join(dir, "README.md")
		if err := os.WriteFile(src, []byte(readme), 0644); err != nil {
			t.Fatal(err)
		}
		var stderr bytes.Buffer
		cmd := &ImportCmd{Source: src, Stdout: &bytes.Buffer{}, Stderr: &stderr}
		if err := cmd.Run(deps); err != nil {
			t.Fatal(err)
		}

		list, err := deps.Store.LoadListFile()
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != 1 || list[0].Title != "Tools" || len(list[0].Links) != 2 {
			t.Fatalf("list = %+v", list)
		}
		if l := list[0].Links[0]; l.Title != "One" || l.URL != "https://github.com/a/one" || l.Description != "First tool." {
			t.Errorf("first link = %+v", l)
		}
		if sub := list[0].Subcategories; len(sub) != 1 || sub[0].Title != "Nested" || len(sub[0].Links) != 1 {
			t.Errorf("subcategories = %+v", sub)
		}
		if !strings.Contains(stderr.String(), `Imported 3 links in 2 categories from "Awesome Test"`) {
			t.Errorf("stderr = %q", stderr.String())
		}
	})

	t.Run("reads stdin and prints a json summary", func(t *testing.T) {
		_, deps := newImport(t)
		var stdout bytes.Buffer
		cmd := &ImportCmd{Source: "-", JSON: true, Stdin: strings.NewReader(readme), Stdout: &stdout, Stderr: &bytes.Buffer{}}
		if err := cmd.Run(deps); err != nil {
			t.Fatal(err)
		}

		var got importSummary
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatalf("invalid json %q: %v", stdout.String(), err)
		}
		if got.Title != "Awesome Test" || got.Links != 3 || got.Categories != 2 || got.Shapes["item-link"] != 3 || got.Skipped["section:contents"] != 1 {
			t.Errorf("summary = %+v", got)
		}
	})

	t.Run("refuses to overwrite unless forced", func(t *testing.T) {
		dir, deps := newImport(t)
		path := filepath.Join(dir, "awelist.yaml")
		if err := os.WriteFile(path, []byte("- title: Mine\n"), 0644); err != nil {
			t.Fatal(err)
		}

		cmd := &ImportCmd{Source: "-", Stdin: strings.NewReader(readme), Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
		if err := cmd.Run(deps); err == nil || !strings.Contains(err.Error(), "--force") {
			t.Fatalf("err = %v, want overwrite refusal", err)
		}
		if data, _ := os.ReadFile(path); string(data) != "- title: Mine\n" {
			t.Fatalf("list file changed: %q", data)
		}

		cmd = &ImportCmd{Source: "-", Force: true, Stdin: strings.NewReader(readme), Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
		if err := cmd.Run(deps); err != nil {
			t.Fatal(err)
		}
		if list, _ := deps.Store.LoadListFile(); list.TotalCount() != 3 {
			t.Errorf("forced import wrote %d links", list.TotalCount())
		}
	})

	t.Run("fails without writing when nothing is found", func(t *testing.T) {
		dir, deps := newImport(t)
		cmd := &ImportCmd{Source: "-", Stdin: strings.NewReader("# Just a title\n\nSome prose.\n"), Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
		if err := cmd.Run(deps); err == nil || !strings.Contains(err.Error(), "no entries") {
			t.Fatalf("err = %v, want no entries", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "awelist.yaml")); !os.IsNotExist(err) {
			t.Errorf("list file should not exist, stat err = %v", err)
		}
	})

	t.Run("reports a missing source file", func(t *testing.T) {
		dir, deps := newImport(t)
		cmd := &ImportCmd{Source: filepath.Join(dir, "missing.md"), Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
		if err := cmd.Run(deps); err == nil || !strings.Contains(err.Error(), "missing.md") {
			t.Fatalf("err = %v", err)
		}
	})
}
