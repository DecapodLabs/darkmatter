package server

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
)

const (
	SecretGuardBlockedCode = "secret_guard_blocked"

	maxZeroSecretGateBodyBytes = 8 * 1024 * 1024
)

type secretPatternRule struct {
	needle     []byte // exact case-sensitive literal that must appear (optional)
	foldNeedle string // lowercase ASCII literal that must appear case-insensitively (optional)
	reqByte    byte   // single required byte that must appear (optional)
	re         *regexp.Regexp
}

func bytesContainsFoldASCII(b []byte, lowerNeedle string) bool {
	n := len(lowerNeedle)
	if n == 0 || len(b) < n {
		return false
	}
	firstLo := lowerNeedle[0]
	firstHi := firstLo
	if firstLo >= 'a' && firstLo <= 'z' {
		firstHi = firstLo - 32
	}
	limit := len(b) - n
	for i := 0; i <= limit; i++ {
		c := b[i]
		if c != firstLo && c != firstHi {
			continue
		}
		match := true
		for j := 1; j < n; j++ {
			bc := b[i+j]
			if bc >= 'A' && bc <= 'Z' {
				bc += 32
			}
			if bc != lowerNeedle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func (r secretPatternRule) mayMatchBytes(b []byte) bool {
	if r.reqByte != 0 && bytes.IndexByte(b, r.reqByte) < 0 {
		return false
	}
	if len(r.needle) > 0 && !bytes.Contains(b, r.needle) {
		return false
	}
	if r.foldNeedle != "" && !bytesContainsFoldASCII(b, r.foldNeedle) {
		return false
	}
	return true
}

func (r secretPatternRule) mayMatchString(s string) bool {
	if r.reqByte != 0 && strings.IndexByte(s, r.reqByte) < 0 {
		return false
	}
	if len(r.needle) > 0 && !strings.Contains(s, string(r.needle)) {
		return false
	}
	if r.foldNeedle != "" && !bytesContainsFoldASCII([]byte(s), r.foldNeedle) {
		return false
	}
	return true
}

var (
	zeroSecretRules = []secretPatternRule{
		{needle: []byte("-----BEGIN "), re: regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)},
		{reqByte: '_', needle: []byte("gh"), re: regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b`)},
		{needle: []byte("github_pat_"), re: regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`)},
		{reqByte: 'A', re: regexp.MustCompile(`\b(?:AKIA|ASIA|AIDA|AROA)[0-9A-Z]{16}\b`)},
		{needle: []byte("sk-ant-"), re: regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}\b`)},
		{needle: []byte("sk-"), re: regexp.MustCompile(`\bsk-(?:proj-|live-|test-)?[A-Za-z0-9_-]{24,}\b`)},
		{reqByte: '_', re: regexp.MustCompile(`\b(?:sk|rk)_(?:live|test)_[A-Za-z0-9]{16,}\b`)},
		{needle: []byte("whsec_"), re: regexp.MustCompile(`\bwhsec_[A-Za-z0-9]{16,}\b`)},
		{needle: []byte("sbp_"), re: regexp.MustCompile(`\bsbp_[A-Za-z0-9]{20,}\b`)},
		{needle: []byte("sb_secret_"), re: regexp.MustCompile(`\bsb_secret_[A-Za-z0-9_-]{16,}\b`)},
		{needle: []byte("nvapi-"), re: regexp.MustCompile(`\bnvapi-[A-Za-z0-9_-]{16,}\b`)},
		{needle: []byte("xox"), re: regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`)},
		{needle: []byte("AIza"), re: regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`)},
		{needle: []byte("hvs."), re: regexp.MustCompile(`\bhvs\.[A-Za-z0-9_-]{20,}\b`)},
		{needle: []byte("eyJ"), re: regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`)},
		{foldNeedle: "bearer", re: regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{16,}`)},
		{reqByte: '=', re: regexp.MustCompile(`(?i)(?:[?&;\s]|^)(?:token|access_token|refresh_token|ticket|api_key|apikey|secret|session_token|workstation_token)=[^\s&;"']{6,}`)},
		{reqByte: ':', foldNeedle: "cookie", re: regexp.MustCompile(`(?i)\b(?:Set-Cookie|Cookie)\s*:\s*[^\r\n]+`)},
		{reqByte: '@', needle: []byte("://"), re: regexp.MustCompile(`(?i)\b(?:postgres(?:ql)?|mysql|mongodb(?:\+srv)?|redis|rediss|amqp|amqps|mssql|sqlserver)://[^/\s:@]+:[^@\s]+@`)},
		{reqByte: ':', foldNeedle: "arn:aws", re: regexp.MustCompile(`(?i)\barn:aws[a-z0-9-]*:kms:[^\s"']+`)},
		{needle: []byte("DARKMATTER_SECRET_CANARY_"), re: regexp.MustCompile(`DARKMATTER_SECRET_CANARY_[A-Za-z0-9_-]+`)},
	}

	zeroSecretPatterns = func() []*regexp.Regexp {
		out := make([]*regexp.Regexp, len(zeroSecretRules))
		for i, r := range zeroSecretRules {
			out[i] = r.re
		}
		return out
	}()

	forbiddenSecretJSONKeys = map[string]struct{}{
		"secret":                {},
		"secret_value":          {},
		"plaintext":             {},
		"plaintext_secret":      {},
		"private_key":           {},
		"kms_key_ref":           {},
		"kms_arn":               {},
		"signing_secret":        {},
		"access_token":          {},
		"refresh_token":         {},
		"id_token":              {},
		"api_key":               {},
		"apikey":                {},
		"password":              {},
		"passwd":                {},
		"dsn":                   {},
		"connection_string":     {},
		"client_secret":         {},
		"aws_secret_access_key": {},
		"aws_session_token":     {},
		"bearer_token":          {},
		"authorization":         {},
		"cookie":                {},
		"credentials":           {},
		"raw_token":             {},
		"vault_token":           {},
		"bao_token":             {},
	}
)

