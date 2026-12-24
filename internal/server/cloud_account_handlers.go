package server

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/cloudaccount"
	"github.com/DecapodLabs/darkmatter/internal/loopback"
)

const (
	cloudAuthCallbackPath   = "/api/v1/cloud/auth/callback"
	cloudAccountAvatarPath  = "/api/v1/cloud/account/avatar"
	maxAvatarBytes          = 512 * 1024
	cloudAccountCallbackCSP = "default-src 'none'; style-src 'unsafe-inline'; img-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
)

type avatarCache struct {
	mu          sync.Mutex
	source      string
	contentType string
	body        []byte
	fetched     time.Time
}

var cloudAvatarCache avatarCache

// loopbackPort returns the listener port from a validated loopback Host header.
func loopbackPort(r *http.Request) (int, bool) {
	_, portRaw, err := net.SplitHostPort(r.Host)
	if err != nil {
		return 0, false
	}
	port, err := strconv.Atoi(portRaw)
	if err != nil || port < 1024 || port > 65535 {
		return 0, false
	}
	return port, true
}

func (c *CloudConnector) handleAccountLogin(w http.ResponseWriter, r *http.Request) {
	port, ok := loopbackPort(r)
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "unsupported_listener", "GitHub sign-in requires a loopback listener port between 1024 and 65535.")
		return
	}
	authURL, err := c.Account.StartLogin(r.Context(), port)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "unavailable",
			"notice": "Darkmatter Pro sign-in is unreachable right now. Check your connection and try again.",
		})
		return
	}
	opened := false
	if c.OpenExternalURL != nil {
		opened = c.OpenExternalURL(authURL) == nil
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "started",
		"authorize_url":  authURL,
		"opened_by_host": opened,
		"notice":         "Complete GitHub sign-in in your browser. Darkmatter updates automatically when you return.",
	})
}

func writeAccountCallbackPage(w http.ResponseWriter, status int, title, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", cloudAccountCallbackCSP)
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.WriteHeader(status)
	fmt.Fprintf(w, `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="dark light"><title>%s · Darkmatter</title>
<style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#070b13;color:#e8eff9;font:15px/1.5 -apple-system,BlinkMacSystemFont,"SF Pro Display",system-ui,sans-serif}
main{max-width:420px;padding:28px 30px;border:1px solid rgba(148,179,224,.26);border-radius:14px;background:rgba(12,18,31,.78)}
h1{margin:0 0 8px;font-size:17px;font-weight:600}p{margin:0;color:#8b9db8}
.mark{font-size:11px;letter-spacing:.18em;text-transform:uppercase;color:#45d3c5;margin-bottom:14px}</style></head>
<body><main><div class="mark">Darkmatter</div><h1>%s</h1><p>%s</p></main></body></html>`,
		html.EscapeString(title), html.EscapeString(title), html.EscapeString(message))
}

func (c *CloudConnector) handleAuthCallback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	for _, key := range []string{"code", "state", "error", "error_description"} {
		if len(q[key]) > 1 {
			writeAccountCallbackPage(w, http.StatusBadRequest, "Sign-in could not be completed", "The sign-in response was malformed. Start again from Darkmatter.")
			return
		}
	}
	if errCode := strings.TrimSpace(q.Get("error")); errCode != "" {
		// Consume the pending state so it cannot be replayed.
		_, _ = c.Account.Complete(r.Context(), "", q.Get("state"))
		msg := "GitHub sign-in was cancelled or denied. You can close this tab and try again from Darkmatter."
		writeAccountCallbackPage(w, http.StatusOK, "Sign-in was not completed", msg)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	prof, err := c.Account.Complete(ctx, q.Get("code"), q.Get("state"))
	if err != nil {
		msg := "Darkmatter could not complete sign-in. Close this tab and start again from Darkmatter."
		if errors.Is(err, cloudaccount.ErrInvalidState) {
			msg = "This sign-in link has expired or was already used. Start again from Darkmatter."
		}
		writeAccountCallbackPage(w, http.StatusBadRequest, "Sign-in could not be completed", msg)
		return
	}
	c.Account.StartSync()
	writeAccountCallbackPage(w, http.StatusOK, "Signed in as @"+prof.GitHubLogin,
		"You can close this tab and return to Darkmatter. Your GitHub profile and repositories are syncing to your Darkmatter Pro account.")
}

