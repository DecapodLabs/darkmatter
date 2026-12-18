package sdlc

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	maxConfigFileBytes = 512 * 1024
	maxRepoConfigBytes = 256 * 1024
)

type CredentialSlotConfig struct {
	SlotName string   `json:"slot_name"`
	Header   string   `json:"header"`
	Prefix   string   `json:"prefix,omitempty"`
	EnvVar   string   `json:"env_var,omitempty"`
	Hosts    []string `json:"hosts,omitempty"`
}

type ExtensionConfig struct {
	ID              string                          `json:"id"`
	Name            string                          `json:"name"`
	Runtime         RuntimeKind                     `json:"runtime"`
	Enabled         bool                            `json:"enabled"`
	BinaryPath      string                          `json:"binary_path,omitempty"`
	SHA256          string                          `json:"sha256,omitempty"`
	Args            []string                        `json:"args,omitempty"`
	AllowedHosts    []string                        `json:"allowed_hosts,omitempty"`
	TimeoutSeconds  int                             `json:"timeout_seconds,omitempty"`
	CacheTTLSeconds int                             `json:"cache_ttl_seconds,omitempty"`
	RateLimitPerMin int                             `json:"rate_limit_per_min,omitempty"`
	Capabilities    []string                        `json:"capabilities,omitempty"`
	CredentialSlots map[string]CredentialSlotConfig `json:"credential_slots,omitempty"`
}

func (c ExtensionConfig) Timeout() time.Duration {
	if c.TimeoutSeconds <= 0 {
		return DefaultExtensionTimeout
	}
	d := time.Duration(c.TimeoutSeconds) * time.Second
	if d > MaxExtensionTimeout {
		return MaxExtensionTimeout
	}
	return d
}

func (c ExtensionConfig) CacheTTL() time.Duration {
	if c.CacheTTLSeconds <= 0 {
		return DefaultCacheTTL
	}
	d := time.Duration(c.CacheTTLSeconds) * time.Second
	if d > time.Hour {
		return time.Hour
	}
	return d
}

type LocalRuntimeConfig struct {
	Enabled             bool     `json:"enabled"`
	Docker              bool     `json:"docker"`
	DockerSocket        string   `json:"docker_socket,omitempty"`
	AppleContainer      bool     `json:"apple_container"`
	Kubectl             bool     `json:"kubectl"`
	AllowedKubeContexts []string `json:"allowed_kube_contexts,omitempty"`
}

type VaultBridgeSettings struct {
	Enabled          bool     `json:"enabled"`
	AllowedProviders []string `json:"allowed_providers,omitempty"`
}

type HostConfig struct {
	Extensions   []ExtensionConfig   `json:"extensions"`
	LocalRuntime LocalRuntimeConfig  `json:"local_runtime"`
	VaultBridge  VaultBridgeSettings `json:"vaultbridge"`
}

type RepoHints struct {
	ProjectSlug       string   `json:"project_slug,omitempty"`
	ServiceNames      []string `json:"service_names,omitempty"`
	CIWorkflows       []string `json:"ci_workflows,omitempty"`
	IaCRoots          []string `json:"iac_roots,omitempty"`
	KubeContexts      []string `json:"kube_contexts,omitempty"`
	AllowedExtensions []string `json:"allowed_extensions,omitempty"`
	Environments      []string `json:"environments,omitempty"`
	Digest            string   `json:"digest,omitempty"`
}

