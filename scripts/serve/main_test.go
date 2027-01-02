package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	hugo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("docs at " + r.URL.Path))
	}))
	defer hugo.Close()
	site := t.TempDir()
	if err := os.WriteFile(filepath.Join(site, "index.html"), []byte("the website"), 0o600); err != nil {
		t.Fatal(err)
	}
	serve := handler(site, strings.TrimPrefix(hugo.URL, "http://"))
	for path, want := range map[string]string{
		"/": "the website", "/docs/": "docs at /docs/", "/docs/files/": "docs at /docs/files/", "/docs/main/files/": "/docs/files/",
	} {
		got := httptest.NewRecorder()
		serve.ServeHTTP(got, httptest.NewRequest(http.MethodGet, path, nil))
		if said := got.Body.String() + got.Header().Get("Location"); !strings.Contains(said, want) {
			t.Errorf("%s: %d %q, want %q", path, got.Code, said, want)
		}
	}
}
