package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const manifestPath = "dist/build.json"

type manifest struct {
	Version  string            `json:"version"`
	Source   string            `json:"source"`
	Binaries map[string]string `json:"sha256"`
}

func checksum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// Include embedded data and the build driver along with Go source.
func sourceChecksum() (string, error) {
	h := sha256.New()
	roots, err := filepath.Glob("*.go")
	if err != nil {
		return "", err
	}
	for _, root := range append(roots, "go.mod", "go.sum", "cmd", "internal", "scripts/build") {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			sum, err := checksum(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(h, "%s\x00%s\n", filepath.ToSlash(path), sum)
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func saveManifest(version, source string, targets []target) error {
	m := manifest{version, source, make(map[string]string)}
	for _, t := range targets {
		sum, err := checksum(filepath.Join("dist", t.Output))
		if err != nil {
			return err
		}
		m.Binaries[t.Output] = sum
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(manifestPath, data, 0644)
}

func verifyManifest(version, source string, targets []target) error {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return err
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	if m.Version != version || m.Source != source {
		return fmt.Errorf("version or source has changed")
	}
	for _, t := range targets {
		sum, err := checksum(filepath.Join("dist", t.Output))
		if err != nil {
			return err
		}
		if m.Binaries[t.Output] != sum {
			return fmt.Errorf("%s checksum mismatch", t.Output)
		}
		fmt.Printf("Verified %s (%s)\n", t.Output, version)
	}
	return nil
}