func ResolveStateDir() string {
	if env := strings.TrimSpace(os.Getenv("DARKMATTER_STATE_DIR")); env != "" {
		return filepath.Clean(env)
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && strings.TrimSpace(cfgDir) != "" {
		return filepath.Join(filepath.Clean(cfgDir), "darkmatter")
	}
	return filepath.Join(os.TempDir(), "darkmatter-state")
}

func ExtensionsConfigPath(stateDir string) string {
	base := strings.TrimSpace(stateDir)
	if base == "" {
		base = ResolveStateDir()
	}
	return filepath.Join(filepath.Clean(base), "extensions.toml")
}

func LoadHostConfig(path string) (HostConfig, bool, error) {
	cleaned := strings.TrimSpace(path)
	if cleaned == "" {
		cleaned = ExtensionsConfigPath("")
	}
	info, err := os.Lstat(cleaned)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return HostConfig{}, false, nil
		}
		return HostConfig{}, false, fmt.Errorf("stat extensions config: %w", err)
	}
	if !info.Mode().IsRegular() {
		return HostConfig{}, false, errors.New("extensions config must be a regular non-symlink file")
	}
	if info.Mode().Perm()&0o077 != 0 {
		return HostConfig{}, false, fmt.Errorf("%w: got %04o", ErrInsecureConfigPerms, info.Mode().Perm())
	}
	if info.Size() > maxConfigFileBytes {
		return HostConfig{}, false, fmt.Errorf("extensions config exceeds %d bytes", maxConfigFileBytes)
	}
	f, err := os.Open(cleaned)
	if err != nil {
		return HostConfig{}, false, fmt.Errorf("open extensions config: %w", err)
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxConfigFileBytes+1))
	if err != nil {
		return HostConfig{}, false, fmt.Errorf("read extensions config: %w", err)
	}
	if len(raw) > maxConfigFileBytes {
		return HostConfig{}, false, fmt.Errorf("extensions config exceeds %d bytes", maxConfigFileBytes)
	}
	cfg, err := ParseHostConfigTOML(raw)
	if err != nil {
		return HostConfig{}, true, err
	}
	return cfg, true, nil
}

