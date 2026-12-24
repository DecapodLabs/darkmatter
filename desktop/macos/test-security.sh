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

// Private localhost denied by default; explicitly allowed non-Darkmatter preview port permitted
precondition(evalURL("http://127.0.0.1:8080/", dmPort: 3000) == .deny("private_localhost_blocked"))
precondition(evalURL("http://127.0.0.1:8080/", dmPort: 3000, previewPorts: [8080]) == .allowEmbedded)

// Dangerous schemes, credentials, cleartext remote HTTP, and metadata endpoints denied
precondition(evalURL("file:///etc/passwd") == .deny("blocked_scheme"))
precondition(evalURL("javascript:alert(1)") == .deny("blocked_scheme"))
precondition(evalURL("data:text/html,<h1>x</h1>") == .deny("blocked_scheme"))
precondition(evalURL("http://169.254.169.254/latest/meta-data/") == .deny("metadata_endpoint_blocked"))
precondition(evalURL("http://example.com/") == .deny("cleartext_remote_http_denied"))
precondition(evalURL("https://user:pass@example.com/") == .deny("embedded_credentials_denied"))

print("IsolatedBrowserPolicy native Swift security isolation passed")
SWIFT
} | swift -
