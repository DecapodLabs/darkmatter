package terminal

import (
	"bytes"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
)

const (
	maxBufferedEscapeBytes  = 4096
	maxBufferedCSIBytes     = 256
	maxTerminalHyperlinkLen = 2048
	maxTerminalTitleLen     = 256
	defaultDiagnosticMaxLen = 160
)

// SanitizerStats counts mediated or stripped privileged terminal escape sequences (#121/#123).
type SanitizerStats struct {
	BlockedOSC52           uint64 `json:"blocked_osc52"`
	BlockedUnsafeOSC       uint64 `json:"blocked_unsafe_osc"`
	BlockedXTWINOPS        uint64 `json:"blocked_xtwinops"`
	BlockedControlStrings  uint64 `json:"blocked_control_strings"`
	SanitizedInputControls uint64 `json:"sanitized_input_controls"`
	TruncatedEscapes       uint64 `json:"truncated_escapes"`
}

const (
	escStateNormal = iota
	escStateAfterESC
	escStateAfterUTF8C2
	escStateCSI
	escStateOSC
	escStateOSCSawESC
	escStateControlString
	escStateControlStringSawESC
	escStateDiscardOSC
	escStateDiscardOSCSawESC
)

// EscapeSanitizer mediates dangerous terminal escape sequences server-side before PTY
// bytes reach the UI renderer (#121/#123):
//   - Blocks OSC 52 (clipboard read/write exfiltration) across 7-bit and 8-bit/UTF-8 C1 forms
//   - Allows only strict http:/https: OSC 8 hyperlinks targeting non-loopback/non-local public hosts
//     with zero credentials or control characters; blocks file:, javascript:, data:, vbscript:, etc.
//   - Blocks OSC 6/7/9/50/777/1337 host side-effect and file-access sequences plus title queries
//   - Blocks CSI XTWINOPS (\x1b[...t) window-manipulation, resize-spoofing, and title-reporting queries
//   - Blocks DCS (\x1bP), APC (\x1b_), PM (\x1b^), and SOS (\x1bX) privileged control strings
//     (including tmux DCS passthrough smuggling)
//   - Bounds malformed or unterminated escape floods cleanly while preserving valid UTF-8 graphemes
type EscapeSanitizer struct {
	state                 int
	utf8Remaining         int
	oscBuf                bytes.Buffer
	csiBuf                bytes.Buffer
	ctrlLen               int
	discardLen            int
	blockedOSC52          atomic.Uint64
	blockedUnsafeOSC      atomic.Uint64
	blockedXTWINOPS       atomic.Uint64
	blockedControlStrings atomic.Uint64
	sanitizedInputCtrls   atomic.Uint64
	truncatedEscapes      atomic.Uint64
}

func NewEscapeSanitizer() *EscapeSanitizer {
	return &EscapeSanitizer{}
}

func (s *EscapeSanitizer) Stats() SanitizerStats {
	return SanitizerStats{
		BlockedOSC52:           s.blockedOSC52.Load(),
		BlockedUnsafeOSC:       s.blockedUnsafeOSC.Load(),
		BlockedXTWINOPS:        s.blockedXTWINOPS.Load(),
		BlockedControlStrings:  s.blockedControlStrings.Load(),
		SanitizedInputControls: s.sanitizedInputCtrls.Load(),
		TruncatedEscapes:       s.truncatedEscapes.Load(),
	}
}

func (s *EscapeSanitizer) Sanitize(in []byte) []byte {
	if len(in) == 0 {
		return nil
	}
	out := make([]byte, 0, len(in))
	for i := 0; i < len(in); i++ {
		b := in[i]
		out = s.stepByte(out, b)
	}
	return out
}

