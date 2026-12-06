package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/0xmzn/awelist/internal/awelist"
)

type ImportCmd struct {
	Source string `kong:"arg,required,help='README file to import, or - to read from stdin.'"`
	Force  bool   `kong:"help='overwrite the list file if it already exists.'"`
	JSON   bool   `kong:"name='json',help='print a JSON summary to stdout.'"`

	Stdin  io.Reader `kong:"-"`
	Stdout io.Writer `kong:"-"`
	Stderr io.Writer `kong:"-"`
}

type importSummary struct {
	Title      string         `json:"title"`
	Categories int            `json:"categories"`
	Links      int            `json:"links"`
	Shapes     map[string]int `json:"shapes"`
	Skipped    map[string]int `json:"skipped"`
}

func (cmd *ImportCmd) Run(deps *Dependencies) error {
	stdin, stdout, stderr := cmd.streams()

	src, err := cmd.read(stdin)
	if err != nil {
		return err
	}

	if !cmd.Force {
		exists, err := deps.Store.ListFileExists()
		if err != nil {
			return fmt.Errorf("failed to check list file: %w", err)
		}
		if exists {
			return errors.New("list file already exists, use --force to overwrite it")
		}
	}

	res, err := awelist.ImportMarkdown(src)
	if errors.Is(err, awelist.ErrNoEntries) {
		return fmt.Errorf("%w in %s", err, cmd.Source)
	}
	if err != nil {
		return err
	}

	if err := deps.Store.WriteListFile(res.List); err != nil {
		return fmt.Errorf("failed to write list file: %w", err)
	}

	summary := importSummary{
		Title:      res.Title,
		Categories: res.CategoryCount,
		Links:      res.LinkCount,
		Shapes:     res.Diagnostics.Shapes,
		Skipped:    res.Diagnostics.Skipped,
	}
	fmt.Fprintf(stderr, "Imported %d links in %d categories", summary.Links, summary.Categories)
	if summary.Title != "" {
		fmt.Fprintf(stderr, " from %q", summary.Title)
	}
	fmt.Fprintln(stderr)
	fmt.Fprintf(stderr, "Entry styles: %s\n", formatCounts(summary.Shapes))
	if len(summary.Skipped) > 0 {
		fmt.Fprintf(stderr, "Skipped: %s\n", formatCounts(summary.Skipped))
	}

	if cmd.JSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(summary)
	}
	return nil
}

func (cmd *ImportCmd) streams() (io.Reader, io.Writer, io.Writer) {
	stdin, stdout, stderr := cmd.Stdin, cmd.Stdout, cmd.Stderr
	if stdin == nil {
		stdin = os.Stdin
	}
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}
	return stdin, stdout, stderr
}

func (cmd *ImportCmd) read(stdin io.Reader) ([]byte, error) {
	if cmd.Source == "-" {
		src, err := io.ReadAll(stdin)
		if err != nil {
			return nil, fmt.Errorf("failed to read stdin: %w", err)
		}
		return src, nil
	}
	src, err := os.ReadFile(cmd.Source)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", cmd.Source, err)
	}
	return src, nil
}

func formatCounts(m map[string]int) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, m[k]))
	}
	return strings.Join(parts, ", ")
}
