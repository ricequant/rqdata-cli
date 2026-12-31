package auth

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func localPath(base, name string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".rqdata", scopedName(name, base)), nil
}

func readLocal(base, name string, dest any) error {
	path, err := localPath(base, name)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

func saveLocal(base, name string, value any) error {
	path, err := localPath(base, name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func deleteLocal(base, name string) error {
	path, err := localPath(base, name)
	if err != nil {
		return err
	}
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func loadTokenCache(base string) (*TokenCache, error) {
	var cache TokenCache
	if err := readLocal(base, tokenFile, &cache); err != nil {
		return nil, err
	}
	return &cache, nil
}
