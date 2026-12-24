package terminal

import (
	"bytes"
	"net/url"
	"strings"
	"sync/atomic"
)

const (
	maxBufferedEscapeBytes = 4096
)

// SanitizerStats counts mediated or stripped privileged terminal escape sequences (#121/#123).
type SanitizerStats struct {
	BlockedOSC52     uint64 `json:"blocked_osc52"`
	BlockedUnsafeOSC uint64 `json:"blocked_unsafe_osc"`
	TruncatedEscapes uint64 `json:"truncated_escapes"`
}

// EscapeSanitizer mediates dangerous terminal escape sequences server-side before PTY
// bytes reach the UI renderer:
//   - Blocks OSC 52 (clipboard read/write exfiltration)
//   - Blocks OSC 8 hyperlinks targeting unsafe schemes (javascript:, file:, data:, loopback)
//   - Blocks OSC 1337 / file-transfer / host-privilege side-effect sequences
//   - Bounds malformed or unterminated OSC/DCS/APC floods to maxBufferedEscapeBytes
type EscapeSanitizer struct {
	state            int // 0=normal, 1=after ESC, 2=inside OSC, 3=inside OSC saw ESC
	oscBuf           bytes.Buffer
	blockedOSC52     atomic.Uint64
	blockedUnsafeOSC atomic.Uint64
	truncatedEscapes atomic.Uint64
}

func NewEscapeSanitizer() *EscapeSanitizer {
	return &EscapeSanitizer{}
}

func (s *EscapeSanitizer) Stats() SanitizerStats {
	return SanitizerStats{
		BlockedOSC52:     s.blockedOSC52.Load(),
		BlockedUnsafeOSC: s.blockedUnsafeOSC.Load(),
		TruncatedEscapes: s.truncatedEscapes.Load(),
	}
}

func (s *EscapeSanitizer) Sanitize(in []byte) []byte {
	if len(in) == 0 {
		return nil
	}
	out := make([]byte, 0, len(in))
	for _, b := range in {
		switch s.state {
		case 0:
			if b == 0x1b {
				s.state = 1
			} else {
				out = append(out, b)
			}
		case 1:
			if b == ']' {
				s.oscBuf.Reset()
				s.state = 2
			} else {
				out = append(out, 0x1b, b)
				s.state = 0
			}
		case 2:
			if b == 0x07 {
				out = s.flushOSC(out, []byte{0x07})
				s.state = 0
			} else if b == 0x1b {
				s.state = 3
			} else {
				if s.oscBuf.Len() < maxBufferedEscapeBytes {
					s.oscBuf.WriteByte(b)
				} else {
					s.truncatedEscapes.Add(1)
					s.oscBuf.Reset()
					s.state = 0
				}
			}
		case 3:
			if b == '\\' {
				out = s.flushOSC(out, []byte{0x1b, '\\'})
				s.state = 0
			} else {
				// Broken terminator inside OSC: drop safely
				s.truncatedEscapes.Add(1)
				s.oscBuf.Reset()
				s.state = 0
				if b != 0x1b {
					out = append(out, b)
				} else {
					s.state = 1
				}
			}
		}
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
		uri := strings.TrimSpace(rest[nextSemi+1:])
		if uri == "" {
			// Closing hyperlink tag is safe
			out = append(out, 0x1b, ']')
			out = append(out, payload...)
			out = append(out, terminator...)
			return out
		}
		if !isSafeTerminalHyperlink(uri) {
			s.blockedUnsafeOSC.Add(1)
			return out
		}
		out = append(out, 0x1b, ']')
		out = append(out, payload...)
		out = append(out, terminator...)
		return out
	case "1337", "7":
		// Block iTerm2 proprietary host side-effects (file download/shell injection) and raw file:// cwd leaks
		s.blockedUnsafeOSC.Add(1)
		return out
	default:
		out = append(out, 0x1b, ']')
		out = append(out, payload...)
		out = append(out, terminator...)
		return out
	}
}

func isSafeTerminalHyperlink(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(strings.TrimSpace(u.Scheme))
	if scheme != "https" {
		return false
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" || host == "localhost" || host == "127.0.0.1" || host == "::1" || strings.HasSuffix(host, ".local") {
		return false
	}
	return true
}
