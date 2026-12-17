package converter

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"io"
)

func writeCSV(out io.Writer, header []string, next readRow) error {
	w := csv.NewWriter(out)
	if err := w.Write(header); err != nil {
		return err
	}
	for {
		row, err := next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func writeJSON(out io.Writer, header []string, next readRow, array bool) error {
	w := bufio.NewWriter(out)
	record := make(map[string]string, len(header))
	first := true
	if array {
		w.WriteByte('[')
	}
	for {
		row, err := next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		for i, key := range header {
			record[key] = row[i]
		}
		data, err := json.Marshal(record)
		if err != nil {
			return err
		}
		if array && !first {
			w.WriteByte(',')
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
		if !array {
			w.WriteByte('\n')
		}
		first = false
	}
	if array {
		w.WriteString("]\n")
	}
	return w.Flush()
}
