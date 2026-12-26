package workstation

import (
	"net"
	"net/url"
	"strconv"
	"strings"
)

const URLPolicySchemaVersion = "darkmatter.url_isolation_policy.v1"

const (
	URLActionAllowEmbedded = "allow_embedded"
	URLActionOpenExternal  = "open_external"
	URLActionDeny          = "deny"
)

type URLPolicyOptions struct {
	DarkmatterLoopbackPort   int
	AllowedLocalPreviewPorts []int
}

type URLPolicyDecision struct {
	SchemaVersion string `json:"schema_version"`
	Allowed       bool   `json:"allowed"`
	Action        string `json:"action"` // allow_embedded | open_external | deny
	Reason        string `json:"reason"`
	NormalizedURL string `json:"normalized_url,omitempty"`
}

var (
	blockedExternalSchemes = map[string]struct{}{
		"javascript": {},
		"file":       {},
		"data":       {},
		"blob":       {},
		"vbscript":   {},
		"about":      {},
		"ftp":        {},
		"ssh":        {},
		"tel":        {},
		"mailto":     {},
		"ws":         {},
		"wss":        {},
		"chrome":     {},
		"webkit":     {},
	}

	cloudMetadataHosts = map[string]struct{}{
		"169.254.169.254":          {},
		"169.254.170.2":            {},
		"100.100.100.200":          {},
		"metadata.google.internal": {},
		"metadata":                 {},
		"fd00:ec2::254":            {},
	}

	externalHandoffHosts = map[string]struct{}{
		"accounts.google.com":       {},
		"login.microsoftonline.com": {},
		"checkout.stripe.com":       {},
		"billing.stripe.com":        {},
	}

	_, cgnatNet, _ = net.ParseCIDR("100.64.0.0/10")
)

// EvaluateExternalURL enforces the canonical server-side fail-closed browser
// navigation, scheme, redirect, and SSRF/private-network isolation policy (#121).
func EvaluateExternalURL(raw string, opts URLPolicyOptions) URLPolicyDecision {
	deny := func(reason string) URLPolicyDecision {
		return URLPolicyDecision{
			SchemaVersion: URLPolicySchemaVersion,
			Allowed:       false,
			Action:        URLActionDeny,
			Reason:        reason,
		}
	}

	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return deny("empty_url")
	}
	if len(trimmed) > 2048 {
		return deny("url_too_long")
	}
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		if c <= 0x20 || c == 0x7f || c == '\\' {
			return deny("control_or_whitespace_char")
		}
	}

	u, err := url.Parse(trimmed)
	if err != nil {
		return deny("malformed_url")
	}
	scheme := strings.ToLower(strings.TrimSpace(u.Scheme))
	if scheme == "" {
		return deny("missing_scheme")
	}
	if _, blocked := blockedExternalSchemes[scheme]; blocked {
		return deny("blocked_scheme")
	}
	if scheme != "https" && scheme != "http" {
		return deny("unsupported_scheme")
	}
	if u.User != nil {
		return deny("embedded_credentials_denied")
	}

	rawHost := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if rawHost == "" {
		return deny("missing_host")
	}

	if _, isMeta := cloudMetadataHosts[rawHost]; isMeta {
		return deny("metadata_endpoint_blocked")
	}

	port := 443
	if scheme == "http" {
		port = 80
	}
	if ps := strings.TrimSpace(u.Port()); ps != "" {
		p, pErr := strconv.Atoi(ps)
		if pErr != nil || p <= 0 || p > 65535 {
			return deny("invalid_port")
		}
		port = p
	}

	if isObfuscatedIPv4Host(rawHost) {
		return deny("obfuscated_ip_blocked")
	}

	isExplicitLoopback := rawHost == "localhost" || rawHost == "127.0.0.1" || rawHost == "::1"
	if ip := parseNormalizedIP(rawHost); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			ip = ip4
		}
		if ip.IsLoopback() {
			if opts.DarkmatterLoopbackPort > 0 && port == opts.DarkmatterLoopbackPort {
				return deny("darkmatter_loopback_isolated")
			}
			if isExplicitLoopback && containsPort(opts.AllowedLocalPreviewPorts, port) {
				return URLPolicyDecision{
					SchemaVersion: URLPolicySchemaVersion,
					Allowed:       true,
					Action:        URLActionAllowEmbedded,
					Reason:        "allowed_local_preview",
					NormalizedURL: u.String(),
				}
			}
			return deny("private_localhost_blocked")
		}
		if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
			return deny("link_local_or_metadata_blocked")
		}
		if ip.IsPrivate() || ip.IsUnspecified() || ip.IsMulticast() || (cgnatNet != nil && cgnatNet.Contains(ip)) {
			return deny("private_network_blocked")
		}
	} else {
		if rawHost == "localhost" {
			if opts.DarkmatterLoopbackPort > 0 && port == opts.DarkmatterLoopbackPort {
				return deny("darkmatter_loopback_isolated")
			}
			if containsPort(opts.AllowedLocalPreviewPorts, port) {
				return URLPolicyDecision{
					SchemaVersion: URLPolicySchemaVersion,
					Allowed:       true,
					Action:        URLActionAllowEmbedded,
					Reason:        "allowed_local_preview",
					NormalizedURL: u.String(),
				}
			}
			return deny("private_localhost_blocked")
		}
		if strings.HasSuffix(rawHost, ".localhost") ||
			strings.HasSuffix(rawHost, ".local") ||
			strings.HasSuffix(rawHost, ".internal") ||
			strings.HasSuffix(rawHost, ".home.arpa") ||
			strings.HasSuffix(rawHost, ".") {
			return deny("local_or_internal_domain_blocked")
		}
	}

	if scheme == "http" {
		return deny("cleartext_remote_http_denied")
	}

	if _, handoff := externalHandoffHosts[rawHost]; handoff || (rawHost == "github.com" && strings.HasPrefix(u.Path, "/login")) {
		return URLPolicyDecision{
			SchemaVersion: URLPolicySchemaVersion,
			Allowed:       true,
			Action:        URLActionOpenExternal,
			Reason:        "auth_or_checkout_external_handoff",
			NormalizedURL: u.String(),
		}
	}

	return URLPolicyDecision{
		SchemaVersion: URLPolicySchemaVersion,
		Allowed:       true,
		Action:        URLActionAllowEmbedded,
		Reason:        "ok",
		NormalizedURL: u.String(),
	}
}

