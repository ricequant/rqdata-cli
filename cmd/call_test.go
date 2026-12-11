package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ricequant/rqdata-cli/internal/client"
)

type apiTransport func(*http.Request) (*http.Response, error)

func (f apiTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestCallCommandPassthrough(t *testing.T) {
	t.Setenv("RQDATAH_USE_APIKEY", "1")
	t.Setenv("RQDATAH_APIKEY", "test-api-key")
	t.Setenv("RQDATAH_BASE_URL", "https://example.com/rqdata/")
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	calls := 0
	response := "{\"result\":9007199254740993}\n"
	http.DefaultTransport = apiTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.String() != "https://example.com/rqdata/api" || req.Method != "POST" || req.Header.Get("apikey") != "test-api-key" || len(req.Header.Values("token")) != 0 {
			t.Fatalf("unexpected HTTP request: %v", req)
		}
		body, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatal(err)
		}
		// Dates, nested values and large integers must reach the server unchanged.
		var payload map[string]json.RawMessage
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		for key, want := range map[string]string{
			"m": `"unregistered_api"`, "method": `"custom_method"`, "id": "9007199254740993",
			"date": `"server-specific-date"`, "fields": `["value"]`, "options": `{"enabled":true}`,
		} {
			if string(payload[key]) != want {
				t.Errorf("%s = %s, want %s", key, payload[key], want)
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response))}, nil
	})
	command := newCallCommand(client.CallAPI)
	var output bytes.Buffer
	command.SetOut(&output)
	command.SetArgs([]string{"unregistered_api", "--format", "raw", "--payload", `{"method":"custom_method","id":9007199254740993,"date":"server-specific-date","fields":["value"],"options":{"enabled":true}}`})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || output.String() != response {
		t.Fatalf("calls = %d, raw output = %q", calls, output.String())
	}
}

func TestCallCommandValidation(t *testing.T) {
	for _, args := range [][]string{
		{}, {"one", "two"}, {" "}, {"method", "--payload", "null"},
		{"method", "--payload", "[]"}, {"method", "--payload", "{"},
		{"method", "--payload", "{} {}"}, {"method", "--payload", "{} trailing"},
		{"method", "--format", "xml"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			command := newCallCommand(func(string, map[string]interface{}) (string, error) {
				t.Fatal("invalid input must not call the API")
				return "", nil
			})
			command.SetOut(io.Discard)
			command.SetErr(io.Discard)
			command.SetArgs(args)
			if err := command.Execute(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestCallCommandOutput(t *testing.T) {
	for _, format := range []string{"default", "raw", "csv", "json", "ndjson"} {
		t.Run(format, func(t *testing.T) {
			command := newCallCommand(func(method string, params map[string]interface{}) (string, error) {
				if method != "method" || len(params) != 0 {
					t.Fatalf("unexpected method or default payload: %s %v", method, params)
				}
				return "value\n42\n", nil
			})
			var output bytes.Buffer
			command.SetOut(&output)
			args := []string{"method"}
			if format != "default" {
				args = append(args, "--format", format)
			}
			command.SetArgs(args)
			if err := command.Execute(); err != nil {
				t.Fatal(err)
			}
			if format == "raw" || format == "csv" {
				if strings.TrimSpace(output.String()) != "value\n42" {
					t.Fatalf("unexpected CSV output: %q", output.String())
				}
			} else if (format == "default" || format == "ndjson") && output.String() != "{\"value\":\"42\"}\n" {
				t.Fatalf("unexpected NDJSON output: %q", output.String())
			} else if !json.Valid(output.Bytes()) || !strings.Contains(output.String(), `"42"`) {
				t.Fatalf("unexpected JSON output: %q", output.String())
			}
		})
	}
}

func TestCallCommandError(t *testing.T) {
	want := errors.New("API 错误: HTTP 500")
	command := newCallCommand(func(string, map[string]interface{}) (string, error) { return "", want })
	var output bytes.Buffer
	command.SetOut(&output)
	command.SilenceErrors, command.SilenceUsage = true, true
	command.SetArgs([]string{"method"})
	if err := command.Execute(); !errors.Is(err, want) || output.Len() != 0 {
		t.Fatalf("error = %v, output = %q", err, output.String())
	}
}
