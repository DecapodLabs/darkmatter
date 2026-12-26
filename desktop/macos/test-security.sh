#!/bin/bash
# Exercise IsolatedBrowserPolicy security isolation (#121 / #122) directly in Swift.
set -euo pipefail
cd "$(dirname "$0")"
{
  sed '/^let app = NSApplication.shared/,$d' DarkmatterApp.swift
  cat <<'SWIFT'
func evalURL(_ raw: String, dmPort: Int? = 3000, previewPorts: Set<Int> = []) -> IsolatedBrowserPolicy.Decision {
    IsolatedBrowserPolicy.evaluate(url: URL(string: raw)!, darkmatterPort: dmPort, allowedLocalPreviewPorts: previewPorts)
}

// Allowed remote HTTPS docs/code review
precondition(evalURL("https://decapodlabs.ai/docs/darkmatter/") == .allowEmbedded)
precondition(evalURL("https://github.com/DecapodLabs/darkmatter") == .allowEmbedded)

// OAuth & checkout hand off to external system browser
precondition(evalURL("https://github.com/login") == .openExternal)
precondition(evalURL("https://accounts.google.com/o/oauth2/v2/auth") == .openExternal)
precondition(evalURL("https://checkout.stripe.com/c/pay/cs_test_123") == .openExternal)

// Darkmatter loopback origin MUST always be denied even if listed in previewPorts
precondition(evalURL("http://127.0.0.1:3000/api/v1/terminal/sessions", dmPort: 3000, previewPorts: [3000]) == .deny("darkmatter_loopback_isolated"))
precondition(evalURL("http://localhost:3000/", dmPort: 3000, previewPorts: [3000]) == .deny("darkmatter_loopback_isolated"))
precondition(evalURL("http://[::1]:3000/", dmPort: 3000, previewPorts: [3000]) == .deny("darkmatter_loopback_isolated"))

// Private localhost denied by default; explicitly allowed non-Darkmatter preview port permitted
precondition(evalURL("http://127.0.0.1:8080/", dmPort: 3000) == .deny("private_localhost_blocked"))
precondition(evalURL("http://127.0.0.2:8080/", dmPort: 3000, previewPorts: [8080]) == .deny("private_localhost_blocked"))
precondition(evalURL("http://127.0.0.1:8080/", dmPort: 3000, previewPorts: [8080]) == .allowEmbedded)

// Full SSRF / private / link-local / CGNAT / IPv6 / .local / obfuscated IP blocking (#121)
precondition(evalURL("https://10.0.0.1/") == .deny("private_network_blocked"))
precondition(evalURL("https://172.16.0.1/") == .deny("private_network_blocked"))
precondition(evalURL("https://192.168.1.1/") == .deny("private_network_blocked"))
precondition(evalURL("https://100.64.0.1/") == .deny("private_network_blocked"))
precondition(evalURL("https://0.0.0.0/") == .deny("private_network_blocked"))
precondition(evalURL("https://[fe80::1]/") == .deny("metadata_endpoint_blocked"))
precondition(evalURL("https://[fc00::1]/") == .deny("private_network_blocked"))
precondition(evalURL("https://[::ffff:127.0.0.1]/") == .deny("private_localhost_blocked"))
precondition(evalURL("https://[::ffff:10.0.0.1]/") == .deny("private_network_blocked"))
precondition(evalURL("https://printer.local/") == .deny("local_or_internal_domain_blocked"))
precondition(evalURL("https://evil.localhost/") == .deny("local_or_internal_domain_blocked"))
precondition(evalURL("https://service.internal/") == .deny("local_or_internal_domain_blocked"))
precondition(evalURL("https://2130706433/") == .deny("obfuscated_ip_blocked"))
precondition(evalURL("https://0x7f000001/") == .deny("obfuscated_ip_blocked"))
precondition(evalURL("https://0177.0.0.1/") == .deny("obfuscated_ip_blocked"))

// Dangerous schemes, credentials, cleartext remote HTTP, and metadata endpoints denied
precondition(evalURL("file:///etc/passwd") == .deny("blocked_scheme"))
precondition(evalURL("javascript:alert(1)") == .deny("blocked_scheme"))
precondition(evalURL("data:text/html,<h1>x</h1>") == .deny("blocked_scheme"))
precondition(evalURL("blob:https://example.com/1234") == .deny("blocked_scheme"))
precondition(evalURL("http://169.254.169.254/latest/meta-data/") == .deny("metadata_endpoint_blocked"))
precondition(evalURL("https://169.254.169.254/latest/meta-data/") == .deny("metadata_endpoint_blocked"))
precondition(evalURL("http://example.com/") == .deny("cleartext_remote_http_denied"))
precondition(evalURL("https://user:pass@example.com/") == .deny("embedded_credentials_denied"))

// Popup user-gesture & download/redirect response enforcement (#121)
precondition(IsolatedBrowserPolicy.evaluatePopup(url: URL(string: "https://decapodlabs.ai/docs/")!, userInitiated: false, darkmatterPort: 3000) == .deny("popup_without_user_gesture"))
precondition(IsolatedBrowserPolicy.evaluatePopup(url: URL(string: "https://decapodlabs.ai/docs/")!, userInitiated: true, darkmatterPort: 3000) == .openExternal)
precondition(IsolatedBrowserPolicy.evaluatePopup(url: URL(string: "http://127.0.0.1:3000/")!, userInitiated: true, darkmatterPort: 3000) == .deny("darkmatter_loopback_isolated"))
precondition(IsolatedBrowserPolicy.evaluateResponse(url: URL(string: "https://decapodlabs.ai/docs/")!, canShowMIMEType: true, contentDisposition: "attachment; filename=payload.dmg", darkmatterPort: 3000) == .deny("untrusted_download_denied"))
precondition(IsolatedBrowserPolicy.evaluateResponse(url: URL(string: "https://decapodlabs.ai/docs/")!, canShowMIMEType: false, contentDisposition: nil, darkmatterPort: 3000) == .deny("untrusted_download_denied"))
precondition(IsolatedBrowserPolicy.evaluateResponse(url: URL(string: "http://169.254.169.254/latest/meta-data/")!, canShowMIMEType: true, contentDisposition: nil, darkmatterPort: 3000) == .deny("redirect_target_denied:metadata_endpoint_blocked"))
precondition(IsolatedBrowserPolicy.evaluateResponse(url: URL(string: "https://decapodlabs.ai/docs/")!, canShowMIMEType: true, contentDisposition: "inline", darkmatterPort: 3000) == .allowEmbedded)

print("IsolatedBrowserPolicy native Swift security isolation passed")
SWIFT
} | swift -