// handleAccountStatus reports local account custody without invoking the
// Decapod CLI. Network activity happens only for an already signed-in user
// whose profile sync is due.
func (c *CloudConnector) handleAccountStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	resp := map[string]any{"authenticated": false}
	c.mergeAccountStatus(r.Context(), resp)
	writeJSON(w, http.StatusOK, resp)
}

func (c *CloudConnector) handleAccountLogout(w http.ResponseWriter, r *http.Request) {
	if err := c.Account.Logout(r.Context()); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "logout_failed", "Local sign-in could not be removed.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "signed_out"})
}

func (c *CloudConnector) handleAccountSync(w http.ResponseWriter, r *http.Request) {
	st := c.Account.Status(r.Context())
	if !st.SignedIn {
		writeJSONError(w, http.StatusUnauthorized, "not_signed_in", "Sign in with GitHub first.")
		return
	}
	c.Account.StartSync()
	writeJSON(w, http.StatusAccepted, map[string]any{"status": "syncing"})
}

func (c *CloudConnector) handleAccountAvatar(w http.ResponseWriter, r *http.Request) {
	st := c.Account.Status(r.Context())
	if !st.SignedIn || st.Profile == nil || st.Profile.AvatarURL == "" {
		http.NotFound(w, r)
		return
	}
	src, err := url.Parse(st.Profile.AvatarURL)
	if err != nil || src.Scheme != "https" || src.Hostname() != "avatars.githubusercontent.com" {
		http.NotFound(w, r)
		return
	}
	cloudAvatarCache.mu.Lock()
	defer cloudAvatarCache.mu.Unlock()
	if cloudAvatarCache.source != src.String() || time.Since(cloudAvatarCache.fetched) > time.Hour || len(cloudAvatarCache.body) == 0 {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.String(), nil)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		resp, err := (&http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer resp.Body.Close()
		ct := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
		if resp.StatusCode != http.StatusOK || (ct != "image/png" && ct != "image/jpeg" && ct != "image/gif" && ct != "image/webp") {
			http.NotFound(w, r)
			return
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxAvatarBytes+1))
		if err != nil || len(body) == 0 || len(body) > maxAvatarBytes {
			http.NotFound(w, r)
			return
		}
		cloudAvatarCache.source, cloudAvatarCache.contentType, cloudAvatarCache.body, cloudAvatarCache.fetched = src.String(), ct, body, time.Now()
	}
	w.Header().Set("Content-Type", cloudAvatarCache.contentType)
	w.Header().Set("Cache-Control", "private, max-age=600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(cloudAvatarCache.body)
}

// mergeAccountStatus adds the native GitHub account session to a cloud status payload.
func (c *CloudConnector) mergeAccountStatus(ctx context.Context, resp map[string]any) {
	if c == nil || c.Account == nil {
		return
	}
	st := c.Account.Status(ctx)
	resp["account_sign_in"] = "github"
	resp["account_sync"] = st.Sync
	if !st.SignedIn || st.Profile == nil {
		resp["account_session"] = false
		return
	}
	resp["available"] = true
	resp["authenticated"] = true
	resp["account_session"] = true
	resp["account"] = st.Profile.GitHubLogin
	resp["account_name"] = st.Profile.Name
	if st.Profile.AvatarURL != "" {
		resp["account_avatar_url"] = cloudAccountAvatarPath
	}
}

// accountRequestRejection guards account routes; the OAuth callback accepts
// cross-site top-level navigations because its single-use state authenticates it.
func accountRequestRejection(r *http.Request) string {
	if r.URL.Path == cloudAuthCallbackPath {
		return loopback.NavigationRejection(r)
	}
	return loopback.RequestRejection(r)
}