func (s *EscapeSanitizer) stepByte(out []byte, b byte) []byte {
	switch s.state {
	case escStateNormal:
		if s.utf8Remaining > 0 {
			if (b & 0xC0) == 0x80 {
				out = append(out, b)
				s.utf8Remaining--
				return out
			}
			// Malformed truncated UTF-8 lead; reset and process current byte.
			s.utf8Remaining = 0
		}
		switch {
		case b == 0x1b:
			s.state = escStateAfterESC
		case b == 0xC2:
			s.state = escStateAfterUTF8C2
		case b >= 0xC3 && b <= 0xDF:
			s.utf8Remaining = 1
			out = append(out, b)
		case b >= 0xE0 && b <= 0xEF:
			s.utf8Remaining = 2
			out = append(out, b)
		case b >= 0xF0 && b <= 0xF4:
			s.utf8Remaining = 3
			out = append(out, b)
		case b == 0x9D:
			// Standalone 8-bit C1 OSC
			s.oscBuf.Reset()
			s.state = escStateOSC
		case b == 0x9B:
			// Standalone 8-bit C1 CSI
			s.csiBuf.Reset()
			s.state = escStateCSI
		case b == 0x90 || b == 0x98 || b == 0x9E || b == 0x9F:
			// Standalone 8-bit C1 DCS / SOS / PM / APC
			s.ctrlLen = 0
			s.state = escStateControlString
		default:
			out = append(out, b)
		}

	case escStateAfterUTF8C2:
		switch b {
		case 0x9D:
			s.oscBuf.Reset()
			s.state = escStateOSC
		case 0x9B:
			s.csiBuf.Reset()
			s.state = escStateCSI
		case 0x90, 0x98, 0x9E, 0x9F:
			s.ctrlLen = 0
			s.state = escStateControlString
		default:
			// Regular UTF-8 codepoint U+0080..U+00BF (e.g. middle dot U+00B7, copyright U+00A9)
			out = append(out, 0xC2, b)
			s.state = escStateNormal
		}

	case escStateAfterESC:
		switch b {
		case ']':
			s.oscBuf.Reset()
			s.state = escStateOSC
		case '[':
			s.csiBuf.Reset()
			s.state = escStateCSI
		case 'P', '_', '^', 'X':
			// DCS (ESC P), APC (ESC _), PM (ESC ^), SOS (ESC X)
			s.ctrlLen = 0
			s.state = escStateControlString
		case 0x1b:
			// Repeated ESC: emit first ESC and stay in AfterESC
			out = append(out, 0x1b)
		default:
			out = append(out, 0x1b, b)
			s.state = escStateNormal
		}

	case escStateCSI:
		if b >= 0x20 && b <= 0x3F {
			if s.csiBuf.Len() < maxBufferedCSIBytes {
				s.csiBuf.WriteByte(b)
			} else {
				s.truncatedEscapes.Add(1)
				s.csiBuf.Reset()
				s.state = escStateNormal
			}
			return out
		}
		if b >= 0x40 && b <= 0x7E {
			params := s.csiBuf.Bytes()
			if b == 't' {
				// Block CSI XTWINOPS window manipulation, resize spoofing, size & title-reporting queries (#123)
				s.blockedXTWINOPS.Add(1)
			} else {
				out = append(out, 0x1b, '[')
				out = append(out, params...)
				out = append(out, b)
			}
			s.csiBuf.Reset()
			s.state = escStateNormal
			return out
		}
		// Malformed or interrupted CSI sequence
		s.truncatedEscapes.Add(1)
		s.csiBuf.Reset()
		s.state = escStateNormal
		if b == 0x1b {
			s.state = escStateAfterESC
		} else if b == '\r' || b == '\n' {
			out = append(out, b)
		}

	case escStateOSC:
		switch b {
		case 0x07:
			out = s.flushOSC(out, []byte{0x07})
			s.state = escStateNormal
		case 0x9C:
			// Handle either standalone 8-bit ST (0x9C) or UTF-8 ST (0xC2 0x9C)
			if s.oscBuf.Len() > 0 && s.oscBuf.Bytes()[s.oscBuf.Len()-1] == 0xC2 {
				s.oscBuf.Truncate(s.oscBuf.Len() - 1)
			}
			out = s.flushOSC(out, []byte{0x1b, '\\'})
			s.state = escStateNormal
		case 0x1b:
			s.state = escStateOSCSawESC
		case 0x18, 0x1A:
			// CAN / SUB abort OSC cleanly
			s.truncatedEscapes.Add(1)
			s.oscBuf.Reset()
			s.state = escStateNormal
		case '\r', '\n':
			// Unterminated OSC interrupted by line break: drop malformed sequence and preserve line break
			s.truncatedEscapes.Add(1)
			s.oscBuf.Reset()
			s.state = escStateNormal
			out = append(out, b)
		default:
			if s.oscBuf.Len() < maxBufferedEscapeBytes {
				s.oscBuf.WriteByte(b)
			} else {
				s.truncatedEscapes.Add(1)
				s.oscBuf.Reset()
				s.discardLen = 0
				s.state = escStateDiscardOSC
			}
		}

	case escStateOSCSawESC:
		if b == '\\' {
			out = s.flushOSC(out, []byte{0x1b, '\\'})
			s.state = escStateNormal
			return out
		}
		// Broken terminator inside OSC: the preceding ESC starts a new escape sequence
		s.truncatedEscapes.Add(1)
		s.oscBuf.Reset()
		s.state = escStateAfterESC
		out = s.stepByte(out, b)

	case escStateDiscardOSC:
		s.discardLen++
		if b == 0x07 || b == 0x9C || b == 0x18 || b == 0x1A {
			s.state = escStateNormal
		} else if b == '\r' || b == '\n' {
			s.state = escStateNormal
			out = append(out, b)
		} else if b == 0x1b {
			s.state = escStateDiscardOSCSawESC
		} else if s.discardLen >= maxBufferedEscapeBytes {
			s.state = escStateNormal
		}

	case escStateDiscardOSCSawESC:
		if b == '\\' {
			s.state = escStateNormal
			return out
		}
		// Preceding ESC starts a new escape sequence after discarded OSC
		s.state = escStateAfterESC
		out = s.stepByte(out, b)

	case escStateControlString:
		switch b {
		case 0x1b:
			s.state = escStateControlStringSawESC
		case 0x9C:
			s.blockedControlStrings.Add(1)
			s.state = escStateNormal
		case 0x18, 0x1A:
			s.blockedControlStrings.Add(1)
			s.truncatedEscapes.Add(1)
			s.state = escStateNormal
		case '\r', '\n':
			// Unterminated malformed DCS/APC/PM/SOS aborted cleanly on newline so normal output recovers
			s.blockedControlStrings.Add(1)
			s.truncatedEscapes.Add(1)
			s.state = escStateNormal
			out = append(out, b)
		default:
			s.ctrlLen++
			if s.ctrlLen >= maxBufferedEscapeBytes {
				s.blockedControlStrings.Add(1)
				s.truncatedEscapes.Add(1)
				s.state = escStateNormal
			}
		}

	case escStateControlStringSawESC:
		if b == '\\' {
			s.blockedControlStrings.Add(1)
			s.state = escStateNormal
			return out
		}
		if b == 0x1b {
			// Doubled ESC inside DCS (e.g. tmux passthrough): remain inside blocked control string
			s.ctrlLen += 2
			if s.ctrlLen >= maxBufferedEscapeBytes {
				s.blockedControlStrings.Add(1)
				s.truncatedEscapes.Add(1)
				s.state = escStateNormal
			} else {
				s.state = escStateControlString
			}
			return out
		}
		// Unterminated control string interrupted by a new ESC sequence
		s.blockedControlStrings.Add(1)
		s.truncatedEscapes.Add(1)
		s.state = escStateAfterESC
		out = s.stepByte(out, b)
	}
	return out
}

