package configs

import "testing"

func TestBaseURL(t *testing.T) {
	for _, tc := range []struct{ base, want string }{
		{"", DefaultBaseURL},
		{"https://example.com/rqdata///", "https://example.com/rqdata"},
		{"http://example.com/rqdata/", "http://example.com/rqdata"},
		{"http://192.168.1.1:8080", "http://192.168.1.1:8080"},
		{"http://localhost:8080", "http://localhost:8080"},
		{"http://127.0.0.1:8080/", "http://127.0.0.1:8080"},
		{"http://[::1]:8080", "http://[::1]:8080"},
	} {
		t.Setenv("RQDATAH_BASE_URL", tc.base)
		if got, err := BaseURL(); err != nil || got != tc.want {
			t.Errorf("%q: got %q, %v", tc.base, got, err)
		}
	}
}

func TestRejectUnsafeServiceURL(t *testing.T) {
	for _, base := range []string{"", "ftp://localhost", "https://", "http://", "https://user:password@example.com", "https://example.com?x", "https://example.com#x"} {
		if _, err := ServiceURL(base); err == nil {
			t.Errorf("accepted %q", base)
		}
	}
}
