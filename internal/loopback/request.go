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
	for _, site := range r.Header.Values("Sec-Fetch-Site") {
		switch site {
		case "same-origin", "none":
		default:
			return "Cross-site Sec-Fetch-Site request rejected."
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
