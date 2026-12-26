package server

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
	"github.com/DecapodLabs/darkmatter/internal/loopback"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/terminal"
	"github.com/DecapodLabs/darkmatter/internal/workstation"
)

const (
	WorkstationTokenHeader = "X-Darkmatter-Workstation-Token"
	WorkstationCookieName  = "dm_ws_epoch"
	wsTicketTTL            = 30 * time.Second
)

type wsTicketEntry struct {
	sessionID string
	epoch     uint64
	expiresAt time.Time
}

type activeWSConn struct {
	epoch uint64
	ws    *terminal.WSConn
}

type amnionProcessStatusProvider interface {
	ProcessStatus() amnionbridge.ProcessStatus
}

type serverResourceRefs struct {
	sceneCache    *sceneObservationCache
	govTrajCache  *govTrajectoryObservationCache
	activeSSE     *atomic.Int64
	maxSSE        int
	snapshotSlots chan struct{}
	maxSnaps      int
}

type workstationRuntime struct {
	sessionMu      sync.RWMutex
	sessionID      string
	sessionToken   string
	sessionEpoch   uint64
	revokedDigests map[[32]byte]struct{}
	cookieKey      [32]byte

	terminalMgr      *terminal.Manager
	repoResolver     ManifoldRepoResolver
	secretGate       *ZeroSecretGate
	journalStore     *workstation.JournalStore
	workloads        *workstation.WorkloadReconciler
	layerMgr         *workstation.ExecutionLayerManager
	hotCache         *workstation.BoundedCache
	eventBus         *workstation.EphemeralEventBus
	frictionLog      *workstation.FrictionLog
	amnionProc       amnionProcessStatusProvider
	resources        serverResourceRefs
	readOnly         bool
	explicitReadOnly bool
	airGapMode       bool
	remoteView       bool

	ticketMu sync.Mutex
	tickets  map[string]wsTicketEntry

	wsConnsMu sync.Mutex
	wsConns   map[*activeWSConn]struct{}
}

func newWorkstationRuntime(opts Options, refs serverResourceRefs, secretGate *ZeroSecretGate) *workstationRuntime {
	var raw [32]byte
	_, _ = rand.Read(raw[:])
	var sidRaw [12]byte
	_, _ = rand.Read(sidRaw[:])
	var cookieKey [32]byte
	_, _ = rand.Read(cookieKey[:])
	jStore := opts.WorkstationJournal
	if jStore == nil {
		jStore = workstation.NewJournalStore("")
	}
	wl := opts.WorkloadReconciler
	if wl == nil {
		wl = workstation.NewWorkloadReconciler()
	}
	lm := workstation.NewExecutionLayerManager("")
	wl.WithLayerManager(lm)
	if len(wl.List()) > 0 {
		// Reconcile previously persisted workload observations immediately on startup (#125).
		wl.Reconcile(opts.TerminalManager)
	}
	fLog := opts.FrictionLog
	if fLog == nil {
		fLog = workstation.NewFrictionLog("")
	}
	amnionProc, _ := opts.AmnionHandler.(amnionProcessStatusProvider)
	repoRes, _ := opts.Provider.(ManifoldRepoResolver)
	if secretGate == nil {
		secretGate = NewZeroSecretGate(opts.SecretGateCanaries)
	}
	return &workstationRuntime{
		sessionID:        "wss_" + hex.EncodeToString(sidRaw[:]),
		sessionToken:     hex.EncodeToString(raw[:]),
		sessionEpoch:     1,
		revokedDigests:   make(map[[32]byte]struct{}),
		cookieKey:        cookieKey,
		terminalMgr:      opts.TerminalManager,
		repoResolver:     repoRes,
		secretGate:       secretGate,
		journalStore:     jStore,
		workloads:        wl,
		layerMgr:         lm,
		hotCache:         workstation.NewBoundedCache(128, 8*1024*1024, 30*time.Second),
		eventBus:         workstation.NewEphemeralEventBus(64),
		frictionLog:      fLog,
		amnionProc:       amnionProc,
		resources:        refs,
		readOnly:         opts.ReadOnly || opts.TerminalManager == nil || !opts.TerminalManager.Enabled(),
		explicitReadOnly: opts.ReadOnly,
		airGapMode:       opts.AirGapMode,
		remoteView:       opts.RemoteView != nil && opts.RemoteView.Enabled(),
		tickets:          make(map[string]wsTicketEntry),
		wsConns:          make(map[*activeWSConn]struct{}),
	}
}

func (rt *workstationRuntime) epochCookieValue(epoch uint64, sid string) string {
	mac := hmac.New(sha256.New, rt.cookieKey[:])
	_, _ = fmt.Fprintf(mac, "%d:%s", epoch, sid)
	return fmt.Sprintf("%d.%s", epoch, hex.EncodeToString(mac.Sum(nil)[:16]))
}