func (s *EscapeSanitizer) flushOSC(out, terminator []byte) []byte {
	payload := s.oscBuf.String()
	s.oscBuf.Reset()

	semi := strings.IndexByte(payload, ';')
	code := payload
	rest := ""
	if semi >= 0 {
		code = payload[:semi]
		rest = payload[semi+1:]
	}
	code = strings.TrimSpace(code)

	switch code {
	case "52":
		// Block clipboard read/write escapes completely
		s.blockedOSC52.Add(1)
		return out
	case "8":
		// OSC 8 ; params ; uri
		nextSemi := strings.IndexByte(rest, ';')
		if nextSemi < 0 {
			s.blockedUnsafeOSC.Add(1)
			return out
		}
		params := rest[:nextSemi]
		if len(params) > 512 || hasASCIIControl(params) {
			s.blockedUnsafeOSC.Add(1)
			return out
		}
		rawURI := rest[nextSemi+1:]
		if hasASCIIControl(rawURI) {
			s.blockedUnsafeOSC.Add(1)
			return out
		}
		uri := strings.TrimSpace(rawURI)
		if uri == "" {
			// Closing hyperlink tag is safe
			out = append(out, 0x1b, ']')
			out = append(out, "8;;"...)
			out = append(out, terminator...)
			return out
		}
		if !IsSafeTerminalHyperlink(uri) {
			s.blockedUnsafeOSC.Add(1)
			return out
		}
		out = append(out, 0x1b, ']')
		out = append(out, payload...)
		out = append(out, terminator...)
		return out
	case "6", "7", "9", "21", "50", "777", "1337":
		// Block file:// document/cwd leaks (OSC 6/7), host notifications/shell injections (9/777/1337),
		// title reporting queries (21), and font manipulation (50).
		s.blockedUnsafeOSC.Add(1)
		return out
	case "0", "1", "2":
		// Block title query probes (?) and sanitize title control characters / length
		if strings.TrimSpace(rest) == "?" {
			s.blockedUnsafeOSC.Add(1)
			return out
		}
		cleanTitle := stripTitleControls(rest, maxTerminalTitleLen)
		out = append(out, 0x1b, ']')
		out = append(out, code...)
		out = append(out, ';')
		out = append(out, cleanTitle...)
		out = append(out, terminator...)
		return out
	default:
		out = append(out, 0x1b, ']')
		out = append(out, payload...)
		out = append(out, terminator...)
		return out
	}
}

