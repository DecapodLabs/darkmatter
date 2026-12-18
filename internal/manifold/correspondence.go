package manifold

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
)

var (

	signedExportedSymRe = regexp.MustCompile(`(?m)^([+-])\s*(?:pub(?:\([^)]*\))?\s+(?:async\s+)?(?:fn|struct|enum|trait|type|const)\s+([A-Za-z_][A-Za-z0-9_]{3,})|(?:func\s+(?:\([^)]*\)\s+)?|type\s+)([A-Z][A-Za-z0-9_]{3,})|export\s+(?:async\s+)?(?:function|class|interface|type|const)\s+([A-Za-z_][A-Za-z0-9_]{3,})|(?i:create\s+(?:or\s+replace\s+)?(?:table|function)\s+(?:if\s+not\s+exists\s+)?(?:public\.)?)([A-Za-z_][A-Za-z0-9_]{4,}))`)
)

func extractSignedSymbolsByComponent(patchText string) (removedByComp map[string]map[string]bool, addedByComp map[string]map[string]bool) {
	removedByComp = map[string]map[string]bool{}
	addedByComp = map[string]map[string]bool{}
	if patchText == "" {
		return removedByComp, addedByComp
	}

	sections := strings.Split(patchText, "diff --git ")
	for _, sec := range sections {
		if strings.TrimSpace(sec) == "" {
			continue
		}

		var oldPath, newPath string
		lines := strings.Split(sec, "\n")
		for _, ln := range lines {
			if strings.HasPrefix(ln, "--- a/") {
				oldPath = strings.TrimSpace(strings.TrimPrefix(ln, "--- a/"))
			} else if strings.HasPrefix(ln, "+++ b/") {
				newPath = strings.TrimSpace(strings.TrimPrefix(ln, "+++ b/"))
			}
			if strings.HasPrefix(ln, "@@ ") {
				break
			}
		}
		remComp := ""
		if oldPath != "" {
			remComp = ComponentIDForPath(oldPath)
		}
		addComp := ""
		if newPath != "" {
			addComp = ComponentIDForPath(newPath)
		}
		if remComp == "" && addComp == "" {
			continue
		}

		for _, m := range signedExportedSymRe.FindAllStringSubmatch(sec, 120) {
			sign := m[1]
			sym := ""
			for i := 2; i < len(m); i++ {
				if s := strings.TrimSpace(m[i]); s != "" {
					sym = s
					break
				}
			}
			if sym == "" || isGenericSymbol(sym) {
				continue
			}
			if sign == "-" && remComp != "" {
				if removedByComp[remComp] == nil {
					removedByComp[remComp] = map[string]bool{}
				}
				removedByComp[remComp][sym] = true
			} else if sign == "+" && addComp != "" {
				if addedByComp[addComp] == nil {
					addedByComp[addComp] = map[string]bool{}
				}
				addedByComp[addComp][sym] = true
			}
		}
	}

	return removedByComp, addedByComp
}

