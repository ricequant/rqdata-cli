package query

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestPayload(t *testing.T) {
	params, err := ParsePayload(`{"id":9007199254740993,"method":"custom"}`)
	if err != nil || params["id"] != json.Number("9007199254740993") || params["method"] != "custom" {
		t.Fatalf("%v: %v", params, err)
	}
	for _, input := range []string{"", "{", "null", "[]", "{} {}", "{} trailing"} {
		if _, err := ParsePayload(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}

type testStream struct {
	io.Reader
	closed bool
}

func (s *testStream) Close() error { s.closed = true; return nil }

func TestTruncatedStream(t *testing.T) {
	for _, format := range []string{"raw", "csv", "ndjson", "json"} {
		body := &testStream{Reader: io.MultiReader(strings.NewReader("x\n1\n"), iotest.ErrReader(io.ErrUnexpectedEOF))}
		call := func(string, map[string]any) (io.ReadCloser, error) { return body, nil }
		err := Run(io.Discard, call, "get_price", nil, format)
		if !errors.Is(err, io.ErrUnexpectedEOF) || !body.closed {
			t.Errorf("%s: %v closed=%v", format, err, body.closed)
		}
	}
}
