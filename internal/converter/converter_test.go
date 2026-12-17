package converter

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestWrite(t *testing.T) {
	const first = `{"close":"2","name":"a,b","open":"1"}`
	const second = `{"close":"4","name":"x","open":"3"}`
	const input = "open,close,name\r\n1,2,\"a,b\"\r\n3,4,x\r\n"
	for _, tc := range []struct {
		name, format, data string
		want               string
	}{
		{"unchanged", "csv", input, input},
		{"array", "json", input, "[" + first + "," + second + "]\n"},
		{"lines", "ndjson", input, first + "\n" + second + "\n"},
		{"no body", "json", "", "[]\n"},
		{"no rows", "json", "x\n", "[]\n"},
		{"no lines", "ndjson", "x\n", ""},
		{"header", "csv", "x,y\n", "x,y\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := Write(&out, strings.NewReader(tc.data), tc.format); err != nil {
				t.Fatal(err)
			}
			if out.String() != tc.want {
				t.Fatalf("got %q want %q", out.String(), tc.want)
			}
		})
	}
}

func TestWriteErrors(t *testing.T) {
	for _, format := range []string{"csv", "json", "ndjson"} {
		input := io.MultiReader(strings.NewReader("a,b\n1,2\n"), iotest.ErrReader(io.ErrUnexpectedEOF))
		if err := Write(io.Discard, input, format); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("%s: %v", format, err)
		}
		if format != "csv" {
			if err := Write(io.Discard, strings.NewReader("a,b\n1\n"), format); err == nil {
				t.Errorf("malformed %s passed", format)
			}
		}
		if err := Write(failingWriter{}, strings.NewReader("a\n1\n"), format); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("write %s: %v", format, err)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWriteColumn(t *testing.T) {
	var out bytes.Buffer
	err := WriteColumn(&out, "indicator", strings.NewReader("a,b\n\nx\n"), "csv")
	if err != nil || out.String() != "indicator\n\"a,b\"\nx\n" {
		t.Fatalf("%q, %v", out.String(), err)
	}
}

func TestSelect(t *testing.T) {
	const input = "open,close,name\n1,2,\"a,b\"\n3,4,x\n"
	for _, tc := range []struct{ format, data, want string }{
		{"csv", input, "name,close\n\"a,b\",2\nx,4\n"},
		{"csv", "open,close,name\n", "name,close\n"},
		{"json", input, `[{"close":"2","name":"a,b"},{"close":"4","name":"x"}]` + "\n"},
		{"ndjson", input, `{"close":"2","name":"a,b"}` + "\n" + `{"close":"4","name":"x"}` + "\n"},
	} {
		var out bytes.Buffer
		if err := Write(&out, strings.NewReader(tc.data), tc.format, "name", "close"); err != nil {
			t.Fatal(err)
		}
		if out.String() != tc.want {
			t.Errorf("%s got %q want %q", tc.format, out.String(), tc.want)
		}
	}
	if err := Write(io.Discard, strings.NewReader(input), "csv", "missing"); err == nil {
		t.Fatal("accepted unknown column")
	}
}