func ParseHostConfigTOML(raw []byte) (HostConfig, error) {
	sections, err := parseSimpleTOML(raw)
	if err != nil {
		return HostConfig{}, fmt.Errorf("parse extensions.toml: %w", err)
	}
	var cfg HostConfig
	extMap := map[string]*ExtensionConfig{}
	ensureExt := func(id string) *ExtensionConfig {
		if e, ok := extMap[id]; ok {
			return e
		}
		e := &ExtensionConfig{
			ID:              id,
			Name:            id,
			Runtime:         RuntimeStdioJSONRPC,
			CredentialSlots: map[string]CredentialSlotConfig{},
		}
		extMap[id] = e
		return e
	}

	if sec, ok := sections["local_runtime"]; ok {
		cfg.LocalRuntime.Enabled = tomlBool(sec["enabled"], false)
		cfg.LocalRuntime.Docker = tomlBool(sec["docker"], false)
		cfg.LocalRuntime.DockerSocket = tomlString(sec["docker_socket"])
		cfg.LocalRuntime.AppleContainer = tomlBool(sec["apple_container"], false)
		cfg.LocalRuntime.Kubectl = tomlBool(sec["kubectl"], false)
		cfg.LocalRuntime.AllowedKubeContexts = tomlStringSlice(sec["allowed_kube_contexts"])
	}

	if sec, ok := sections["vaultbridge"]; ok {
		cfg.VaultBridge.Enabled = tomlBool(sec["enabled"], false)
		cfg.VaultBridge.AllowedProviders = tomlStringSlice(sec["allowed_providers"])
	}

	keys := make([]string, 0, len(sections))
	for k := range sections {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, secName := range keys {
		sec := sections[secName]
		if !strings.HasPrefix(secName, "extensions.") {
			continue
		}
		rest := strings.TrimPrefix(secName, "extensions.")
		var extID, slotName string
		if idx := strings.Index(rest, ".credential_slots."); idx >= 0 {
			extID = unquoteTOMLString(strings.TrimSpace(rest[:idx]))
			slotName = unquoteTOMLString(strings.TrimSpace(rest[idx+len(".credential_slots."):]))
		} else {
			extID = unquoteTOMLString(strings.TrimSpace(rest))
		}
		if !safeExtIDRe.MatchString(extID) {
			return HostConfig{}, fmt.Errorf("invalid extension id %q in extensions.toml", extID)
		}
		ext := ensureExt(extID)
		if slotName == "" {
			if v := tomlString(sec["name"]); v != "" {
				ext.Name = v
			}
			if v := tomlString(sec["runtime"]); v != "" {
				ext.Runtime = RuntimeKind(strings.ToLower(v))
			}
			if _, has := sec["enabled"]; has {
				ext.Enabled = tomlBool(sec["enabled"], false)
			}
			if v := tomlString(sec["binary_path"]); v != "" {
				ext.BinaryPath = v
			}
			if v := tomlString(sec["sha256"]); v != "" {
				ext.SHA256 = strings.ToLower(strings.TrimSpace(v))
			}
			if v := tomlStringSlice(sec["args"]); len(v) > 0 {
				ext.Args = v
			}
			if v := tomlStringSlice(sec["allowed_hosts"]); len(v) > 0 {
				ext.AllowedHosts = v
			}
			if v, ok := tomlInt(sec["timeout_seconds"]); ok {
				ext.TimeoutSeconds = v
			}
			if v, ok := tomlInt(sec["cache_ttl_seconds"]); ok {
				ext.CacheTTLSeconds = v
			}
			if v, ok := tomlInt(sec["rate_limit_per_min"]); ok {
				ext.RateLimitPerMin = v
			}
			if v := tomlStringSlice(sec["capabilities"]); len(v) > 0 {
				ext.Capabilities = v
			}
		} else {
			if slotName == "" {
				continue
			}
			slot := CredentialSlotConfig{
				SlotName: slotName,
				Header:   tomlString(sec["header"]),
				Prefix:   tomlString(sec["prefix"]),
				EnvVar:   tomlString(sec["env_var"]),
				Hosts:    tomlStringSlice(sec["hosts"]),
			}
			if slot.Header == "" {
				slot.Header = "Authorization"
			}

			if _, hasRaw := sec["value"]; hasRaw {
				return HostConfig{}, fmt.Errorf("extension %q credential slot %q must use env_var, never inline secret value", extID, slotName)
			}
			if _, hasRaw := sec["secret"]; hasRaw {
				return HostConfig{}, fmt.Errorf("extension %q credential slot %q must use env_var, never inline secret", extID, slotName)
			}
			ext.CredentialSlots[slotName] = slot
		}
	}

	extIDs := make([]string, 0, len(extMap))
	for id := range extMap {
		extIDs = append(extIDs, id)
	}
	sort.Strings(extIDs)
	for _, id := range extIDs {
		ext := extMap[id]
		if err := ValidateExtensionConfig(*ext); err != nil {
			return HostConfig{}, err
		}
		cfg.Extensions = append(cfg.Extensions, *ext)
	}
	return cfg, nil
}

func ValidateExtensionConfig(ext ExtensionConfig) error {
	if !safeExtIDRe.MatchString(ext.ID) {
		return fmt.Errorf("invalid extension id %q", ext.ID)
	}
	switch ext.Runtime {
	case RuntimeBuiltinLocal, RuntimeStdioJSONRPC, RuntimeWASMJSONRPC:
	default:
		return fmt.Errorf("extension %q: unsupported runtime %q", ext.ID, ext.Runtime)
	}
	if ext.Runtime == RuntimeStdioJSONRPC || ext.Runtime == RuntimeWASMJSONRPC {
		if strings.TrimSpace(ext.BinaryPath) == "" {
			return fmt.Errorf("extension %q: binary_path is required for %s runtime", ext.ID, ext.Runtime)
		}
		if !sha256HexRe.MatchString(strings.TrimSpace(ext.SHA256)) {
			return fmt.Errorf("extension %q: mandatory 64-hex sha256 digest pin is required", ext.ID)
		}
	}
	return nil
}

func SaveHostConfig(path string, cfg HostConfig) error {
	cleaned := filepath.Clean(strings.TrimSpace(path))
	if cleaned == "" || cleaned == "." {
		return errors.New("extensions config path is required")
	}
	var b strings.Builder
	b.WriteString("# Darkmatter host-local SDLC extension configuration (mode 0600)\n")
	b.WriteString("# Raw secrets are NEVER stored here; credential slots reference host env vars only.\n\n")
	b.WriteString("[local_runtime]\n")
	fmt.Fprintf(&b, "enabled = %t\n", cfg.LocalRuntime.Enabled)
	fmt.Fprintf(&b, "docker = %t\n", cfg.LocalRuntime.Docker)
	if cfg.LocalRuntime.DockerSocket != "" {
		fmt.Fprintf(&b, "docker_socket = %q\n", cfg.LocalRuntime.DockerSocket)
	}
	fmt.Fprintf(&b, "apple_container = %t\n", cfg.LocalRuntime.AppleContainer)
	fmt.Fprintf(&b, "kubectl = %t\n", cfg.LocalRuntime.Kubectl)
	if len(cfg.LocalRuntime.AllowedKubeContexts) > 0 {
		fmt.Fprintf(&b, "allowed_kube_contexts = %s\n", formatTOMLStringArray(cfg.LocalRuntime.AllowedKubeContexts))
	}
	b.WriteString("\n[vaultbridge]\n")
	fmt.Fprintf(&b, "enabled = %t\n", cfg.VaultBridge.Enabled)
	if len(cfg.VaultBridge.AllowedProviders) > 0 {
		fmt.Fprintf(&b, "allowed_providers = %s\n", formatTOMLStringArray(cfg.VaultBridge.AllowedProviders))
	}
	for _, ext := range cfg.Extensions {
		if err := ValidateExtensionConfig(ext); err != nil {
			return err
		}
		fmt.Fprintf(&b, "\n[extensions.%s]\n", ext.ID)
		fmt.Fprintf(&b, "name = %q\n", ext.Name)
		fmt.Fprintf(&b, "runtime = %q\n", ext.Runtime)
		fmt.Fprintf(&b, "enabled = %t\n", ext.Enabled)
		if ext.BinaryPath != "" {
			fmt.Fprintf(&b, "binary_path = %q\n", ext.BinaryPath)
		}
		if ext.SHA256 != "" {
			fmt.Fprintf(&b, "sha256 = %q\n", strings.ToLower(ext.SHA256))
		}
		if len(ext.Args) > 0 {
			fmt.Fprintf(&b, "args = %s\n", formatTOMLStringArray(ext.Args))
		}
		if len(ext.AllowedHosts) > 0 {
			fmt.Fprintf(&b, "allowed_hosts = %s\n", formatTOMLStringArray(ext.AllowedHosts))
		}
		if ext.TimeoutSeconds > 0 {
			fmt.Fprintf(&b, "timeout_seconds = %d\n", ext.TimeoutSeconds)
		}
		if ext.CacheTTLSeconds > 0 {
			fmt.Fprintf(&b, "cache_ttl_seconds = %d\n", ext.CacheTTLSeconds)
		}
		if ext.RateLimitPerMin > 0 {
			fmt.Fprintf(&b, "rate_limit_per_min = %d\n", ext.RateLimitPerMin)
		}
		if len(ext.Capabilities) > 0 {
			fmt.Fprintf(&b, "capabilities = %s\n", formatTOMLStringArray(ext.Capabilities))
		}
		slotNames := make([]string, 0, len(ext.CredentialSlots))
		for sn := range ext.CredentialSlots {
			slotNames = append(slotNames, sn)
		}
		sort.Strings(slotNames)
		for _, sn := range slotNames {
			sl := ext.CredentialSlots[sn]
			fmt.Fprintf(&b, "\n[extensions.%s.credential_slots.%s]\n", ext.ID, sn)
			if sl.Header != "" {
				fmt.Fprintf(&b, "header = %q\n", sl.Header)
			}
			if sl.Prefix != "" {
				fmt.Fprintf(&b, "prefix = %q\n", sl.Prefix)
			}
			if sl.EnvVar != "" {
				fmt.Fprintf(&b, "env_var = %q\n", sl.EnvVar)
			}
			if len(sl.Hosts) > 0 {
				fmt.Fprintf(&b, "hosts = %s\n", formatTOMLStringArray(sl.Hosts))
			}
		}
	}

	dir := filepath.Dir(cleaned)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("mkdir state dir: %w", err)
	}
	_ = os.Chmod(dir, 0o700)

	tmp, err := os.CreateTemp(dir, ".extensions-*.toml.tmp")
	if err != nil {
		return fmt.Errorf("create temp extensions config: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.WriteString(b.String()); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, cleaned); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func LoadRepoHints(repoRoot string) (*RepoHints, error) {
	if strings.TrimSpace(repoRoot) == "" {
		return nil, nil
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return nil, nil
	}
	defer root.Close()
	info, err := root.Lstat(".decapod/config.toml")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, nil
	}
	if !info.Mode().IsRegular() || info.Size() > maxRepoConfigBytes {
		return nil, nil
	}
	f, err := root.Open(".decapod/config.toml")
	if err != nil {
		return nil, nil
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxRepoConfigBytes+1))
	if err != nil || len(raw) > maxRepoConfigBytes {
		return nil, nil
	}
	return ParseRepoHintsTOML(raw)
}

