package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestCallCommandPassthrough(t *testing.T) {
	const response = "{\"result\":9007199254740993}\n"
	calls := 0
	command := newCallCommand(func(method string, params map[string]any) (io.ReadCloser, error) {
		calls++
		want := map[string]any{
			"method": "custom_method", "id": json.Number("9007199254740993"),
			"date": "server-specific-date", "fields": []any{"value"}, "options": map[string]any{"enabled": true},
		}
		if method != "unregistered_api" || !reflect.DeepEqual(params, want) {
			t.Fatalf("unexpected call: %s %+v", method, params)
		}
		return io.NopCloser(strings.NewReader(response)), nil
	})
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
		{"method", "--format", "xml"},
		{"method", "--format", "raw", "--select", "close"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			command := newCallCommand(func(string, map[string]any) (io.ReadCloser, error) {
				t.Fatal("invalid input must not call the API")
				return nil, nil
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

func TestCallDefaults(t *testing.T) {
	command := newCallCommand(func(method string, params map[string]any) (io.ReadCloser, error) {
		if method != "get_trading_dates" || len(params) != 0 {
			t.Fatalf("unexpected call: %s %+v", method, params)
		}
		return io.NopCloser(strings.NewReader("date\n20240102\n20240103\n")), nil
	})
	var output bytes.Buffer
	command.SetOut(&output)
	command.SetArgs([]string{"get_trading_dates"})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "{\"date\":\"20240102\"}\n{\"date\":\"20240103\"}\n" {
		t.Fatalf("unexpected NDJSON: %q", got)
	}
}

func TestCallCommandError(t *testing.T) {
	want := errors.New("API 错误: HTTP 500")
	command := newCallCommand(func(string, map[string]any) (io.ReadCloser, error) { return nil, want })
	var output bytes.Buffer
	command.SetOut(&output)
	command.SilenceErrors, command.SilenceUsage = true, true
	command.SetArgs([]string{"method"})
	if err := command.Execute(); !errors.Is(err, want) || output.Len() != 0 {
		t.Fatalf("error = %v, output = %q", err, output.String())
	}
}

func TestCallSelect(t *testing.T) {
	command := newCallCommand(func(method string, params map[string]any) (io.ReadCloser, error) {
		data, err := json.Marshal(params)
		if err != nil || string(data) != `{"fields":["open","close"]}` {
			t.Fatalf("unexpected payload: %s, %v", data, err)
		}
		return io.NopCloser(strings.NewReader("date,open,close\n20261217,1,2\n")), nil
	})
	var out bytes.Buffer
	command.SetOut(&out)
	command.SetArgs([]string{"get_price", "--payload", `{"fields":["open","close"]}`, "--select", "close,date", "--format", "csv"})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if out.String() != "close,date\n2,20261217\n" {
		t.Fatalf("unexpected output: %q", out.String())
	}
}