func hasASCIIControl(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

func stripTitleControls(raw string, maxLen int) string {
	var b strings.Builder
	b.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c < 0x20 || c == 0x7f {
			continue
		}
		b.WriteByte(c)
		if maxLen > 0 && b.Len() >= maxLen {
			break
		}
	}
	return b.String()
}

// IsSafeTerminalHyperlink validates OSC 8 hyperlink URIs against a strict http:/https:
// allowlist, rejecting file:, javascript:, data:, vbscript:, control characters, credentials,
// loopback/local/link-local/metadata addresses, and malformed URLs (#121/#123).
func IsSafeTerminalHyperlink(raw string) bool {
	if raw == "" || len(raw) > maxTerminalHyperlinkLen {
		return false
	}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c <= 0x20 || c == 0x7f || c == '\\' {
			return false
		}
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(strings.TrimSpace(u.Scheme))
	if scheme != "https" && scheme != "http" {
		return false
	}
	if u.User != nil {
		return false
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return false
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") ||
		strings.HasSuffix(host, ".home.arpa") || strings.HasSuffix(host, ".") ||
		host == "0.0.0.0" || host == "::" || host == "::1" || host == "100.100.100.200" {
		return false
	}
	// Reject decimal/hex/octal obfuscated IPv4 literals (e.g. 2130706433, 0x7f000001, 0177.0.0.1)
	if isObfuscatedIPLiteral(host) {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			ip = ip4
		}
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
			ip.IsUnspecified() || ip.IsMulticast() {
			return false
		}
		if len(ip) == net.IPv4len && ip[0] == 100 && ip[1] >= 64 && ip[1] <= 127 {
			return false
		}
	}
	return true
}

