package amnionbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxTodoTitleRunes       = 512
	maxTodoDescriptionRunes = 8192
	maxTodoMetaRunes        = 256
	maxTodoScopeRunes       = 512
	maxTodoTagsRunes        = 512
	maxConfigTOMLBytes      = 256 << 10
	maxDecapodStdoutBytes   = 2 << 20
	maxDecapodStderrBytes   = 256 << 10
	defaultDecapodTimeout   = 30 * time.Second
)

var (
	errDecapodUnavailable = errors.New("verified decapod binary is unavailable")

	allowedTodoPriorities = map[string]bool{
		"":         true,
		"critical": true,
		"high":     true,
		"medium":   true,
		"low":      true,
	}

	allowedTodoListStatuses = map[string]bool{
		"":            true,
		"open":        true,
		"in_progress": true,
		"done":        true,
		"blocked":     true,
		"all":         true,
	}

	cliSecretKVRe    = regexp.MustCompile(`(?i)\b(?:access_token|refresh_token|id_token|api_key|apikey|x-api-key|x-amnion-token|token|secret|password|authorization)\s*[:=]\s*["']?[^\s"',;}{]+["']?`)
	cliBearerRe      = regexp.MustCompile(`(?i)\bbearer\s+[^\s"',;}{]+`)
	cliJWTRe         = regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b`)
	cliPrefixedKeyRe = regexp.MustCompile(`\b(?:nvapi-|sk-|ghp_|gho_|ghu_|ghs_|github_pat_|sb_secret_|sbp_|dcp_|AIza)[A-Za-z0-9._-]{8,}\b`)
)

type BackendMetadata struct {
	Elected     string `json:"elected"`
	ConfigValue string `json:"config_value"`
	Label       string `json:"label"`
	IsCloud     bool   `json:"is_cloud"`
	Authority   string `json:"authority"`
}

type boundedBuffer struct {
	buf       bytes.Buffer
	max       int
	truncated bool
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if b.max <= 0 {
		return len(p), nil
	}
	remain := b.max - b.buf.Len()
	if remain <= 0 {
		b.truncated = true
		return len(p), nil
	}
	if len(p) > remain {
		_, _ = b.buf.Write(p[:remain])
		b.truncated = true
		return len(p), nil
	}
	return b.buf.Write(p)
}

func (b *boundedBuffer) Bytes() []byte {
	return b.buf.Bytes()
}

// DetectRepoBackend reads the repository's elected [repo].backend from .decapod/config.toml.
func DetectRepoBackend(repoRoot string) BackendMetadata {
	return detectRepoBackend(repoRoot)
}

func detectRepoBackend(repoRoot string) BackendMetadata {
	meta := BackendMetadata{
		Elected:     "local",
		ConfigValue: "",
		Label:       "Local SQLite",
		IsCloud:     false,
		Authority:   "local_sqlite",
	}
	if strings.TrimSpace(repoRoot) == "" {
		return meta
	}
	cfgPath := filepath.Join(repoRoot, ".decapod", "config.toml")
	info, err := os.Stat(cfgPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxConfigTOMLBytes {
		return meta
	}
	f, err := os.Open(cfgPath)
	if err != nil {
		return meta
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxConfigTOMLBytes+1))
	if err != nil || len(raw) > maxConfigTOMLBytes {
		return meta
	}

	rawBackend := parseTOMLRepoBackend(string(raw))
	meta.ConfigValue = rawBackend
	switch strings.ToLower(strings.TrimSpace(rawBackend)) {
	case "cloud", "dactyl", "darkmatter":
		meta.Elected = "cloud"
		meta.Label = "Decapod Cloud"
		meta.IsCloud = true
		meta.Authority = "decapod_cloud"
	default:
		meta.Elected = "local"
		meta.Label = "Local SQLite"
		meta.IsCloud = false
		meta.Authority = "local_sqlite"
	}
	return meta
}

func parseTOMLRepoBackend(content string) string {
	inRepoSection := false
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {

			end := strings.Index(line, "]")
			if end < 0 {
				continue
			}
			sec := strings.TrimSpace(line[1:end])
			inRepoSection = (sec == "repo")
			continue
		}
		if !inRepoSection {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		if key != "backend" {
			continue
		}
		val := strings.TrimSpace(line[eq+1:])
		return parseTOMLStringValue(val)
	}
	return ""
}

func parseTOMLStringValue(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if s[0] == '"' || s[0] == '\'' {
		quote := s[0]
		var out strings.Builder
		escaped := false
		for i := 1; i < len(s); i++ {
			ch := s[i]
			if quote == '"' && !escaped && ch == '\\' {
				escaped = true
				continue
			}
			if !escaped && ch == quote {
				return strings.TrimSpace(out.String())
			}
			escaped = false
			out.WriteByte(ch)
		}
		return strings.TrimSpace(out.String())
	}
	if idx := strings.IndexByte(s, '#'); idx >= 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}

func (b *Bridge) resolveDecapodBin() (string, error) {
	if b.opts.ResolveDecapodBin != nil {
		p, err := b.opts.ResolveDecapodBin()
		if err != nil || strings.TrimSpace(p) == "" {
			if err != nil {
				return "", err
			}
			return "", errDecapodUnavailable
		}
		return strings.TrimSpace(p), nil
	}
	if b.opts.BundleManager != nil {
		p, _, err := b.opts.BundleManager.VerifyAndResolve("decapod")
		if err != nil || strings.TrimSpace(p) == "" {
			if err != nil {
				return "", err
			}
			return "", errDecapodUnavailable
		}
		return strings.TrimSpace(p), nil
	}
	return "", errDecapodUnavailable
}

func (b *Bridge) decapodAvailable() bool {
	_, err := b.resolveDecapodBin()
	return err == nil
}

func (b *Bridge) runDecapod(ctx context.Context, dir string, args ...string) ([]byte, []byte, error) {
	bin, err := b.resolveDecapodBin()
	if err != nil {
		return nil, nil, errDecapodUnavailable
	}
	timeout := defaultDecapodTimeout
	if b.opts.RequestTimeout > 0 && b.opts.RequestTimeout < timeout {
		timeout = b.opts.RequestTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var cmd *exec.Cmd
	if b.opts.CommandBuilder != nil {
		cmd = b.opts.CommandBuilder(bin, args)
	} else {
		cmd = exec.CommandContext(runCtx, bin, args...)
	}
	if strings.TrimSpace(dir) != "" {
		cmd.Dir = dir
	}

	rawEnv := cmd.Env
	if len(rawEnv) == 0 {
		rawEnv = os.Environ()
	}
	env := make([]string, 0, len(rawEnv)+2)
	for _, entry := range rawEnv {
		if strings.HasPrefix(entry, "DECAPOD_CLAIM_AUTORUN=") || strings.HasPrefix(entry, "DECAPOD_HEADLESS=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "DECAPOD_CLAIM_AUTORUN=0", "DECAPOD_HEADLESS=1")
	cmd.Env = env

	stdout := &boundedBuffer{max: maxDecapodStdoutBytes}
	stderr := &boundedBuffer{max: maxDecapodStderrBytes}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	runErr := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), runErr
}

func hasStrictJSONContentType(r *http.Request) bool {
	ct := strings.TrimSpace(r.Header.Get("Content-Type"))
	if ct == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(ct)
	return err == nil && strings.EqualFold(mediaType, "application/json")
}

func scrubCLIErrorText(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = cliBearerRe.ReplaceAllString(s, "Bearer [REDACTED]")
	s = cliSecretKVRe.ReplaceAllString(s, "[REDACTED]")
	s = cliJWTRe.ReplaceAllString(s, "[REDACTED]")
	s = cliPrefixedKeyRe.ReplaceAllString(s, "[REDACTED]")
	if utf8.RuneCountInString(s) > 600 {
		runes := []rune(s)
		s = string(runes[:600]) + "..."
	}
	return s
}

type decapodCLIErrorInfo struct {
	HTTPStatus  int
	Code        string
	Message     string
	OperationID string
}

func parseDecapodCLIError(stdout, stderr []byte, runErr error, backend BackendMetadata) decapodCLIErrorInfo {
	info := decapodCLIErrorInfo{
		HTTPStatus: http.StatusBadGateway,
		Code:       "decapod_command_failed",
		Message:    "Decapod command failed.",
	}
	if errors.Is(runErr, errDecapodUnavailable) {
		info.HTTPStatus = http.StatusServiceUnavailable
		info.Code = "decapod_unavailable"
		info.Message = "Verified Decapod binary is unavailable."
		return info
	}
	if errors.Is(runErr, context.DeadlineExceeded) {
		info.HTTPStatus = http.StatusServiceUnavailable
		info.Code = "decapod_timeout"
		info.Message = "Decapod command timed out."
		return info
	}

	var parsed map[string]any
	for _, candidate := range [][]byte{bytes.TrimSpace(stdout), bytes.TrimSpace(stderr)} {
		if len(candidate) == 0 {
			continue
		}
		var obj map[string]any
		if json.Unmarshal(candidate, &obj) == nil && obj != nil {
			parsed = obj
			break
		}
	}

	if parsed != nil {
		if opID := extractStringField(parsed, "operation_id", "resumable_operation_id"); opID != "" {
			info.OperationID = opID
		} else if nested, ok := parsed["details"].(map[string]any); ok {
			info.OperationID = extractStringField(nested, "operation_id", "resumable_operation_id")
		}
		if code := extractStringField(parsed, "code", "error_code", "error"); code != "" && !strings.Contains(code, " ") {
			info.Code = strings.ToLower(code)
		}
		msg := extractStringField(parsed, "message", "error_message", "detail", "reason")
		if msg == "" {
			if errStr, ok := parsed["error"].(string); ok {
				msg = errStr
			}
		}
		if msg != "" {
			info.Message = scrubCLIErrorText(msg)
		}
	} else {
		combined := strings.TrimSpace(string(stderr))
		if combined == "" {
			combined = strings.TrimSpace(string(stdout))
		}
		if combined != "" {
			info.Message = scrubCLIErrorText(combined)
		}
	}

	low := strings.ToLower(info.Code + " " + info.Message)
	switch {
	case strings.Contains(low, "unauth") || strings.Contains(low, "not logged in") || strings.Contains(low, "login required") ||
		strings.Contains(low, "auth_required") || strings.Contains(low, "cloud_auth") || strings.Contains(low, "session") && strings.Contains(low, "missing"):
		info.HTTPStatus = http.StatusUnauthorized
		if info.Code == "decapod_command_failed" {
			info.Code = "decapod_auth_required"
		}
	case strings.Contains(low, "conflict") || strings.Contains(low, "already exists") || strings.Contains(low, "locked") || strings.Contains(low, "in_progress"):
		info.HTTPStatus = http.StatusConflict
	case strings.Contains(low, "invalid") || strings.Contains(low, "bad request") || strings.Contains(low, "validation"):
		info.HTTPStatus = http.StatusBadRequest
	case strings.Contains(low, "unavailable") || strings.Contains(low, "unreachable") || strings.Contains(low, "offline") ||
		strings.Contains(low, "network") || strings.Contains(low, "timeout") || strings.Contains(low, "connection refused") ||
		strings.Contains(low, "dns") || backend.IsCloud && info.OperationID != "":
		info.HTTPStatus = http.StatusServiceUnavailable
		if info.Code == "decapod_command_failed" && backend.IsCloud {
			info.Code = "cloud_backend_unavailable"
		}
	case backend.IsCloud:
		info.HTTPStatus = http.StatusServiceUnavailable
		if info.Code == "decapod_command_failed" {
			info.Code = "cloud_backend_error"
		}
	}

	if info.Message == "" {
		if backend.IsCloud {
			info.Message = "Decapod Cloud backend request failed; zero local SQLite fallback was attempted."
		} else {
			info.Message = "Decapod todo command failed."
		}
	}
	return info
}

func extractStringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func sanitizeSingleLineField(raw string, maxRunes int, fieldName string) (string, string) {
	if strings.ContainsRune(raw, 0) {
		return "", fmt.Sprintf("%s must not contain NUL bytes.", fieldName)
	}
	cleaned := strings.ReplaceAll(raw, "\r\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\r", " ")
	cleaned = strings.TrimSpace(cleaned)
	if utf8.RuneCountInString(cleaned) > maxRunes {
		return "", fmt.Sprintf("%s exceeds %d character limit.", fieldName, maxRunes)
	}
	return cleaned, ""
}

func sanitizeMultiLineField(raw string, maxRunes int, fieldName string) (string, string) {
	if strings.ContainsRune(raw, 0) {
		return "", fmt.Sprintf("%s must not contain NUL bytes.", fieldName)
	}
	cleaned := strings.ReplaceAll(raw, "\r\n", "\n")
	cleaned = strings.TrimSpace(cleaned)
	if utf8.RuneCountInString(cleaned) > maxRunes {
		return "", fmt.Sprintf("%s exceeds %d character limit.", fieldName, maxRunes)
	}
	return cleaned, ""
}

func parseTagsField(raw any) (string, string) {
	if raw == nil {
		return "", ""
	}
	switch v := raw.(type) {
	case string:
		return sanitizeSingleLineField(v, maxTodoTagsRunes, "tags")
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return "", "tags entries must be strings."
			}
			clean, errMsg := sanitizeSingleLineField(s, maxTodoMetaRunes, "tags")
			if errMsg != "" {
				return "", errMsg
			}
			if clean != "" {
				parts = append(parts, clean)
			}
		}
		return sanitizeSingleLineField(strings.Join(parts, ","), maxTodoTagsRunes, "tags")
	default:
		return "", "tags must be a comma-separated string or array of strings."
	}
}

func parseOneShotField(raw any) (bool, string) {
	if raw == nil {
		return false, ""
	}
	switch v := raw.(type) {
	case bool:
		return v, ""
	case float64:
		if v == 0 {
			return false, ""
		}
		if v == 1 {
			return true, ""
		}
		return false, "one_shot must be boolean or 0/1."
	default:
		return false, "one_shot must be boolean or 0/1."
	}
}

func enrichFromSelectionContext(sel map[string]any, refVal, scopeVal, descVal string) (string, string, string) {
	if len(sel) == 0 {
		return refVal, scopeVal, descVal
	}
	cleanMeta := func(keys ...string) string {
		for _, k := range keys {
			if raw, ok := sel[k].(string); ok {
				c, errMsg := sanitizeSingleLineField(raw, maxTodoMetaRunes, k)
				if errMsg == "" && c != "" {
					return c
				}
			}
		}
		return ""
	}

	compID := cleanMeta("component_id", "component", "short_id")
	filePath := cleanMeta("file_path", "path", "file")
	edgeKey := cleanMeta("edge_key", "edge")
	entityKind := cleanMeta("entity_kind", "kind", "finding_kind")
	entityID := cleanMeta("entity_id", "id", "finding_id")
	evidenceRef := cleanMeta("evidence_ref")
	label := cleanMeta("label", "title")
	rev := cleanMeta("accepted_rev", "revision", "rev", "head_sha")

	if compID == "" && entityID != "" && (entityKind == "component" || entityKind == "component_node" || entityKind == "module") {
		compID = entityID
	}

	if refVal == "" {
		switch {
		case evidenceRef != "":
			refVal = evidenceRef
		case filePath != "":
			refVal = "file:" + filePath
		case compID != "":
			refVal = "component:" + compID
		case edgeKey != "":
			refVal = "edge:" + edgeKey
		case entityID != "":
			if entityKind != "" {
				refVal = entityKind + ":" + entityID
			} else {
				refVal = entityID
			}
		}
		if utf8.RuneCountInString(refVal) > maxTodoMetaRunes {
			refVal = string([]rune(refVal)[:maxTodoMetaRunes])
		}
	}

	if scopeVal == "" {
		switch {
		case filePath != "":
			scopeVal = filePath
		case compID != "":
			scopeVal = compID
		}
		if utf8.RuneCountInString(scopeVal) > maxTodoScopeRunes {
			scopeVal = string([]rune(scopeVal)[:maxTodoScopeRunes])
		}
	}

	parts := make([]string, 0, 5)
	if compID != "" {
		parts = append(parts, "component="+compID)
	}
	if filePath != "" {
		parts = append(parts, "file="+filePath)
	}
	if edgeKey != "" {
		parts = append(parts, "edge="+edgeKey)
	}
	if label != "" && label != compID && label != filePath {
		parts = append(parts, "label="+label)
	}
	if rev != "" {
		parts = append(parts, "revision="+rev)
	}

	if len(parts) > 0 {
		ctxLine := "Amnion selection context: " + strings.Join(parts, ", ")
		if !strings.Contains(descVal, ctxLine) {
			candidate := ctxLine
			if descVal != "" {
				candidate = descVal + "\n\n" + ctxLine
			}
			if utf8.RuneCountInString(candidate) <= maxTodoDescriptionRunes {
				descVal = candidate
			}
		}
	}

	return refVal, scopeVal, descVal
}

func (b *Bridge) handleListTodos(w http.ResponseWriter, r *http.Request) {
	repoID, canonRoot, status, code, msg := b.resolveAllowedRepo(r.URL.Query().Get("repo"))
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}

	statusFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	if !allowedTodoListStatuses[statusFilter] {
		writeJSONError(w, http.StatusBadRequest, "invalid_status", "Status filter must be one of: open, in_progress, done, blocked, all.")
		return
	}

	backend := detectRepoBackend(canonRoot)
	if _, err := b.resolveDecapodBin(); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":                false,
			"repo_id":           repoID,
			"decapod_available": false,
			"backend":           backend,
			"todos":             []any{},
			"error":             "decapod_unavailable",
			"message":           "Verified Decapod binary is unavailable.",
		})
		return
	}

	args := []string{"todo", "list", "--format=json", "--headless"}
	if statusFilter != "" {
		args = append(args, "--status="+statusFilter)
	}

	stdout, stderr, runErr := b.runDecapod(r.Context(), canonRoot, args...)
	if runErr != nil {
		errInfo := parseDecapodCLIError(stdout, stderr, runErr, backend)
		resp := map[string]any{
			"ok":                false,
			"repo_id":           repoID,
			"decapod_available": true,
			"backend":           backend,
			"todos":             []any{},
			"error":             errInfo.Code,
			"message":           errInfo.Message,
		}
		if errInfo.OperationID != "" {
			resp["operation_id"] = errInfo.OperationID
		}
		writeJSON(w, errInfo.HTTPStatus, resp)
		return
	}

	todos, ok := parseDecapodTodoList(stdout)
	if !ok {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":                false,
			"repo_id":           repoID,
			"decapod_available": true,
			"backend":           backend,
			"todos":             []any{},
			"error":             "decapod_invalid_output",
			"message":           "Decapod todo list returned unreadable JSON.",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                true,
		"repo_id":           repoID,
		"decapod_available": true,
		"backend":           backend,
		"todos":             todos,
	})
}

func parseDecapodTodoList(raw []byte) ([]any, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return []any{}, true
	}
	var parsed any
	if err := json.Unmarshal(trimmed, &parsed); err != nil {
		return nil, false
	}
	switch v := parsed.(type) {
	case []any:
		return v, true
	case map[string]any:
		if items, ok := v["items"].([]any); ok {
			return items, true
		}
		if todos, ok := v["todos"].([]any); ok {
			return todos, true
		}
		return []any{}, true
	default:
		return nil, false
	}
}

func (b *Bridge) handleCreateTodo(w http.ResponseWriter, r *http.Request) {
	if !hasStrictJSONContentType(r) {
		writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json.")
		return
	}
	body, err := readJSONObject(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	rawRepo, _ := body["repo"].(string)
	if strings.TrimSpace(rawRepo) == "" {
		rawRepo = r.URL.Query().Get("repo")
	}
	repoID, canonRoot, status, code, msg := b.resolveAllowedRepo(rawRepo)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}

	rawTitle, _ := body["title"].(string)
	title, errMsg := sanitizeSingleLineField(rawTitle, maxTodoTitleRunes, "title")
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_title", errMsg)
		return
	}
	if title == "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_title", "Todo title is required.")
		return
	}

	rawDesc, _ := body["description"].(string)
	description, errMsg := sanitizeMultiLineField(rawDesc, maxTodoDescriptionRunes, "description")
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_description", errMsg)
		return
	}

	rawPriority, _ := body["priority"].(string)
	priority := strings.ToLower(strings.TrimSpace(rawPriority))
	if !allowedTodoPriorities[priority] {
		writeJSONError(w, http.StatusBadRequest, "invalid_priority", "Priority must be one of: critical, high, medium, low.")
		return
	}

	tags, errMsg := parseTagsField(body["tags"])
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_tags", errMsg)
		return
	}

	rawScope, _ := body["scope"].(string)
	scopeVal, errMsg := sanitizeSingleLineField(rawScope, maxTodoScopeRunes, "scope")
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_scope", errMsg)
		return
	}

	rawRef, _ := body["ref"].(string)
	refVal, errMsg := sanitizeSingleLineField(rawRef, maxTodoMetaRunes, "ref")
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_ref", errMsg)
		return
	}

	rawParent, _ := body["parent"].(string)
	parentVal, errMsg := sanitizeSingleLineField(rawParent, maxTodoMetaRunes, "parent")
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_parent", errMsg)
		return
	}

	rawDependsOn, _ := body["depends_on"].(string)
	dependsOnVal, errMsg := sanitizeSingleLineField(rawDependsOn, maxTodoScopeRunes, "depends_on")
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_depends_on", errMsg)
		return
	}

	rawBlocks, _ := body["blocks"].(string)
	blocksVal, errMsg := sanitizeSingleLineField(rawBlocks, maxTodoScopeRunes, "blocks")
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_blocks", errMsg)
		return
	}

	rawOwner, _ := body["owner"].(string)
	ownerVal, errMsg := sanitizeSingleLineField(rawOwner, maxTodoMetaRunes, "owner")
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_owner", errMsg)
		return
	}

	rawDue, _ := body["due"].(string)
	dueVal, errMsg := sanitizeSingleLineField(rawDue, maxTodoMetaRunes, "due")
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_due", errMsg)
		return
	}

	rawOpID, _ := body["operation_id"].(string)
	operationIDVal, errMsg := sanitizeSingleLineField(rawOpID, maxTodoMetaRunes, "operation_id")
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_operation_id", errMsg)
		return
	}

	oneShotVal, errMsg := parseOneShotField(body["one_shot"])
	if errMsg != "" {
		writeJSONError(w, http.StatusBadRequest, "invalid_one_shot", errMsg)
		return
	}

	if selCtx, ok := body["selection_context"].(map[string]any); ok && len(selCtx) > 0 {
		refVal, scopeVal, description = enrichFromSelectionContext(selCtx, refVal, scopeVal, description)
	}

	backend := detectRepoBackend(canonRoot)
	if _, err := b.resolveDecapodBin(); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":                false,
			"repo_id":           repoID,
			"decapod_available": false,
			"backend":           backend,
			"error":             "decapod_unavailable",
			"message":           "Verified Decapod binary is unavailable.",
		})
		return
	}

	args := []string{"todo", "add", "--format=json", "--headless"}
	if description != "" {
		args = append(args, "--description="+description)
	}
	if priority != "" {
		args = append(args, "--priority="+priority)
	}
	if tags != "" {
		args = append(args, "--tags="+tags)
	}
	if scopeVal != "" {
		args = append(args, "--scope="+scopeVal)
	}
	if refVal != "" {
		args = append(args, "--ref="+refVal)
	}
	if parentVal != "" {
		args = append(args, "--parent="+parentVal)
	}
	if dependsOnVal != "" {
		args = append(args, "--depends-on="+dependsOnVal)
	}
	if blocksVal != "" {
		args = append(args, "--blocks="+blocksVal)
	}
	if ownerVal != "" {
		args = append(args, "--owner="+ownerVal)
	}
	if dueVal != "" {
		args = append(args, "--due="+dueVal)
	}
	if oneShotVal {
		args = append(args, "--one-shot=1")
	}
	if operationIDVal != "" {
		args = append(args, "--operation-id="+operationIDVal)
	}

	args = append(args, "--", title)

	stdout, stderr, runErr := b.runDecapod(r.Context(), canonRoot, args...)
	if runErr != nil {
		errInfo := parseDecapodCLIError(stdout, stderr, runErr, backend)
		resp := map[string]any{
			"ok":      false,
			"repo_id": repoID,
			"backend": backend,
			"error":   errInfo.Code,
			"message": errInfo.Message,
		}
		if errInfo.OperationID != "" {
			resp["operation_id"] = errInfo.OperationID
		}
		writeJSON(w, errInfo.HTTPStatus, resp)
		return
	}

	var parsed map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(stdout), &parsed); err != nil || parsed == nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":      false,
			"repo_id": repoID,
			"backend": backend,
			"error":   "decapod_invalid_output",
			"message": "Decapod todo add returned unreadable JSON.",
		})
		return
	}

	var todoObj map[string]any
	if item, ok := parsed["item"].(map[string]any); ok && item != nil {
		todoObj = item
	} else if todo, ok := parsed["todo"].(map[string]any); ok && todo != nil {
		todoObj = todo
	}

	createdID := extractStringField(parsed, "id", "todo_id")
	if createdID == "" && todoObj != nil {
		createdID = extractStringField(todoObj, "id", "todo_id")
	}
	if createdID == "" {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":      false,
			"repo_id": repoID,
			"backend": backend,
			"error":   "decapod_invalid_output",
			"message": "Decapod todo add succeeded without returning a todo identifier.",
		})
		return
	}

	createdTitle := ""
	if todoObj != nil {
		createdTitle = extractStringField(todoObj, "title")
	}
	if createdTitle == "" {
		createdTitle = extractStringField(parsed, "title")
	}
	if createdTitle == "" {
		createdTitle = title
	}
	if todoObj == nil {
		todoObj = map[string]any{
			"id":       createdID,
			"title":    createdTitle,
			"status":   "open",
			"priority": priority,
		}
		if todoObj["priority"] == "" {
			todoObj["priority"] = "medium"
		}
	}

	resp := map[string]any{
		"ok":              true,
		"repo_id":         repoID,
		"backend":         backend,
		"id":              createdID,
		"title":           createdTitle,
		"todo":            todoObj,
		"agent_prompt":    fmt.Sprintf("Work on Decapod todo %s: %s", createdID, createdTitle),
		"handoff_command": fmt.Sprintf("decapod todo show %s", createdID),
	}
	if opID := extractStringField(parsed, "operation_id"); opID != "" {
		resp["operation_id"] = opID
	}

	if b.opts.OnTodoCreated != nil {
		b.opts.OnTodoCreated(repoID)
	}

	writeJSON(w, http.StatusCreated, resp)
}
