// Command build is the shared Go compiler entry point for local and package builds.
// Run it from the repository root: go run ./scripts/build --target all
package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed targets.json
var targetsJSON []byte

type target struct {
	Key    string
	GOOS   string
	GOARCH string
	Output string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	selection := flag.String("target", "native", "native, all, or a key from scripts/build/targets.json")
	output := flag.String("out", "", "output file (single target only)")
	version := flag.String("version", os.Getenv("VERSION"), "binary version (defaults to package.json)")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flag.Args(), " "))
	}
	var targets []target
	if err := json.Unmarshal(targetsJSON, &targets); err != nil {
		return err
	}
	if *selection == "native" {
		name := "rqdata"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		targets = []target{{Key: "native", GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Output: name}}
	} else if *selection != "all" {
		var selected []target
		for _, t := range targets {
			if t.Key == *selection {
				selected = append(selected, t)
			}
		}
		if len(selected) == 0 {
			return fmt.Errorf("unsupported target %q; see scripts/build/targets.json", *selection)
		}
		targets = selected
	}
	if *output != "" && len(targets) != 1 {
		return fmt.Errorf("--out requires a single target")
	}
	if *version == "" {
		data, err := os.ReadFile("package.json")
		if err != nil {
			return err
		}
		var pkg struct{ Version string }
		if err := json.Unmarshal(data, &pkg); err != nil {
			return err
		}
		*version = pkg.Version
	}
	if *version == "" || strings.ContainsAny(*version, " \t\r\n'\"") {
		return fmt.Errorf("invalid version %q", *version)
	}
	reuse := os.Getenv("RQDATA_REUSE_BUILD") == "1" && *selection != "native" && *output == ""
	var source string
	if reuse || *selection == "all" {
		var err error
		source, err = sourceChecksum()
		if err != nil {
			return err
		}
		if reuse {
			if err := verifyManifest(*version, source, targets); err != nil {
				return fmt.Errorf("cannot reuse dist: %w. Unset RQDATA_REUSE_BUILD and rebuild all targets", err)
			}
			return nil
		}
	}
	cache := os.Getenv("GOCACHE_DIR")
	if cache == "" {
		cache = os.Getenv("GOCACHE")
	}
	if cache == "" {
		cache = filepath.Join(".cache", "go-build")
	}
	cache, err := filepath.Abs(cache)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return err
	}
	for _, t := range targets {
		destination := *output
		if destination == "" {
			destination = t.Output
			if t.Key != "native" {
				destination = filepath.Join("dist", destination)
			}
		}
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			return err
		}
		fmt.Printf("Building %s (%s) -> %s\n", t.Key, *version, destination)
		cmd := exec.Command("go", "build", "-trimpath", "-ldflags",
			"-s -w -X github.com/ricequant/rqdata-cli/cmd.Version="+*version,
			"-o", destination, ".")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+t.GOOS, "GOARCH="+t.GOARCH, "GOCACHE="+cache)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("build %s: %w", t.Key, err)
		}
	}
	if *selection == "all" {
		return saveManifest(*version, source, targets)
	}
	return nil
}