func (rt *workstationRuntime) setSessionCookie(w http.ResponseWriter, epoch uint64, sid string) {
	http.SetCookie(w, &http.Cookie{
		Name:     WorkstationCookieName,
		Value:    rt.epochCookieValue(epoch, sid),
		Path:     "/api/v1/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

func (rt *workstationRuntime) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     WorkstationCookieName,
		Value:    "",
		Path:     "/api/v1/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

func (rt *workstationRuntime) currentSessionState() (token, sid string, epoch uint64) {
	rt.sessionMu.RLock()
	defer rt.sessionMu.RUnlock()
	return rt.sessionToken, rt.sessionID, rt.sessionEpoch
}

func (rt *workstationRuntime) ensureActiveSession() (token, sid string, epoch uint64) {
	rt.sessionMu.Lock()
	defer rt.sessionMu.Unlock()
	if rt.sessionToken == "" {
		var raw [32]byte
		_, _ = rand.Read(raw[:])
		var sidRaw [12]byte
		_, _ = rand.Read(sidRaw[:])
		rt.sessionEpoch++
		rt.sessionID = "wss_" + hex.EncodeToString(sidRaw[:])
		rt.sessionToken = hex.EncodeToString(raw[:])
	}
	return rt.sessionToken, rt.sessionID, rt.sessionEpoch
}

func (rt *workstationRuntime) rotateSession() (newToken, newSID string, prevEpoch, newEpoch uint64) {
	rt.sessionMu.Lock()
	prevEpoch = rt.sessionEpoch
	if rt.sessionToken != "" {
		rt.revokedDigests[sha256.Sum256([]byte(rt.sessionToken))] = struct{}{}
	}
	var raw [32]byte
	_, _ = rand.Read(raw[:])
	var sidRaw [12]byte
	_, _ = rand.Read(sidRaw[:])
	rt.sessionEpoch++
	newEpoch = rt.sessionEpoch
	rt.sessionID = "wss_" + hex.EncodeToString(sidRaw[:])
	rt.sessionToken = hex.EncodeToString(raw[:])
	newToken = rt.sessionToken
	newSID = rt.sessionID
	rt.sessionMu.Unlock()

	rt.invalidateTicketsBeforeEpoch(newEpoch)
	rt.closeWSConnsBeforeEpoch(newEpoch)
	return newToken, newSID, prevEpoch, newEpoch
}

func (rt *workstationRuntime) revokeSession() (revokedEpoch uint64) {
	rt.sessionMu.Lock()
	revokedEpoch = rt.sessionEpoch
	if rt.sessionToken != "" {
		rt.revokedDigests[sha256.Sum256([]byte(rt.sessionToken))] = struct{}{}
	}
	rt.sessionToken = ""
	rt.sessionEpoch++
	cutoff := rt.sessionEpoch
	rt.sessionMu.Unlock()

	rt.invalidateTicketsBeforeEpoch(cutoff)
	rt.closeWSConnsBeforeEpoch(cutoff)
	return revokedEpoch
}

func (rt *workstationRuntime) invalidateTicketsBeforeEpoch(minEpoch uint64) {
	rt.ticketMu.Lock()
	defer rt.ticketMu.Unlock()
	for k, v := range rt.tickets {
		if v.epoch < minEpoch {
			delete(rt.tickets, k)
		}
	}
}

func (rt *workstationRuntime) registerWSConn(epoch uint64, ws *terminal.WSConn) *activeWSConn {
	entry := &activeWSConn{epoch: epoch, ws: ws}
	rt.wsConnsMu.Lock()
	rt.wsConns[entry] = struct{}{}
	rt.wsConnsMu.Unlock()
	return entry
}

func (rt *workstationRuntime) unregisterWSConn(entry *activeWSConn) {
	if entry == nil {
		return
	}
	rt.wsConnsMu.Lock()
	delete(rt.wsConns, entry)
	rt.wsConnsMu.Unlock()
}

func (rt *workstationRuntime) closeWSConnsBeforeEpoch(minEpoch uint64) {
	rt.wsConnsMu.Lock()
	var toClose []*terminal.WSConn
	for entry := range rt.wsConns {
		if entry.epoch < minEpoch {
			toClose = append(toClose, entry.ws)
			delete(rt.wsConns, entry)
		}
	}
	rt.wsConnsMu.Unlock()
	for _, ws := range toClose {
		_ = ws.Close()
	}
}

func (rt *workstationRuntime) validateTokenDetailed(candidate string, r *http.Request) (ok bool, errCode, errMsg string, epoch uint64) {
	if rt == nil {
		return false, "workstation_token_required", "Valid local workstation session token required.", 0
	}
	cand := strings.TrimSpace(candidate)
	rt.sessionMu.RLock()
	activeToken := rt.sessionToken
	activeSID := rt.sessionID
	activeEpoch := rt.sessionEpoch
	var isRevoked bool
	if cand != "" {
		_, isRevoked = rt.revokedDigests[sha256.Sum256([]byte(cand))]
	}
	rt.sessionMu.RUnlock()

	if isRevoked {
		return false, "workstation_session_revoked", "Workstation session token has been rotated or revoked; re-authenticate on loopback.", 0
	}
	if activeToken == "" || cand == "" || subtle.ConstantTimeCompare([]byte(activeToken), []byte(cand)) != 1 {
		return false, "workstation_token_required", "Valid local workstation session token required.", 0
	}
	if r != nil {
		if c, err := r.Cookie(WorkstationCookieName); err == nil && strings.TrimSpace(c.Value) != "" {
			want := rt.epochCookieValue(activeEpoch, activeSID)
			if subtle.ConstantTimeCompare([]byte(want), []byte(strings.TrimSpace(c.Value))) != 1 {
				return false, "workstation_session_epoch_mismatch", "Stale or mismatched workstation session cookie rejected.", 0
			}
		}
	}
	return true, "", "", activeEpoch
}

func (rt *workstationRuntime) validToken(candidate string) bool {
	ok, _, _, _ := rt.validateTokenDetailed(candidate, nil)
	return ok
}

func (rt *workstationRuntime) mintWSTicket(sessionID string) string {
	var raw [24]byte
	_, _ = rand.Read(raw[:])
	ticket := hex.EncodeToString(raw[:])
	now := time.Now().UTC()
	_, _, epoch := rt.currentSessionState()

	rt.ticketMu.Lock()
	defer rt.ticketMu.Unlock()
	for k, v := range rt.tickets {
		if now.After(v.expiresAt) || v.epoch < epoch {
			delete(rt.tickets, k)
		}
	}
	rt.tickets[ticket] = wsTicketEntry{
		sessionID: sessionID,
		epoch:     epoch,
		expiresAt: now.Add(wsTicketTTL),
	}
	return ticket
}

func (rt *workstationRuntime) consumeWSTicket(ticket, sessionID string) (ok bool, epoch uint64, reason string) {
	t := strings.TrimSpace(ticket)
	if t == "" {
		return false, 0, "missing_ticket"
	}
	activeToken, _, curEpoch := rt.currentSessionState()
	if activeToken == "" {
		return false, 0, "workstation_session_revoked"
	}
	rt.ticketMu.Lock()
	defer rt.ticketMu.Unlock()
	entry, found := rt.tickets[t]
	if !found {
		return false, 0, "invalid_or_replayed_ticket"
	}
	delete(rt.tickets, t)
	if time.Now().UTC().After(entry.expiresAt) {
		return false, 0, "ticket_expired"
	}
	if entry.epoch != curEpoch {
		return false, 0, "workstation_session_revoked"
	}
	if entry.sessionID != sessionID {
		return false, 0, "ticket_session_mismatch"
	}
	return true, entry.epoch, ""
}

func (rt *workstationRuntime) enforceLocalAuth(w http.ResponseWriter, r *http.Request, requireToken bool) bool {
	if rt.remoteView {
		writeJSONError(w, http.StatusForbidden, "remote_view_forbidden", "Workstation local terminal and control surfaces are disabled in remote view.")
		return false
	}
	if reason := loopback.StrictMutationRejection(r); reason != "" {
		writeJSONError(w, http.StatusForbidden, "loopback_origin_required", reason)
		return false
	}
	if requireToken {
		ok, code, msg, _ := rt.validateTokenDetailed(r.Header.Get(WorkstationTokenHeader), r)
		if !ok {
			writeJSONError(w, http.StatusUnauthorized, code, msg)
			return false
		}
	}
	return true
}

func (rt *workstationRuntime) handleWorkstationSession(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/api/v1/workstation/session/rotate":
		if !rt.enforceLocalAuth(w, r, true) {
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/v1/workstation/session/rotate.")
			return
		}
		newToken, newSID, prevEpoch, newEpoch := rt.rotateSession()
		rt.setSessionCookie(w, newEpoch, newSID)
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":                     true,
			"schema_version":         "darkmatter.workstation_session.v1",
			"token":                  newToken,
			"session_id":             newSID,
			"session_epoch":          newEpoch,
			"previous_epoch":         prevEpoch,
			"previous_epoch_revoked": true,
		})
		return

	case "/api/v1/workstation/session/revoke":
		if !rt.enforceLocalAuth(w, r, true) {
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/v1/workstation/session/revoke.")
			return
		}
		revokedEpoch := rt.revokeSession()
		rt.clearSessionCookie(w)
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":              true,
			"revoked_epoch":   revokedEpoch,
			"session_revoked": true,
		})
		return
	}

	if r.Method == http.MethodDelete {
		if !rt.enforceLocalAuth(w, r, true) {
			return
		}
		revokedEpoch := rt.revokeSession()
		rt.clearSessionCookie(w)
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":              true,
			"revoked_epoch":   revokedEpoch,
			"session_revoked": true,
		})
		return
	}

	if !rt.enforceLocalAuth(w, r, false) {
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST, DELETE")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST or DELETE for /api/v1/workstation/session.")
		return
	}
	token, sid, epoch := rt.ensureActiveSession()
	rt.setSessionCookie(w, epoch, sid)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"schema_version": "darkmatter.workstation_session.v1",
		"token":          token,
		"session_id":     sid,
		"session_epoch":  epoch,
		"capabilities": map[string]any{
			"terminal_enabled":        rt.terminalMgr != nil && rt.terminalMgr.Enabled(),
			"read_only":               rt.readOnly,
			"air_gap":                 rt.airGapMode,
			"remote_view":             rt.remoteView,
			"surface_class_default":   terminal.SurfaceClassHumanShell,
			"authority_class_default": terminal.AuthorityClassLocalHumanInteractive,
			"governed_proof_capable":  false,
			"grants_governed_proof":   false,
			"terminal_emulator":       "@xterm/xterm@6.0.0",
			"escape_mediation_active": true,
		},
	})
}

