package sqliteadapter

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type DiscoveredRepo struct {
	ID       string
	Name     string
	RepoRoot string
	Reader   *Reader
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
	seenPaths := map[string]bool{}
	var out []DiscoveredRepo

	for _, rawRoot := range scanDirs {
		dir := expandHome(strings.TrimSpace(rawRoot))
		if dir == "" {
			continue
		}
		absRoot, err := filepath.Abs(dir)
		if err != nil {
			continue
		}
		realRoot, err := filepath.EvalSymlinks(absRoot)
		if err != nil {
			continue
		}
		entries, err := os.ReadDir(realRoot)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if name == "" || strings.HasPrefix(name, ".") || strings.Contains(name, "..") {
				continue
			}
			childPath := filepath.Join(realRoot, name)

			realChild, err := filepath.EvalSymlinks(childPath)
			if err != nil {
				continue
			}
			rel, err := filepath.Rel(realRoot, realChild)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
				continue
			}
			info, err := os.Stat(realChild)
			if err != nil || !info.IsDir() {
				continue
			}

			dbPath := filepath.Join(realChild, ".decapod", "data", "decapod.db")
			realDB, err := filepath.EvalSymlinks(dbPath)
			if err != nil {
				continue
			}
			relDB, err := filepath.Rel(realChild, realDB)
			if err != nil || strings.HasPrefix(relDB, "..") || filepath.IsAbs(relDB) {
				continue
			}
			dbInfo, err := os.Stat(realDB)
			if err != nil || dbInfo.IsDir() {
				continue
			}
			if seenPaths[realChild] {
				continue
			}
			seenPaths[realChild] = true

			out = append(out, discoveredCheckout(realChild))
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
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
