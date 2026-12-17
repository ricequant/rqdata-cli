package loader

import (
	"io"

	"github.com/ricequant/rqdata-cli/internal/converter"
	"github.com/ricequant/rqdata-cli/internal/query"
)

func executeCommand(out io.Writer, call query.CallAPI, cmd Command, payloadStr, format string, columns ...string) error {
	if err := converter.ValidateFormat(format); err != nil {
		return err
	}
	params, err := query.ParsePayload(payloadStr)
	if err != nil {
		return err
	}
	if err := validateIDs(params, cmd.Validator); err != nil {
		return err
	}
	if err := validateDates(params); err != nil {
		return err
	}
	for k, v := range cmd.InjectDefaults {
		if _, exists := params[k]; !exists {
			params[k] = v
		}
	}
	return query.Run(out, call, cmd.APIMethod, params, format, columns...)
}
