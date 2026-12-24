package sqliteadapter

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const sqlite3HeaderMagic = "SQLite format 3\x00"

type DiscoveredRepo struct {
	ID       string
	Name     string
	RepoRoot string
	Reader   *Reader
}

// ScanError describes a non-fatal or root-level project directory discovery
// failure while preserving the structured report (including any readable
// repositories that were discovered alongside broken siblings).
type ScanError struct {
	Report snapshot.DiscoveryReport
	Cause  error
}

func (e *ScanError) Error() string {
	if e == nil {
		return ""
	}
	if strings.TrimSpace(e.Report.Summary) != "" {
		return e.Report.Summary
	}
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return fmt.Sprintf("project directory discovery failed (%s)", e.Report.Status)
}

func (e *ScanError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func DefaultScanDir() string {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		return ""
	}
	if runtime.GOOS == "darwin" {
		return macScanDir(home)
	}
	return filepath.Join(home, "src")
}

// Keep a saved root as one path, including commas. A disconnected drive
// must not silently cause a different folder to be scanned.
func macScanDir(home string) string {
	pref := filepath.Join(home, "Library", "Application Support", "Darkmatter", "scan-root")
	info, err := os.Lstat(pref)
	if err == nil && info.Mode().IsRegular() && info.Size() <= 4096 {
		if raw, err := os.ReadFile(pref); err == nil && filepath.IsAbs(string(raw)) && !strings.ContainsRune(string(raw), 0) {
			return string(raw)
		}
	}
	return filepath.Join(home, "src")
}

func ScanDirectories(scanDirs []string) ([]DiscoveredRepo, error) {
	repos, report, cause := scanDirectoriesInternal(scanDirs)
	if report.IssueCount > 0 {
		return repos, &ScanError{Report: report, Cause: cause}
	}
	return repos, nil
}

func ScanDirectoriesDetailed(scanDirs []string) ([]DiscoveredRepo, snapshot.DiscoveryReport) {
	repos, report, _ := scanDirectoriesInternal(scanDirs)
	return repos, report
}

