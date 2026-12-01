package streaming

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

// The /ws/ stream must only accept same-origin browsers, so another website
// can't open it from a logged-in user's browser.
func TestServeWsOriginCheck(t *testing.T) {
	hub := NewClientHub()
	go hub.Run()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ServeWs(hub, w, r)
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	host := strings.TrimPrefix(srv.URL, "http://")

	cases := []struct {
		name   string
		origin string
		want   bool
	}{
		{"no origin header (non-browser client)", "", true},
		{"same origin", "http://" + host, true},
		{"other site", "https://evil.example.com", false},
		{"look-alike host", "http://" + host + ".evil.example.com", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			header := http.Header{}
			if tc.origin != "" {
				header.Set("Origin", tc.origin)
			}
			conn, resp, err := websocket.DefaultDialer.Dial(wsURL, header)
			if conn != nil {
				conn.Close()
			}
			got := err == nil
			if got != tc.want {
				status := 0
				if resp != nil {
					status = resp.StatusCode
				}
				t.Fatalf("origin %q: upgrade allowed=%v, want %v (status %d, err %v)", tc.origin, got, tc.want, status, err)
			}
			if !tc.want && (resp == nil || resp.StatusCode != http.StatusForbidden) {
				t.Fatalf("origin %q: want 403, got %v", tc.origin, resp)
			}
		})
	}
}
