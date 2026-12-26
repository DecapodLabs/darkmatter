package server

import (
	"io"
	"regexp"
	"strings"
	"sync"
)

var (
	redactorPEMBlockRe = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)
	redactorHeaderRe   = regexp.MustCompile(`(?i)\b(authorization|cookie|set-cookie|x-darkmatter-workstation-token|x-amnion-token|x-api-key)\s*:\s*[^\r\n]+`)
	redactorQueryRe    = regexp.MustCompile(`(?i)([?&])(token|access_token|refresh_token|ticket|api_key|apikey|secret|session_token|workstation_token|password)=([^&\s#"']+)`)
	redactorANSIRe     = regexp.MustCompile(`(?:\x1b(?:\][^\x07\x1b\r\n]*(?:\x07|\x1b\\)?|\[[0-?]*[ -/]*[@-~]?|[P_^X][^\x1b\r\n]*(?:\x1b\\)?|[@-Z\\-_])|(?:\xc2)?\x9d[^\x07\x9c\r\n]*(?:\x9c|\x07)?|(?:\xc2)?\x9b[0-?]*[ -/]*[@-~]?|(?:\xc2)?[\x90\x98\x9e\x9f][^\x9c\r\n]*(?:\x9c)?)`)
)

// RedactSecretText centrally scrubs bearer tokens, session cookies, API keys,
// Stripe/GitHub/Supabase/NVIDIA/AWS/JWT tokens, private keys, query ?token=
// parameters, and raw ANSI escape sequences from HTTP error responses, logs,
// and audit strings (#121).
func RedactSecretText(raw string) string {
	if raw == "" {
		return ""
	}
	s := raw
	if strings.IndexByte(s, 0x1b) >= 0 || strings.IndexByte(s, 0xc2) >= 0 || strings.ContainsAny(s, "\x90\x98\x9b\x9d\x9e\x9f") {
		s = redactorANSIRe.ReplaceAllString(s, "")
	}
	if strings.Contains(s, "-----BEGIN ") {
		s = redactorPEMBlockRe.ReplaceAllString(s, "[REDACTED_PRIVATE_KEY]")
	}
	if strings.IndexByte(s, ':') >= 0 {
		s = redactorHeaderRe.ReplaceAllString(s, "$1: [REDACTED]")
	}
	if strings.IndexByte(s, '=') >= 0 {
		s = redactorQueryRe.ReplaceAllString(s, "$1$2=[REDACTED]")
		s = queryTokenSecretRe.ReplaceAllString(s, "[REDACTED]")
	}
	if bytesContainsFoldASCII([]byte(s), "bearer") {
		s = bearerSecretRe.ReplaceAllString(s, "Bearer [REDACTED]")
	}
	for _, rule := range zeroSecretRules {
		if rule.mayMatchString(s) {
			s = rule.re.ReplaceAllString(s, "[REDACTED]")
		}
	}
	return s
}

type redactingWriter struct {
	mu  sync.Mutex
	dst io.Writer
}

// NewRedactingWriter wraps an io.Writer (such as http.Server.ErrorLog) so
// secrets, tokens, cookies, and query credentials are always redacted before
// reaching stderr or log sinks (#121).
func NewRedactingWriter(dst io.Writer) io.Writer {
	if dst == nil {
		return io.Discard
	}
	return &redactingWriter{dst: dst}
}

func (w *redactingWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	clean := RedactSecretText(string(p))
	// Preserve trailing newline if original had one.
	if strings.HasSuffix(string(p), "\n") && !strings.HasSuffix(clean, "\n") {
		clean += "\n"
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, err := io.WriteString(w.dst, clean); err != nil {
		return 0, err
	}
	return len(p), nil
}