func ComputeSemanticCorrespondences(ctx context.Context, gr *gitRunner, wc *windowCache) []SemanticCorrespondence {
	if wc == nil || len(wc.rawRevs) == 0 {
		return []SemanticCorrespondence{}
	}

	var candidateIdx []int
	for i := len(wc.rawRevs) - 1; i >= 0 && len(candidateIdx) < 24; i-- {
		rr := wc.rawRevs[i]
		rn := wc.revisions[i]
		hasRename := false
		hasContract := false
		for _, f := range rr.Files {
			if f.Renamed {
				hasRename = true
			}
			if IsContractFile(f.Path) {
				hasContract = true
			}
		}
		multiCompWithBoth := len(rn.TouchedComponents) >= 2 && rr.Insertions > 0 && rr.Deletions > 0
		if hasRename || hasContract || multiCompWithBoth {
			candidateIdx = append(candidateIdx, i)
		}
	}

	for i, j := 0, len(candidateIdx)-1; i < j; i, j = i+1, j-1 {
		candidateIdx[i], candidateIdx[j] = candidateIdx[j], candidateIdx[i]
	}

	var out []SemanticCorrespondence
	seenID := map[string]bool{}

	for _, idx := range candidateIdx {
		rr := wc.rawRevs[idx]
		rn := wc.revisions[idx]

		relocByFrom := map[string]map[string][]string{}
		relocByTo := map[string]map[string][]string{}
		for _, f := range rr.Files {
			if f.Renamed && f.OldPath != "" {
				fromC := ComponentIDForPath(f.OldPath)
				toC := ComponentIDForPath(f.Path)
				if fromC != toC {
					if relocByFrom[fromC] == nil {
						relocByFrom[fromC] = map[string][]string{}
					}
					relocByFrom[fromC][toC] = append(relocByFrom[fromC][toC], f.OldPath+" -> "+f.Path)
					if relocByTo[toC] == nil {
						relocByTo[toC] = map[string][]string{}
					}
					relocByTo[toC][fromC] = append(relocByTo[toC][fromC], f.OldPath+" -> "+f.Path)
				}
			}
		}

		var inspectPaths []string
		compContractFiles := map[string][]string{}
		for _, f := range rr.Files {
			lang := DetectLanguage(f.Path)
			if lang == "go" || lang == "rust" || lang == "typescript" || lang == "javascript" || lang == "sql" {
				if len(inspectPaths) < 12 {
					inspectPaths = append(inspectPaths, f.Path)
				}
				if f.Renamed && f.OldPath != "" && len(inspectPaths) < 12 {
					inspectPaths = append(inspectPaths, f.OldPath)
				}
			}
			if IsContractFile(f.Path) {
				cid := ComponentIDForPath(f.Path)
				compContractFiles[cid] = append(compContractFiles[cid], f.Path)
			}
		}

		patchText := ""
		if len(inspectPaths) > 0 && (rr.Insertions > 0 && rr.Deletions > 0 || len(relocByFrom) > 0) {
			patchText = gr.readBoundedPatch(ctx, rr.SHA, inspectPaths)
		}
		removedByComp, addedByComp := extractSignedSymbolsByComponent(patchText)

		netRemoved := map[string]map[string]bool{}
		netAdded := map[string]map[string]bool{}
		for c, syms := range removedByComp {
			for s := range syms {
				if !addedByComp[c][s] {
					if netRemoved[c] == nil {
						netRemoved[c] = map[string]bool{}
					}
					netRemoved[c][s] = true
				}
			}
		}
		for c, syms := range addedByComp {
			for s := range syms {
				if !removedByComp[c][s] {
					if netAdded[c] == nil {
						netAdded[c] = map[string]bool{}
					}
					netAdded[c][s] = true
				}
			}
		}

		ambiguousPreds := map[string]bool{}
		transfersFromPred := map[string]map[string][]string{}
		transfersToSucc := map[string]map[string][]string{}

		for pred, remSyms := range netRemoved {
			competingBySucc := map[string][]string{}
			var conflictingSyms []string
			for sym := range remSyms {
				var receivers []string
				for succ, addSyms := range netAdded {
					if succ == pred {
						continue
					}
					if addSyms[sym] {
						receivers = append(receivers, succ)
					}
				}
				sort.Strings(receivers)
				if len(receivers) >= 2 {

					conflictingSyms = append(conflictingSyms, sym)
					for _, r := range receivers {
						competingBySucc[r] = append(competingBySucc[r], sym)
					}
				} else if len(receivers) == 1 {
					succ := receivers[0]
					if transfersFromPred[pred] == nil {
						transfersFromPred[pred] = map[string][]string{}
					}
					transfersFromPred[pred][succ] = append(transfersFromPred[pred][succ], sym)
					if transfersToSucc[succ] == nil {
						transfersToSucc[succ] = map[string][]string{}
					}
					transfersToSucc[succ][pred] = append(transfersToSucc[succ][pred], sym)
				}
			}

			if len(conflictingSyms) > 0 {
				sort.Strings(conflictingSyms)
				ambiguousPreds[pred] = true
				succIDs := sortedKeysSliceMap(competingBySucc)
				cands := make([]CompetingCandidate, 0, len(succIDs))
				evid := make([]string, 0, len(succIDs))
				for _, sid := range succIDs {
					syms := competingBySucc[sid]
					sort.Strings(syms)
					cands = append(cands, CompetingCandidate{
						ComponentID:    sid,
						SharedSymbols:  syms,
						EvidenceReason: fmt.Sprintf("independently declares removed exported symbol(s): %s", strings.Join(syms, ", ")),
					})
					evid = append(evid, fmt.Sprintf("%s claims %s", sid, strings.Join(syms, ", ")))
				}
				id := fmt.Sprintf("corr:ambig:%s:%s", rn.ShortSHA, pred)
				if !seenID[id] {
					seenID[id] = true
					out = append(out, SemanticCorrespondence{
						ID:                    id,
						Kind:                  "ambiguous",
						Status:                "ambiguous",
						RevisionSHA:           rn.SHA,
						ShortSHA:              rn.ShortSHA,
						Timestamp:             rn.Timestamp,
						PredecessorComponents: []string{pred},
						SuccessorComponents:   succIDs,
						WitnessKind:           "competing_symbol_witnesses",
						WitnessEvidence:       evid,
						CompetingCandidates:   cands,
						Note:                  "Multiple candidate successors independently introduced identical exported symbols removed from predecessor; retained explicitly as ambiguous rather than collapsing into false identity.",
					})
				}
			}
		}

		for fromC, toMap := range relocByFrom {
			if ambiguousPreds[fromC] {
				continue
			}
			for toC, moves := range toMap {
				if transfersFromPred[fromC] == nil {
					transfersFromPred[fromC] = map[string][]string{}
				}
				if transfersToSucc[toC] == nil {
					transfersToSucc[toC] = map[string][]string{}
				}
				for _, mv := range moves {
					transfersFromPred[fromC][toC] = append(transfersFromPred[fromC][toC], "git-mv:"+mv)
					transfersToSucc[toC][fromC] = append(transfersToSucc[toC][fromC], "git-mv:"+mv)
				}
			}
		}

		emittedPairs := map[string]bool{}
		for _, pred := range sortedKeysNested(transfersFromPred) {
			if ambiguousPreds[pred] {
				continue
			}
			succMap := transfersFromPred[pred]
			if len(succMap) < 2 {
				continue
			}
			succs := sortedKeysSliceMap(succMap)
			var evid []string
			for _, s := range succs {
				emittedPairs[pred+"->"+s] = true
				items := succMap[s]
				sort.Strings(items)
				evid = append(evid, fmt.Sprintf("%s -> %s (%s)", pred, s, strings.Join(items, ", ")))
			}
			id := fmt.Sprintf("corr:split:%s:%s", rn.ShortSHA, pred)
			if !seenID[id] {
				seenID[id] = true
				out = append(out, SemanticCorrespondence{
					ID:                    id,
					Kind:                  "split_1_to_n",
					Status:                "established",
					RevisionSHA:           rn.SHA,
					ShortSHA:              rn.ShortSHA,
					Timestamp:             rn.Timestamp,
					PredecessorComponents: []string{pred},
					SuccessorComponents:   succs,
					WitnessKind:           "exported_symbol_split",
					WitnessEvidence:       evid,
					Note:                  fmt.Sprintf("Predecessor %s split responsibilities across %d successor components via witnessed symbol/file transfer.", pred, len(succs)),
				})
			}
		}

		for _, succ := range sortedKeysNested(transfersToSucc) {
			predMap := transfersToSucc[succ]
			var preds []string
			for _, p := range sortedKeysSliceMap(predMap) {
				if ambiguousPreds[p] {
					continue
				}
				preds = append(preds, p)
			}
			if len(preds) < 2 {
				continue
			}
			var evid []string
			for _, p := range preds {
				emittedPairs[p+"->"+succ] = true
				items := predMap[p]
				sort.Strings(items)
				evid = append(evid, fmt.Sprintf("%s -> %s (%s)", p, succ, strings.Join(items, ", ")))
			}
			id := fmt.Sprintf("corr:merge:%s:%s", rn.ShortSHA, succ)
			if !seenID[id] {
				seenID[id] = true
				out = append(out, SemanticCorrespondence{
					ID:                    id,
					Kind:                  "merge_n_to_1",
					Status:                "established",
					RevisionSHA:           rn.SHA,
					ShortSHA:              rn.ShortSHA,
					Timestamp:             rn.Timestamp,
					PredecessorComponents: preds,
					SuccessorComponents:   []string{succ},
					WitnessKind:           "exported_symbol_merge",
					WitnessEvidence:       evid,
					Note:                  fmt.Sprintf("%d predecessor components consolidated into %s via witnessed symbol/file transfer.", len(preds), succ),
				})
			}
		}

		for _, pred := range sortedKeysNested(transfersFromPred) {
			if ambiguousPreds[pred] {
				continue
			}
			for _, succ := range sortedKeysSliceMap(transfersFromPred[pred]) {
				if emittedPairs[pred+"->"+succ] {
					continue
				}
				items := transfersFromPred[pred][succ]
				sort.Strings(items)
				id := fmt.Sprintf("corr:reloc:%s:%s:%s", rn.ShortSHA, pred, succ)
				if !seenID[id] {
					seenID[id] = true
					out = append(out, SemanticCorrespondence{
						ID:                    id,
						Kind:                  "relocation",
						Status:                "established",
						RevisionSHA:           rn.SHA,
						ShortSHA:              rn.ShortSHA,
						Timestamp:             rn.Timestamp,
						PredecessorComponents: []string{pred},
						SuccessorComponents:   []string{succ},
						WitnessKind:           "git_rename_symbol_continuity",
						WitnessEvidence:       items,
						Note:                  fmt.Sprintf("Architectural object relocated from %s to %s with preserved identity.", pred, succ),
					})
				}
			}
		}

		for _, cid := range rn.TouchedComponents {
			if ambiguousPreds[cid] || len(transfersFromPred[cid]) > 0 {
				continue
			}
			rem := sortedKeys(netRemoved[cid])
			add := sortedKeys(netAdded[cid])
			if len(rem) == 0 || len(add) == 0 {
				continue
			}
			hasContractOrGov := len(compContractFiles[cid]) > 0 || len(rn.SpecsTouched) > 0 || (rn.GovernanceSummary != nil && len(rn.GovernanceSummary.Boundaries) > 0)
			if !hasContractOrGov && (len(rem) < 2 || len(add) < 2) {
				continue
			}
			evid := []string{
				"removed exports: " + strings.Join(rem[:minInt(4, len(rem))], ", "),
				"added exports: " + strings.Join(add[:minInt(4, len(add))], ", "),
			}
			if len(compContractFiles[cid]) > 0 {
				evid = append(evid, "contract file: "+path.Base(compContractFiles[cid][0]))
			}
			if len(rn.SpecsTouched) > 0 {
				evid = append(evid, "living specs updated: "+strings.Join(rn.SpecsTouched, ", "))
			}
			id := fmt.Sprintf("corr:shift:%s:%s", rn.ShortSHA, cid)
			if !seenID[id] {
				seenID[id] = true
				out = append(out, SemanticCorrespondence{
					ID:                    id,
					Kind:                  "same_path_responsibility_shift",
					Status:                "established",
					RevisionSHA:           rn.SHA,
					ShortSHA:              rn.ShortSHA,
					Timestamp:             rn.Timestamp,
					PredecessorComponents: []string{cid},
					SuccessorComponents:   []string{cid},
					WitnessKind:           "contract_and_spec_shift",
					WitnessEvidence:       evid,
					Note:                  fmt.Sprintf("Component %s retained its repository path while replacing exported contract responsibilities.", cid),
				})
			}
		}
	}

	if out == nil {
		out = []SemanticCorrespondence{}
	}
	return out
}

func sortedKeysSliceMap(m map[string][]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeysNested(m map[string]map[string][]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