func (rt *workstationRuntime) handleTerminalRoute(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	path := r.URL.Path

	// WebSocket upgrade path: /api/v1/terminal/sessions/{id}/ws
	if strings.HasPrefix(path, "/api/v1/terminal/sessions/") && strings.HasSuffix(path, "/ws") {
		rt.handleTerminalWS(w, r)
		return
	}

	if !rt.enforceLocalAuth(w, r, true) {
		return
	}
	if rt.terminalMgr == nil || !rt.terminalMgr.Enabled() {
		writeJSONError(w, http.StatusForbidden, "terminal_disabled", terminal.ErrTerminalDisabled.Error())
		return
	}

	if path == "/api/v1/terminal/sessions" {
		switch r.Method {
		case http.MethodGet:
			repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
			items := rt.terminalMgr.List(repoID, true)
			if items == nil {
				items = []terminal.SessionInfo{}
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"schema_version": terminal.SessionSchemaVersion,
				"sessions":       items,
				"active_count":   rt.terminalMgr.ActiveCount(),
			})
		case http.MethodPost:
			var req terminal.CreateRequest
			if err := json.NewDecoder(io.LimitReader(r.Body, 32*1024)).Decode(&req); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Invalid terminal creation payload.")
				return
			}
			sess, err := rt.terminalMgr.Create(req)
			if err != nil {
				status := http.StatusBadRequest
				code := "terminal_create_failed"
				switch {
				case errors.Is(err, terminal.ErrHumanShellProofForbidden):
					status = http.StatusForbidden
					code = "human_shell_cannot_mint_governed_proof"
				case errors.Is(err, terminal.ErrCustodyRequired):
					status = http.StatusForbidden
					code = "decapod_custody_required"
				case errors.Is(err, terminal.ErrTerminalDisabled), errors.Is(err, terminal.ErrRepoForbidden), errors.Is(err, terminal.ErrInvalidAuthority):
					status = http.StatusForbidden
					code = "terminal_forbidden"
				case errors.Is(err, terminal.ErrSessionLimit):
					status = http.StatusTooManyRequests
					code = "terminal_session_limit"
				case errors.Is(err, terminal.ErrInvalidWorkdir):
					status = http.StatusBadRequest
					code = "invalid_workdir"
				}
				writeJSONError(w, status, code, terminal.SanitizeDiagnosticText(err.Error(), 160))
				return
			}
			info := sess.Info(true)
			rt.eventBus.Publish("terminal_created", info.RepoID, info.SessionID)
			ticket := rt.mintWSTicket(info.SessionID)
			writeJSON(w, http.StatusCreated, map[string]any{
				"session":   info,
				"ws_ticket": ticket,
			})
		default:
			w.Header().Set("Allow", "GET, POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or POST.")
		}
		return
	}

	// Subpaths: /api/v1/terminal/sessions/{id}[/resize|/ticket]
	rest := strings.TrimPrefix(path, "/api/v1/terminal/sessions/")
	parts := strings.Split(rest, "/")
	if len(parts) == 0 || parts[0] == "" {
		writeJSONError(w, http.StatusNotFound, "not_found", "Unknown terminal endpoint.")
		return
	}
	sid := parts[0]

	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			sess, ok := rt.terminalMgr.Get(sid)
			if !ok {
				writeJSONError(w, http.StatusNotFound, "session_not_found", "Terminal session not found.")
				return
			}
			if !enforceTerminalSessionScope(w, r, sess) {
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"session": sess.Info(true)})
		case http.MethodDelete:
			if sess, ok := rt.terminalMgr.Get(sid); ok {
				if !enforceTerminalSessionScope(w, r, sess) {
					return
				}
			}
			if err := rt.terminalMgr.Terminate(sid, "user_requested_delete"); err != nil {
				if errors.Is(err, terminal.ErrSessionNotFound) {
					writeJSONError(w, http.StatusNotFound, "session_not_found", "Terminal session not found.")
					return
				}
				writeJSONError(w, http.StatusInternalServerError, "terminate_failed", err.Error())
				return
			}
			rt.eventBus.Publish("terminal_terminated", "", sid)
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "session_id": sid, "state": terminal.StateTerminated})
		default:
			w.Header().Set("Allow", "GET, DELETE")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or DELETE.")
		}
		return
	}

	if len(parts) == 2 && (parts[1] == "claim-proof" || parts[1] == "mint-proof") {
		writeJSONError(w, http.StatusForbidden, "human_shell_cannot_mint_governed_proof", "Interactive terminal PTY shells are non-governed and cannot mint Decapod proof or claim execution admission.")
		return
	}

	if len(parts) == 2 && parts[1] == "resize" && r.Method == http.MethodPost {
		sess, ok := rt.terminalMgr.Get(sid)
		if !ok {
			writeJSONError(w, http.StatusNotFound, "session_not_found", "Terminal session not found.")
			return
		}
		if !enforceTerminalSessionScope(w, r, sess) {
			return
		}
		var payload struct {
			Cols uint16 `json:"cols"`
			Rows uint16 `json:"rows"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&payload); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_resize", "Invalid resize body.")
			return
		}
		if err := sess.Resize(payload.Cols, payload.Rows); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "resize_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "session": sess.Info(false)})
		return
	}

	if len(parts) == 2 && parts[1] == "ticket" && r.Method == http.MethodPost {
		sess, ok := rt.terminalMgr.Get(sid)
		if !ok {
			writeJSONError(w, http.StatusNotFound, "session_not_found", "Terminal session not found.")
			return
		}
		if !enforceTerminalSessionScope(w, r, sess) {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"session_id": sid,
			"ws_ticket":  rt.mintWSTicket(sid),
		})
		return
	}

	writeJSONError(w, http.StatusNotFound, "not_found", "Unknown terminal endpoint.")
}

func (rt *workstationRuntime) handleTerminalWS(w http.ResponseWriter, r *http.Request) {
	// Strict loopback origin + Sec-Fetch-Site + explicit Origin presence for browser WebSockets (#121)
	if !rt.enforceLocalAuth(w, r, false) {
		return
	}
	if rt.terminalMgr == nil || !rt.terminalMgr.Enabled() {
		writeJSONError(w, http.StatusForbidden, "terminal_disabled", terminal.ErrTerminalDisabled.Error())
		return
	}
	// Require either valid header token or single-use WS ticket bound to the exact session ID
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/terminal/sessions/")
	sid := strings.TrimSuffix(rest, "/ws")
	if sid == "" || strings.ContainsRune(sid, '/') {
		writeJSONError(w, http.StatusNotFound, "session_not_found", "Invalid session path.")
		return
	}
	// Browser WebSocket connections MUST present a same-origin loopback Origin header (no cross-origin WS!)
	originHeaders := r.Header.Values("Origin")
	tokHeader := r.Header.Get(WorkstationTokenHeader)
	tokOK, tokErrCode, tokErrMsg, tokEpoch := rt.validateTokenDetailed(tokHeader, r)
	if len(originHeaders) == 0 {
		// Allow non-browser local clients only if carrying the explicit active workstation header token
		if !tokOK {
			writeJSONError(w, http.StatusForbidden, "websocket_origin_required", "WebSocket origin or valid workstation session token header required.")
			return
		}
	}
	var boundEpoch uint64
	if tokOK {
		boundEpoch = tokEpoch
	} else {
		ticket := r.URL.Query().Get("ticket")
		tOK, tEpoch, tReason := rt.consumeWSTicket(ticket, sid)
		if !tOK {
			code := "websocket_unauthorized"
			msg := "Valid workstation token or single-use WebSocket ticket required."
			if tokErrCode == "workstation_session_revoked" || tReason == "workstation_session_revoked" {
				code = "workstation_session_revoked"
				msg = "Workstation session token or WebSocket ticket belongs to a rotated or revoked session epoch."
			} else if tokErrCode == "workstation_session_epoch_mismatch" {
				code = tokErrCode
				msg = tokErrMsg
			}
			writeJSONError(w, http.StatusUnauthorized, code, msg)
			return
		}
		boundEpoch = tEpoch
	}

	sess, ok := rt.terminalMgr.Get(sid)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "session_not_found", "Terminal session not found.")
		return
	}
	if !enforceTerminalSessionScope(w, r, sess) {
		return
	}

	ws, err := terminal.UpgradeWebSocket(w, r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "websocket_upgrade_failed", err.Error())
		return
	}
	wsEntry := rt.registerWSConn(boundEpoch, ws)
	defer func() {
		rt.unregisterWSConn(wsEntry)
		_ = ws.Close()
	}()

	sub, replay := sess.Subscribe()
	defer sess.Unsubscribe(sub)

	if len(replay) > 0 {
		if err := ws.WriteBinary(replay); err != nil {
			return
		}
	}

	connDone := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-connDone:
				return
			case chunk := <-sub.C():
				if err := ws.WriteBinary(chunk); err != nil {
					return
				}
			case <-sub.Done():
				statusBytes, _ := json.Marshal(map[string]any{
					"type":    "session_closed",
					"session": sess.Info(false),
				})
				_ = ws.WriteText(statusBytes)
				return
			}
		}
	}()
	// Ensure the writer goroutine exits deterministically on UI detach/disconnect
	// without killing or disrupting the persistent backend PTY session (#124).
	defer func() {
		close(connDone)
		_ = ws.Close()
		<-done
	}()

	for {
		op, payload, err := ws.ReadMessage()
		if err != nil {
			return
		}
		if op == 0x1 {
			// JSON control message: { "type": "resize", "cols": N, "rows": M },
			// { "type": "input", "data": "..." }, or { "type": "paste", "data": "...", "bracketed": true }
			var msg struct {
				Type      string `json:"type"`
				Data      string `json:"data"`
				Bracketed bool   `json:"bracketed"`
				Cols      uint16 `json:"cols"`
				Rows      uint16 `json:"rows"`
			}
			if json.Unmarshal(payload, &msg) == nil && msg.Type != "" {
				switch msg.Type {
				case "resize":
					_ = sess.Resize(msg.Cols, msg.Rows)
				case "input":
					_ = sess.WriteInput([]byte(msg.Data))
				case "paste":
					_, _ = sess.WritePaste(msg.Data, msg.Bracketed)
				}
				continue
			}
		}
		_ = sess.WriteInput(payload)
	}
}

func enforceTerminalSessionScope(w http.ResponseWriter, r *http.Request, sess *terminal.Session) bool {
	if sess == nil {
		return true
	}
	info := sess.Info(false)
	if reqRepo := strings.TrimSpace(r.URL.Query().Get("repo")); reqRepo != "" && reqRepo != info.RepoID {
		writeJSONError(w, http.StatusForbidden, "session_scope_mismatch", terminal.ErrSessionScopeMismatch.Error())
		return false
	}
	if reqUser := strings.TrimSpace(r.URL.Query().Get("user_id")); reqUser != "" && reqUser != info.UserID {
		writeJSONError(w, http.StatusForbidden, "session_scope_mismatch", terminal.ErrSessionScopeMismatch.Error())
		return false
	}
	return true
}

func (rt *workstationRuntime) validateCanonicalRepoRoot(rawPath, repoID string) (string, int, string, string) {
	cleaned := strings.TrimSpace(rawPath)
	if cleaned == "" {
		return "", http.StatusOK, "", ""
	}
	if strings.ContainsRune(cleaned, '\x00') {
		return "", http.StatusBadRequest, "invalid_repo_root", "Repository path contains invalid NUL bytes."
	}
	for _, seg := range strings.Split(filepath.ToSlash(cleaned), "/") {
		if seg == ".." {
			return "", http.StatusBadRequest, "invalid_repo_root", "Path traversal ('..') is not permitted in repository root."
		}
	}
	abs, err := filepath.Abs(cleaned)
	if err != nil {
		return "", http.StatusBadRequest, "invalid_repo_root", "Unable to resolve repository root."
	}
	eval, evalErr := filepath.EvalSymlinks(abs)
	// Reject explicit symlink escapes when repoResolver knows the authorized repositories
	if rt.repoResolver != nil {
		if evalErr != nil {
			return "", http.StatusForbidden, "repo_root_escape_denied", "Repository root could not be canonicalized inside an authorized repository."
		}
		if strings.TrimSpace(repoID) != "" {
			rawRoot, ok := rt.repoResolver.ResolveRepoRoot(strings.TrimSpace(repoID))
			if !ok {
				return "", http.StatusForbidden, "repo_root_escape_denied", "Requested repository is not registered."
			}
			canonReg, err := filepath.EvalSymlinks(rawRoot)
			if err != nil {
				return "", http.StatusForbidden, "repo_root_escape_denied", "Registered repository root is unreadable."
			}
			if eval != canonReg {
				return "", http.StatusForbidden, "repo_root_escape_denied", "Canonical repository root does not match the registered repository boundary."
			}
			return eval, http.StatusOK, "", ""
		}
		matched := false
		for _, target := range rt.repoResolver.ListRepoRoots() {
			if canonReg, err := filepath.EvalSymlinks(target.RepoRoot); err == nil && eval == canonReg {
				matched = true
				break
			}
		}
		if !matched {
			return "", http.StatusForbidden, "repo_root_escape_denied", "Repository root is outside registered canonical repositories."
		}
		return eval, http.StatusOK, "", ""
	}
	if evalErr == nil {
		return eval, http.StatusOK, "", ""
	}
	return abs, http.StatusOK, "", ""
}

func (rt *workstationRuntime) handleWorkstationRoute(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	switch {
	case r.URL.Path == "/api/v1/workstation/session" ||
		r.URL.Path == "/api/v1/workstation/session/rotate" ||
		r.URL.Path == "/api/v1/workstation/session/revoke":
		rt.handleWorkstationSession(w, r)
	case r.URL.Path == "/api/v1/workstation/journal":
		rt.secretGate.ServeGated(w, r, rt.handleJournal)
	case r.URL.Path == "/api/v1/workstation/workloads" || strings.HasPrefix(r.URL.Path, "/api/v1/workstation/workloads/"):
		rt.secretGate.ServeGated(w, r, rt.handleWorkloads)
	case r.URL.Path == "/api/v1/workstation/resources":
		rt.secretGate.ServeGated(w, r, rt.handleResources)
	case r.URL.Path == "/api/v1/workstation/runtime-adapters":
		rt.secretGate.ServeGated(w, r, rt.handleRuntimeAdapters)
	case r.URL.Path == "/api/v1/workstation/friction":
		rt.secretGate.ServeGated(w, r, rt.handleFriction)
	case r.URL.Path == "/api/v1/workstation/browser/evaluate-url":
		rt.secretGate.ServeGated(w, r, rt.handleBrowserEvaluateURL)
	default:
		writeJSONError(w, http.StatusNotFound, "not_found", "Unknown workstation endpoint.")
	}
}

func (rt *workstationRuntime) handleBrowserEvaluateURL(w http.ResponseWriter, r *http.Request) {
	if !rt.enforceLocalAuth(w, r, true) {
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/v1/workstation/browser/evaluate-url.")
		return
	}
	var req struct {
		Mode                     string `json:"mode,omitempty"` // navigate | redirect | popup | download
		URL                      string `json:"url"`
		FromURL                  string `json:"from_url,omitempty"`
		UserGesture              bool   `json:"user_gesture,omitempty"`
		ContentDisposition       string `json:"content_disposition,omitempty"`
		MimeType                 string `json:"mime_type,omitempty"`
		AllowedLocalPreviewPorts []int  `json:"allowed_local_preview_ports,omitempty"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16*1024)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Invalid browser URL policy request.")
		return
	}
	dmPort := 0
	if _, portStr, err := net.SplitHostPort(r.Host); err == nil {
		if p, pErr := strconv.Atoi(portStr); pErr == nil && p > 0 {
			dmPort = p
		}
	}
	opts := workstation.URLPolicyOptions{
		DarkmatterLoopbackPort:   dmPort,
		AllowedLocalPreviewPorts: req.AllowedLocalPreviewPorts,
	}
	var decision workstation.URLPolicyDecision
	switch strings.ToLower(strings.TrimSpace(req.Mode)) {
	case "redirect":
		decision = workstation.EvaluateRedirect(req.FromURL, req.URL, opts)
	case "popup":
		decision = workstation.EvaluatePopup(req.URL, req.UserGesture, opts)
	case "download":
		decision = workstation.EvaluateDownload(req.URL, req.ContentDisposition, req.MimeType, opts)
	default:
		decision = workstation.EvaluateExternalURL(req.URL, opts)
	}
	if !decision.Allowed {
		writeJSON(w, http.StatusForbidden, map[string]any{
			"error":    "browser_navigation_denied",
			"decision": decision,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"decision": decision,
	})
}

