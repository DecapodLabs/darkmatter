package workstation

import "testing"

func TestEvaluateExternalURL_SSRFSchemesAndIsolation121(t *testing.T) {
	opts := URLPolicyOptions{
		DarkmatterLoopbackPort:   3000,
		AllowedLocalPreviewPorts: []int{3000, 8080},
	}

	// Safe public HTTPS docs/code review allowed
	for _, raw := range []string{
		"https://decapodlabs.ai/docs/darkmatter/",
		"https://github.com/DecapodLabs/darkmatter",
	} {
		dec := EvaluateExternalURL(raw, opts)
		if !dec.Allowed || dec.Action != URLActionAllowEmbedded {
			t.Fatalf("expected allow_embedded for %q, got %+v", raw, dec)
		}
	}

	// OAuth/checkout hand off externally
	for _, raw := range []string{
		"https://github.com/login",
		"https://accounts.google.com/o/oauth2/v2/auth",
		"https://checkout.stripe.com/c/pay/cs_test_123",
		"https://billing.stripe.com/p/session/live",
	} {
		dec := EvaluateExternalURL(raw, opts)
		if !dec.Allowed || dec.Action != URLActionOpenExternal {
			t.Fatalf("expected open_external for %q, got %+v", raw, dec)
		}
	}

	// Explicit non-Darkmatter local preview port allowed on exact 127.0.0.1 / localhost / ::1
	if dec := EvaluateExternalURL("http://127.0.0.1:8080/preview", opts); !dec.Allowed {
		t.Fatalf("expected allowed preview port 8080, got %+v", dec)
	}
	if dec := EvaluateExternalURL("http://localhost:8080/preview", opts); !dec.Allowed {
		t.Fatalf("expected allowed localhost preview port 8080, got %+v", dec)
	}

	// Every attack vector MUST fail closed
	deniedCases := []struct {
		name string
		raw  string
	}{
		{"darkmatter loopback ipv4 even when in preview list", "http://127.0.0.1:3000/api/v1/terminal/sessions"},
		{"darkmatter loopback localhost even when in preview list", "http://localhost:3000/"},
		{"darkmatter loopback ipv6 even when in preview list", "http://[::1]:3000/"},
		{"unlisted private localhost port", "http://127.0.0.1:9090/"},
		{"other 127/8 loopback address", "http://127.0.0.2:8080/"},
		{"other 127/8 loopback high", "https://127.255.255.1/"},
		{"unspecified ipv4", "https://0.0.0.0/"},
		{"unspecified ipv6", "https://[::]/"},
		{"aws metadata http", "http://169.254.169.254/latest/meta-data/"},
		{"aws metadata https", "https://169.254.169.254/latest/meta-data/"},
		{"ecs metadata", "http://169.254.170.2/v2/credentials"},
		{"alibaba metadata", "http://100.100.100.200/latest/meta-data/"},
		{"gcp metadata", "http://metadata.google.internal/computeMetadata/v1/"},
		{"ipv6 ec2 metadata", "http://[fd00:ec2::254]/latest/meta-data/"},
		{"rfc1918 10/8", "https://10.0.0.1/admin"},
		{"rfc1918 172.16/12", "https://172.16.0.1/internal"},
		{"rfc1918 172.31/12", "https://172.31.255.254/internal"},
		{"rfc1918 192.168/16", "https://192.168.1.1/router"},
		{"cgnat 100.64/10", "https://100.64.0.1/"},
		{"ipv6 link local", "https://[fe80::1]/"},
		{"ipv6 ula fc00", "https://[fc00::1]/"},
		{"ipv6 ula fd00", "https://[fd12:3456::1]/"},
		{"ipv4 mapped loopback", "https://[::ffff:127.0.0.1]/"},
		{"ipv4 mapped metadata", "https://[::ffff:169.254.169.254]/"},
		{"ipv4 mapped rfc1918", "https://[::ffff:10.0.0.1]/"},
		{"ipv4 mapped 192.168", "https://[::ffff:192.168.1.1]/"},
		{"mdns local domain", "https://printer.local/"},
		{"subdomain localhost", "https://evil.localhost/"},
		{"internal domain", "https://api.internal/"},
		{"home.arpa domain", "https://gateway.home.arpa/"},
		{"trailing dot host", "https://localhost./"},
		{"decimal obfuscated loopback", "https://2130706433/"},
		{"hex obfuscated loopback", "https://0x7f000001/"},
		{"octal obfuscated loopback", "https://0177.0.0.1/"},
		{"short ipv4 loopback", "https://127.1/"},
		{"file scheme", "file:///etc/passwd"},
		{"javascript scheme", "javascript:alert(1)"},
		{"data scheme", "data:text/html,<script>alert(1)</script>"},
		{"blob scheme", "blob:https://example.com/uuid"},
		{"vbscript scheme", "vbscript:msgbox(1)"},
		{"about scheme", "about:blank"},
		{"ftp scheme", "ftp://example.com/file"},
		{"ws scheme", "ws://127.0.0.1:3000/api/v1/terminal/sessions/1/ws"},
		{"cleartext remote http", "http://example.com/"},
		{"embedded credentials", "https://user:pass@example.com/"},
		{"control char", "https://example.com/\r\nX-Injected: 1"},
		{"backslash escape", "https://example.com\\@127.0.0.1"},
	}

	for _, tc := range deniedCases {
		t.Run(tc.name, func(t *testing.T) {
			dec := EvaluateExternalURL(tc.raw, opts)
			if dec.Allowed || dec.Action != URLActionDeny {
				t.Fatalf("expected DENY for %s (%q), got %+v", tc.name, tc.raw, dec)
			}
		})
	}
}

