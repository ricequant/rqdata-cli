package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCLIHTTP400(t *testing.T) {
	// Run the real CLI entry point in a subprocess so its exit code and both
	// Cobra's and main's error output are checked together.
	if os.Getenv("RQDATA_CLI_TEST_HTTP400") == "1" {
		os.Args = append([]string{"rqdata"}, strings.Split(os.Getenv("RQDATA_CLI_TEST_COMMAND"), " ")...)
		os.Args = append(os.Args, "--payload", `{"order_book_ids":["000001.XSHE","000001.XSHG"]}`)
		main()
		os.Exit(0)
	}

	for _, command := range []string{"call get_price", "stock cn price"} {
		t.Run(command, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != http.MethodPost || r.URL.Path != "/api" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				var payload struct {
					Method string   `json:"m"`
					IDs    []string `json:"order_book_ids"`
				}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
				}
				if payload.Method != "get_price" || strings.Join(payload.IDs, ",") != "000001.XSHE,000001.XSHG" {
					t.Errorf("unexpected payload: %+v", payload)
				}
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"error":"invalid get_price parameters"}`)
			}))
			defer server.Close()

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			process := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCLIHTTP400$")
			home := t.TempDir()
			process.Dir = home
			process.Env = append(os.Environ(), "HOME="+home, "USERPROFILE="+home,
				"RQDATA_CLI_TEST_HTTP400=1", "RQDATA_CLI_TEST_COMMAND="+command,
				"RQDATAH_BASE_URL="+server.URL, "RQDATAH_USE_APIKEY=1", "RQDATAH_APIKEY=test-key")
			var stdout, stderr bytes.Buffer
			process.Stdout, process.Stderr = &stdout, &stderr
			err := process.Run()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
				t.Fatalf("expected exit code 1, got %v; stderr: %s", err, &stderr)
			}
			if requests.Load() != 1 {
				t.Errorf("expected one HTTP request, got %d", requests.Load())
			}
			if stdout.Len() != 0 {
				t.Errorf("unexpected stdout: %s", &stdout)
			}
			want := "API 错误: HTTP 400, {\"error\":\"invalid get_price parameters\"}\n"
			if stderr.String() != want {
				t.Errorf("stderr = %q, want %q", stderr.String(), want)
			}
		})
	}
}
