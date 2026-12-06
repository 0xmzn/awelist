package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/0xmzn/awelist/internal/types"
)

func TestLockFile(t *testing.T) {
	t.Run("round trips the current format", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "awelist.lock")
		fs := New("", path)

		want := &types.Lock{
			Version:   types.LockVersion,
			UpdatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
			Repos: map[string]*types.RepoStats{
				"github.com/a/a": {Status: types.StatusOK, Stars: 5, EnrichedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
				"example.com/x":  {Status: types.StatusUnsupported},
			},
		}
		if err := fs.WriteLockFile(want); err != nil {
			t.Fatal(err)
		}

		got, err := fs.LoadLockFile()
		if err != nil {
			t.Fatal(err)
		}
		if got.Repos["github.com/a/a"].Stars != 5 || got.Repos["example.com/x"].Status != types.StatusUnsupported {
			t.Errorf("unexpected repos: %+v", got.Repos)
		}
	})

	t.Run("rejects the old tree format", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "awelist.lock")
		old := `{"metadata": {"updated_at": "2026-06-20T16:25:31Z"}, "list": [{"title": "A"}]}`
		if err := os.WriteFile(path, []byte(old), 0644); err != nil {
			t.Fatal(err)
		}

		_, err := New("", path).LoadLockFile()
		if !errors.Is(err, ErrLockVersion) {
			t.Errorf("expected ErrLockVersion, got %v", err)
		}
	})

	t.Run("missing file returns os.ErrNotExist", func(t *testing.T) {
		_, err := New("", filepath.Join(t.TempDir(), "nope.lock")).LoadLockFile()
		if !errors.Is(err, os.ErrNotExist) {
			t.Errorf("expected os.ErrNotExist, got %v", err)
		}
	})
}

func TestListFileExists(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "awelist.yaml")
	fs := New(path, "")

	if ok, err := fs.ListFileExists(); ok || err != nil {
		t.Fatalf("before write: %v, %v", ok, err)
	}
	if err := os.WriteFile(path, []byte("[]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if ok, err := fs.ListFileExists(); !ok || err != nil {
		t.Fatalf("after write: %v, %v", ok, err)
	}
}