func scanDirectoriesInternal(scanDirs []string) ([]DiscoveredRepo, snapshot.DiscoveryReport, error) {
	seenPaths := map[string]bool{}
	seenRoots := map[string]bool{}
	var out []DiscoveredRepo
	var scannedPaths []string
	var roots []snapshot.DiscoveryRootStatus
	var issues []snapshot.DiscoveryIssue
	var firstCause error

	recordCause := func(err error) {
		if firstCause == nil && err != nil {
			firstCause = err
		}
	}

	rootMissingCount := 0
	rootUnreadableCount := 0

	for _, rawRoot := range scanDirs {
		dir := expandHome(strings.TrimSpace(rawRoot))
		if dir == "" {
			continue
		}
		absRoot, err := filepath.Abs(dir)
		if err != nil {
			recordCause(err)
			rootUnreadableCount++
			scannedPaths = append(scannedPaths, dir)
			msg := fmt.Sprintf("Project directory path cannot be resolved (%s): %s", sanitizeScanErr(err), dir)
			issues = append(issues, snapshot.DiscoveryIssue{
				Scope:   "root",
				Code:    "unreadable_root",
				Path:    dir,
				Message: msg,
			})
			roots = append(roots, snapshot.DiscoveryRootStatus{
				Path:       dir,
				Status:     string(snapshot.DiscoveryStatusUnreadableRoot),
				IssueCount: 1,
				Message:    msg,
			})
			continue
		}
		if seenRoots[absRoot] {
			continue
		}
		seenRoots[absRoot] = true
		scannedPaths = append(scannedPaths, absRoot)

		rootInfo, statErr := os.Stat(absRoot)
		if statErr != nil {
			recordCause(statErr)
			if errors.Is(statErr, os.ErrNotExist) {
				rootMissingCount++
				msg := fmt.Sprintf("Project directory does not exist: %s", absRoot)
				if linfo, lerr := os.Lstat(absRoot); lerr == nil && linfo.Mode()&os.ModeSymlink != 0 {
					msg = fmt.Sprintf("Project directory symlink target does not exist: %s", absRoot)
				}
				issues = append(issues, snapshot.DiscoveryIssue{
					Scope:   "root",
					Code:    "missing_root",
					Path:    absRoot,
					Message: msg,
				})
				roots = append(roots, snapshot.DiscoveryRootStatus{
					Path:       absRoot,
					Status:     string(snapshot.DiscoveryStatusMissingRoot),
					IssueCount: 1,
					Message:    msg,
				})
				continue
			}
			rootUnreadableCount++
			msg := fmt.Sprintf("Project directory cannot be accessed (%s): %s", sanitizeScanErr(statErr), absRoot)
			if errors.Is(statErr, os.ErrPermission) {
				msg = fmt.Sprintf("Project directory is not readable (permission denied): %s", absRoot)
			}
			issues = append(issues, snapshot.DiscoveryIssue{
				Scope:   "root",
				Code:    "unreadable_root",
				Path:    absRoot,
				Message: msg,
			})
			roots = append(roots, snapshot.DiscoveryRootStatus{
				Path:       absRoot,
				Status:     string(snapshot.DiscoveryStatusUnreadableRoot),
				IssueCount: 1,
				Message:    msg,
			})
			continue
		}
		if !rootInfo.IsDir() {
			recordCause(syscall.ENOTDIR)
			rootUnreadableCount++
			msg := fmt.Sprintf("Scanned path is not a directory: %s", absRoot)
			issues = append(issues, snapshot.DiscoveryIssue{
				Scope:   "root",
				Code:    "not_directory",
				Path:    absRoot,
				Message: msg,
			})
			roots = append(roots, snapshot.DiscoveryRootStatus{
				Path:       absRoot,
				Status:     string(snapshot.DiscoveryStatusUnreadableRoot),
				IssueCount: 1,
				Message:    msg,
			})
			continue
		}

		realRoot, err := filepath.EvalSymlinks(absRoot)
		if err != nil {
			recordCause(err)
			if errors.Is(err, os.ErrNotExist) {
				rootMissingCount++
				msg := fmt.Sprintf("Project directory does not exist: %s", absRoot)
				issues = append(issues, snapshot.DiscoveryIssue{
					Scope:   "root",
					Code:    "missing_root",
					Path:    absRoot,
					Message: msg,
				})
				roots = append(roots, snapshot.DiscoveryRootStatus{
					Path:       absRoot,
					Status:     string(snapshot.DiscoveryStatusMissingRoot),
					IssueCount: 1,
					Message:    msg,
				})
				continue
			}
			rootUnreadableCount++
			msg := fmt.Sprintf("Project directory cannot be resolved (%s): %s", sanitizeScanErr(err), absRoot)
			issues = append(issues, snapshot.DiscoveryIssue{
				Scope:   "root",
				Code:    "unreadable_root",
				Path:    absRoot,
				Message: msg,
			})
			roots = append(roots, snapshot.DiscoveryRootStatus{
				Path:       absRoot,
				Status:     string(snapshot.DiscoveryStatusUnreadableRoot),
				IssueCount: 1,
				Message:    msg,
			})
			continue
		}

		entries, err := os.ReadDir(realRoot)
		if err != nil {
			recordCause(err)
			rootUnreadableCount++
			msg := fmt.Sprintf("Unable to read project directory (%s): %s", sanitizeScanErr(err), absRoot)
			if errors.Is(err, os.ErrPermission) {
				msg = fmt.Sprintf("Project directory is not readable (permission denied): %s", absRoot)
			}
			issues = append(issues, snapshot.DiscoveryIssue{
				Scope:   "root",
				Code:    "unreadable_root",
				Path:    absRoot,
				Message: msg,
			})
			roots = append(roots, snapshot.DiscoveryRootStatus{
				Path:       absRoot,
				Status:     string(snapshot.DiscoveryStatusUnreadableRoot),
				IssueCount: 1,
				Message:    msg,
			})
			continue
		}

		rootDiscovered := 0
		rootIssues := 0
		addEntryIssue := func(code, entryName, entryPath, msg string, cause error) {
			recordCause(cause)
			rootIssues++
			issues = append(issues, snapshot.DiscoveryIssue{
				Scope:   "entry",
				Code:    code,
				Path:    entryPath,
				Entry:   entryName,
				Message: msg,
			})
		}

		for _, entry := range entries {
			name := entry.Name()
			if name == "" || strings.HasPrefix(name, ".") || strings.Contains(name, "..") {
				continue
			}
			childPath := filepath.Join(realRoot, name)
			displayChildPath := filepath.Join(absRoot, name)

			linfo, lerr := os.Lstat(childPath)
			if lerr != nil {
				if errors.Is(lerr, os.ErrNotExist) {
					continue
				}
				addEntryIssue("unreadable_entry", name, displayChildPath, fmt.Sprintf("Skipped %s: unable to inspect entry (%s).", name, sanitizeScanErr(lerr)), lerr)
				continue
			}

			realChild, err := filepath.EvalSymlinks(childPath)
			if err != nil {
				if linfo.Mode()&os.ModeSymlink != 0 && errors.Is(err, os.ErrNotExist) {
					addEntryIssue("broken_symlink", name, displayChildPath, fmt.Sprintf("Skipped %s: broken symlink target is missing.", name), err)
				} else if errors.Is(err, os.ErrPermission) {
					addEntryIssue("unreadable_entry", name, displayChildPath, fmt.Sprintf("Skipped %s: directory is unreadable (permission denied).", name), err)
				} else {
					addEntryIssue("unreadable_entry", name, displayChildPath, fmt.Sprintf("Skipped %s: unable to resolve entry (%s).", name, sanitizeScanErr(err)), err)
				}
				continue
			}

			rel, err := filepath.Rel(realRoot, realChild)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
				// Symlinks escaping the configured scan root are silently skipped
				// without disclosing external targets.
				continue
			}

			info, err := os.Stat(realChild)
			if err != nil {
				if errors.Is(err, os.ErrPermission) {
					addEntryIssue("unreadable_entry", name, displayChildPath, fmt.Sprintf("Skipped %s: directory is unreadable (permission denied).", name), err)
				} else if !errors.Is(err, os.ErrNotExist) {
					addEntryIssue("unreadable_entry", name, displayChildPath, fmt.Sprintf("Skipped %s: unable to stat entry (%s).", name, sanitizeScanErr(err)), err)
				}
				continue
			}
			if !info.IsDir() {
				continue
			}

			// Verify read-only openability of the immediate child directory so
			// unreadable sibling directories (e.g. chmod 0000 / 0111) are never
			// silently mistaken for empty folders.
			dirHandle, openDirErr := os.Open(realChild)
			if openDirErr != nil {
				if errors.Is(openDirErr, os.ErrPermission) {
					addEntryIssue("unreadable_entry", name, displayChildPath, fmt.Sprintf("Skipped %s: directory is unreadable (permission denied).", name), openDirErr)
				} else {
					addEntryIssue("unreadable_entry", name, displayChildPath, fmt.Sprintf("Skipped %s: directory cannot be opened (%s).", name, sanitizeScanErr(openDirErr)), openDirErr)
				}
				continue
			}
			_ = dirHandle.Close()

			decapodDir := filepath.Join(realChild, ".decapod")
			decInfo, decErr := os.Stat(decapodDir)
			if decErr != nil {
				if errors.Is(decErr, os.ErrPermission) {
					addEntryIssue("unreadable_entry", name, displayChildPath, fmt.Sprintf("Skipped %s: directory cannot be traversed (permission denied).", name), decErr)
					continue
				}
				if errors.Is(decErr, os.ErrNotExist) {
					if gitCode, gitMsg, gitErr := checkBrokenGitEntry(realChild, name); gitCode != "" {
						addEntryIssue(gitCode, name, displayChildPath, gitMsg, gitErr)
					}
					continue
				}
				addEntryIssue("unreadable_entry", name, displayChildPath, fmt.Sprintf("Skipped %s: unable to inspect .decapod (%s).", name, sanitizeScanErr(decErr)), decErr)
				continue
			}
			if !decInfo.IsDir() {
				addEntryIssue("invalid_store", name, displayChildPath, fmt.Sprintf("Skipped %s: .decapod is not a directory.", name), syscall.ENOTDIR)
				continue
			}

			dataDir := filepath.Join(decapodDir, "data")
			dataInfo, dataErr := os.Stat(dataDir)
			if dataErr != nil {
				if errors.Is(dataErr, os.ErrNotExist) {
					continue
				}
				if errors.Is(dataErr, os.ErrPermission) {
					addEntryIssue("unreadable_store", name, displayChildPath, fmt.Sprintf("Skipped %s: .decapod/data is unreadable (permission denied).", name), dataErr)
				} else {
					addEntryIssue("unreadable_store", name, displayChildPath, fmt.Sprintf("Skipped %s: unable to inspect .decapod/data (%s).", name, sanitizeScanErr(dataErr)), dataErr)
				}
				continue
			}
			if !dataInfo.IsDir() {
				addEntryIssue("invalid_store", name, displayChildPath, fmt.Sprintf("Skipped %s: .decapod/data is not a directory.", name), syscall.ENOTDIR)
				continue
			}

			dbPath := filepath.Join(dataDir, "decapod.db")
			dbLInfo, dbLErr := os.Lstat(dbPath)
			if dbLErr != nil {
				if errors.Is(dbLErr, os.ErrNotExist) {
					continue
				}
				if errors.Is(dbLErr, os.ErrPermission) {
					addEntryIssue("unreadable_store", name, displayChildPath, fmt.Sprintf("Skipped %s: .decapod/data/decapod.db is unreadable (permission denied).", name), dbLErr)
				} else {
					addEntryIssue("unreadable_store", name, displayChildPath, fmt.Sprintf("Skipped %s: unable to inspect .decapod/data/decapod.db (%s).", name, sanitizeScanErr(dbLErr)), dbLErr)
				}
				continue
			}

			realDB, err := filepath.EvalSymlinks(dbPath)
			if err != nil {
				if dbLInfo.Mode()&os.ModeSymlink != 0 && errors.Is(err, os.ErrNotExist) {
					addEntryIssue("broken_symlink", name, displayChildPath, fmt.Sprintf("Skipped %s: .decapod/data/decapod.db symlink target is missing.", name), err)
				} else {
					addEntryIssue("unreadable_store", name, displayChildPath, fmt.Sprintf("Skipped %s: .decapod/data/decapod.db cannot be resolved (%s).", name, sanitizeScanErr(err)), err)
				}
				continue
			}
			relDB, err := filepath.Rel(realChild, realDB)
			if err != nil || strings.HasPrefix(relDB, "..") || filepath.IsAbs(relDB) {
				// Store symlink escaping repository root is skipped without leaking target.
				continue
			}
			dbInfo, err := os.Stat(realDB)
			if err != nil {
				addEntryIssue("unreadable_store", name, displayChildPath, fmt.Sprintf("Skipped %s: .decapod/data/decapod.db cannot be accessed (%s).", name, sanitizeScanErr(err)), err)
				continue
			}
			if !dbInfo.Mode().IsRegular() {
				addEntryIssue("invalid_store", name, displayChildPath, fmt.Sprintf("Skipped %s: .decapod/data/decapod.db is not a regular file.", name), syscall.EISDIR)
				continue
			}

			if storeCode, storeMsg, storeErr := verifyReadableSQLiteStore(realDB, dbInfo, name); storeCode != "" {
				addEntryIssue(storeCode, name, displayChildPath, storeMsg, storeErr)
				continue
			}

			if seenPaths[realChild] {
				continue
			}
			seenPaths[realChild] = true
			rootDiscovered++
			out = append(out, discoveredCheckout(realChild))
		}

		rootStatus := "ok"
		rootMsg := ""
		switch {
		case rootDiscovered > 0 && rootIssues > 0:
			rootStatus = string(snapshot.DiscoveryStatusPartialError)
			rootMsg = fmt.Sprintf("Discovered %d readable project(s) and skipped %d unreadable or broken entry(ies).", rootDiscovered, rootIssues)
		case rootDiscovered == 0 && rootIssues > 0:
			rootStatus = string(snapshot.DiscoveryStatusPartialError)
			rootMsg = fmt.Sprintf("0 readable projects discovered; skipped %d unreadable or broken entry(ies).", rootIssues)
		case rootDiscovered == 0:
			rootStatus = string(snapshot.DiscoveryStatusEmpty)
			rootMsg = "Readable directory with 0 repositories containing .decapod/data/decapod.db."
		}
		roots = append(roots, snapshot.DiscoveryRootStatus{
			Path:            absRoot,
			Status:          rootStatus,
			DiscoveredCount: rootDiscovered,
			IssueCount:      rootIssues,
			Message:         rootMsg,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	sort.Slice(issues, func(i, j int) bool {
		if issues[i].Scope != issues[j].Scope {
			return issues[i].Scope < issues[j].Scope
		}
		if issues[i].Path != issues[j].Path {
			return issues[i].Path < issues[j].Path
		}
		return issues[i].Code < issues[j].Code
	})

	if scannedPaths == nil {
		scannedPaths = []string{}
	}

	status := classifyDiscoveryStatus(len(out), len(roots), rootMissingCount, rootUnreadableCount, len(issues))
	report := snapshot.DiscoveryReport{
		Status:          status,
		ScannedPaths:    scannedPaths,
		Roots:           roots,
		DiscoveredCount: len(out),
		IssueCount:      len(issues),
		Issues:          issues,
		Recovery:        snapshot.DefaultDiscoveryRecovery(),
		ReadOnly:        true,
	}
	report.Summary = snapshot.FormatDiscoverySummary(report)
	return out, report, firstCause
}

func classifyDiscoveryStatus(discovered, totalRoots, rootMissing, rootUnreadable, totalIssues int) snapshot.DiscoveryStatus {
	switch {
	case discovered > 0 && totalIssues == 0:
		return snapshot.DiscoveryStatusReady
	case discovered > 0 && totalIssues > 0:
		return snapshot.DiscoveryStatusPartialError
	case totalIssues == 0:
		return snapshot.DiscoveryStatusEmpty
	case rootUnreadable > 0:
		return snapshot.DiscoveryStatusUnreadableRoot
	case rootMissing > 0 && rootMissing == totalRoots:
		return snapshot.DiscoveryStatusMissingRoot
	default:
		return snapshot.DiscoveryStatusPartialError
	}
}

func verifyReadableSQLiteStore(realDB string, dbInfo os.FileInfo, name string) (code, msg string, err error) {
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		sinfo, serr := os.Lstat(realDB + suffix)
		switch {
		case errors.Is(serr, os.ErrNotExist):
		case serr != nil:
			return "unreadable_store", fmt.Sprintf("Skipped %s: local SQLite sidecar %s is unreadable (%s).", name, suffix, sanitizeScanErr(serr)), serr
		case !sinfo.Mode().IsRegular():
			return "invalid_store", fmt.Sprintf("Skipped %s: local SQLite sidecar %s is not a regular file.", name, suffix), errors.New("non-regular SQLite sidecar")
		}
	}
	f, openErr := os.Open(realDB)
	if openErr != nil {
		if errors.Is(openErr, os.ErrPermission) {
			return "unreadable_store", fmt.Sprintf("Skipped %s: .decapod/data/decapod.db is unreadable (permission denied).", name), openErr
		}
		return "unreadable_store", fmt.Sprintf("Skipped %s: .decapod/data/decapod.db cannot be opened (%s).", name, sanitizeScanErr(openErr)), openErr
	}
	var hdr [16]byte
	n, readErr := io.ReadFull(f, hdr[:])
	_ = f.Close()
	if dbInfo.Size() > 0 {
		if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
			return "unreadable_store", fmt.Sprintf("Skipped %s: .decapod/data/decapod.db cannot be read (%s).", name, sanitizeScanErr(readErr)), readErr
		}
		if n < len(sqlite3HeaderMagic) || string(hdr[:]) != sqlite3HeaderMagic {
			return "corrupt_store", fmt.Sprintf("Skipped %s: .decapod/data/decapod.db is corrupt or not a SQLite database.", name), errors.New("corrupt SQLite header")
		}
	}
	return "", "", nil
}

