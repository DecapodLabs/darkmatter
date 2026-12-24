package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const (
	sourceClassUnavailable  = "unavailable"
	sourceClassInaccessible = "inaccessible"
	sourceClassNotFound     = "not_found"
	sourceClassInvalidInput = "invalid_input"
	sourceClassPartial      = "partial"
)

var safeCorrelationIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{6,64}$`)

type sourceReadDiagnostic struct {
	Classification    string `json:"classification"`
	RequestClass      string `json:"request_class"`
	Repo              string `json:"repo,omitempty"`
	Ref               string `json:"ref,omitempty"`
	Resource          string `json:"resource,omitempty"`
	HTTPStatus        int    `json:"http_status"`
	CorrelationID     string `json:"correlation_id"`
	Retryable         bool   `json:"retryable"`
	ExistenceRedacted bool   `json:"existence_redacted,omitempty"`
}

func resolveRequestCorrelationID(r *http.Request) string {
	if r != nil {
		for _, hdr := range []string{"X-Darkmatter-Correlation-Id", "X-Request-Id"} {
			raw := strings.TrimSpace(r.Header.Get(hdr))
			if safeCorrelationIDPattern.MatchString(raw) {
				return raw
			}
		}
	}
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "dm-src-fallback"
	}
	return "dm-src-" + hex.EncodeToString(buf[:])
}

func attachSourceCorrelationHeader(w http.ResponseWriter, r *http.Request) string {
	corrID := ""
	if w != nil {
		corrID = strings.TrimSpace(w.Header().Get("X-Darkmatter-Correlation-Id"))
	}
	if corrID == "" {
		corrID = resolveRequestCorrelationID(r)
		if w != nil {
			w.Header().Set("X-Darkmatter-Correlation-Id", corrID)
		}
	}
	return corrID
}

func sourceRequestClassForPath(path string) string {
	switch path {
	case "/api/codebase/v1/source":
		return "source_file"
	case "/api/codebase/v1/git/tree":
		return "source_tree"
	case "/api/codebase/v1/diff":
		return "revision_compare"
	case "/api/codebase/v1/git/commit":
		return "git_commit"
	case "/api/codebase/v1/git/commits":
		return "git_commits"
	case "/api/codebase/v1/git/refs":
		return "git_refs"
	case "/api/codebase/v1/tracked-context":
		return "tracked_context"
	case "/api/codebase/v1/symbols":
		return "source_symbols"
	case "/api/codebase/v1/component-detail":
		return "component_detail"
	case "/api/codebase/v1/history":
		return "codebase_history"
	case "/api/codebase/v1/mesh":
		return "codebase_mesh"
	case "/api/codebase/v1/epochs":
		return "workspace_epochs"
	case "/api/codebase/v1/epoch":
		return "workspace_epoch"
	case "/api/sdlc/v1/observation", "/api/sdlc/v1/status", "/api/sdlc/v1/component":
		return "actions_runs"
	default:
		return ""
	}
}

func sanitizeDiagnosticToken(raw string, maxLen int) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.Contains(s, "..") || strings.HasPrefix(s, "/") || strings.HasPrefix(s, "\\") || strings.ContainsAny(s, "\x00\r\n") {
		return "[redacted]"
	}
	s = redactAuditString(s)
	if len(s) > maxLen {
		return s[:maxLen]
	}
	return s
}

func classifySourceReadStatus(status int, code string) (classification string, retryable bool) {
	c := strings.ToLower(strings.TrimSpace(code))
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return sourceClassInaccessible, false
	case http.StatusNotFound:
		if strings.Contains(c, "unavailable") {
			return sourceClassUnavailable, false
		}
		return sourceClassNotFound, false
	case http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity:
		return sourceClassInvalidInput, false
	case http.StatusRequestTimeout, http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return sourceClassUnavailable, true
	case http.StatusPartialContent:
		return sourceClassPartial, true
	default:
		if status >= 500 {
			return sourceClassUnavailable, true
		}
		if status >= 400 {
			return sourceClassInvalidInput, false
		}
		return sourceClassUnavailable, false
	}
}

func writeSourceReadError(w http.ResponseWriter, r *http.Request, status int, code, message, requestClass, repo, ref, resource string, existenceRedacted bool) {
	w.Header().Set("Cache-Control", "no-store")
	corrID := attachSourceCorrelationHeader(w, r)
	classification, retryable := classifySourceReadStatus(status, code)
	diag := sourceReadDiagnostic{
		Classification:    classification,
		RequestClass:      requestClass,
		HTTPStatus:        status,
		CorrelationID:     corrID,
		Retryable:         retryable,
		ExistenceRedacted: existenceRedacted,
	}
	if !existenceRedacted {
		diag.Repo = sanitizeDiagnosticToken(repo, 96)
		diag.Ref = sanitizeDiagnosticToken(ref, 64)
		diag.Resource = sanitizeDiagnosticToken(resource, 160)
	}
	writeJSON(w, status, map[string]any{
		"error":          code,
		"message":        message,
		"correlation_id": corrID,
		"diagnostic":     diag,
	})
}

func workspaceInspectErrorDiagnostic(w http.ResponseWriter, r *http.Request, err error, requestClass, repo, ref, resource, internalCode, internalMsg string) {
	switch {
	case errors.Is(err, context.DeadlineExceeded) || (r != nil && errors.Is(r.Context().Err(), context.DeadlineExceeded)):
		writeSourceReadError(w, r, http.StatusGatewayTimeout, "source_read_timeout", "Source read timed out before completing. Retry when available.", requestClass, repo, ref, resource, false)
	case errors.Is(err, manifold.ErrWorkspaceInvalidPath):
		writeSourceReadError(w, r, http.StatusBadRequest, "invalid_path", "Path must be a non-empty repository-relative path without '..'.", requestClass, repo, ref, resource, false)
	case errors.Is(err, manifold.ErrWorkspaceInvalidRev):
		writeSourceReadError(w, r, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.", requestClass, repo, ref, resource, false)
	case errors.Is(err, manifold.ErrWorkspaceInvalidSHA):
		writeSourceReadError(w, r, http.StatusBadRequest, "invalid_sha", "sha must be 7-40 lowercase hex characters.", requestClass, repo, ref, resource, false)
	case errors.Is(err, manifold.ErrWorkspaceAmbiguousRevision):
		writeSourceReadError(w, r, http.StatusConflict, "ambiguous_revision", "Revision abbreviation matches multiple commits. Provide a longer or full 40-hex SHA.", requestClass, repo, ref, resource, false)
	case errors.Is(err, manifold.ErrWorkspaceUnprocessable):
		writeSourceReadError(w, r, http.StatusUnprocessableEntity, "unprocessable_source_request", "Requested revision or resource could not be processed for this read class.", requestClass, repo, ref, resource, false)
	case errors.Is(err, manifold.ErrWorkspaceNotFound):
		writeSourceReadError(w, r, http.StatusNotFound, "not_found", "Requested object was not found at the selected revision.", requestClass, repo, ref, resource, false)
	default:
		writeSourceReadError(w, r, http.StatusInternalServerError, internalCode, internalMsg, requestClass, repo, ref, resource, false)
	}
}
