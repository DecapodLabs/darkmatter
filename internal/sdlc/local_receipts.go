package sdlc

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	localReceiptsExtensionID = "builtin.local_receipts"
	maxGovernanceJSONBytes   = 2 * 1024 * 1024
)

type LocalReceiptReader struct{}

func NewLocalReceiptReader() *LocalReceiptReader {
	return &LocalReceiptReader{}
}

func (r *LocalReceiptReader) ID() string   { return localReceiptsExtensionID }
func (r *LocalReceiptReader) Name() string { return "Local Decapod Proof & Receipt Reader" }
func (r *LocalReceiptReader) Capabilities() []string {
	return []string{"proof_contract", "governance_receipts", "sqlite_receipts", "sha_binding_55"}
}
func (r *LocalReceiptReader) ZeroEgress() bool       { return true }
func (r *LocalReceiptReader) Enabled(HostConfig) bool { return true }

func (r *LocalReceiptReader) Observe(ctx context.Context, target RepoTarget, anchor Anchor, _ *RepoHints, _ HostConfig) (Observation, error) {
	obs := Observation{
		SchemaVersion:     ObservationSchemaVersion,
		ExtensionID:       r.ID(),
		ExtensionKind:     RuntimeBuiltinLocal,
		ReadOnly:          true,
		GrantsReadiness:   false,
		AuthorityBoundary: AuthorityBoundary,
		ObservedAt:        time.Now().UTC().Format(time.RFC3339),
		Anchor:            anchor,
		Health:            HealthActiveFresh,
	}
	obs.EnsureNonNilSlices()

	root, err := os.OpenRoot(target.RepoRoot)
	if err != nil {
		obs.Health = HealthUnconfigured
		obs.HealthReason = "Repository root is not readable."
		return obs, nil
	}
	defer root.Close()

	headSHA := strings.ToLower(strings.TrimSpace(anchor.CommitSHA))
	foundSources := 0

	if raw, ok := readBoundedRootFile(root, ".decapod/config.toml", maxRepoConfigBytes); ok {
		foundSources++
		contractRuns := parseProofContractReceipts(raw, anchor, headSHA)
		obs.CIRuns = append(obs.CIRuns, contractRuns...)
	}

	if raw, ok := readBoundedRootFile(root, ".decapod/governance.json", maxGovernanceJSONBytes); ok {
		foundSources++
		govRuns := parseGovernanceReceiptRuns(raw, anchor, headSHA)
		obs.CIRuns = append(obs.CIRuns, govRuns...)
	}

	dbRuns, dbFound := readSQLiteReceipts(ctx, target.RepoRoot, anchor, headSHA)
	if dbFound {
		foundSources++
		obs.CIRuns = append(obs.CIRuns, dbRuns...)
	}

	if len(obs.CIRuns) > MaxEntitiesPerObservation {
		obs.CIRuns = obs.CIRuns[:MaxEntitiesPerObservation]
		obs.Truncated = true
	}

	if foundSources == 0 {
		obs.Health = HealthUnconfigured
		obs.HealthReason = "No local .decapod proof contract, governance journal, or SQLite store found."
	} else {
		obs.HealthReason = fmt.Sprintf("Observed %d local Decapod proof/verification receipts across %d sources (read-only).", len(obs.CIRuns), foundSources)
	}
	return obs, nil
}

func readBoundedRootFile(root *os.Root, rel string, limit int64) ([]byte, bool) {
	info, err := root.Lstat(rel)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, false
	}
	f, err := root.Open(rel)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(raw)) > limit {
		return nil, false
	}
	return raw, true
}

func BindReceiptToHead(recordedStatus, candidateSHA, headSHA string) (status string, binding string) {
	return bindReceiptToHead(recordedStatus, candidateSHA, headSHA)
}

func bindReceiptToHead(recordedStatus, candidateSHA, headSHA string) (status string, binding string) {
	rec := normalizeReceiptStatus(recordedStatus)
	cand := strings.ToLower(strings.TrimSpace(candidateSHA))
	head := strings.ToLower(strings.TrimSpace(headSHA))

	if cand == "" {
		return "unverified", "unbound"
	}
	if DetectHashAlg(cand) == "" {
		return "unverified", "invalid"
	}
	if head != "" && cand != head {
		return "stale_behind_head", "stale_behind_head"
	}
	return rec, "exact_head"
}

func normalizeReceiptStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pass", "passed", "verified", "ok", "success", "succeeded", "green":
		return "passed"
	case "fail", "failed", "error", "rejected", "denied", "red":
		return "failed"
	case "running", "in_progress":
		return "running"
	case "pending", "queued", "open":
		return "pending"
	case "cancelled", "canceled":
		return "cancelled"
	case "skipped":
		return "skipped"
	default:
		return "unverified"
	}
}

func parseProofContractReceipts(raw []byte, anchor Anchor, headSHA string) []CIRunObservation {
	text := string(raw)
	sections, err := parseSimpleTOML(raw)
	if err != nil {
		return nil
	}
	var out []CIRunObservation

	if sec, ok := sections["proof.repository_contract"]; ok {
		digest := tomlString(sec["reviewed_commands_digest"])
		profileID := ""
		if psec, ok := sections["proof.required_profile"]; ok {
			profileID = tomlString(psec["id"])
		}
		summary := "Configured proof repository contract"
		if profileID != "" {
			summary += " (" + profileID + ")"
		}
		if digest != "" {
			summary += " digest=" + truncateReceiptStr(digest, 32)
		}
		out = append(out, CIRunObservation{
			ID:              "decapod:proof_contract",
			Provider:        "decapod_local",
			Pipeline:        "proof.repository_contract",
			Status:          "pending",
			RecordedStatus:  "configured",
			BindingStatus:   "exact_head",
			CandidateSHA:    headSHA,
			ObservedHeadSHA: headSHA,
			ComponentID:     ".decapod/governance",
			Summary:         summary,
			Required:        true,
			Anchor:          anchor,
		})
	}

	blocks := strings.Split(text, "[[proof.commands]]")
	for i := 1; i < len(blocks); i++ {
		blk := blocks[i]
		if nextSec := strings.Index(blk, "\n["); nextSec >= 0 {
			blk = blk[:nextSec]
		}
		parsed, err := parseSimpleTOML([]byte(blk))
		if err != nil {
			continue
		}
		rootMap := parsed[""]
		name := tomlString(rootMap["name"])
		if name == "" {
			continue
		}
		desc := tomlString(rootMap["description"])
		req := tomlBool(rootMap["required"], false)
		out = append(out, CIRunObservation{
			ID:              "decapod:proof_command:" + name,
			Provider:        "decapod_local",
			Pipeline:        "proof.commands",
			Job:             name,
			Status:          "pending",
			RecordedStatus:  "declared",
			BindingStatus:   "exact_head",
			CandidateSHA:    headSHA,
			ObservedHeadSHA: headSHA,
			ComponentID:     ".decapod/governance",
			Summary:         nonEmptyStr(desc, "Declared required proof command "+name),
			Required:        req,
			Anchor:          anchor,
		})
	}
	return out
}

func parseGovernanceReceiptRuns(raw []byte, anchor Anchor, headSHA string) []CIRunObservation {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil || doc == nil {
		return nil
	}
	var out []CIRunObservation

	docCandidateSHA := extractFirstNestedSHA(doc)

	if sections, ok := doc["sections"].(map[string]any); ok {
		if valSec, ok := sections["validation"].(map[string]any); ok {
			valSHA := nonEmptyStr(firstMapStr(valSec, "candidate_sha", "commit_sha", "head_sha"), docCandidateSHA)
			recStatus := firstMapStr(valSec, "verdict", "status", "result")
			if recStatus != "" {
				st, bind := bindReceiptToHead(recStatus, valSHA, headSHA)
				out = append(out, CIRunObservation{
					ID:              "governance:validation",
					Provider:        "decapod_local",
					Pipeline:        "decapod.validate",
					Status:          st,
					RecordedStatus:  recStatus,
					BindingStatus:   bind,
					CandidateSHA:    strings.ToLower(valSHA),
					ObservedHeadSHA: headSHA,
					ComponentID:     ".decapod/governance",
					CompletedAt:     firstMapStr(valSec, "validated_at", "updated_at", "timestamp"),
					Summary:         fmt.Sprintf("governance.json validation=%s (%s)", recStatus, bind),
					Required:        true,
					Anchor:          anchor,
				})
			}
		}

		if traj, ok := sections["trajectory"].(map[string]any); ok {
			trajSHA := nonEmptyStr(firstMapStr(traj, "candidate_sha", "commit_sha", "head_sha"), docCandidateSHA)
			if checks, ok := traj["checks"].([]any); ok {
				for idx, item := range checks {
					name := fmt.Sprintf("check-%d", idx+1)
					recStatus := ""
					itemSHA := trajSHA
					switch v := item.(type) {
					case string:
						if parts := strings.SplitN(v, "=", 2); len(parts) == 2 {
							name = strings.TrimSpace(parts[0])
							recStatus = strings.TrimSpace(parts[1])
						} else {
							recStatus = strings.TrimSpace(v)
						}
					case map[string]any:
						if n := firstMapStr(v, "name", "id", "check"); n != "" {
							name = n
						}
						recStatus = firstMapStr(v, "status", "result")
						if s := firstMapStr(v, "candidate_sha", "commit_sha", "head_sha"); s != "" {
							itemSHA = s
						}
					}
					if recStatus == "" {
						continue
					}
					st, bind := bindReceiptToHead(recStatus, itemSHA, headSHA)
					out = append(out, CIRunObservation{
						ID:              fmt.Sprintf("governance:trajectory:%s:%d", name, idx),
						Provider:        "decapod_local",
						Pipeline:        "governance.trajectory",
						Job:             name,
						Status:          st,
						RecordedStatus:  recStatus,
						BindingStatus:   bind,
						CandidateSHA:    strings.ToLower(itemSHA),
						ObservedHeadSHA: headSHA,
						ComponentID:     ".decapod/governance",
						Summary:         fmt.Sprintf("Trajectory check %s recorded %s (%s)", name, recStatus, bind),
						Anchor:          anchor,
					})
				}
			}
		}
	}
	return out
}

