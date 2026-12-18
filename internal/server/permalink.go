package server

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

const (

	PerspectivePermalinkSchemaVersion = "darkmatter.perspective_permalink.v1"

	maxPerspectivePermalinkBytes = 2048
	maxPerspectiveParamLen       = 160
)

var (

	ErrInvalidPerspectivePermalink = errors.New("invalid or secret-bearing perspective permalink")

	safePermalinkTokenRe = regexp.MustCompile(`^[a-zA-Z0-9._:/,@-]{1,160}$`)
	safePermalinkRevRe   = regexp.MustCompile(`^(?:HEAD|[0-9a-fA-F]{7,64})$`)

	allowedPerspectiveRoles = map[string]bool{
		"":                true,
		"engineer":        true,
		"sre_oncall":      true,
		"security":        true,
		"release_manager": true,
		"executive":       true,
	}

	allowedPerspectiveScales = map[string]bool{
		"":       true,
		"repo":   true,
		"galaxy": true,
	}

	allowedPerspectiveReprs = map[string]bool{
		"":           true,
		"mesh":       true,
		"matrix":     true,
		"spacetime":  true,
		"field":      true,
		"governance": true,
		"source":     true,
	}

	allowedPerspectiveOverlays = map[string]bool{
		"iac":                        true,
		"ci":                         true,
		"runtime":                    true,
		"alerts":                     true,
		"secrets":                    true,
		"validation_readiness":       true,
		"iac_deploy_drift":           true,
		"runtime_alert_heat":         true,
		"secret_cbom_hygiene":        true,
		"blind_spot_null_never_zero": true,
	}

	allowedPermalinkKeys = map[string]bool{
		"v":         true,
		"role":      true,
		"scale":     true,
		"repr":      true,
		"slice":     true,
		"overlays":  true,
		"focus":     true,
		"repo":      true,
		"rev":       true,
		"branch":    true,
		"tag":       true,
		"group":     true,
		"workbench": true,
		"preset":    true,
	}

	forbiddenPermalinkSecretKeyParts = []string{
		"secret", "token", "password", "passwd", "api_key", "apikey",
		"auth", "bearer", "cookie", "credential", "dsn", "key", "jwt", "session",
	}
)

type PerspectivePermalink struct {
	SchemaVersion string   `json:"schema_version"`
	Version       string   `json:"v"`
	Preset        string   `json:"preset,omitempty"`
	Role          string   `json:"role,omitempty"`
	Scale         string   `json:"scale,omitempty"`
	Repr          string   `json:"repr,omitempty"`
	Slice         string   `json:"slice,omitempty"`
	Overlays      []string `json:"overlays,omitempty"`
	Focus         string   `json:"focus,omitempty"`
	Repo          string   `json:"repo,omitempty"`
	Rev           string   `json:"rev,omitempty"`
	Branch        string   `json:"branch,omitempty"`
	Tag           string   `json:"tag,omitempty"`
	Group         string   `json:"group,omitempty"`
	Workbench     bool     `json:"workbench,omitempty"`
	CanonicalHash string   `json:"canonical_hash"`
	SecretFree    bool     `json:"secret_free"`
}

