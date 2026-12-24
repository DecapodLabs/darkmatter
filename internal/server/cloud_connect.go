package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
	"github.com/DecapodLabs/darkmatter/internal/cloudaccount"
	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/loopback"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const canonicalDarkmatterProCheckoutURL = "https://decapodlabs.ai/darkmatter/?intent=onboard&purchase_contract=darkmatter_pro&source=desktop"

type CloudConnector struct {
	ResolveDecapodBin func() (string, error)
	RepoResolver      ManifoldRepoResolver
	Timeout           time.Duration
	// ReadOnly blocks repository configuration mutations such as init-backend.
	ReadOnly bool
	// Account, when set, provides native GitHub sign-in to Darkmatter Pro.
	Account *cloudaccount.Manager
	// OpenExternalURL, when set, opens a server-generated sign-in URL in the
	// user's default browser. Embedded web views block script-initiated popups
	// after asynchronous work, so the host opens the URL it created itself.
	OpenExternalURL func(string) error
}

var (
	cloudAuthURLRe        = regexp.MustCompile(`https://(?:api\.)?decapodlabs\.ai/[^\s"'<>]+`)
	safeCloudParamPattern = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,128}$`)
	githubRepoSlugPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)
)

const maxCloudMemberBodyBytes = 64 * 1024

func isSafeCloudParam(s string) bool {
	return safeCloudParamPattern.MatchString(s) && !strings.HasPrefix(s, "-")
}

func isValidGitHubRepoSlug(s string) bool {
	s = strings.TrimSpace(s)
	if !githubRepoSlugPattern.MatchString(s) {
		return false
	}
	parts := strings.Split(s, "/")
	if len(parts) != 2 {
		return false
	}
	for _, p := range parts {
		if p == "" || p == "." || p == ".." || strings.Contains(p, "..") || strings.HasPrefix(p, "-") {
			return false
		}
	}
	return true
}

func parseCloudStatusPayload(stdout []byte) (map[string]any, bool) {
	if len(stdout) == 0 {
		return nil, false
	}
	var parsed map[string]any
	if json.Unmarshal(stdout, &parsed) != nil || parsed == nil {
		return nil, false
	}
	authenticated := false
	if sess, ok := parsed["session_present"].(bool); ok && sess {
		authenticated = true
	}
	if auth, ok := parsed["authenticated"].(bool); ok && auth {
		authenticated = true
	}
	if st, ok := parsed["status"].(string); ok && (st == "authenticated" || st == "ready" || st == "ok") {
		authenticated = true
	}
	return parsed, authenticated
}

func parseCloudProjectsPayload(stdout []byte) []any {
	if len(stdout) == 0 {
		return nil
	}
	var parsed any
	if json.Unmarshal(stdout, &parsed) != nil || parsed == nil {
		return nil
	}
	switch v := parsed.(type) {
	case map[string]any:
		if arr, ok := v["projects"].([]any); ok {
			return arr
		}
		if arr, ok := v["repositories"].([]any); ok {
			return arr
		}
	case []any:
		return v
	}
	return nil
}

func isProjectEntitled(m map[string]any) bool {
	for _, boolKey := range []string{"entitled", "pro_active", "active", "authorized", "verified_entitlement"} {
		if b, ok := m[boolKey].(bool); ok && !b {
			return false
		}
	}
	for _, stKey := range []string{"status", "entitlement_status", "subscription_status"} {
		if s, ok := m[stKey].(string); ok {
			low := strings.ToLower(strings.TrimSpace(s))
			switch low {
			case "revoked", "suspended", "inactive", "canceled", "cancelled", "unpaid", "expired", "denied", "unverified", "pending":
				return false
			}
		}
	}
	return true
}

func parseEnrolledRepos(projects []any) []string {
	if len(projects) == 0 {
		return []string{}
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(projects))
	addSlug := func(raw string) {
		slug := strings.TrimSuffix(strings.TrimSpace(raw), ".git")
		if !isValidGitHubRepoSlug(slug) {
			return
		}
		key := strings.ToLower(slug)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, slug)
	}
	for _, item := range projects {
		switch v := item.(type) {
		case string:
			addSlug(v)
		case map[string]any:
			if !isProjectEntitled(v) {
				continue
			}
			for _, k := range []string{"repository", "repo", "github_repo", "repo_slug", "full_name", "slug", "name"} {
				if s, ok := v[k].(string); ok && isValidGitHubRepoSlug(s) {
					addSlug(s)
					break
				}
			}
		}
	}
	return out
}

func hasVerifiedRepoEntitlement(enrolled []string, targetRepo string) bool {
	target := strings.TrimSpace(targetRepo)
	if !isValidGitHubRepoSlug(target) {
		return false
	}
	for _, slug := range enrolled {
		if strings.EqualFold(slug, target) {
			return true
		}
	}
	return false
}

func repoBackendLabelValue(meta amnionbridge.BackendMetadata) string {
	if !meta.IsCloud {
		return "local"
	}
	if strings.EqualFold(strings.TrimSpace(meta.ConfigValue), "cloud") {
		return "cloud"
	}
	return "darkmatter"
}

func hasJSONContentType(r *http.Request, allowEmptyBodyless bool) bool {
	ct := strings.TrimSpace(r.Header.Get("Content-Type"))
	if ct == "" {
		return allowEmptyBodyless && r.ContentLength == 0
	}
	mediaType, _, err := mime.ParseMediaType(ct)
	return err == nil && strings.EqualFold(mediaType, "application/json")
}

func (c *CloudConnector) timeout() time.Duration {
	if c != nil && c.Timeout > 0 {
		return c.Timeout
	}
	return 12 * time.Second
}

func (c *CloudConnector) resolveRepoRoot(repoID string) string {
	if c == nil || c.RepoResolver == nil {
		return ""
	}
	if root, ok := c.RepoResolver.ResolveRepoRoot(strings.TrimSpace(repoID)); ok {
		return root
	}
	return ""
}

func (c *CloudConnector) runDecapod(ctx context.Context, dir string, args ...string) ([]byte, []byte, error) {
	if c == nil || c.ResolveDecapodBin == nil {
		return nil, nil, errCloudBinaryUnavailable
	}
	bin, err := c.ResolveDecapodBin()
	if err != nil || strings.TrimSpace(bin) == "" {
		return nil, nil, errCloudBinaryUnavailable
	}
	runCtx, cancel := context.WithTimeout(ctx, c.timeout())
	defer cancel()
	cmd := exec.CommandContext(runCtx, bin, args...)
	if strings.TrimSpace(dir) != "" {
		cmd.Dir = dir
	}
	stdout := &cappedBuffer{max: maxSubprocessOutputBytes}
	stderr := &cappedBuffer{max: maxSubprocessOutputBytes}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	err = cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

var errCloudBinaryUnavailable = &cloudConnectErr{code: "decapod_unavailable", msg: "Verified Decapod binary is unavailable."}

type cloudConnectErr struct {
	code string
	msg  string
}

func (e *cloudConnectErr) Error() string { return e.msg }

func (c *CloudConnector) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	repoRoot := c.resolveRepoRoot(repoID)
	backendMeta := amnionbridge.DetectRepoBackend(repoRoot)
	detectedRepo := localgit.ReadGitHubRemoteSlug(repoRoot)

	resp := map[string]any{
		"available":              true,
		"authenticated":          false,
		"device_key_present":     false,
		"cloud_origin":           "https://api.decapodlabs.ai",
		"signup_url":             canonicalDarkmatterProCheckoutURL,
		"darkmatter_cloud_url":   "https://decapodlabs.ai/darkmatter/",
		"repo_backend":           repoBackendLabelValue(backendMeta),
		"repo_backend_is_cloud":  backendMeta.IsCloud,
		"repo_backend_label":     backendMeta.Label,
		"detected_repo":          detectedRepo,
		"enrolled_repos":         []string{},
		"detected_repo_enrolled": false,
		"projects":               []any{},
	}

	stdout, _, err := c.runDecapod(r.Context(), repoRoot, "cloud", "status", "--format", "json")
	if err == nil && len(stdout) > 0 {
		if parsed, authed := parseCloudStatusPayload(stdout); parsed != nil {
			if dk, ok := parsed["device_key_present"].(bool); ok {
				resp["device_key_present"] = dk
			}
			if authed {
				resp["authenticated"] = true
			}
			if acct, ok := parsed["account_email"].(string); ok && acct != "" {
				resp["account"] = acct
			} else if login, ok := parsed["github_login"].(string); ok && login != "" {
				resp["account"] = login
			}
			if proj, ok := parsed["project"].(string); ok && proj != "" {
				resp["selected_project"] = proj
			} else if proj, ok := parsed["selected_project"].(string); ok && proj != "" {
				resp["selected_project"] = proj
			}
			if b, ok := parsed["backend"].(string); ok && b != "" {
				resp["backend"] = b
			}
		}
	} else if err == errCloudBinaryUnavailable {
		resp["available"] = false
		resp["notice"] = err.Error()
	}

	if resp["authenticated"] == true {
		if pOut, _, pErr := c.runDecapod(r.Context(), repoRoot, "cloud", "projects", "--format", "json"); pErr == nil && len(pOut) > 0 {
			if projects := parseCloudProjectsPayload(pOut); projects != nil {
				resp["projects"] = projects
				enrolled := parseEnrolledRepos(projects)
				resp["enrolled_repos"] = enrolled
				if detectedRepo != "" {
					resp["detected_repo_enrolled"] = hasVerifiedRepoEntitlement(enrolled, detectedRepo)
				}
			}
		}
		if oOut, _, oErr := c.runDecapod(r.Context(), repoRoot, "cloud", "orgs", "--format", "json"); oErr == nil && len(oOut) > 0 {
			var parsed any
			if json.Unmarshal(oOut, &parsed) == nil {
				switch v := parsed.(type) {
				case map[string]any:
					if arr, ok := v["organizations"].([]any); ok {
						resp["organizations"] = arr
					}
				case []any:
					resp["organizations"] = v
				}
			}
		}
		if mOut, _, mErr := c.runDecapod(r.Context(), repoRoot, "cloud", "members", "list", "--format", "json"); mErr == nil && len(mOut) > 0 {
			var parsed any
			if json.Unmarshal(mOut, &parsed) == nil {
				switch v := parsed.(type) {
				case map[string]any:
					if arr, ok := v["members"].([]any); ok {
						resp["members"] = arr
					} else if arr, ok := v["slots"].([]any); ok {
						resp["members"] = arr
					}
				case []any:
					resp["members"] = v
				}
			}
		}
	}

	c.mergeAccountStatus(r.Context(), resp)
	c.bridgeAccountEntitlementStatus(r.Context(), detectedRepo, resp)
	writeJSON(w, http.StatusOK, resp)
}

func (c *CloudConnector) bridgeAccountEntitlementStatus(ctx context.Context, detectedRepo string, resp map[string]any) {
	if c == nil || c.Account == nil || resp["account_session"] != true {
		return
	}
	fetchCtx, cancel := context.WithTimeout(ctx, c.timeout())
	defer cancel()
	ent, err := c.Account.FetchAccountStatus(fetchCtx, detectedRepo)
	if err != nil || ent == nil {
		return
	}

	existingEnrolled, _ := resp["enrolled_repos"].([]string)
	mergedEnrolled := make([]string, 0, len(existingEnrolled)+len(ent.EnrolledRepos))
	seen := map[string]bool{}
	addEnrolled := func(slug string) {
		trimmed := strings.TrimSpace(slug)
		if !isValidGitHubRepoSlug(trimmed) {
			return
		}
		key := strings.ToLower(trimmed)
		if seen[key] {
			return
		}
		seen[key] = true
		mergedEnrolled = append(mergedEnrolled, trimmed)
	}
	for _, s := range existingEnrolled {
		addEnrolled(s)
	}
	for _, s := range ent.EnrolledRepos {
		addEnrolled(s)
	}
	if detectedRepo != "" && ent.BackendAuthorizedKnown && !ent.BackendAuthorized {
		filtered := make([]string, 0, len(mergedEnrolled))
		for _, s := range mergedEnrolled {
			if !strings.EqualFold(s, detectedRepo) {
				filtered = append(filtered, s)
			}
		}
		mergedEnrolled = filtered
	}
	resp["enrolled_repos"] = mergedEnrolled
	if detectedRepo != "" {
		if ent.BackendAuthorizedKnown && !ent.BackendAuthorized {
			resp["detected_repo_enrolled"] = false
		} else {
			resp["detected_repo_enrolled"] = hasVerifiedRepoEntitlement(mergedEnrolled, detectedRepo)
		}
	}

	if existingProjects, _ := resp["projects"].([]any); len(existingProjects) == 0 {
		if len(ent.ProjectDetails) > 0 {
			resp["projects"] = ent.ProjectDetails
		} else if len(ent.Projects) > 0 {
			resp["projects"] = ent.Projects
		}
	}
	if _, hasOrgs := resp["organizations"]; !hasOrgs && len(ent.Organizations) > 0 {
		resp["organizations"] = ent.Organizations
	}
	if len(ent.Reservations) > 0 {
		resp["reservations"] = ent.Reservations
	}
	if ent.OrganizationSlug != "" {
		resp["organization"] = ent.OrganizationSlug
	} else if ent.CloudOrgID != "" {
		resp["organization"] = ent.CloudOrgID
	} else if ent.OrganizationID != "" {
		resp["organization"] = ent.OrganizationID
	}
	if len(ent.Organizations) > 0 {
		resp["organization_provisioned"] = true
	}
	if resp["detected_repo_enrolled"] == true {
		resp["repository_authorized"] = true
	}
	if ent.SettlementVerified {
		resp["settlement_verified"] = true
	}
	if ent.PaymentStatus != "" {
		resp["payment_status"] = ent.PaymentStatus
	}
	if ent.BillingPortalAvailable != nil {
		resp["billing_portal_available"] = *ent.BillingPortalAvailable
	}
	if ent.MarketingEligibility != "" {
		resp["marketing_eligibility"] = ent.MarketingEligibility
	}
	if ent.PriorPurchaser {
		resp["prior_purchaser"] = true
	}
	if ent.PromotionalSuppressed {
		resp["promotional_suppressed"] = true
	}
	if ent.ActivationStage != "" {
		resp["activation_stage"] = ent.ActivationStage
	}
	if ent.ResumeActivationURL != "" {
		if safeResume := sanitizePortalURL(ent.ResumeActivationURL, ""); safeResume != "" {
			resp["resume_activation_url"] = safeResume
		}
	}
	if ent.RoleVerified && ent.Role != "" {
		resp["verified_role"] = ent.Role
		resp["role_verified"] = true
	}
	if ent.Admin {
		resp["is_admin"] = true
		resp["can_manage_seats"] = true
	}
}

func (c *CloudConnector) handleBillingPortal(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if rej := loopback.RequestRejection(r); rej != "" {
		writeJSONError(w, http.StatusForbidden, "origin_forbidden", rej)
		return
	}
	if !hasJSONContentType(r, true) {
		writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json.")
		return
	}
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	repoRoot := c.resolveRepoRoot(repoID)
	detectedRepo := localgit.ReadGitHubRemoteSlug(repoRoot)

	portalURL := ""
	stepUpNeeded := false
	accountTried := false

	if c.Account != nil && c.Account.Status(r.Context()).SignedIn {
		accountTried = true
		portalCtx, cancel := context.WithTimeout(r.Context(), c.timeout())
		u, accErr := c.Account.BillingPortalURL(portalCtx, "", detectedRepo)
		cancel()
		if accErr == nil && strings.TrimSpace(u) != "" {
			portalURL = strings.TrimSpace(u)
		} else if errors.Is(accErr, cloudaccount.ErrStepUpRequired) {
			stepUpNeeded = true
		}
	}

	var cliErr error
	var cliStderr []byte
	if portalURL == "" && c.ResolveDecapodBin != nil {
		stdout, stderr, err := c.runDecapod(r.Context(), repoRoot, "cloud", "billing", "portal", "--format", "json")
		cliErr = err
		cliStderr = stderr
		if err == nil && len(stdout) > 0 {
			var parsed map[string]any
			if json.Unmarshal(stdout, &parsed) == nil && parsed != nil {
				if u, ok := parsed["url"].(string); ok {
					portalURL = strings.TrimSpace(u)
				} else if u, ok := parsed["portal_url"].(string); ok {
					portalURL = strings.TrimSpace(u)
				}
			}
		}
	}

	portalURL = sanitizePortalURL(portalURL, canonicalDarkmatterProCheckoutURL)
	notice := "Manage subscription, repositories, and seats securely in Darkmatter Pro."
	if stepUpNeeded || (cliErr != nil && len(cliStderr) > 0 && !accountTried) {
		notice = "Complete sign-in or two-factor verification in Darkmatter Pro to manage billing and seats."
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"portal_url": portalURL,
		"signup_url": canonicalDarkmatterProCheckoutURL,
		"notice":     notice,
	})
}

func (c *CloudConnector) handleAddMember(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if rej := loopback.RequestRejection(r); rej != "" {
		writeJSONError(w, http.StatusForbidden, "origin_forbidden", rej)
		return
	}
	if !hasJSONContentType(r, false) {
		writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json.")
		return
	}
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	if r.Body == nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid member assignment payload.")
		return
	}
	rawBody, readErr := io.ReadAll(io.LimitReader(r.Body, maxCloudMemberBodyBytes+1))
	if readErr != nil || len(rawBody) > maxCloudMemberBodyBytes {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Member assignment payload must be <= 64 KiB.")
		return
	}
	var body struct {
		ProjectID string `json:"project_id"`
		Slot      string `json:"slot"`
		Handle    string `json:"handle"`
	}
	if err := json.Unmarshal(rawBody, &body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid member assignment payload.")
		return
	}
	repoRoot := c.resolveRepoRoot(repoID)
	proj := strings.TrimSpace(body.ProjectID)
	slot := strings.TrimSpace(body.Slot)
	if proj != "" && !isSafeCloudParam(proj) {
		writeJSONError(w, http.StatusBadRequest, "invalid_project_id", "Invalid project identifier.")
		return
	}
	if slot != "" && !isSafeCloudParam(slot) {
		writeJSONError(w, http.StatusBadRequest, "invalid_slot", "Invalid member slot identifier.")
		return
	}
	if proj != "" && slot != "" {
		stdout, _, err := c.runDecapod(r.Context(), repoRoot, "cloud", "members", "assign", "--project-id", proj, "--slot", slot, "--format", "json")
		if err == nil {
			var parsed any
			if json.Unmarshal(stdout, &parsed) == nil {
				writeJSON(w, http.StatusOK, map[string]any{"status": "assigned", "result": parsed})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"status": "assigned"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status":     "requires_cloud_portal",
			"portal_url": "https://decapodlabs.ai/darkmatter/",
			"message":    "Sign in to Darkmatter Pro or verify repository enrollment.",
			"notice":     "Assigning paid seats requires two-factor verification or an active seat in Darkmatter Pro.",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":     "requires_cloud_portal",
		"portal_url": "https://decapodlabs.ai/darkmatter/",
		"handle":     strings.TrimSpace(body.Handle),
		"notice":     "Approve GitHub teammates and allocate paid repository seats in Darkmatter Pro.",
	})
}

func (c *CloudConnector) handleLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if rej := loopback.RequestRejection(r); rej != "" {
		writeJSONError(w, http.StatusForbidden, "origin_forbidden", rej)
		return
	}
	if !hasJSONContentType(r, true) {
		writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json.")
		return
	}
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	if c.Account != nil {
		c.handleAccountLogin(w, r)
		return
	}
	repoRoot := c.resolveRepoRoot(repoID)
	stdout, stderr, err := c.runDecapod(r.Context(), repoRoot, "cloud", "login")
	combined := string(stdout) + "\n" + string(stderr)
	authURL := sanitizePortalURL(cloudAuthURLRe.FindString(combined), "")

	status := "started"
	if err == nil && authURL == "" {
		status = "authenticated"
	} else if err != nil && authURL == "" {
		status = "manual_login_required"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":        status,
		"authorize_url": authURL,
		"signup_url":    canonicalDarkmatterProCheckoutURL,
		"notice":        "Authorize Darkmatter Pro in your browser; credentials stay in OS Keychain on this device.",
	})
}

func (c *CloudConnector) handleInitBackend(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if rej := loopback.RequestRejection(r); rej != "" {
		writeJSONError(w, http.StatusForbidden, "origin_forbidden", rej)
		return
	}
	if !hasJSONContentType(r, false) {
		writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json.")
		return
	}
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	if r.Body == nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid backend initialization payload.")
		return
	}
	rawBody, readErr := io.ReadAll(io.LimitReader(r.Body, maxCloudMemberBodyBytes+1))
	if readErr != nil || len(rawBody) > maxCloudMemberBodyBytes {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Backend initialization payload must be <= 64 KiB.")
		return
	}
	var body struct {
		Repository string `json:"repository"`
		Confirm    bool   `json:"confirm"`
	}
	if err := json.Unmarshal(rawBody, &body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Invalid backend initialization payload.")
		return
	}
	if !body.Confirm {
		writeJSONError(w, http.StatusBadRequest, "confirmation_required", "Explicit user confirmation is required to switch repository backend to darkmatter.")
		return
	}
	targetRepo := strings.TrimSpace(body.Repository)
	if !isValidGitHubRepoSlug(targetRepo) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository", "Repository must be a valid GitHub owner/repo slug.")
		return
	}
	repoRoot := c.resolveRepoRoot(repoID)
	if repoRoot == "" {
		writeJSONError(w, http.StatusNotFound, "repository_not_found", "Select a discovered repository before activating Darkmatter Pro.")
		return
	}

	if c.ReadOnly {
		writeJSONError(w, http.StatusForbidden, "read_only_mode", "Repository backend changes are disabled in read-only mode.")
		return
	}

	if detectedRepo := localgit.ReadGitHubRemoteSlug(repoRoot); detectedRepo != "" && !strings.EqualFold(detectedRepo, targetRepo) {
		writeJSONError(w, http.StatusForbidden, "entitlement_unverified", "Requested repository does not match the selected local repository remote.")
		return
	}

	entitled, entitlementSource, errMsg := c.verifyRepositoryEntitlement(r.Context(), repoRoot, targetRepo)
	if !entitled {
		writeJSONError(w, http.StatusForbidden, "entitlement_unverified", errMsg)
		return
	}

	if _, _, initErr := c.runDecapod(r.Context(), repoRoot, "init", "--backend", "darkmatter"); initErr != nil {
		writeJSONError(w, http.StatusBadGateway, "init_backend_failed", "Decapod CLI failed to initialize [repo].backend = \"darkmatter\".")
		return
	}
	if after := amnionbridge.DetectRepoBackend(repoRoot); !after.IsCloud {
		writeJSONError(w, http.StatusBadGateway, "init_backend_failed", "Repository .decapod/config.toml did not confirm [repo].backend = \"darkmatter\".")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                   true,
		"backend":              "darkmatter",
		"repository":           targetRepo,
		"verified_entitlement": true,
		"entitlement_source":   entitlementSource,
	})
}

func (c *CloudConnector) verifyRepositoryEntitlement(ctx context.Context, repoRoot, targetRepo string) (bool, string, string) {
	cliAuthed := false
	cliChecked := false
	if statusOut, _, statusErr := c.runDecapod(ctx, repoRoot, "cloud", "status", "--format", "json"); statusErr == nil {
		if _, authenticated := parseCloudStatusPayload(statusOut); authenticated {
			cliAuthed = true
			if projOut, _, projErr := c.runDecapod(ctx, repoRoot, "cloud", "projects", "--format", "json"); projErr == nil {
				cliChecked = true
				enrolled := parseEnrolledRepos(parseCloudProjectsPayload(projOut))
				if hasVerifiedRepoEntitlement(enrolled, targetRepo) {
					return true, "cli", ""
				}
			}
		}
	}

	accountAuthed := false
	if c.Account != nil && c.Account.Status(ctx).SignedIn {
		accountAuthed = true
		verifyCtx, cancel := context.WithTimeout(ctx, c.timeout())
		ok, err := c.Account.VerifyRepositoryEntitlement(verifyCtx, targetRepo)
		cancel()
		if err == nil && ok {
			return true, "account", ""
		}
		if err != nil {
			return false, "", "Unable to verify enrolled repositories with Darkmatter Pro."
		}
		return false, "", "Repository is not enrolled with a verified Darkmatter Pro entitlement."
	}

	if cliAuthed {
		if !cliChecked {
			return false, "", "Unable to verify enrolled repositories with Darkmatter Pro."
		}
		return false, "", "Repository is not enrolled with a verified Darkmatter Pro entitlement."
	}
	if !accountAuthed {
		return false, "", "Sign in to Darkmatter Pro and verify repository entitlement before enabling Darkmatter Pro."
	}
	return false, "", "Repository is not enrolled with a verified Darkmatter Pro entitlement."
}

func (c *CloudConnector) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}
	repoRoot := c.resolveRepoRoot(repoID)
	if repoRoot == "" {
		writeJSONError(w, http.StatusNotFound, "repository_not_found", "Select a discovered repository before observing Darkmatter Pro.")
		return
	}

	out, _, err := c.runDecapod(r.Context(), repoRoot, "todo", "list", "--format", "json")
	if err != nil {
		writeJSONError(w, http.StatusBadGateway, "cloud_snapshot_unavailable", "Sign in to Darkmatter Pro or verify repository enrollment.")
		return
	}

	now := time.Now().UTC().Format(time.RFC3339)
	branch, headCommit := localgit.ReadHead(repoRoot)
	headTreeSHA := localgit.ReadCommitTree(repoRoot, headCommit)
	headSHA := headCommit
	if len(headSHA) > 12 {
		headSHA = headSHA[:12]
	}
	snap := snapshot.Snapshot{
		SchemaVersion: snapshot.SchemaVersion,
		GeneratedAt:   now,
		Source: snapshot.Source{
			Mode:        "cloud_dpop",
			Repository:  repoID,
			Branch:      branch,
			HeadSHA:     headSHA,
			HeadCommit:  headCommit,
			HeadTreeSHA: headTreeSHA,
			Freshness:   "live",
			Watermark:   "cloud:" + now,
			ReadOnly:    true,
			Notice:      "Connected locally to Darkmatter Pro shared workspace.",
		},
		Tasks:  []snapshot.Task{},
		Proofs: []snapshot.Proof{},
	}

	var parsed map[string]any
	if err := json.Unmarshal(out, &parsed); err != nil || parsed == nil {
		snap.Source.Freshness = "degraded"
		snap.Source.Notice = "Shared workspace observation payload could not be decoded; partial or unavailable projection."
		snap.RecomputeSummary(0)
		writeJSON(w, http.StatusOK, snap)
		return
	}

	strField := func(m map[string]any, keys ...string) string {
		for _, k := range keys {
			if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
		return ""
	}

	expectedBase := strField(parsed, "base_sha", "accepted_base_sha")
	expectedPolicy := strField(parsed, "policy_revision")
	cloudHead := strField(parsed, "head_commit", "observation_head_sha")
	if headCommit == "" && cloudHead != "" {
		headCommit = cloudHead
		snap.Source.HeadCommit = headCommit
		if len(headCommit) > 12 {
			snap.Source.HeadSHA = headCommit[:12]
		} else {
			snap.Source.HeadSHA = headCommit
		}
	}
	if headTreeSHA == "" {
		headTreeSHA = strField(parsed, "head_tree_sha", "tree_sha")
		snap.Source.HeadTreeSHA = headTreeSHA
	}

	verifiedTasks := map[string]bool{}
	taskDisposition := map[string]string{}
	if rawProofs, ok := parsed["proofs"].([]any); ok {
		for _, raw := range rawProofs {
			m, ok := raw.(map[string]any)
			if !ok {
				snap.Source.Freshness = "degraded"
				continue
			}
			id := strField(m, "id", "proof_id")
			if id == "" {
				snap.Source.Freshness = "degraded"
				continue
			}
			p := snapshot.NormalizeProofRecord(snapshot.Proof{
				ID:                 id,
				Kind:               strField(m, "kind"),
				Status:             strField(m, "status"),
				RecordedStatus:     strField(m, "recorded_status", "status"),
				CandidateSHA:       strField(m, "candidate_sha", "commit_sha"),
				ObservationHeadSHA: headCommit,
				TreeSHA:            strField(m, "tree_sha"),
				BaseSHA:            strField(m, "base_sha"),
				PolicyRevision:     strField(m, "policy_revision"),
				IntentRevision:     strField(m, "intent_revision"),
				ObligationRevision: strField(m, "obligation_revision"),
				CustodyGrantID:     strField(m, "custody_grant_id"),
				CustodyState:       strField(m, "custody_state"),
				RepoScope:          strField(m, "repo_scope", "repository"),
				ReceiptID:          strField(m, "receipt_id", "validation_id"),
				Applicability:      strField(m, "applicability"),
				AcceptanceState:    strField(m, "acceptance_state"),
				PublicationState:   strField(m, "publication_state"),
				CanonicalSource:    "cloud_dpop:" + strField(m, "kind"),
				TargetRef:          strField(m, "target_ref", "task_id", "todo_id"),
				Summary:            strField(m, "summary"),
				RecordedAt:         strField(m, "recorded_at", "ts"),
				ObservedAt:         now,
				AssuranceClass:     strField(m, "assurance_class"),
			}, headCommit, headTreeSHA, expectedBase, expectedPolicy, repoID)
			snap.Proofs = append(snap.Proofs, p)
			if p.TargetRef != "" && !p.IsNonProofRecord() {
				if p.IsCurrentVerified() {
					verifiedTasks[p.TargetRef] = true
				} else if p.Status == "failed" || p.Status == "denied" || p.Status == "contradictory" || p.Status == "persistence_failed" || p.Status == "stale" {
					taskDisposition[p.TargetRef] = p.Status
				}
			}
		}
	}

	if items, ok := parsed["todos"].([]any); ok {
		for _, raw := range items {
			m, ok := raw.(map[string]any)
			if !ok {
				snap.Source.Freshness = "degraded"
				continue
			}
			id := strField(m, "id")
			if id == "" {
				snap.Source.Freshness = "degraded"
				continue
			}
			recordedVer := strField(m, "recorded_verification_status", "last_verified_status", "verification_state")
			verState := "unverified"
			if disp, hasNeg := taskDisposition[id]; hasNeg {
				verState = disp
			} else if verifiedTasks[id] {
				verState = "verified"
			} else if strings.EqualFold(recordedVer, "verified") || strings.EqualFold(recordedVer, "pass") || strings.EqualFold(recordedVer, "passed") || strings.EqualFold(recordedVer, "claimed") {
				verState = "claimed_unverified"
			} else if strings.EqualFold(recordedVer, "failed") || strings.EqualFold(recordedVer, "denied") || strings.EqualFold(recordedVer, "contradictory") || strings.EqualFold(recordedVer, "persistence_failed") {
				verState = strings.ToLower(recordedVer)
			}
			snap.Tasks = append(snap.Tasks, snapshot.Task{
				ID:                         id,
				Title:                      strField(m, "title"),
				Status:                     snapshot.NormalizeTaskStatus(strField(m, "status")),
				Priority:                   strField(m, "priority"),
				Owner:                      strField(m, "owner"),
				AssignedTo:                 strField(m, "assigned_to"),
				UpdatedAt:                  strField(m, "updated_at"),
				VerificationState:          verState,
				RecordedVerificationStatus: recordedVer,
			})
		}
	}
	snap.RecomputeSummary(0)
	writeJSON(w, http.StatusOK, snap)
}