func readSQLiteReceipts(ctx context.Context, repoRoot string, anchor Anchor, headSHA string) ([]CIRunObservation, bool) {
	dbPath := filepath.Join(repoRoot, ".decapod", "data", "decapod.db")
	info, err := os.Lstat(dbPath)
	if err != nil || !info.Mode().IsRegular() {
		return nil, false
	}

	evalRoot, rErr := filepath.EvalSymlinks(repoRoot)
	evalDB, dErr := filepath.EvalSymlinks(dbPath)
	if rErr != nil || dErr != nil {
		return nil, false
	}
	rel, relErr := filepath.Rel(evalRoot, evalDB)
	if relErr != nil || !filepath.IsLocal(rel) {
		return nil, false
	}

	u := url.URL{Scheme: "file", Path: filepath.ToSlash(evalDB)}
	q := url.Values{}
	q.Set("mode", "ro")
	q.Add("_pragma", "query_only(1)")
	q.Add("_pragma", "busy_timeout(2000)")
	q.Add("_pragma", "temp_store(MEMORY)")
	u.RawQuery = q.Encode()

	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, false
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	qctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	tables := map[string]bool{}
	rows, err := db.QueryContext(qctx, `SELECT name FROM sqlite_master WHERE type='table' AND name IN ('proof_events','task_verification','health_cache')`)
	if err != nil {
		return nil, false
	}
	for rows.Next() {
		var name string
		if rows.Scan(&name) == nil {
			tables[name] = true
		}
	}
	_ = rows.Close()

	var out []CIRunObservation

	if tables["proof_events"] {
		cols := sqliteTableCols(qctx, db, "proof_events")
		idCol := sqliteFirstCol(cols, "id", "event_id")
		gateCol := sqliteFirstCol(cols, "gate", "command", "check_name", "name")
		resCol := sqliteFirstCol(cols, "result", "status")
		tsCol := sqliteFirstCol(cols, "ts", "created_at", "recorded_at")
		shaCol := sqliteFirstCol(cols, "candidate_sha", "commit_sha", "head_sha")
		metaCol := sqliteFirstCol(cols, "metadata", "details", "artifacts_json", "payload")

		query := fmt.Sprintf("SELECT %s, %s, %s, %s, %s, %s FROM proof_events ORDER BY rowid DESC LIMIT 64",
			sqliteExpr(idCol, "CAST(rowid AS TEXT)"),
			sqliteExpr(gateCol, "'proof_event'"),
			sqliteExpr(resCol, "''"),
			sqliteExpr(tsCol, "''"),
			sqliteExpr(shaCol, "''"),
			sqliteExpr(metaCol, "''"),
		)
		if pRows, pErr := db.QueryContext(qctx, query); pErr == nil {
			for pRows.Next() {
				var id, gate, res, ts, sha, meta string
				if pRows.Scan(&id, &gate, &res, &ts, &sha, &meta) != nil {
					continue
				}
				if sha == "" && meta != "" {
					sha = extractSHAFromJSONText(meta)
				}
				st, bind := bindReceiptToHead(res, sha, headSHA)
				out = append(out, CIRunObservation{
					ID:              "sqlite:proof_event:" + id,
					Provider:        "decapod_local",
					Pipeline:        "sqlite.proof_events",
					Job:             gate,
					RunID:           id,
					Status:          st,
					RecordedStatus:  res,
					BindingStatus:   bind,
					CandidateSHA:    strings.ToLower(strings.TrimSpace(sha)),
					ObservedHeadSHA: headSHA,
					ComponentID:     ".decapod/governance",
					CompletedAt:     ts,
					Summary:         fmt.Sprintf("proof_event %s=%s (%s)", gate, res, bind),
					Anchor:          anchor,
				})
			}
			_ = pRows.Close()
		}
	}

	if tables["task_verification"] {
		cols := sqliteTableCols(qctx, db, "task_verification")
		tidCol := sqliteFirstCol(cols, "task_id", "todo_id", "id")
		stCol := sqliteFirstCol(cols, "last_verified_status", "status")
		tsCol := sqliteFirstCol(cols, "last_verified_at", "updated_at")
		shaCol := sqliteFirstCol(cols, "candidate_sha", "commit_sha", "head_sha")
		artCol := sqliteFirstCol(cols, "artifacts_json", "verification_artifacts", "metadata")

		query := fmt.Sprintf("SELECT %s, %s, %s, %s, %s FROM task_verification ORDER BY rowid DESC LIMIT 64",
			sqliteExpr(tidCol, "CAST(rowid AS TEXT)"),
			sqliteExpr(stCol, "''"),
			sqliteExpr(tsCol, "''"),
			sqliteExpr(shaCol, "''"),
			sqliteExpr(artCol, "''"),
		)
		if vRows, vErr := db.QueryContext(qctx, query); vErr == nil {
			for vRows.Next() {
				var tid, res, ts, sha, art string
				if vRows.Scan(&tid, &res, &ts, &sha, &art) != nil {
					continue
				}
				if sha == "" && art != "" {
					sha = extractSHAFromJSONText(art)
				}
				st, bind := bindReceiptToHead(res, sha, headSHA)
				out = append(out, CIRunObservation{
					ID:              "sqlite:task_verification:" + tid,
					Provider:        "decapod_local",
					Pipeline:        "sqlite.task_verification",
					Job:             tid,
					RunID:           tid,
					Status:          st,
					RecordedStatus:  res,
					BindingStatus:   bind,
					CandidateSHA:    strings.ToLower(strings.TrimSpace(sha)),
					ObservedHeadSHA: headSHA,
					ComponentID:     ".decapod/governance",
					CompletedAt:     ts,
					Summary:         fmt.Sprintf("task_verification %s=%s (%s)", tid, res, bind),
					Anchor:          anchor,
				})
			}
			_ = vRows.Close()
		}
	}

	return out, true
}

