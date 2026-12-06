package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/0xmzn/awelist/internal/types"
	"github.com/goccy/go-yaml"
)

var ErrLockVersion = errors.New("unsupported lock file format")

type FileStore struct {
	listFilePath string
	lockFilePath string
}

func New(yamlPath, jsonPath string) *FileStore {
	return &FileStore{yamlPath, jsonPath}
}

func (fs *FileStore) ListFileExists() (bool, error) {
	_, err := os.Stat(fs.listFilePath)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (fs *FileStore) LoadListFile() (types.List, error) {
	data, err := os.ReadFile(fs.listFilePath)
	if err != nil {
		return nil, err
	}

	var list types.List
	if err := yaml.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (fs *FileStore) LoadLockFile() (*types.Lock, error) {
	data, err := os.ReadFile(fs.lockFilePath)
	if err != nil {
		return nil, err
	}

	data = bytes.TrimSpace(data)

	var lock types.Lock
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, err
	}
	if lock.Version != types.LockVersion {
		return nil, fmt.Errorf("%w: got version %d, want %d", ErrLockVersion, lock.Version, types.LockVersion)
	}
	if lock.Repos == nil {
		lock.Repos = make(map[string]*types.RepoStats)
	}

	return &lock, nil
}

func (fs *FileStore) WriteListFile(list types.List) error {
	data, err := yaml.Marshal(list)
	if err != nil {
		return err
	}
	return os.WriteFile(fs.listFilePath, data, 0644)
}

func (fs *FileStore) WriteLockFile(lock *types.Lock) error {
	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(fs.lockFilePath, append(data, '\n'), 0644)
}
