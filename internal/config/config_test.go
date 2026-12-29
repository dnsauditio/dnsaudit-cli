package config

import "testing"

func TestBaseURL(t *testing.T) {
	const def = "https://dnsaudit.io/api"
	ok := map[string]string{
		"":                          def,
		"https://api.example":       "https://api.example",
		"https://api.example/v/ ":   "https://api.example/v",
		"http://localhost:5000/api": "http://localhost:5000/api",
	}
	for in, want := range ok {
		t.Setenv("DNSAUDIT_BASE_URL", in)
		if got, err := BaseURL(def); err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"http://dnsaudit.io/api", "dnsaudit.io/api", "ftp://dnsaudit.io", "https://", "http://localhost.evil.example"} {
		t.Setenv("DNSAUDIT_BASE_URL", in)
		if got, err := BaseURL(def); err == nil {
			t.Errorf("%q: accepted as %q", in, got)
		}
	}
}