func (rt *workstationRuntime) handleJournal(w http.ResponseWriter, r *http.Request) {
	if !rt.enforceLocalAuth(w, r, true) {
		return
	}
	if rt.explicitReadOnly && r.Method != http.MethodGet {
		writeJSONError(w, http.StatusForbidden, "read_only_mode", "Workspace journal mutations are disabled in --read-only mode.")
		return
	}
	switch r.Method {
	case http.MethodGet:
		rawRoot := strings.TrimSpace(r.URL.Query().Get("repo_root"))
		canonRoot, stCode, eCode, eMsg := rt.validateCanonicalRepoRoot(rawRoot, "")
		if stCode != http.StatusOK {
			writeJSONError(w, stCode, eCode, eMsg)
			return
		}
		scope := workstation.JournalScope{
			LocalUserID:       strings.TrimSpace(r.URL.Query().Get("user_id")),
			AccountID:         strings.TrimSpace(r.URL.Query().Get("account_id")),
			CanonicalRepoRoot: canonRoot,
			TemporaryView:     strings.EqualFold(r.URL.Query().Get("temporary"), "true"),
		}
		snap, status, err := rt.journalStore.LoadAndReconcile(scope, rt.terminalMgr)
		if err != nil {
			code := http.StatusBadRequest
			if errors.Is(err, workstation.ErrJournalTemporaryDenied) {
				code = http.StatusForbidden
			}
			writeJSONError(w, code, status, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": status, "journal": snap})
	case http.MethodPut, http.MethodPost:
		var snap workstation.WorkspaceJournalSnapshot
		if err := json.NewDecoder(io.LimitReader(r.Body, 512*1024)).Decode(&snap); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_journal_body", "Invalid workspace journal JSON.")
			return
		}
		canonRoot, stCode, eCode, eMsg := rt.validateCanonicalRepoRoot(snap.Scope.CanonicalRepoRoot, snap.SelectedRepoID)
		if stCode != http.StatusOK {
			writeJSONError(w, stCode, eCode, eMsg)
			return
		}
		snap.Scope.CanonicalRepoRoot = canonRoot
		saved, err := rt.journalStore.Save(snap)
		if err != nil {
			code := http.StatusBadRequest
			if errors.Is(err, workstation.ErrJournalTemporaryDenied) {
				code = http.StatusForbidden
			}
			writeJSONError(w, code, "journal_save_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "journal": saved})
	case http.MethodDelete:
		rawRoot := strings.TrimSpace(r.URL.Query().Get("repo_root"))
		canonRoot, stCode, eCode, eMsg := rt.validateCanonicalRepoRoot(rawRoot, "")
		if stCode != http.StatusOK {
			writeJSONError(w, stCode, eCode, eMsg)
			return
		}
		scope := workstation.JournalScope{
			LocalUserID:       strings.TrimSpace(r.URL.Query().Get("user_id")),
			AccountID:         strings.TrimSpace(r.URL.Query().Get("account_id")),
			CanonicalRepoRoot: canonRoot,
		}
		if err := rt.journalStore.ResetScope(scope); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "journal_reset_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "status": "reset"})
	default:
		w.Header().Set("Allow", "GET, PUT, POST, DELETE")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET, PUT, POST, or DELETE.")
	}
}

func (rt *workstationRuntime) handleWorkloads(w http.ResponseWriter, r *http.Request) {
	if !rt.enforceLocalAuth(w, r, true) {
		return
	}
	if rt.explicitReadOnly {
		writeJSONError(w, http.StatusForbidden, "read_only_mode", "Workstation workload control and enumeration are disabled in --read-only mode.")
		return
	}
	if r.URL.Path == "/api/v1/workstation/workloads" {
		switch r.Method {
		case http.MethodGet:
			list, recSummary := rt.workloads.ReconcileDetailed(rt.terminalMgr)
			if repoFilter := strings.TrimSpace(r.URL.Query().Get("repo")); repoFilter != "" {
				filtered := make([]workstation.WorkloadStatus, 0, len(list))
				for _, item := range list {
					if item.Spec.RepoID == repoFilter {
						filtered = append(filtered, item)
					}
				}
				list = filtered
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"schema_version":                workstation.WorkloadSchemaVersion,
				"workloads":                     list,
				"summary":                       workstation.SummarizeWorkloads(list),
				"reconciliation":                recSummary,
				"grants_authority":              false,
				"establishes_verified_complete": false,
				"local_scheduler_created":       false,
				"local_lease_authority_created": false,
			})
		case http.MethodPost:
			rawBody, readErr := io.ReadAll(io.LimitReader(r.Body, 32*1024))
			if readErr != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_workload_body", "Invalid workload spec.")
				return
			}
			var rawFields map[string]any
			if err := json.Unmarshal(rawBody, &rawFields); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_workload_body", "Invalid workload spec.")
				return
			}
			if b, ok := rawFields["grants_authority"].(bool); ok && b {
				writeJSONError(w, http.StatusForbidden, "governed_proof_escalation_denied", "Workloads cannot claim governance authority.")
				return
			}
			if b, ok := rawFields["establishes_verified_completion"].(bool); ok && b {
				writeJSONError(w, http.StatusForbidden, "governed_proof_escalation_denied", "Workloads cannot mint governed completion proof.")
				return
			}
			var spec workstation.WorkloadSpec
			if err := json.Unmarshal(rawBody, &spec); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_workload_body", "Invalid workload spec.")
				return
			}
			if spec.CanonicalRepoRoot != "" {
				canonRoot, stCode, eCode, eMsg := rt.validateCanonicalRepoRoot(spec.CanonicalRepoRoot, spec.RepoID)
				if stCode != http.StatusOK {
					writeJSONError(w, stCode, eCode, eMsg)
					return
				}
				spec.CanonicalRepoRoot = canonRoot
			}
			requestedAdapter := strings.TrimSpace(spec.RequestedAdapter)
			if requestedAdapter == "" {
				if strings.EqualFold(spec.Kind, "managed_agent") {
					requestedAdapter = workstation.AdapterOCIConfined
				} else {
					requestedAdapter = workstation.AdapterHostProcess
				}
				spec.RequestedAdapter = requestedAdapter
			}
			inv := workstation.InventoryRuntimeAdapters()
			decision := workstation.EvaluateAdapterAdmission(requestedAdapter, inv)
			if !decision.Admitted || decision.FallbackOccurred {
				writeJSON(w, http.StatusForbidden, map[string]any{
					"error":             "isolation_boundary_denied",
					"message":           "Requested execution isolation profile is unavailable; refusing silent downgrade to weaker isolation.",
					"admission":         decision,
					"fallback_occurred": false,
				})
				return
			}
			if strings.EqualFold(spec.Kind, "managed_agent") {
				if spec.SessionID != "" && rt.terminalMgr != nil {
					if sess, ok := rt.terminalMgr.Get(spec.SessionID); ok && sess.Info(false).SurfaceClass == terminal.SurfaceClassHumanShell {
						writeJSONError(w, http.StatusForbidden, "human_shell_cannot_escalate_to_managed_agent", "Ordinary human shell PTY sessions cannot be promoted to managed_agent execution.")
						return
					}
				}
				if strings.TrimSpace(spec.TaskID) == "" || strings.TrimSpace(spec.AuthorityRef) == "" {
					writeJSONError(w, http.StatusForbidden, "decapod_custody_required", "managed_agent workloads require an explicit Decapod task_id and authority_ref.")
					return
				}
			}
			st, err := rt.workloads.RegisterWithAdmission(spec, decision)
			if err != nil {
				status := http.StatusBadRequest
				code := "workload_register_failed"
				switch {
				case errors.Is(err, workstation.ErrWorkloadIdentityConflict):
					status = http.StatusConflict
					code = "workload_identity_conflict"
				case errors.Is(err, workstation.ErrWorkloadCapacityExhausted):
					status = http.StatusTooManyRequests
					code = "workload_capacity_exhausted"
				case errors.Is(err, workstation.ErrWorkloadAuthorityDenied):
					status = http.StatusForbidden
					code = "workload_authority_denied"
				case errors.Is(err, workstation.ErrWorkloadRulePaused):
					status = http.StatusConflict
					code = "workload_rule_paused"
				}
				writeJSONError(w, status, code, terminal.SanitizeDiagnosticText(err.Error(), 160))
				return
			}
			if st.Spec.SessionID != "" && rt.terminalMgr != nil {
				if bound, ok := rt.workloads.BindSessionProcess(st.Spec.WorkloadID, rt.terminalMgr); ok {
					st = bound
				}
			}
			rt.eventBus.Publish("workload_registered", st.Spec.RepoID, st.Spec.WorkloadID)
			writeJSON(w, http.StatusCreated, map[string]any{
				"workload":                      st,
				"admission":                     decision,
				"grants_authority":              false,
				"establishes_verified_complete": false,
			})
		default:
			w.Header().Set("Allow", "GET, POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or POST.")
		}
		return
	}

	if r.URL.Path == "/api/v1/workstation/workloads/reconcile" {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for /api/v1/workstation/workloads/reconcile.")
			return
		}
		list, recSummary := rt.workloads.ReconcileDetailed(rt.terminalMgr)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":                            true,
			"schema_version":                workstation.WorkloadSchemaVersion,
			"reconciliation":                recSummary,
			"summary":                       workstation.SummarizeWorkloads(list),
			"workloads":                     list,
			"grants_authority":              false,
			"establishes_verified_complete": false,
			"local_scheduler_created":       false,
			"local_lease_authority_created": false,
		})
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/workstation/workloads/")
	parts := strings.Split(rest, "/")
	if len(parts) == 0 || parts[0] == "" {
		writeJSONError(w, http.StatusNotFound, "not_found", "Unknown workload endpoint.")
		return
	}
	wid := parts[0]

	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			rt.workloads.Reconcile(rt.terminalMgr)
			st, ok := rt.workloads.Get(wid)
			if !ok {
				writeJSONError(w, http.StatusNotFound, "workload_not_found", "Workload not found.")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"workload":                      st,
				"grants_authority":              false,
				"establishes_verified_complete": false,
			})
		case http.MethodDelete:
			var body struct {
				RepoID string `json:"repo_id"`
				Reason string `json:"reason"`
			}
			if r.Body != nil {
				_ = json.NewDecoder(io.LimitReader(r.Body, 8*1024)).Decode(&body)
			}
			if body.RepoID == "" {
				body.RepoID = strings.TrimSpace(r.URL.Query().Get("repo"))
			}
			if body.Reason == "" {
				body.Reason = "user_canceled"
			}
			st, err := rt.workloads.CancelScoped(wid, body.RepoID, body.Reason, rt.terminalMgr)
			if err != nil {
				if errors.Is(err, workstation.ErrWorkloadNotFound) {
					writeJSONError(w, http.StatusNotFound, "workload_not_found", "Workload not found.")
					return
				}
				if errors.Is(err, workstation.ErrWorkloadScopeMismatch) {
					writeJSONError(w, http.StatusForbidden, "workload_scope_mismatch", err.Error())
					return
				}
				writeJSONError(w, http.StatusBadRequest, "workload_cancel_failed", err.Error())
				return
			}
			rt.eventBus.Publish("workload_canceled", st.Spec.RepoID, st.Spec.WorkloadID)
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":                 true,
				"cleanup_verified":   st.CleanupVerified,
				"orphan_descendants": st.Resources.OrphanDescendants,
				"workload":           st,
			})
		default:
			w.Header().Set("Allow", "GET, DELETE")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or DELETE.")
		}
		return
	}

	if len(parts) == 2 && r.Method == http.MethodPost {
		action := parts[1]
		switch action {
		case "cancel":
			var body struct {
				RepoID string `json:"repo_id"`
				Reason string `json:"reason"`
			}
			if r.Body != nil {
				_ = json.NewDecoder(io.LimitReader(r.Body, 8*1024)).Decode(&body)
			}
			if body.Reason == "" {
				body.Reason = "user_canceled"
			}
			st, err := rt.workloads.CancelScoped(wid, body.RepoID, body.Reason, rt.terminalMgr)
			if err != nil {
				if errors.Is(err, workstation.ErrWorkloadNotFound) {
					writeJSONError(w, http.StatusNotFound, "workload_not_found", "Workload not found.")
					return
				}
				if errors.Is(err, workstation.ErrWorkloadScopeMismatch) {
					writeJSONError(w, http.StatusForbidden, "workload_scope_mismatch", err.Error())
					return
				}
				writeJSONError(w, http.StatusBadRequest, "workload_cancel_failed", err.Error())
				return
			}
			rt.eventBus.Publish("workload_canceled", st.Spec.RepoID, st.Spec.WorkloadID)
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":                 true,
				"cleanup_verified":   st.CleanupVerified,
				"orphan_descendants": st.Resources.OrphanDescendants,
				"workload":           st,
			})
			return

		case "revoke":
			st, ok := rt.workloads.RevokeAuthority(wid, rt.terminalMgr)
			if !ok {
				writeJSONError(w, http.StatusNotFound, "workload_not_found", "Workload not found.")
				return
			}
			rt.eventBus.Publish("workload_authority_revoked", st.Spec.RepoID, st.Spec.WorkloadID)
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":                 true,
				"cleanup_verified":   st.CleanupVerified,
				"orphan_descendants": st.Resources.OrphanDescendants,
				"workload":           st,
			})
			return

		case "events":
			var ev workstation.LifecycleEvent
			if err := json.NewDecoder(io.LimitReader(r.Body, 16*1024)).Decode(&ev); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_event_body", "Invalid lifecycle event JSON.")
				return
			}
			ev.WorkloadID = wid
			res := rt.workloads.ApplyEventDetailed(ev)
			if res.Reason == "workload_not_found" {
				writeJSONError(w, http.StatusNotFound, "workload_not_found", "Workload not found.")
				return
			}
			if res.Reason == "wrong_repository" {
				writeJSONError(w, http.StatusForbidden, "workload_scope_mismatch", "Lifecycle event repository does not match workload binding.")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"applied":  res.Applied,
				"reason":   res.Reason,
				"workload": res.Status,
			})
			return

		case "retry":
			var req workstation.RetryRequest
			if r.Body != nil {
				_ = json.NewDecoder(io.LimitReader(r.Body, 16*1024)).Decode(&req)
			}
			st, err := rt.workloads.RequestRetry(wid, req, rt.terminalMgr)
			if err != nil {
				switch {
				case errors.Is(err, workstation.ErrWorkloadNotFound):
					writeJSONError(w, http.StatusNotFound, "workload_not_found", "Workload not found.")
				case errors.Is(err, workstation.ErrWorkloadScopeMismatch):
					writeJSONError(w, http.StatusForbidden, "workload_scope_mismatch", err.Error())
				case errors.Is(err, workstation.ErrWorkloadRetryBlocked):
					writeJSON(w, http.StatusConflict, map[string]any{
						"error":                "workload_retry_blocked",
						"message":              err.Error(),
						"retry_allowed":        false,
						"retry_blocked_reason": st.RetryBlockedReason,
						"workload":             st,
					})
				default:
					writeJSONError(w, http.StatusBadRequest, "workload_retry_failed", err.Error())
				}
				return
			}
			rt.eventBus.Publish("workload_retried", st.Spec.RepoID, st.Spec.WorkloadID)
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "workload": st})
			return

		case "replace-worker":
			var req workstation.ReplaceWorkerRequest
			if err := json.NewDecoder(io.LimitReader(r.Body, 16*1024)).Decode(&req); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_replace_worker_body", "Invalid replace-worker payload.")
				return
			}
			st, err := rt.workloads.ReplaceWorker(wid, req, rt.terminalMgr)
			if err != nil {
				switch {
				case errors.Is(err, workstation.ErrWorkloadNotFound):
					writeJSONError(w, http.StatusNotFound, "workload_not_found", "Workload not found.")
				case errors.Is(err, workstation.ErrWorkloadScopeMismatch):
					writeJSONError(w, http.StatusForbidden, "workload_scope_mismatch", err.Error())
				case errors.Is(err, workstation.ErrWorkloadAuthorityDenied):
					writeJSONError(w, http.StatusForbidden, "workload_authority_denied", err.Error())
				case errors.Is(err, workstation.ErrWorkloadRulePaused):
					writeJSONError(w, http.StatusConflict, "workload_rule_paused", err.Error())
				default:
					writeJSONError(w, http.StatusBadRequest, "replace_worker_failed", err.Error())
				}
				return
			}
			rt.eventBus.Publish("workload_worker_replaced", st.Spec.RepoID, st.Spec.WorkloadID)
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "workload": st})
			return

		case "reap":
			var body struct {
				RepoID string `json:"repo_id"`
				Reason string `json:"reason"`
			}
			if r.Body != nil {
				_ = json.NewDecoder(io.LimitReader(r.Body, 8*1024)).Decode(&body)
			}
			rep, err := rt.workloads.ReapOrphan(wid, body.RepoID, body.Reason)
			if err != nil {
				switch {
				case errors.Is(err, workstation.ErrWorkloadNotFound):
					writeJSONError(w, http.StatusNotFound, "workload_not_found", "Workload not found.")
				case errors.Is(err, workstation.ErrWorkloadScopeMismatch):
					writeJSONError(w, http.StatusForbidden, "workload_scope_mismatch", err.Error())
				case errors.Is(err, workstation.ErrWorkloadProcessIdentityBad):
					writeJSON(w, http.StatusConflict, map[string]any{
						"error":              "process_identity_unverified",
						"message":            err.Error(),
						"reaped":             false,
						"reason":             rep.Reason,
						"orphan_descendants": rep.OrphanDescendants,
						"workload":           rep.Status,
					})
				default:
					writeJSONError(w, http.StatusInternalServerError, "orphan_reap_failed", err.Error())
				}
				return
			}
			rt.eventBus.Publish("workload_orphan_reaped", rep.Status.Spec.RepoID, rep.WorkloadID)
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":                 true,
				"reaped":             rep.Reaped,
				"reason":             rep.Reason,
				"orphan_descendants": rep.OrphanDescendants,
				"cleanup_verified":   rep.CleanupVerified,
				"workload":           rep.Status,
			})
			return
		}
	}
	writeJSONError(w, http.StatusNotFound, "not_found", "Unknown workload endpoint.")
}

