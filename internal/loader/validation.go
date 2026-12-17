package loader

import (
	"fmt"
	"time"

	"github.com/ricequant/rqdata-cli/internal/validator"
)

func validateIDs(payload map[string]interface{}, validatorType string) error {
	if validatorType == "" || validatorType == "null" {
		return nil
	}

	ids, ok := payload["order_book_ids"]
	if !ok {
		return nil
	}

	var idList []string
	switch v := ids.(type) {
	case string:
		idList = []string{v}
	case []interface{}:
		for _, id := range v {
			if s, ok := id.(string); ok {
				idList = append(idList, s)
			}
		}
	}

	for _, id := range idList {
		var err error
		switch validatorType {
		case "cn_stock_code":
			err = validator.ValidateCNStock(id)
		case "hk_stock_code":
			err = validator.ValidateHKStock(id)
		case "index_code":
			err = validator.ValidateIndex(id)
		case "futures_code":
			err = validator.ValidateFutures(id)
		case "fund_code":
			err = validator.ValidateFund(id)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func validateDates(payload map[string]interface{}) error {
	var start, end time.Time
	for _, field := range []string{"start_date", "end_date", "date"} {
		value, ok := payload[field].(string)
		if !ok {
			continue
		}
		date, err := validator.ParseDate(value)
		if err != nil {
			return err
		}
		if len(value) == len(time.DateOnly) {
			payload[field] = date.Format("20060102")
		}
		switch field {
		case "start_date":
			start = date
		case "end_date":
			end = date
		}
	}
	if !end.IsZero() && start.After(end) {
		return fmt.Errorf("start_date must be <= end_date")
	}
	return nil
}