func ParseRepoHintsTOML(raw []byte) (*RepoHints, error) {
	sections, err := parseSimpleTOML(raw)
	if err != nil {
		return nil, err
	}
	sec, ok := sections["darkmatter.sdlc"]
	if !ok || len(sec) == 0 {
		return nil, nil
	}
	for k := range sec {
		if isSecretLikeKey(k) {
			return nil, fmt.Errorf("%w: forbidden key %q in [darkmatter.sdlc]", ErrSecretInRepoHints, k)
		}
	}
	hints := &RepoHints{
		ProjectSlug:       tomlString(sec["project_slug"]),
		ServiceNames:      tomlStringSlice(sec["service_names"]),
		CIWorkflows:       tomlStringSlice(sec["ci_workflows"]),
		IaCRoots:          tomlStringSlice(sec["iac_roots"]),
		KubeContexts:      tomlStringSlice(sec["kube_contexts"]),
		AllowedExtensions: tomlStringSlice(sec["allowed_extensions"]),
		Environments:      tomlStringSlice(sec["environments"]),
	}
	sum := sha256.Sum256(raw)
	hints.Digest = hex.EncodeToString(sum[:16])
	return hints, nil
}

type Registry struct {
	stateDir     string
	configPath   string
	configLoaded bool
	configErr    string
	hostConfig   HostConfig
}