func isObfuscatedIPLiteral(host string) bool {
	// Pure integer host (e.g. 2130706433) or hex literal (0x7f000001)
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

var (
	bracketedPasteStartSeqs = [][]byte{
		[]byte("\x1b[200~"),
		[]byte("\x9b200~"),
		[]byte("\xc2\x9b200~"),
	}
	bracketedPasteEndSeqs = [][]byte{
		[]byte("\x1b[201~"),
		[]byte("\x9b201~"),
		[]byte("\xc2\x9b201~"),
	}
)

// SanitizeBracketedPasteInput neutralizes bracketed-paste breakout attempts
// (embedded \x1b[201~ / \x1b[200~ / 8-bit CSI 201~ inside a bracketed paste envelope)
// while leaving normal interactive keystrokes (Ctrl+C, ESC, arrow keys, SGR mouse) untouched.
func (s *EscapeSanitizer) SanitizeBracketedPasteInput(in []byte) ([]byte, int) {
	clean, removed := SanitizeBracketedPasteBytes(in)
	if removed > 0 && s != nil {
		s.sanitizedInputCtrls.Add(uint64(removed))
	}
	return clean, removed
}

// SanitizeBracketedPasteBytes inspects raw client input; if it begins a bracketed paste
// envelope (\x1b[200~), it strips any nested \x1b[201~ / \x1b[200~ breakout markers and
// raw ESC/NUL bytes from the paste body before closing cleanly with \x1b[201~.
func SanitizeBracketedPasteBytes(in []byte) ([]byte, int) {
	if len(in) == 0 {
		return nil, 0
	}
	startIdx := -1
	startLen := 0
	for _, seq := range bracketedPasteStartSeqs {
		if idx := bytes.Index(in, seq); idx >= 0 && (startIdx < 0 || idx < startIdx) {
			startIdx = idx
			startLen = len(seq)
		}
	}
	if startIdx < 0 {
		return in, 0
	}

	prefix := in[:startIdx]
	rest := in[startIdx+startLen:]
	endIdx := -1
	endLen := 0
	for _, seq := range bracketedPasteEndSeqs {
		if idx := bytes.LastIndex(rest, seq); idx >= 0 && idx > endIdx {
			endIdx = idx
			endLen = len(seq)
		}
	}

	var body, suffix []byte
	hadClosing := false
	if endIdx >= 0 {
		body = rest[:endIdx]
		suffix = rest[endIdx+endLen:]
		hadClosing = true
	} else {
		body = rest
	}

	cleanBody, removed := sanitizePasteBody(body)
	// Also strip any residual breakout markers in trailing suffix after the last closing tag
	if len(suffix) > 0 {
		var suffixRemoved int
		suffix, suffixRemoved = stripBreakoutMarkers(suffix)
		removed += suffixRemoved
	}

	out := make([]byte, 0, len(prefix)+6+len(cleanBody)+6+len(suffix))
	out = append(out, prefix...)
	out = append(out, "\x1b[200~"...)
	out = append(out, cleanBody...)
	if hadClosing {
		out = append(out, "\x1b[201~"...)
		out = append(out, suffix...)
	} else {
		// Always close unterminated bracketed paste envelopes so terminal input cannot hang in paste mode
		out = append(out, "\x1b[201~"...)
		removed++
	}
	return out, removed
}

// WrapSanitizedPaste sanitizes an explicit paste payload (neutralizing breakout markers and
// dangerous C0/ESC controls while preserving tabs, newlines, and UTF-8 graphemes) and
// optionally wraps it in a clean bracketed paste envelope.
func (s *EscapeSanitizer) WrapSanitizedPaste(raw string, bracketed bool) ([]byte, int) {
	cleanBody, removed := sanitizePasteBody([]byte(raw))
	if removed > 0 && s != nil {
		s.sanitizedInputCtrls.Add(uint64(removed))
	}
	if !bracketed {
		return cleanBody, removed
	}
	out := make([]byte, 0, len(cleanBody)+12)
	out = append(out, "\x1b[200~"...)
	out = append(out, cleanBody...)
	out = append(out, "\x1b[201~"...)
	return out, removed
}

func stripBreakoutMarkers(in []byte) ([]byte, int) {
	out := make([]byte, 0, len(in))
	removed := 0
	for i := 0; i < len(in); {
		matched := false
		for _, seq := range append(bracketedPasteEndSeqs, bracketedPasteStartSeqs...) {
			if bytes.HasPrefix(in[i:], seq) {
				i += len(seq)
				removed++
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		out = append(out, in[i])
		i++
	}
	return out, removed
}

func sanitizePasteBody(body []byte) ([]byte, int) {
	stripped, removed := stripBreakoutMarkers(body)
	out := make([]byte, 0, len(stripped))
	utf8Rem := 0
	for i := 0; i < len(stripped); i++ {
		b := stripped[i]
		if utf8Rem > 0 {
			if (b & 0xC0) == 0x80 {
				out = append(out, b)
				utf8Rem--
				continue
			}
			utf8Rem = 0
		}
		if b == 0xC2 && i+1 < len(stripped) && stripped[i+1] >= 0x80 && stripped[i+1] <= 0x9F {
			// Strip UTF-8 encoded C1 control codepoints inside pasted body
			removed++
			i++
			continue
		}
		if b >= 0xC2 && b <= 0xDF {
			utf8Rem = 1
			out = append(out, b)
			continue
		}
		if b >= 0xE0 && b <= 0xEF {
			utf8Rem = 2
			out = append(out, b)
			continue
		}
		if b >= 0xF0 && b <= 0xF4 {
			utf8Rem = 3
			out = append(out, b)
			continue
		}
		// Allow printable ASCII, tab, LF, CR; strip NUL, ESC, DEL, other C0 controls, and raw 8-bit C1 controls
		if b == '\t' || b == '\n' || b == '\r' || (b >= 0x20 && b <= 0x7e) {
			out = append(out, b)
			continue
		}
		removed++
	}
	return out, removed
}

var (
	diagANSIStripRe = regexp.MustCompile(`(?:\x1b(?:\][^\x07\x1b\r\n]*(?:\x07|\x1b\\)?|\[[0-?]*[ -/]*[@-~]?|[P_^X][^\x1b\r\n]*(?:\x1b\\)?|[@-Z\\-_])|(?:\xc2)?\x9d[^\x07\x9c\r\n]*(?:\x9c|\x07)?|(?:\xc2)?\x9b[0-?]*[ -/]*[@-~]?|(?:\xc2)?[\x90\x98\x9e\x9f][^\x9c\r\n]*(?:\x9c)?)`)
	diagSecretRe    = regexp.MustCompile(`(?i)(?:-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z0-9 ]*PRIVATE KEY-----|-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----|\bbearer\s+[A-Za-z0-9._~+/=-]{8,}|\b(?:sk|rk|nvapi|ghp|gho|ghu|ghs|ghr|github_pat|xoxb|xoxp|whsec|sbp|sb_secret)[_-][A-Za-z0-9_-]{8,}|\b(?:AKIA|ASIA|AIDA|AROA)[0-9A-Z]{16}\b|\bAIza[0-9A-Za-z_-]{35}\b|\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b|\b(?:set-cookie|cookie|x-darkmatter-workstation-token|x-amnion-token)\s*:\s*[^\r\n;]+|\b(?:token|access_token|refresh_token|ticket|api[_-]?key|apikey|secret|password|session_token|workstation_token)\s*[=:]\s*[^\s,;'"&]{6,})`)
)

// SanitizeDiagnosticText strips ANSI/OSC/CSI/DCS/APC/PM control sequences and redacts
// credential/token substrings before emitting terminal metadata or error strings (#123).
func SanitizeDiagnosticText(raw string, maxLen int) string {
	if maxLen <= 0 {
		maxLen = defaultDiagnosticMaxLen
	}
	cleaned := diagANSIStripRe.ReplaceAllString(raw, "")
	cleaned = diagSecretRe.ReplaceAllString(cleaned, "[REDACTED]")

	var b strings.Builder
	b.Grow(len(cleaned))
	prevSpace := false
	for _, r := range cleaned {
		if r == '\r' || r == '\n' || r == '\t' || r == ' ' {
			if b.Len() > 0 && !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			continue
		}
		b.WriteRune(r)
		prevSpace = false
	}
	out := strings.TrimSpace(b.String())
	if len(out) <= maxLen {
		return out
	}
	if maxLen <= 3 {
		return out[:maxLen]
	}
	// Truncate on UTF-8 rune boundary
	runes := []rune(out)
	if len(runes) <= maxLen {
		return out
	}
	return string(runes[:maxLen-3]) + "..."
}
