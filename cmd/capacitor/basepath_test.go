package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithBasePath(t *testing.T) {
	// Echo the path the inner handler sees.
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.URL.Path))
	})

	t.Run("empty base path leaves handler unchanged", func(t *testing.T) {
		for _, bp := range []string{"", "/"} {
			rec := httptest.NewRecorder()
			withBasePath(bp, inner).ServeHTTP(rec, httptest.NewRequest("GET", "/api/fluxState", nil))
			if rec.Code != 200 || rec.Body.String() != "/api/fluxState" {
				t.Fatalf("basePath %q: got %d %q", bp, rec.Code, rec.Body.String())
			}
		}
	})

	h := withBasePath("/api/flux-observability/", inner) // trailing slash tolerated

	cases := []struct {
		path     string
		wantCode int
		wantBody string
		wantLoc  string
	}{
		{"/api/flux-observability/", 200, "/", ""},
		{"/api/flux-observability/api/fluxState", 200, "/api/fluxState", ""},
		{"/api/flux-observability/ws/", 200, "/ws/", ""},
		{"/api/flux-observability", 301, "", "/api/flux-observability/"},
		{"/api/flux-observability?x=1", 301, "", "/api/flux-observability/?x=1"},
		{"/api/fluxState", 404, "", ""},
		{"/api/flux-observabilityX/api/fluxState", 404, "", ""},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", tc.path, nil))
		if rec.Code != tc.wantCode {
			t.Fatalf("%s: code %d, want %d", tc.path, rec.Code, tc.wantCode)
		}
		if tc.wantBody != "" && rec.Body.String() != tc.wantBody {
			t.Fatalf("%s: inner saw %q, want %q", tc.path, rec.Body.String(), tc.wantBody)
		}
		if tc.wantLoc != "" && rec.Header().Get("Location") != tc.wantLoc {
			t.Fatalf("%s: Location %q, want %q", tc.path, rec.Header().Get("Location"), tc.wantLoc)
		}
	}
}
