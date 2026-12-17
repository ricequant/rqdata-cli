package main

import (
	"os"
	"testing"
)

func TestManifest(t *testing.T) {
	dir := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Error(err)
		}
	})
	for _, path := range []string{"cmd", "internal", "scripts/build", "dist"} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, content string) {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"go.mod", "go.sum", "main.go", "internal/schema.json", "dist/binary"} {
		write(path, "original")
	}
	targets := []target{{Output: "binary"}}
	source, err := sourceChecksum()
	if err != nil {
		t.Fatal(err)
	}
	if err := saveManifest("1", source, targets); err != nil {
		t.Fatal(err)
	}
	if err := verifyManifest("1", source, targets); err != nil {
		t.Fatal(err)
	}
	if verifyManifest("2", source, targets) == nil {
		t.Fatal("accepted different version")
	}
	write("internal/schema.json", "changed")
	changed, err := sourceChecksum()
	if err != nil {
		t.Fatal(err)
	}
	if verifyManifest("1", changed, targets) == nil {
		t.Fatal("accepted modified source")
	}
	write("dist/binary", "changed")
	if verifyManifest("1", source, targets) == nil {
		t.Fatal("accepted modified binary")
	}
}