func checkBrokenGitEntry(realChild, name string) (code, msg string, err error) {
	gitPath := filepath.Join(realChild, ".git")
	gInfo, gErr := os.Lstat(gitPath)
	if gErr != nil {
		if errors.Is(gErr, os.ErrNotExist) {
			return "", "", nil
		}
		if errors.Is(gErr, os.ErrPermission) {
			return "unreadable_git", fmt.Sprintf("Skipped %s: .git metadata is unreadable (permission denied).", name), gErr
		}
		return "unreadable_git", fmt.Sprintf("Skipped %s: .git metadata cannot be inspected (%s).", name, sanitizeScanErr(gErr)), gErr
	}
	if gInfo.Mode()&os.ModeSymlink != 0 {
		if _, err := filepath.EvalSymlinks(gitPath); err != nil {
			return "broken_symlink", fmt.Sprintf("Skipped %s: .git symlink target cannot be resolved.", name), err
		}
		return "", "", nil
	}
	if gInfo.IsDir() {
		f, openErr := os.Open(gitPath)
		if openErr != nil {
			if errors.Is(openErr, os.ErrPermission) {
				return "unreadable_git", fmt.Sprintf("Skipped %s: .git directory is unreadable (permission denied).", name), openErr
			}
			return "unreadable_git", fmt.Sprintf("Skipped %s: .git directory cannot be opened (%s).", name, sanitizeScanErr(openErr)), openErr
		}
		_ = f.Close()
		if _, headErr := os.Stat(filepath.Join(gitPath, "HEAD")); headErr != nil && errors.Is(headErr, os.ErrPermission) {
			return "unreadable_git", fmt.Sprintf("Skipped %s: .git/HEAD is unreadable (permission denied).", name), headErr
		}
		return "", "", nil
	}
	if gInfo.Mode().IsRegular() {
		f, openErr := os.Open(gitPath)
		if openErr != nil {
			if errors.Is(openErr, os.ErrPermission) {
				return "unreadable_git", fmt.Sprintf("Skipped %s: .git pointer file is unreadable (permission denied).", name), openErr
			}
			return "unreadable_git", fmt.Sprintf("Skipped %s: .git pointer file cannot be opened (%s).", name, sanitizeScanErr(openErr)), openErr
		}
		_ = f.Close()
	}
	return "", "", nil
}