type ZeroSecretGate struct {
	canaries []string
}

func NewZeroSecretGate(canaries []string) *ZeroSecretGate {
	var clean []string
	for _, c := range canaries {
		if t := strings.TrimSpace(c); len(t) >= 8 {
			clean = append(clean, t)
		}
	}
	return &ZeroSecretGate{canaries: clean}
}

func (g *ZeroSecretGate) ScanResponse(body []byte) (bool, string) {
	if len(body) == 0 {
		return false, ""
	}
	if len(body) > maxZeroSecretGateBodyBytes {
		return true, "response_body_cap_exceeded"
	}
	if g != nil {
		for _, canary := range g.canaries {
			if bytes.Contains(body, []byte(canary)) {
				return true, "canary_match"
			}
		}
	}
	for _, rule := range zeroSecretRules {
		if rule.mayMatchBytes(body) && rule.re.Match(body) {
			return true, "secret_pattern_match"
		}
	}

	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		var parsed any
		if json.Unmarshal(trimmed, &parsed) == nil {
			if badKey, found := findForbiddenSecretField(parsed); found {
				return true, "forbidden_json_field:" + badKey
			}
		}
	}
	return false, ""
}

func findForbiddenSecretField(v any) (string, bool) {
	switch cur := v.(type) {
	case map[string]any:
		for k, val := range cur {
			low := strings.ToLower(strings.TrimSpace(k))
			if _, forbidden := forbiddenSecretJSONKeys[low]; forbidden {
				switch s := val.(type) {
				case string:
					if strings.TrimSpace(s) != "" {
						return low, true
					}
				case map[string]any:
					if len(s) > 0 {
						return low, true
					}
				case []any:
					if len(s) > 0 {
						return low, true
					}
				default:
					if val != nil {
						return low, true
					}
				}
			}
			if badKey, found := findForbiddenSecretField(val); found {
				return badKey, true
			}
		}
	case []any:
		for _, item := range cur {
			if badKey, found := findForbiddenSecretField(item); found {
				return badKey, true
			}
		}
	}
	return "", false
}

func (g *ZeroSecretGate) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g.ServeGated(w, r, next.ServeHTTP)
	})
}

