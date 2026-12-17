// Package query handles the common JSON input and response stream for data commands.
package query

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/ricequant/rqdata-cli/internal/converter"
)

type CallAPI func(string, map[string]any) (io.ReadCloser, error)

func ParsePayload(payload string) (map[string]any, error) {
	var params map[string]any
	decoder := json.NewDecoder(strings.NewReader(payload))
	decoder.UseNumber()
	if err := decoder.Decode(&params); err != nil {
		return nil, fmt.Errorf("invalid payload: %w", err)
	}
	if params == nil {
		return nil, fmt.Errorf("payload must be a JSON object")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("payload must contain a single JSON object")
	}
	return params, nil
}

func Run(out io.Writer, call CallAPI, method string, params map[string]any, format string, columns ...string) error {
	body, err := call(method, params)
	if err != nil {
		return err
	}
	defer body.Close()
	if format == "raw" {
		_, err = io.Copy(out, body)
	} else {
		err = converter.Write(out, body, format, columns...)
	}
	if err != nil {
		return fmt.Errorf("输出 API 响应失败: %w", err)
	}
	return nil
}