func (rt *workstationRuntime) pruneExpiredWSTickets() int {
	now := time.Now().UTC()
	rt.ticketMu.Lock()
	defer rt.ticketMu.Unlock()
	removed := 0
	for k, v := range rt.tickets {
		if now.After(v.expiresAt) {
			delete(rt.tickets, k)
			removed++
		}
	}
	return removed
}

func countSelfOpenFDs() *int {
	for _, dir := range []string{"/dev/fd", "/proc/self/fd"} {
		entries, err := os.ReadDir(dir)
		if err == nil {
			// Subtract 1 for the directory handle opened by os.ReadDir itself.
			n := len(entries)
			if n > 0 {
				n--
			}
			return &n
		}
	}
	return nil
}

func (rt *workstationRuntime) handleResources(w http.ResponseWriter, r *http.Request) {
	if !rt.enforceLocalAuth(w, r, true) {
		return
	}
	if rt.explicitReadOnly {
		writeJSONError(w, http.StatusForbidden, "read_only_mode", "Local service and resource telemetry is disabled in --read-only mode.")
		return
	}
	var reclaimReport map[string]any
	if r.Method == http.MethodPost {
		hotEntries, hotBytes := rt.hotCache.Reclaim()
		sceneEntries, sceneWireEntries, sceneWireBytes := rt.resources.sceneCache.Flush()
		govTrajEntries := rt.resources.govTrajCache.Flush()
		eventBusRetained := rt.eventBus.Flush()
		manifold.ResetCodebaseCaches()
		manifold.ResetWorkspaceInspectCaches()
		exitedRemoved, exitedBytes := rt.terminalMgr.ReclaimExited(0)
		expiredTickets := rt.pruneExpiredWSTickets()
		rt.eventBus.Publish("resources_reclaimed", "", "explicit_reclaim")
		runtime.GC()
		reclaimReport = map[string]any{
			"hot_cache_entries_freed":        hotEntries,
			"hot_cache_bytes_freed":          hotBytes,
			"scene_cache_entries_freed":      sceneEntries,
			"scene_wire_entries_freed":       sceneWireEntries,
			"scene_wire_bytes_freed":         sceneWireBytes,
			"gov_trajectory_entries_freed":   govTrajEntries,
			"event_bus_retained_freed":       eventBusRetained,
			"exited_terminal_sessions_freed": exitedRemoved,
			"exited_scrollback_bytes_freed":  exitedBytes,
			"expired_ws_tickets_freed":       expiredTickets,
			"active_work_preserved":          true,
		}
	} else if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or POST.")
		return
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	termSnap := rt.terminalMgr.ResourceSnapshot(true)
	var pincherStatus amnionbridge.ProcessStatus
	if rt.amnionProc != nil {
		pincherStatus = rt.amnionProc.ProcessStatus()
	} else {
		pincherStatus = amnionbridge.ProcessStatus{SingleSharedSupervisor: true}
	}
	var sseActive int64
	if rt.resources.activeSSE != nil {
		sseActive = rt.resources.activeSSE.Load()
	}
	snapInflight := 0
	if rt.resources.snapshotSlots != nil {
		snapInflight = len(rt.resources.snapshotSlots)
	}
	rt.ticketMu.Lock()
	pendingTickets := len(rt.tickets)
	rt.ticketMu.Unlock()

	activeChildProcs := termSnap.ActiveProcessCount
	if pincherStatus.Running {
		activeChildProcs += pincherStatus.ProcessCount
	}

	payload := map[string]any{
		"schema_version":           "darkmatter.workstation_resources.v1",
		"pid":                      os.Getpid(),
		"goroutines":               runtime.NumGoroutine(),
		"open_fds":                 countSelfOpenFDs(),
		"heap_alloc_bytes":         m.HeapAlloc,
		"heap_inuse_bytes":         m.HeapInuse,
		"active_terminal_sessions": termSnap.ActiveSessions,
		"cache": rt.hotCache.Stats(),
		"caches": map[string]any{
			"hot_cache":                       rt.hotCache.Stats(),
			"scene_cache":                     rt.resources.sceneCache.Stats(),
			"gov_trajectory_cache":            rt.resources.govTrajCache.Stats(),
			"cache_is_authoritative":          false,
			"cache_outage_blocks_correctness": false,
			"no_duplicated_governance_store":  true,
		},
		"supervisor": map[string]any{
			"single_shared_supervisor": true,
			"active_child_processes":   activeChildProcs,
			"terminal":                 termSnap,
			"amnion_pincher":           pincherStatus,
		},
		"subscriptions": map[string]any{
			"sse_active_streams":      sseActive,
			"sse_max_streams":         rt.resources.maxSSE,
			"snapshot_inflight":       snapInflight,
			"snapshot_max_concurrent": rt.resources.maxSnaps,
			"pending_ws_tickets":      pendingTickets,
			"event_bus":               rt.eventBus.Stats(),
		},
		"workloads":             rt.workloads.Summary(),
		"active_work_preserved": true,
		"reclaimed":             r.Method == http.MethodPost,
	}
	if reclaimReport != nil {
		payload["reclaim_report"] = reclaimReport
	}
	writeJSON(w, http.StatusOK, payload)
}