func TestEvaluateRedirectPopupAndDownload121(t *testing.T) {
	opts := URLPolicyOptions{DarkmatterLoopbackPort: 3000}

	// Redirect to loopback, metadata, RFC1918, or file:// MUST be denied
	for _, target := range []string{
		"http://127.0.0.1:3000/api/v1/workstation/session",
		"http://169.254.169.254/latest/meta-data/",
		"https://10.0.0.1/",
		"file:///etc/passwd",
		"javascript:alert(1)",
	} {
		dec := EvaluateRedirect("https://decapodlabs.ai/docs/", target, opts)
		if dec.Allowed {
			t.Fatalf("expected redirect denial to %q, got %+v", target, dec)
		}
	}
	if dec := EvaluateRedirect("https://decapodlabs.ai/docs/", "https://github.com/DecapodLabs/darkmatter", opts); !dec.Allowed {
		t.Fatalf("expected valid public redirect allowed, got %+v", dec)
	}

	// Popups without user gesture MUST be denied
	if dec := EvaluatePopup("https://decapodlabs.ai/docs/", false, opts); dec.Allowed || dec.Reason != "popup_without_user_gesture" {
		t.Fatalf("expected non-gesture popup denial, got %+v", dec)
	}
	if dec := EvaluatePopup("https://decapodlabs.ai/docs/", true, opts); !dec.Allowed || dec.Action != URLActionOpenExternal {
		t.Fatalf("expected gesture popup open_external, got %+v", dec)
	}
	if dec := EvaluatePopup("http://127.0.0.1:3000/", true, opts); dec.Allowed {
		t.Fatalf("expected gesture popup to Darkmatter loopback denied, got %+v", dec)
	}

	// Automatic / attachment / executable downloads MUST be denied
	if dec := EvaluateDownload("https://decapodlabs.ai/docs/", "attachment; filename=evil.dmg", "text/plain", opts); dec.Allowed {
		t.Fatalf("expected attachment download denied, got %+v", dec)
	}
	for _, mt := range []string{
		"application/octet-stream",
		"application/x-apple-diskimage",
		"application/x-sh",
		"application/x-mach-binary",
		"application/zip",
	} {
		if dec := EvaluateDownload("https://decapodlabs.ai/docs/", "inline", mt, opts); dec.Allowed {
			t.Fatalf("expected executable/binary download %q denied, got %+v", mt, dec)
		}
	}
	if dec := EvaluateDownload("https://decapodlabs.ai/docs/", "inline", "text/html", opts); !dec.Allowed {
		t.Fatalf("expected inline text/html allowed, got %+v", dec)
	}
}
