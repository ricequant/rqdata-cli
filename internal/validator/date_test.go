package validator

import "testing"

func TestParseDate(t *testing.T) {
	for _, v := range []string{"2024-02-29", "2024-02-29 14:30:00"} {
		if _, err := ParseDate(v); err != nil {
			t.Error(err)
		}
	}
	for _, v := range []string{"2025-02-29", "2024-01-01 25:00:00", "2024-1-1", ""} {
		if _, err := ParseDate(v); err == nil {
			t.Errorf("accepted %q", v)
		}
	}
}
