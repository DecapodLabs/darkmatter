package loopback

import (
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func RequestRejection(r *http.Request) string {
	scheme, defaultPort := "http", "80"
	if r.TLS != nil {
		scheme, defaultPort = "https", "443"
	}
	host, port, ok := parseHost(r.Host, defaultPort)
	if !ok {
		return "Non-loopback Host header rejected."
	}
	for _, origin := range r.Header.Values("Origin") {
		u, err := url.Parse(origin)
		if err != nil || u.Scheme != scheme || u.User != nil || u.Path != "" || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
			return "Origin does not match the local listener."
		}
		originHost, originPort, ok := parseHost(u.Host, defaultPort)
		if !ok || host != originHost || port != originPort {
			return "Origin does not match the local listener."
		}
	}
	for _, ref := range r.Header.Values("Referer") {
		trimmed := strings.TrimSpace(ref)
		if trimmed == "" {
			continue
		}
		u, err := url.Parse(trimmed)
		if err != nil || u.Scheme != scheme || u.User != nil || u.Host == "" {
			return "Referer does not match the local listener."
		}
		refHost, refPort, ok := parseHost(u.Host, defaultPort)
		if !ok || host != refHost || port != refPort {
			return "Referer does not match the local listener."
		}
	}
	for _, site := range r.Header.Values("Sec-Fetch-Site") {
		switch site {
		case "same-origin", "none":
		default:
			return "Cross-site Sec-Fetch-Site request rejected."
		}
	}
	return ""
}

// StrictMutationRejection enforces RequestRejection plus blocks cross-origin
// no-cors fetch/form CSRF probes on state-changing HTTP verbs (#121).
func StrictMutationRejection(r *http.Request) string {
	if reason := RequestRejection(r); reason != "" {
		return reason
	}
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch:
		for _, mode := range r.Header.Values("Sec-Fetch-Mode") {
			if strings.EqualFold(strings.TrimSpace(mode), "no-cors") {
				return "Cross-origin no-cors state-changing request rejected."
			}
		}
	}
	return ""
}

func parseHost(authority, defaultPort string) (host, port string, ok bool) {
	host, port = authority, defaultPort
	if name, value, err := net.SplitHostPort(authority); err == nil {
		number, err := strconv.ParseUint(value, 10, 16)
		if err != nil || number == 0 {
			return "", "", false
		}
		host, port = name, strconv.FormatUint(number, 10)
	} else if strings.HasPrefix(authority, "[") && strings.HasSuffix(authority, "]") {
		host = authority[1 : len(authority)-1]
	}
	if strings.EqualFold(host, "localhost") {
		return "localhost", port, true
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return "", "", false
	}
	return strings.ToLower(host), port, true
}

// NavigationRejection admits only top-level browser document navigations
// (GET) to a loopback Host. Unlike RequestRejection it tolerates cross-site
// Sec-Fetch-Site because it guards single-use OAuth callbacks that are
// authenticated by unguessable, process-held state rather than by origin.
func NavigationRejection(r *http.Request) string {
	if r.Method != http.MethodGet {
		return "Only GET navigations are accepted."
	}
	defaultPort := "80"
	if r.TLS != nil {
		defaultPort = "443"
	}
	if _, _, ok := parseHost(r.Host, defaultPort); !ok {
		return "Non-loopback Host header rejected."
	}
	if len(r.Header.Values("Origin")) > 0 {
		return "Callback navigations must not carry an Origin header."
	}
	for _, mode := range r.Header.Values("Sec-Fetch-Mode") {
		if mode != "navigate" {
			return "Only top-level navigations are accepted."
		}
	}
	for _, dest := range r.Header.Values("Sec-Fetch-Dest") {
		if dest != "document" {
			return "Only document navigations are accepted."
		}
	}
	return ""
}
