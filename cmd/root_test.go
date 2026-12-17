package cmd

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/ricequant/rqdata-cli/internal/loader"
)

func TestIndependentCommandTrees(t *testing.T) {
	t.Setenv("RQDATAH_USE_APIKEY", "1")
	t.Setenv("RQDATAH_APIKEY", "test-key")
	first := newRootCommand(loader.Config{})
	second := newRootCommand(loader.Config{})
	var out bytes.Buffer
	first.SetOut(&out)
	for _, args := range [][]string{{"auth", "login"}, {"auth", "logout"}, {"auth", "status"}, {"schema", "list"}, {"call"}} {
		a, rest, err := first.Find(args)
		if err != nil || len(rest) != 0 || a.Root() != first {
			t.Fatalf("first tree: %v: %v, remaining %v", args, err, rest)
		}
		b, rest, err := second.Find(args)
		if err != nil || len(rest) != 0 || b.Root() != second || a == b {
			t.Fatalf("second tree: %v: %v, remaining %v", args, err, rest)
		}
	}
	first.SetArgs([]string{"auth", "status"})
	if err := first.Execute(); err != nil {
		t.Fatal(err)
	}
	var status struct{ Credentials string }
	if err := json.Unmarshal(out.Bytes(), &status); err != nil || status.Credentials != "RQDATAH_APIKEY" {
		t.Fatalf("unexpected auth status: %s, %v", out.String(), err)
	}
}
