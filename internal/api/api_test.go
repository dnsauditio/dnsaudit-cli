package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEveryCallUsesBaseURL(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "k" {
			t.Errorf("missing key on %s", r.URL.Path)
		}
		paths = append(paths, r.URL.Path)
		_, _ = w.Write([]byte("{}"))
	}))
	defer srv.Close()

	c := NewClient("k", srv.URL+"/api")
	_, _ = c.Scan("example.com")
	_, _ = c.ExportJSON("example.com")
	_, _ = c.ExportPDF("example.com")
	_, _ = c.History(5)
	_ = c.ClearCache("example.com")

	want := []string{"/api/v1/scan", "/api/export/json/example.com", "/api/export/pdf/example.com", "/api/v1/scan-history", "/api/v1/cache/clear/example.com"}
	if len(paths) != len(want) {
		t.Fatalf("got %v", paths)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Errorf("call %d: got %s, want %s", i, paths[i], want[i])
		}
	}
}
