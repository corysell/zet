package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLatestVersion(t *testing.T) {
	for name, tc := range map[string]struct {
		status     int
		body, want string
	}{
		"release":   {200, `{"Version":"v0.6.0","Time":"2026-12-22T07:43:48Z"}`, "v0.6.0"},
		"not found": {404, `not found`, ""},
		"not JSON":  {200, `<html>`, ""},
		"empty":     {200, `{}`, ""},
		"escapes":   {200, `{"Version":"v1.0.0\u001b[2J"}`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			got, err := latestVersion(context.Background(), srv.URL)
			if got != tc.want || (err == nil) != (tc.want != "") {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}