func NewRegistry(stateDir string, explicit *HostConfig) *Registry {
	if strings.TrimSpace(stateDir) == "" {
		stateDir = ResolveStateDir()
	}
	reg := &Registry{
		stateDir:   filepath.Clean(stateDir),
		configPath: ExtensionsConfigPath(stateDir),
	}
	if explicit != nil {
		reg.hostConfig = *explicit
		reg.configLoaded = true
		return reg
	}
	cfg, loaded, err := LoadHostConfig(reg.configPath)
	reg.configLoaded = loaded
	if err != nil {
		reg.configErr = err.Error()

		reg.hostConfig = HostConfig{}
	} else {
		reg.hostConfig = cfg
	}
	return reg
}

func (r *Registry) StateDir() string { return r.stateDir }

func (r *Registry) ConfigLoaded() bool { return r.configLoaded }

func (r *Registry) ConfigError() string { return r.configErr }

func (r *Registry) LocalRuntimeConfig() LocalRuntimeConfig { return r.hostConfig.LocalRuntime }

func (r *Registry) VaultBridgeSettings() VaultBridgeSettings { return r.hostConfig.VaultBridge }

func (r *Registry) Tier2Extensions() []ExtensionConfig {
	out := make([]ExtensionConfig, len(r.hostConfig.Extensions))
	copy(out, r.hostConfig.Extensions)
	return out
}

func (r *Registry) FindTier2(id string) (ExtensionConfig, bool) {
	for _, ext := range r.hostConfig.Extensions {
		if ext.ID == id {
			return ext, true
		}
	}
	return ExtensionConfig{}, false
}

type tomlValue struct {
	raw    string
	str    string
	list   []string
	isList bool
}

