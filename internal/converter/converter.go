package converter

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"slices"
)

func ValidateFormat(format string) error {
	switch format {
	case "ndjson", "json", "csv":
		return nil
	default:
		return fmt.Errorf("unsupported format %q: use ndjson, json or csv", format)
	}
}

// Write converts one CSV record at a time. Unfiltered CSV retains the original
// quoting, line endings and header, even for an empty result set.
func Write(out io.Writer, in io.Reader, format string, columns ...string) error {
	if format == "csv" && len(columns) == 0 {
		_, err := io.Copy(out, in)
		return err
	}
	r := csv.NewReader(in)
	header, err := r.Read()
	if err == io.EOF {
		if format == "json" {
			_, err = io.WriteString(out, "[]\n")
			return err
		}
		return nil
	}
	if err != nil {
		return err
	}
	r.ReuseRecord = true
	return writeRows(out, header, r.Read, format, columns)
}

// WriteColumn handles local single-column data without interpreting values as CSV.
func WriteColumn(out io.Writer, name string, in io.Reader, format string, columns ...string) error {
	if err := ValidateFormat(format); err != nil {
		return err
	}
	scanner := bufio.NewScanner(in)
	next := func() ([]string, error) {
		for scanner.Scan() {
			if value := scanner.Text(); value != "" {
				return []string{value}, nil
			}
		}
		if err := scanner.Err(); err != nil {
			return nil, err
		}
		return nil, io.EOF
	}
	return writeRows(out, []string{name}, next, format, columns)
}

type readRow func() ([]string, error)

func writeRows(out io.Writer, header []string, next readRow, format string, columns []string) error {
	if len(columns) > 0 {
		// Resolve column positions once and reuse the projected row for the stream.
		indexes := make([]int, len(columns))
		for i, name := range columns {
			indexes[i] = slices.Index(header, name)
			if indexes[i] < 0 {
				return fmt.Errorf("--select: unknown column %q", name)
			}
		}
		header = columns
		read := next
		selected := make([]string, len(columns))
		next = func() ([]string, error) {
			row, err := read()
			if err != nil {
				return nil, err
			}
			for i, j := range indexes {
				selected[i] = row[j]
			}
			return selected, nil
		}
	}
	if format == "csv" {
		return writeCSV(out, header, next)
	}
	return writeJSON(out, header, next, format == "json")
}
