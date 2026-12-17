package validator

import (
	"fmt"
	"time"
)

func ParseDate(value string) (time.Time, error) {
	for _, layout := range []string{time.DateOnly, time.DateTime} {
		if len(value) == len(layout) {
			if date, err := time.Parse(layout, value); err == nil {
				return date, nil
			}
		}
	}
	return time.Time{}, fmt.Errorf("invalid date format: %s", value)
}