func parseSimpleTOML(raw []byte) (map[string]map[string]tomlValue, error) {
	sections := map[string]map[string]tomlValue{
		"": {},
	}
	current := ""
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 0, 16*1024), 512*1024)

	var multiKey string
	var multiBuf strings.Builder

	flushMulti := func() error {
		if multiKey == "" {
			return nil
		}
		items, err := parseTOMLArray(multiBuf.String())
		if err != nil {
			return err
		}
		sections[current][multiKey] = tomlValue{raw: multiBuf.String(), list: items, isList: true}
		multiKey = ""
		multiBuf.Reset()
		return nil
	}

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := stripTOMLComment(scanner.Text())
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if multiKey != "" {
			multiBuf.WriteString(" ")
			multiBuf.WriteString(line)
			if strings.Contains(line, "]") {
				if err := flushMulti(); err != nil {
					return nil, fmt.Errorf("line %d: %w", lineNum, err)
				}
			}
			continue
		}
		if strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]") {

			name := strings.TrimSpace(line[2 : len(line)-2])
			current = name
			if _, ok := sections[current]; !ok {
				sections[current] = map[string]tomlValue{}
			}
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.TrimSpace(line[1 : len(line)-1])
			current = name
			if _, ok := sections[current]; !ok {
				sections[current] = map[string]tomlValue{}
			}
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		valRaw := strings.TrimSpace(line[eq+1:])
		if key == "" {
			continue
		}
		if strings.HasPrefix(valRaw, "[") {
			if !strings.Contains(valRaw, "]") {
				multiKey = key
				multiBuf.WriteString(valRaw)
				continue
			}
			items, err := parseTOMLArray(valRaw)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNum, err)
			}
			sections[current][key] = tomlValue{raw: valRaw, list: items, isList: true}
			continue
		}
		sections[current][key] = tomlValue{raw: valRaw, str: unquoteTOMLString(valRaw)}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if multiKey != "" {
		return nil, fmt.Errorf("unterminated array for key %q", multiKey)
	}
	return sections, nil
}

func stripTOMLComment(line string) string {
	inDouble := false
	inSingle := false
	escaped := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if escaped {
			escaped = false
			continue
		}
		if inDouble {
			if c == '\\' {
				escaped = true
			} else if c == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			if c == '\'' {
				inSingle = false
			}
			continue
		}
		if c == '"' {
			inDouble = true
		} else if c == '\'' {
			inSingle = true
		} else if c == '#' {
			return line[:i]
		}
	}
	return line
}

func unquoteTOMLString(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if uq, err := strconv.Unquote(s); err == nil {
			return uq
		}
		return s[1 : len(s)-1]
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1]
	}
	return s
}

func parseTOMLArray(raw string) ([]string, error) {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "[") || !strings.HasSuffix(s, "]") {
		return nil, fmt.Errorf("invalid array literal %q", raw)
	}
	inner := strings.TrimSpace(s[1 : len(s)-1])
	if inner == "" {
		return nil, nil
	}
	var items []string
	var cur strings.Builder
	inDouble := false
	inSingle := false
	escaped := false
	flush := func() {
		tok := strings.TrimSpace(cur.String())
		if tok != "" {
			items = append(items, unquoteTOMLString(tok))
		}
		cur.Reset()
	}
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if escaped {
			cur.WriteByte(c)
			escaped = false
			continue
		}
		if inDouble {
			cur.WriteByte(c)
			if c == '\\' {
				escaped = true
			} else if c == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			cur.WriteByte(c)
			if c == '\'' {
				inSingle = false
			}
			continue
		}
		switch c {
		case '"':
			inDouble = true
			cur.WriteByte(c)
		case '\'':
			inSingle = true
			cur.WriteByte(c)
		case ',':
			flush()
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return items, nil
}

func tomlString(v tomlValue) string {
	return strings.TrimSpace(v.str)
}

func tomlBool(v tomlValue, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(v.raw)) {
	case "true":
		return true
	case "false":
		return false
	default:
		return fallback
	}
}

func tomlInt(v tomlValue) (int, bool) {
	s := strings.TrimSpace(v.raw)
	if s == "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return n, true
}

func tomlStringSlice(v tomlValue) []string {
	if !v.isList || len(v.list) == 0 {
		return nil
	}
	out := make([]string, 0, len(v.list))
	for _, s := range v.list {
		if t := strings.TrimSpace(s); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func formatTOMLStringArray(items []string) string {
	parts := make([]string, len(items))
	for i, s := range items {
		parts[i] = strconv.Quote(s)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