func (rt *workstationRuntime) handleRuntimeAdapters(w http.ResponseWriter, r *http.Request) {
	if !rt.enforceLocalAuth(w, r, true) {
		return
	}
	if rt.explicitReadOnly {
		writeJSONError(w, http.StatusForbidden, "read_only_mode", "Local runtime adapter enumeration is disabled in --read-only mode.")
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET.")
		return
	}
	inv := workstation.InventoryRuntimeAdapters()
	writeJSON(w, http.StatusOK, map[string]any{
		"schema_version":     inv.SchemaVersion,
		"host_os":            inv.HostOS,
		"host_arch":          inv.HostArch,
		"adapters":           inv.Adapters,
		"layer_diagnostics":  rt.layerMgr.Diagnostics(),
		"admission_policy":   "fail_closed_no_downgrade",
		"fallback_to_weaker": false,
	})
}

func (rt *workstationRuntime) handleFriction(w http.ResponseWriter, r *http.Request) {
	if !rt.enforceLocalAuth(w, r, true) {
		return
	}
	if rt.explicitReadOnly && r.Method != http.MethodGet {
		writeJSONError(w, http.StatusForbidden, "read_only_mode", "Friction recording is disabled in --read-only mode.")
		return
	}
	switch r.Method {
	case http.MethodGet:
		items, err := rt.frictionLog.List()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "friction_read_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"schema_version":   workstation.FrictionSchemaVersion,
			"telemetry_upload": false,
			"entries":          items,
		})
	case http.MethodPost:
		var rec workstation.FrictionRecord
		if err := json.NewDecoder(io.LimitReader(r.Body, 32*1024)).Decode(&rec); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_friction_body", "Invalid friction payload.")
			return
		}
		saved, err := rt.frictionLog.Record(rec)
		if err != nil {
			code := http.StatusBadRequest
			if errors.Is(err, workstation.ErrFrictionConsentRequired) {
				code = http.StatusForbidden
			}
			writeJSONError(w, code, "friction_record_denied", err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"entry": saved})
	default:
		w.Header().Set("Allow", "GET, POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET or POST.")
	}
}
