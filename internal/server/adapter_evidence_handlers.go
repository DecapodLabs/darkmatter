package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

const (
	defaultAdapterEvidenceLimit    = 200
	maxAdapterEvidenceLimit        = 500
	defaultAdapterEvidenceMaxFiles = 256
	maxAdapterEvidenceMaxFiles     = 1024
	maxAdapterEvidencePayloadBytes = 2 * 1024 * 1024
	maxAdapterEvidenceCacheEntries = 8
)

var safeAdapterFilterIDPattern = regexp.MustCompile(`^[a-zA-Z0-9._:/-]{1,128}$`)

type cachedAdapterEvidence struct {
	key     string
	payload []byte
}

var (
	adapterEvidenceCacheMu sync.RWMutex
	adapterEvidenceCache   = map[string]cachedAdapterEvidence{}
)

func parseAdapterEvidenceBool(raw string, def bool) (bool, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return def, true
	}
	switch s {
	case "1", "true":
		return true, true
	case "0", "false":
		return false, true
	default:
		return false, false
	}
}

func serveAdapterEvidence(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")

	q := r.URL.Query()
	repoID := strings.TrimSpace(q.Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}

	limit, limOK := parseSceneBoundedInt(q.Get("limit"), defaultAdapterEvidenceLimit, 1, maxAdapterEvidenceLimit)
	if !limOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_limit", "limit must be an integer between 1 and 500.")
		return
	}

	maxFiles, mfOK := parseSceneBoundedInt(q.Get("max_files"), defaultAdapterEvidenceMaxFiles, 1, maxAdapterEvidenceMaxFiles)
	if !mfOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_max_files", "max_files must be an integer between 1 and 1024.")
		return
	}

	includeDigests, digOK := parseAdapterEvidenceBool(q.Get("include_digests"), true)
	if !digOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_include_digests", "include_digests must be 0, 1, true, or false.")
		return
	}

	taskID := strings.TrimSpace(q.Get("task_id"))
	if taskID != "" && !safeAdapterFilterIDPattern.MatchString(taskID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_task_id", "Invalid task_id filter.")
		return
	}

	capsuleID := strings.TrimSpace(q.Get("capsule_id"))
	if capsuleID != "" && !safeAdapterFilterIDPattern.MatchString(capsuleID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_capsule_id", "Invalid capsule_id filter.")
		return
	}

	if provider == nil {
		writeJSONError(w, http.StatusNotFound, "adapter_evidence_unavailable", "No read-only repository provider is configured.")
		return
	}

	if provider.Mode() == "fixture" {
		if !isDefaultRepository(repoID) {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		ev := snapshot.FixtureDecapodAdapterEvidence()
		writeBoundedAdapterEvidence(w, r, ev)
		return
	}

	resolver, ok := provider.(ManifoldRepoResolver)
	if !ok {
		writeJSONError(w, http.StatusNotFound, "adapter_evidence_unavailable", "Adapter evidence inspection requires a local repository provider.")
		return
	}

	repoRoot, found := resolver.ResolveRepoRoot(repoID)
	if !found || repoRoot == "" {
		writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
		return
	}

	reader := sqliteadapter.New(repoRoot)
	wm := reader.AdapterEvidenceWatermark(r.Context())
	cacheKey := fmt.Sprintf("%s|%s|%d|%d|%t|%s|%s", repoRoot, wm, limit, maxFiles, includeDigests, taskID, capsuleID)
	if wm != "" && wm != "disconnected" {
		adapterEvidenceCacheMu.RLock()
		if hit, ok := adapterEvidenceCache[cacheKey]; ok {
			adapterEvidenceCacheMu.RUnlock()
			writeEncodedAdapterEvidence(w, r, hit.payload)
			return
		}
		adapterEvidenceCacheMu.RUnlock()
	}

	ev, err := reader.ReadAdapterEvidence(r.Context(), sqliteadapter.AdapterEvidenceOptions{
		Limit:              limit,
		MaxWorktreeFiles:   maxFiles,
		IncludeFileDigests: &includeDigests,
		TaskID:             taskID,
		CapsuleID:          capsuleID,
	})
	if err != nil && ev.SchemaVersion == "" {
		writeJSONError(w, http.StatusInternalServerError, "adapter_evidence_error", "Unable to read Decapod adapter evidence for the selected repository.")
		return
	}

	encoded, err := json.Marshal(ev)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "adapter_evidence_encode_error", "Unable to encode Decapod adapter evidence.")
		return
	}
	if len(encoded) > maxAdapterEvidencePayloadBytes {
		writeJSONError(w, http.StatusRequestEntityTooLarge, "adapter_evidence_payload_too_large", "Adapter evidence payload exceeded the 2 MiB bound; reduce limit or max_files.")
		return
	}

	if wm != "" && wm != "disconnected" && ev.Source.Freshness != "stale" && ev.Source.SourceQuality != "torn_or_mutated" {
		adapterEvidenceCacheMu.Lock()
		if len(adapterEvidenceCache) >= maxAdapterEvidenceCacheEntries {
			adapterEvidenceCache = map[string]cachedAdapterEvidence{}
		}
		adapterEvidenceCache[cacheKey] = cachedAdapterEvidence{key: cacheKey, payload: encoded}
		adapterEvidenceCacheMu.Unlock()
	}

	writeEncodedAdapterEvidence(w, r, encoded)
}

func writeBoundedAdapterEvidence(w http.ResponseWriter, r *http.Request, ev snapshot.DecapodAdapterEvidence) {
	encoded, err := json.Marshal(ev)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "adapter_evidence_encode_error", "Unable to encode Decapod adapter evidence.")
		return
	}
	if len(encoded) > maxAdapterEvidencePayloadBytes {
		writeJSONError(w, http.StatusRequestEntityTooLarge, "adapter_evidence_payload_too_large", "Adapter evidence payload exceeded the 2 MiB bound.")
		return
	}
	writeEncodedAdapterEvidence(w, r, encoded)
}

func writeEncodedAdapterEvidence(w http.ResponseWriter, r *http.Request, payload []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Darkmatter-Evidence-Bytes", strconv.Itoa(len(payload)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(payload)
		_, _ = w.Write([]byte{'\n'})
	}
}
