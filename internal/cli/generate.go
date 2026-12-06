package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/0xmzn/awelist/internal/awelist"
	"github.com/0xmzn/awelist/internal/store"
)

type GenerateCmd struct {
	HTML         bool   `kong:"short='H',help='output HTML.'"`
	OutputFile   string `kong:"short='o',long='output',help='path to output file. defaults to stdout.'"`
	TemplateFile string `kong:"arg,required,help='path to template file.'"`
}

func (cmd *GenerateCmd) Run(deps *Dependencies) error {
	list, err := deps.Store.LoadListFile()
	if err != nil {
		return fmt.Errorf("failed to load list file: %w", err)
	}

	lock, err := deps.Store.LoadLockFile()
	switch {
	case errors.Is(err, os.ErrNotExist):
		fmt.Fprintln(os.Stderr, "No lock file found, generating without repository stats")
	case errors.Is(err, store.ErrLockVersion):
		fmt.Fprintln(os.Stderr, "Lock file uses an older format, generating without repository stats. Run 'awelist enrich' to update it.")
	case err != nil:
		return fmt.Errorf("failed to load lock file: %w", err)
	}

	source, err := os.ReadFile(cmd.TemplateFile)
	if err != nil {
		return fmt.Errorf("could not read template file: %w", err)
	}

	var buf bytes.Buffer
	opts := awelist.RenderOptions{HTML: cmd.HTML, TemplateName: cmd.TemplateFile}
	if err := awelist.Render(&buf, string(source), list, lock, opts); err != nil {
		return err
	}

	if cmd.OutputFile == "" {
		_, err = io.Copy(os.Stdout, &buf)
		return err
	}

	f, err := os.Create(cmd.OutputFile)
	if err != nil {
		return fmt.Errorf("could not create output file: %w", err)
	}

	_, err = io.Copy(f, &buf)
	if closeErr := f.Close(); closeErr != nil && err == nil {
		return fmt.Errorf("could not close output file: %w", closeErr)
	}
	return err
}