func SanitizePerspectivePermalink(raw string, gate *ZeroSecretGate) (PerspectivePermalink, error) {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > maxPerspectivePermalinkBytes {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
		}
	}
	if gate == nil {
		gate = NewZeroSecretGate(nil)
	}
	if blocked, _ := gate.ScanResponse([]byte(s)); blocked {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}

	s = strings.TrimPrefix(s, "#")
	s = strings.TrimPrefix(s, "?")
	if strings.HasPrefix(s, "dm=") {
		decoded, err := url.QueryUnescape(strings.TrimPrefix(s, "dm="))
		if err != nil || len(decoded) > maxPerspectivePermalinkBytes {
			return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
		}
		if blocked, _ := gate.ScanResponse([]byte(decoded)); blocked {
			return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
		}
		s = decoded
	}

	vals, err := url.ParseQuery(s)
	if err != nil {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}
	if len(vals) == 0 {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}

	for k, list := range vals {
		lowK := strings.ToLower(strings.TrimSpace(k))
		for _, frag := range forbiddenPermalinkSecretKeyParts {
			if strings.Contains(lowK, frag) {
				return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
			}
		}
		if !allowedPermalinkKeys[lowK] || len(list) != 1 {
			return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
		}
		val := strings.TrimSpace(list[0])
		if len(val) > maxPerspectiveParamLen {
			return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
		}
		if blocked, _ := gate.ScanResponse([]byte(val)); blocked {
			return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
		}
		if strings.Contains(val, "..") {
			return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
		}
	}

	ver := strings.TrimSpace(vals.Get("v"))
	if ver == "" {
		ver = "1"
	}
	if ver != "1" {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}

	role := strings.ToLower(strings.TrimSpace(vals.Get("role")))
	if !allowedPerspectiveRoles[role] {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}
	scale := strings.ToLower(strings.TrimSpace(vals.Get("scale")))
	if !allowedPerspectiveScales[scale] {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}
	repr := strings.ToLower(strings.TrimSpace(vals.Get("repr")))
	if !allowedPerspectiveReprs[repr] {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}

	repo := strings.TrimSpace(vals.Get("repo"))
	if repo != "" && !safeRepoIDPattern.MatchString(repo) {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}
	rev := strings.TrimSpace(vals.Get("rev"))
	if rev != "" && !safePermalinkRevRe.MatchString(rev) {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}

	cleanToken := func(name string) (string, bool) {
		v := strings.TrimSpace(vals.Get(name))
		if v == "" {
			return "", true
		}
		if !safePermalinkTokenRe.MatchString(v) {
			return "", false
		}
		return v, true
	}

	sliceID, ok := cleanToken("slice")
	if !ok {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}
	focus, ok := cleanToken("focus")
	if !ok {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}
	branch, ok := cleanToken("branch")
	if !ok {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}
	tag, ok := cleanToken("tag")
	if !ok {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}
	group, ok := cleanToken("group")
	if !ok {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}
	preset, ok := cleanToken("preset")
	if !ok {
		return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
	}

	var overlays []string
	if rawOv := strings.TrimSpace(vals.Get("overlays")); rawOv != "" {
		seenOv := map[string]bool{}
		for part := range strings.SplitSeq(rawOv, ",") {
			id := strings.ToLower(strings.TrimSpace(part))
			if id == "" {
				continue
			}
			if !allowedPerspectiveOverlays[id] {
				return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
			}
			if !seenOv[id] {
				seenOv[id] = true
				overlays = append(overlays, id)
			}
		}
		sort.Strings(overlays)
	}

	wbRaw := strings.ToLower(strings.TrimSpace(vals.Get("workbench")))
	wb := false
	if wbRaw != "" {
		if wbRaw == "1" || wbRaw == "true" {
			wb = true
		} else if wbRaw != "0" && wbRaw != "false" {
			return PerspectivePermalink{}, ErrInvalidPerspectivePermalink
		}
	}

	p := PerspectivePermalink{
		SchemaVersion: PerspectivePermalinkSchemaVersion,
		Version:       ver,
		Preset:        preset,
		Role:          role,
		Scale:         scale,
		Repr:          repr,
		Slice:         sliceID,
		Overlays:      overlays,
		Focus:         focus,
		Repo:          repo,
		Rev:           rev,
		Branch:        branch,
		Tag:           tag,
		Group:         group,
		Workbench:     wb,
		SecretFree:    true,
	}
	p.CanonicalHash = formatCanonicalPermalinkHash(p)
	return p, nil
}

func formatCanonicalPermalinkHash(p PerspectivePermalink) string {
	q := url.Values{}
	q.Set("v", "1")
	if p.Preset != "" {
		q.Set("preset", p.Preset)
	}
	if p.Role != "" {
		q.Set("role", p.Role)
	}
	if p.Scale != "" {
		q.Set("scale", p.Scale)
	}
	if p.Repr != "" {
		q.Set("repr", p.Repr)
	}
	if p.Slice != "" {
		q.Set("slice", p.Slice)
	}
	if len(p.Overlays) > 0 {
		q.Set("overlays", strings.Join(p.Overlays, ","))
	}
	if p.Focus != "" {
		q.Set("focus", p.Focus)
	}
	if p.Repo != "" {
		q.Set("repo", p.Repo)
	}
	if p.Rev != "" {
		q.Set("rev", p.Rev)
	}
	if p.Branch != "" {
		q.Set("branch", p.Branch)
	}
	if p.Tag != "" {
		q.Set("tag", p.Tag)
	}
	if p.Group != "" {
		q.Set("group", p.Group)
	}
	if p.Workbench {
		q.Set("workbench", "1")
	}
	return "#dm=" + url.QueryEscape(q.Encode())
}

func servePermalinkValidate(w http.ResponseWriter, r *http.Request, gate *ZeroSecretGate) {
	raw := strings.TrimSpace(r.URL.Query().Get("permalink"))
	if raw == "" {
		writeJSONError(w, http.StatusBadRequest, "missing_permalink", "Query parameter 'permalink' is required.")
		return
	}
	parsed, err := SanitizePerspectivePermalink(raw, gate)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_permalink", "Perspective permalink rejected: oversized, unknown parameter, or secret-bearing token detected.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"read_only":        true,
		"grants_readiness": false,
		"permalink":        parsed,
	})
}