func sqliteTableCols(ctx context.Context, db *sql.DB, table string) map[string]bool {
	cols := map[string]bool{}
	rows, err := db.QueryContext(ctx, "PRAGMA table_info("+table+")")
	if err != nil {
		return cols
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk) == nil {
			cols[strings.ToLower(name)] = true
		}
	}
	return cols
}

func sqliteFirstCol(cols map[string]bool, names ...string) string {
	for _, n := range names {
		if cols[strings.ToLower(n)] {
			return n
		}
	}
	return ""
}

func sqliteExpr(col, fallback string) string {
	if col == "" {
		return fallback
	}
	return "COALESCE(CAST(" + col + " AS TEXT), '')"
}

func extractFirstNestedSHA(m map[string]any) string {
	if s := firstMapStr(m, "candidate_sha", "commit_sha", "head_sha", "accepted_commit"); DetectHashAlg(s) != "" {
		return s
	}
	for _, key := range []string{"baseline", "sections", "validation", "trajectory", "candidate"} {
		if sub, ok := m[key].(map[string]any); ok {
			if s := extractFirstNestedSHA(sub); s != "" {
				return s
			}
		}
	}
	return ""
}

func extractSHAFromJSONText(raw string) string {
	var parsed any
	if json.Unmarshal([]byte(raw), &parsed) != nil {
		return ""
	}
	switch v := parsed.(type) {
	case map[string]any:
		return extractFirstNestedSHA(v)
	case []any:
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				if s := extractFirstNestedSHA(m); s != "" {
					return s
				}
			}
		}
	}
	return ""
}

func firstMapStr(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func truncateReceiptStr(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
