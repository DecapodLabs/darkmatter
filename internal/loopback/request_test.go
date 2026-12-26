package loopback

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestRejection_HostOriginRefererAndFetchMetadata(t *testing.T) {
	allowed := []struct {
		name      string
		host      string
		origin    string
		referer   string
		fetchSite string
	}{
		{name: "plain ipv4 loopback", host: "127.0.0.1:3000"},
		{name: "same-origin ipv4", host: "127.0.0.1:3000", origin: "http://127.0.0.1:3000", referer: "http://127.0.0.1:3000/morphogenesis/", fetchSite: "same-origin"},
		{name: "same-origin localhost", host: "localhost:3000", origin: "http://localhost:3000", referer: "http://localhost:3000/?repo=alpha", fetchSite: "none"},
		{name: "same-origin ipv6 loopback", host: "[::1]:3000", origin: "http://[::1]:3000", referer: "http://[::1]:3000/classic", fetchSite: "same-origin"},
	}
	for _, tc := range allowed {
		t.Run("allow/"+tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://"+tc.host+"/api/v1/health", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.referer != "" {
				req.Header.Set("Referer", tc.referer)
			}
			if tc.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			}
			if reason := RequestRejection(req); reason != "" {
				t.Fatalf("expected allow for %s, got rejection %q", tc.name, reason)
			}
		})
	}

	denied := []struct {
		name      string
		host      string
		origin    string
		referer   string
		fetchSite string
	}{
		{name: "dns rebinding attacker domain", host: "attacker.example:3000"},
		{name: "dns rebinding loopback lookalike", host: "127.0.0.1.evil.example:3000"},
		{name: "dns rebinding localhost trailing dot", host: "localhost.:3000"},
		{name: "wildcard host", host: "0.0.0.0:3000"},
		{name: "ipv6 wildcard host", host: "[::]:3000"},
		{name: "private lan host", host: "192.168.1.25:3000"},
		{name: "cross-origin evil origin", host: "127.0.0.1:3000", origin: "https://evil.example"},
		{name: "null origin", host: "127.0.0.1:3000", origin: "null"},
		{name: "port mismatch origin", host: "127.0.0.1:3000", origin: "http://127.0.0.1:9999"},
		{name: "localhost vs ipv4 origin mismatch", host: "127.0.0.1:3000", origin: "http://localhost:3000"},
		{name: "userinfo spoofed origin", host: "localhost:3000", origin: "http://localhost:3000@evil.example"},
		{name: "cross-origin referer without origin", host: "127.0.0.1:3000", referer: "https://evil.example/csrf.html"},
		{name: "mismatched local port referer", host: "127.0.0.1:3000", referer: "http://127.0.0.1:9999/"},
		{name: "file scheme referer", host: "127.0.0.1:3000", referer: "file:///tmp/attack.html"},
		{name: "cross-site fetch metadata", host: "127.0.0.1:3000", fetchSite: "cross-site"},
		{name: "same-site fetch metadata", host: "127.0.0.1:3000", fetchSite: "same-site"},
	}
	for _, tc := range denied {
		t.Run("deny/"+tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3000/api/v1/workstation/session", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.referer != "" {
				req.Header.Set("Referer", tc.referer)
			}
			if tc.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			}
			if reason := RequestRejection(req); reason == "" {
				t.Fatalf("expected rejection for %s, got allow", tc.name)
			}
		})
	}
}

func TestStrictMutationRejection_NoCorsCSRFDenied(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		req := httptest.NewRequest(method, "http://127.0.0.1:3000/api/v1/workstation/session", nil)
		req.Host = "127.0.0.1:3000"
		req.Header.Set("Sec-Fetch-Mode", "no-cors")
		if reason := StrictMutationRejection(req); reason == "" {
			t.Fatalf("expected StrictMutationRejection to block %s Sec-Fetch-Mode: no-cors", method)
		}
	}

	// GET with no-cors (normal browser subresource) remains allowed
	getReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3000/darkmatter-ui.css", nil)
	getReq.Host = "127.0.0.1:3000"
	getReq.Header.Set("Sec-Fetch-Mode", "no-cors")
	if reason := StrictMutationRejection(getReq); reason != "" {
		t.Fatalf("expected GET no-cors allowed, got %q", reason)
	}
}