func sanitizeScanErr(err error) string {
	if err == nil {
		return "unknown error"
	}
	switch {
	case errors.Is(err, os.ErrPermission):
		return "permission denied"
	case errors.Is(err, os.ErrNotExist):
		return "not found"
	case errors.Is(err, syscall.ENOTDIR):
		return "not a directory"
	case errors.Is(err, syscall.EISDIR):
		return "is a directory"
	case errors.Is(err, syscall.ELOOP):
		return "too many symlink levels"
	default:
		return "I/O error"
	}
}

func FromPaths(paths []string) ([]DiscoveredRepo, error) {
	seenPaths := map[string]bool{}
	var out []DiscoveredRepo

	for _, raw := range paths {
		p := expandHome(strings.TrimSpace(raw))
		if p == "" {
			continue
		}
		absPath, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}
		realPath, err := filepath.EvalSymlinks(absPath)
		if err != nil {
			return nil, errors.New("repository path is not a readable directory: " + raw)
		}
		info, err := os.Stat(realPath)
		if err != nil || !info.IsDir() {
			return nil, errors.New("repository path is not a readable directory: " + raw)
		}
		if seenPaths[realPath] {
			continue
		}
		seenPaths[realPath] = true
		out = append(out, discoveredCheckout(realPath))
	}
	return out, nil
}

func canonicalCheckoutID(repoRoot string) string {
	absolute, err := filepath.Abs(repoRoot)
	if err != nil {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return ""
	}
	return resolvedCheckoutID(resolved)
}

func resolvedCheckoutID(realRoot string) string {
	return fmt.Sprintf("checkout-%x", sha256.Sum256([]byte(realRoot)))
}

func discoveredCheckout(realRoot string) DiscoveredRepo {
	return DiscoveredRepo{
		ID:       resolvedCheckoutID(realRoot),
		Name:     detectRepoName(realRoot),
		RepoRoot: realRoot,
		Reader:   New(realRoot),
	}
}

func expandHome(p string) string {
	if p == "~" {
		if h, err := os.UserHomeDir(); err == nil {
			return h
		}
	}
	if strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, p[2:])
		}
	}
	return p
}