func (g *ZeroSecretGate) ServeGated(w http.ResponseWriter, r *http.Request, fn http.HandlerFunc) {
	rec := &gatedResponseBuffer{
		headers: make(http.Header),
		status:  http.StatusOK,
		maxSize: maxZeroSecretGateBodyBytes,
	}
	fn(rec, r)

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Darkmatter-Secret-Gate", "enforced")

	if rec.overflowed {
		writeSecretGateBlocked(w, r.Method)
		return
	}

	for hk, vals := range rec.headers {
		if strings.EqualFold(hk, "Set-Cookie") || strings.EqualFold(hk, "Authorization") {
			writeSecretGateBlocked(w, r.Method)
			return
		}
		for _, hv := range vals {
			if blocked, _ := g.ScanResponse([]byte(hv)); blocked {
				writeSecretGateBlocked(w, r.Method)
				return
			}
		}
	}
	scanBytes := rec.body.Bytes()
	if strings.EqualFold(strings.TrimSpace(rec.headers.Get("Content-Encoding")), "gzip") ||
		(len(scanBytes) >= 2 && scanBytes[0] == 0x1f && scanBytes[1] == 0x8b) {
		gzr, err := gzip.NewReader(bytes.NewReader(scanBytes))
		if err != nil {
			writeSecretGateBlocked(w, r.Method)
			return
		}
		decoded, err := io.ReadAll(io.LimitReader(gzr, int64(maxZeroSecretGateBodyBytes)+1))
		_ = gzr.Close()
		if err != nil || len(decoded) > maxZeroSecretGateBodyBytes {
			writeSecretGateBlocked(w, r.Method)
			return
		}
		scanBytes = decoded
	}
	if blocked, _ := g.ScanResponse(scanBytes); blocked {
		writeSecretGateBlocked(w, r.Method)
		return
	}

	for hk, vals := range rec.headers {
		if strings.EqualFold(hk, "Cache-Control") || strings.EqualFold(hk, "Pragma") || strings.EqualFold(hk, "X-Darkmatter-Secret-Gate") {
			continue
		}
		for _, hv := range vals {
			w.Header().Add(hk, hv)
		}
	}
	w.WriteHeader(rec.status)
	if r.Method != http.MethodHead && rec.body.Len() > 0 {
		_, _ = w.Write(rec.body.Bytes())
	}
}

func writeSecretGateBlocked(w http.ResponseWriter, method string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("X-Darkmatter-Secret-Gate", "blocked")
	w.WriteHeader(http.StatusInternalServerError)
	if method == http.MethodHead {
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":     SecretGuardBlockedCode,
		"message":   "Response blocked by Darkmatter Browser Zero-Secret Gate.",
		"read_only": true,
	})
}

type gatedResponseBuffer struct {
	headers    http.Header
	body       bytes.Buffer
	status     int
	wroteHdr   bool
	maxSize    int
	overflowed bool
}

func (b *gatedResponseBuffer) Header() http.Header { return b.headers }

func (b *gatedResponseBuffer) WriteHeader(code int) {
	if !b.wroteHdr {
		b.status = code
		b.wroteHdr = true
	}
}

func (b *gatedResponseBuffer) Write(p []byte) (int, error) {
	if !b.wroteHdr {
		b.status = http.StatusOK
		b.wroteHdr = true
	}
	if b.body.Len()+len(p) > b.maxSize {
		b.overflowed = true
		return len(p), nil
	}
	return b.body.Write(p)
}

func isZeroSecretGatedPath(p string) bool {
	return p == "/api/sdlc" || strings.HasPrefix(p, "/api/sdlc/") ||
		p == "/api/delivery" || strings.HasPrefix(p, "/api/delivery/") ||
		p == "/api/v1/secrets" || strings.HasPrefix(p, "/api/v1/secrets/") ||
		p == "/api/v1/infra" || strings.HasPrefix(p, "/api/v1/infra/") ||
		p == "/api/v1/discovery" || strings.HasPrefix(p, "/api/v1/discovery/") ||
		p == "/api/v1/constellation" || strings.HasPrefix(p, "/api/v1/constellation/") ||
		p == "/api/v1/workbench" || strings.HasPrefix(p, "/api/v1/workbench/") ||
		p == "/api/v1/perspectives" || strings.HasPrefix(p, "/api/v1/perspectives/") ||
		p == "/api/v1/lenses" || strings.HasPrefix(p, "/api/v1/lenses/") ||
		p == "/api/v1/steering" || strings.HasPrefix(p, "/api/v1/steering/") ||
		p == "/api/v1/identity" || strings.HasPrefix(p, "/api/v1/identity/") ||
		p == "/api/v1/warroom" || strings.HasPrefix(p, "/api/v1/warroom/") ||
		p == "/api/v1/scorecards" || strings.HasPrefix(p, "/api/v1/scorecards/") ||
		p == "/api/v1/marketplace" || strings.HasPrefix(p, "/api/v1/marketplace/") ||
		p == "/api/v1/sandbox" || strings.HasPrefix(p, "/api/v1/sandbox/") ||
		p == "/api/v1/diligence" || strings.HasPrefix(p, "/api/v1/diligence/") ||
		p == "/api/v1/formal" || strings.HasPrefix(p, "/api/v1/formal/") ||
		p == "/api/v1/sessions/cross-harness" || strings.HasPrefix(p, "/api/v1/sessions/cross-harness/") ||
		p == "/api/scene/v1" ||
		p == "/api/scene/v1/reentry-delta" ||
		p == "/api/scene/v1/supervisory" ||
		p == "/api/scene/v1/return-to-work-briefing" ||
		p == "/api/scene/v1/intervention-preview" ||
		p == "/api/v1/control-plane" || strings.HasPrefix(p, "/api/v1/control-plane/")
}
