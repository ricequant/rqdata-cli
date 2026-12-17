package loader

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestExecuteCommand(t *testing.T) {
	cmd := Command{APIMethod: "get_price", InjectDefaults: map[string]any{"frequency": "1d"}}
	call := func(method string, p map[string]any) (io.ReadCloser, error) {
		if method != "get_price" || !reflect.DeepEqual(p["fields"], []any{"open", "close"}) ||
			p["frequency"] != "1d" || p["start_date"] != "20261201" ||
			p["end_date"] != "2026-12-01 14:30:00" || p["id"] != json.Number("9007199254740993") {
			t.Fatalf("unexpected request %s %+v", method, p)
		}
		return io.NopCloser(strings.NewReader("date,open,close\n20261201,1,2\n")), nil
	}
	var out bytes.Buffer
	err := executeCommand(&out, call, cmd, `{"fields":["open","close"],"id":9007199254740993,"start_date":"2026-12-01","end_date":"2026-12-01 14:30:00"}`, "ndjson")
	if err != nil || out.String() != "{\"close\":\"2\",\"date\":\"20261201\",\"open\":\"1\"}\n" {
		t.Fatalf("%q: %v", out.String(), err)
	}
}

func TestFailBeforeRequest(t *testing.T) {
	cmd := Command{Validator: "cn_stock_code", InjectDefaults: map[string]any{"frequency": "1d"}}
	call := func(string, map[string]any) (io.ReadCloser, error) {
		t.Fatal("unexpected API request")
		return nil, nil
	}
	for _, tc := range []struct{ payload, format string }{
		{"null", "ndjson"}, {"{}", "xml"}, {"{}", "raw"},
		{`{"date":"2026-02-30"}`, "json"},
		{`{"start_date":"2026-01-01 11:00:00","end_date":"2026-01-01 10:00:00"}`, "csv"},
		{`{"order_book_ids":["bad"]}`, "ndjson"},
	} {
		if err := executeCommand(io.Discard, call, cmd, tc.payload, tc.format); err == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
}

func TestConfigOverrides(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".rqdata")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil || len(cfg.ListCommands()) == 0 {
		t.Fatalf("embedded config: %v", err)
	}
	if err := writeSchema(io.Discard, "get_price"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "schema.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err != nil {
		t.Fatal("schema should be lazy", err)
	}
	if err := writeSchema(io.Discard, "get_price"); err == nil || !strings.Contains(err.Error(), "schema.json") {
		t.Fatalf("invalid schema: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "commands.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "commands.json") {
		t.Fatalf("invalid config: %v", err)
	}
}
