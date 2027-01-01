package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRedirectPaths(t *testing.T) {
	path, exclude := *targetPath, *excludeQuery
	defer func() { *targetPath, *excludeQuery = path, exclude }()
	for _, tc := range []struct {
		path, request string
		exclude       bool
		want          string
	}{
		{"", "/a%3Fb%2Fc%23d?q=1", false, "/a%3Fb%2Fc%23d?q=1"},
		{"docs", "/old", false, "/docs"},
		{"/landing?a=1", "/old?b=2&b=3", false, "/landing?a=1&b=2&b=3"},
		{"/landing?a=1", "/old?b=2", true, "/landing?a=1"},
		{"docs#part", "/old?q=1", false, "/docs?q=1#part"},
		{"docs?", "/old?q=1", false, "/docs?q=1"},
		{"docs?next=/foo?#part", "/old?id=42", false, "/docs?next=/foo?&id=42#part"},
		{"docs?a=1&", "/old?q=1", false, "/docs?a=1&q=1"},
	} {
		*targetPath, *excludeQuery = tc.path, tc.exclude
		rec := httptest.NewRecorder()
		redirect(rec, httptest.NewRequest(http.MethodGet, "http://example.org"+tc.request, nil))
		if got := rec.Header().Get("Location"); got != "https://example.org"+tc.want || rec.Code != http.StatusPermanentRedirect {
			t.Errorf("path %q request %q: got %d %q, want 308 https://example.org%s", tc.path, tc.request, rec.Code, got, tc.want)
		}
	}
}