// EvaluateRedirect validates both the originating URL and the redirect target so
// external pages cannot redirect into Darkmatter loopback, private LANs, metadata,
// or dangerous schemes (#121).
func EvaluateRedirect(fromURL, toURL string, opts URLPolicyOptions) URLPolicyDecision {
	if strings.TrimSpace(fromURL) != "" {
		fromDec := EvaluateExternalURL(fromURL, opts)
		if !fromDec.Allowed {
			return URLPolicyDecision{
				SchemaVersion: URLPolicySchemaVersion,
				Allowed:       false,
				Action:        URLActionDeny,
				Reason:        "redirect_origin_denied:" + fromDec.Reason,
			}
		}
	}
	toDec := EvaluateExternalURL(toURL, opts)
	if !toDec.Allowed {
		return URLPolicyDecision{
			SchemaVersion: URLPolicySchemaVersion,
			Allowed:       false,
			Action:        URLActionDeny,
			Reason:        "redirect_target_denied:" + toDec.Reason,
		}
	}
	return toDec
}

// EvaluatePopup denies script-initiated popups without an explicit user gesture
// and applies EvaluateExternalURL to the target URL (#121).
func EvaluatePopup(targetURL string, userGesture bool, opts URLPolicyOptions) URLPolicyDecision {
	if !userGesture {
		return URLPolicyDecision{
			SchemaVersion: URLPolicySchemaVersion,
			Allowed:       false,
			Action:        URLActionDeny,
			Reason:        "popup_without_user_gesture",
		}
	}
	dec := EvaluateExternalURL(targetURL, opts)
	if !dec.Allowed {
		return dec
	}
	dec.Action = URLActionOpenExternal
	return dec
}

// EvaluateDownload blocks automatic or untrusted downloads from isolated browser
// surfaces fail-closed (#121).
func EvaluateDownload(sourceURL, contentDisposition, mimeType string, opts URLPolicyOptions) URLPolicyDecision {
	dec := EvaluateExternalURL(sourceURL, opts)
	if !dec.Allowed {
		return dec
	}
	disp := strings.ToLower(strings.TrimSpace(contentDisposition))
	if strings.Contains(disp, "attachment") {
		return URLPolicyDecision{
			SchemaVersion: URLPolicySchemaVersion,
			Allowed:       false,
			Action:        URLActionDeny,
			Reason:        "untrusted_download_denied",
		}
	}
	mt := strings.ToLower(strings.TrimSpace(mimeType))
	if strings.HasPrefix(mt, "application/octet-stream") ||
		strings.HasPrefix(mt, "application/x-apple-diskimage") ||
		strings.HasPrefix(mt, "application/x-sh") ||
		strings.HasPrefix(mt, "application/x-mach-binary") ||
		strings.HasPrefix(mt, "application/x-msdownload") ||
		strings.HasPrefix(mt, "application/zip") {
		return URLPolicyDecision{
			SchemaVersion: URLPolicySchemaVersion,
			Allowed:       false,
			Action:        URLActionDeny,
			Reason:        "untrusted_download_mime_denied",
		}
	}
	return dec
}

func containsPort(ports []int, target int) bool {
	for _, p := range ports {
		if p == target {
			return true
		}
	}
	return false
}

func parseNormalizedIP(host string) net.IP {
	clean := strings.TrimPrefix(strings.TrimSuffix(host, "]"), "[")
	if idx := strings.IndexByte(clean, '%'); idx >= 0 {
		clean = clean[:idx]
	}
	return net.ParseIP(clean)
}

func isObfuscatedIPv4Host(host string) bool {
	if _, err := strconv.ParseUint(host, 0, 64); err == nil {
		return true
	}
	parts := strings.Split(host, ".")
	if len(parts) >= 2 && len(parts) <= 4 {
		allNumeric := true
		hasObfuscated := false
		for _, p := range parts {
			if p == "" {
				return true
			}
			if strings.HasPrefix(p, "0x") || strings.HasPrefix(p, "0X") {
				hasObfuscated = true
				if _, err := strconv.ParseUint(p[2:], 16, 64); err != nil {
					allNumeric = false
					break
				}
				continue
			}
			if len(p) > 1 && p[0] == '0' {
				hasObfuscated = true
			}
			for i := 0; i < len(p); i++ {
				if p[i] < '0' || p[i] > '9' {
					allNumeric = false
					break
				}
			}
			if !allNumeric {
				break
			}
		}
		if allNumeric && (hasObfuscated || len(parts) != 4) {
			return true
		}
	}
	return false
}
