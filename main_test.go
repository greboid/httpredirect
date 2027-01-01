package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRedirectLocation(t *testing.T) {
	tests := []struct {
		name         string
		targetHost   string
		targetPath   string
		excludeQuery bool
		request      string
		want         string
	}{
		{name: "requested host and path", request: "/a/b?id=42", want: "https://old.example.com/a/b?id=42"},
		{name: "target host", targetHost: "new.example.com", request: "/a", want: "https://new.example.com/a"},
		{name: "exclude query", excludeQuery: true, request: "/a?id=42", want: "https://old.example.com/a"},
		{name: "encoded delimiters", request: "/a%3Fb%2Fc%23d", want: "https://old.example.com/a%3Fb%2Fc%23d"},
		{name: "encoded percent", request: "/100%25/a%2541", want: "https://old.example.com/100%25/a%2541"},
		{name: "encoded space", request: "/a%20b", want: "https://old.example.com/a%20b"},
		{name: "encoded newline", request: "/a%0d%0ab", want: "https://old.example.com/a%0d%0ab"},
		{name: "target path", targetPath: "/docs", request: "/old", want: "https://old.example.com/docs"},
		{name: "target path without slash", targetPath: "docs", request: "/old", want: "https://old.example.com/docs"},
		{name: "target path is only a query", targetPath: "?a=b", request: "/old", want: "https://old.example.com/?a=b"},
		{name: "target path query", targetPath: "/new?a=b", request: "/old", want: "https://old.example.com/new?a=b"},
		{name: "merged queries", targetPath: "/new?a=b", request: "/old?id=42", want: "https://old.example.com/new?a=b&id=42"},
		{name: "exclude query keeps target path query", targetPath: "/new?a=b", excludeQuery: true, request: "/old?id=42", want: "https://old.example.com/new?a=b"},
		{name: "query before fragment", targetPath: "/new?a=b#frag", request: "/old?id=42", want: "https://old.example.com/new?a=b&id=42#frag"},
		{name: "target path with empty query", targetPath: "docs?", request: "/old?q=1", want: "https://old.example.com/docs?q=1"},
		{name: "target path query with trailing ampersand", targetPath: "docs?a=1&", request: "/old?q=1", want: "https://old.example.com/docs?a=1&q=1"},
		{name: "question mark in target path query", targetPath: "docs?next=/foo?#part", request: "/old?id=42", want: "https://old.example.com/docs?next=/foo?&id=42#part"},
		{name: "repeated query keys", targetPath: "/new?a=1", request: "/old?b=2&b=3", want: "https://old.example.com/new?a=1&b=2&b=3"},
	}

	oldHost, oldPath, oldExclude := *targetHost, *targetPath, *excludeQuery
	t.Cleanup(func() {
		*targetHost, *targetPath, *excludeQuery = oldHost, oldPath, oldExclude
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			*targetHost, *targetPath, *excludeQuery = tt.targetHost, tt.targetPath, tt.excludeQuery

			rec := httptest.NewRecorder()
			redirect(rec, httptest.NewRequest(http.MethodGet, "http://old.example.com"+tt.request, nil))

			if rec.Code != http.StatusPermanentRedirect {
				t.Errorf("Status = %d, want %d", rec.Code, http.StatusPermanentRedirect)
			}
			if got := rec.Header().Get("Location"); got != tt.want {
				t.Errorf("Location = %q, want %q", got, tt.want)
			}
		})
	}
}
