package sdlc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

type RPCMethod string

const (
	RPCMethodDescribe RPCMethod = "extension.describe"
	RPCMethodHealth   RPCMethod = "extension.health"
	RPCMethodObserve  RPCMethod = "extension.observe"
)

type JSONRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

type ExtensionDescriptor struct {
	Protocol        string   `json:"protocol"`
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Version         string   `json:"version,omitempty"`
	ReadOnly        bool     `json:"read_only"`
	GrantsReadiness bool     `json:"grants_readiness"`
	AllowedHosts    []string `json:"allowed_hosts,omitempty"`
	Capabilities    []string `json:"capabilities,omitempty"`
}

type ExtensionHealthResult struct {
	Health          HealthState `json:"health"`
	Reason          string      `json:"reason,omitempty"`
	ReadOnly        bool        `json:"read_only"`
	GrantsReadiness bool        `json:"grants_readiness"`
}

type ObserveParams struct {
	Protocol        string     `json:"protocol"`
	Anchor          Anchor     `json:"anchor"`
	RepoHints       *RepoHints `json:"repo_hints,omitempty"`
	CredentialSlots []string   `json:"credential_slots,omitempty"`
	MaxEntities     int        `json:"max_entities"`
}

func VerifyFileSHA256(path, expectedHex string) (string, error) {
	cleaned := filepath.Clean(strings.TrimSpace(path))
	if cleaned == "" || cleaned == "." {
		return "", fmt.Errorf("%w: empty binary path", ErrDigestMismatch)
	}
	want := strings.ToLower(strings.TrimSpace(expectedHex))
	if !sha256HexRe.MatchString(want) {
		return "", fmt.Errorf("%w: invalid expected sha256 digest", ErrDigestMismatch)
	}
	info, err := os.Lstat(cleaned)
	if err != nil {
		return "", fmt.Errorf("%w: stat binary: %v", ErrDigestMismatch, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%w: extension binary must be a regular non-symlink file", ErrDigestMismatch)
	}
	f, err := os.Open(cleaned)
	if err != nil {
		return "", fmt.Errorf("%w: open binary: %v", ErrDigestMismatch, err)
	}
	defer f.Close()

	openedInfo, err := f.Stat()
	if err != nil || !os.SameFile(info, openedInfo) {
		return "", fmt.Errorf("%w: extension binary changed during digest verification", ErrDigestMismatch)
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("%w: hash binary: %v", ErrDigestMismatch, err)
	}
	actual := hex.EncodeToString(h.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(actual), []byte(want)) != 1 {
		return actual, fmt.Errorf("%w: expected %s, got %s", ErrDigestMismatch, want[:12], actual[:12])
	}
	return actual, nil
}

type StdioExecutor struct {
	ResolveSecret SecretResolver
	MaxStdout     int

	EgressOptionsHook func(opts *EgressProxyOptions)
}

func (e *StdioExecutor) Describe(ctx context.Context, cfg ExtensionConfig) (ExtensionDescriptor, error) {
	raw, err := e.callRPC(ctx, cfg, RPCMethodDescribe, map[string]any{"protocol": ExtensionRPCProtocol}, false)
	if err != nil {
		return ExtensionDescriptor{}, err
	}
	var desc ExtensionDescriptor
	if err := json.Unmarshal(raw, &desc); err != nil {
		return ExtensionDescriptor{}, fmt.Errorf("decode extension.describe result: %w", err)
	}
	if !desc.ReadOnly {
		return ExtensionDescriptor{}, ErrWriteCapabilityForbidden
	}
	if desc.GrantsReadiness {
		return ExtensionDescriptor{}, ErrReadinessGrantForbidden
	}
	if desc.ID == "" {
		desc.ID = cfg.ID
	}
	return desc, nil
}

func (e *StdioExecutor) Health(ctx context.Context, cfg ExtensionConfig) (ExtensionHealthResult, error) {
	raw, err := e.callRPC(ctx, cfg, RPCMethodHealth, map[string]any{"protocol": ExtensionRPCProtocol}, len(cfg.AllowedHosts) > 0)
	if err != nil {
		return ExtensionHealthResult{}, err
	}
	var res ExtensionHealthResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return ExtensionHealthResult{}, fmt.Errorf("decode extension.health result: %w", err)
	}
	if !res.ReadOnly {
		return ExtensionHealthResult{}, ErrWriteCapabilityForbidden
	}
	if res.GrantsReadiness {
		return ExtensionHealthResult{}, ErrReadinessGrantForbidden
	}
	if !IsValidHealthState(res.Health) {
		return ExtensionHealthResult{}, fmt.Errorf("%w: invalid health state %q", ErrInvalidObservation, res.Health)
	}
	return res, nil
}

func (e *StdioExecutor) Observe(ctx context.Context, cfg ExtensionConfig, anchor Anchor, hints *RepoHints) (Observation, error) {
	slotNames := make([]string, 0, len(cfg.CredentialSlots))
	for name := range cfg.CredentialSlots {
		slotNames = append(slotNames, name)
	}
	params := ObserveParams{
		Protocol:        ExtensionRPCProtocol,
		Anchor:          anchor,
		RepoHints:       hints,
		CredentialSlots: slotNames,
		MaxEntities:     MaxEntitiesPerObservation,
	}
	raw, err := e.callRPC(ctx, cfg, RPCMethodObserve, params, len(cfg.AllowedHosts) > 0)
	if err != nil {
		return Observation{}, err
	}
	var obs Observation
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&obs); err != nil {
		return Observation{}, fmt.Errorf("decode extension.observe result: %w", err)
	}
	if obs.ExtensionID == "" {
		obs.ExtensionID = cfg.ID
	}
	obs.ExtensionKind = RuntimeStdioJSONRPC
	if obs.Anchor.RepoID == "" {
		obs.Anchor.RepoID = anchor.RepoID
	}
	if obs.Anchor.CommitSHA == "" {
		obs.Anchor.CommitSHA = anchor.CommitSHA
	}
	if obs.Anchor.HashAlg == "" {
		obs.Anchor.HashAlg = anchor.HashAlg
	}
	if obs.Anchor.Branch == "" {
		obs.Anchor.Branch = anchor.Branch
	}
	if obs.Anchor.Tag == "" {
		obs.Anchor.Tag = anchor.Tag
	}
	if err := ValidateObservation(&obs); err != nil {
		return Observation{}, err
	}
	return obs, nil
}

func (e *StdioExecutor) callRPC(ctx context.Context, cfg ExtensionConfig, method RPCMethod, params any, enableProxy bool) (json.RawMessage, error) {
	if err := ValidateExtensionConfig(cfg); err != nil {
		return nil, err
	}
	if cfg.Runtime != RuntimeStdioJSONRPC {
		return nil, fmt.Errorf("%w: expected %s, got %s", ErrUnsupportedInMode, RuntimeStdioJSONRPC, cfg.Runtime)
	}

	if _, err := VerifyFileSHA256(cfg.BinaryPath, cfg.SHA256); err != nil {
		return nil, err
	}

	timeout := cfg.Timeout()
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	tmpDir, err := os.MkdirTemp("", "darkmatter-sdlc-ext-*")
	if err != nil {
		return nil, fmt.Errorf("create sandbox temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)
	_ = os.Chmod(tmpDir, 0o700)

	var proxy *EgressProxy
	if enableProxy && len(cfg.AllowedHosts) > 0 {
		proxyOpts := EgressProxyOptions{
			AllowedHosts:    cfg.AllowedHosts,
			CredentialSlots: cfg.CredentialSlots,
			ResolveSecret:   e.ResolveSecret,
			Timeout:         timeout,
		}
		if e.EgressOptionsHook != nil {
			e.EgressOptionsHook(&proxyOpts)
		}
		proxy, err = StartEgressProxy(proxyOpts)
		if err != nil {
			return nil, fmt.Errorf("start egress proxy: %w", err)
		}
		defer proxy.Close()
	}

	reqPayload, err := json.Marshal(JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  string(method),
		Params:  params,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal rpc request: %w", err)
	}
	reqPayload = append(reqPayload, '\n')

	cmd := exec.Command(cfg.BinaryPath, cfg.Args...)
	cmd.Dir = tmpDir
	cmd.Stdin = bytes.NewReader(reqPayload)

	env := []string{
		"LC_ALL=C",
		"LANG=C",
		"TZ=UTC",
		"NO_COLOR=1",
		"TMPDIR=" + tmpDir,
		"DARKMATTER_SDLC_READ_ONLY=1",
		"DARKMATTER_SDLC_PROTOCOL=" + ExtensionRPCProtocol,
	}
	if proxy != nil {
		env = append(env,
			"DARKMATTER_EGRESS_PROXY_URL="+proxy.BaseURL(),
			"DARKMATTER_EGRESS_PROXY_TOKEN="+proxy.Token(),
		)
	}
	cmd.Env = env

	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	maxOut := e.MaxStdout
	if maxOut <= 0 || maxOut > MaxStdoutBytes {
		maxOut = MaxStdoutBytes
	}

	stdoutBuf := &limitedBytesBuffer{max: maxOut + 1}
	stderrBuf := &limitedBytesBuffer{max: 8192}
	cmd.Stdout = stdoutBuf
	cmd.Stderr = stderrBuf

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start sandboxed extension: %w", err)
	}

	waitCh := make(chan error, 1)
	go func() {
		waitCh <- cmd.Wait()
	}()

	var waitErr error
	select {
	case <-runCtx.Done():
		killProcessGroup(cmd)
		<-waitCh
		return nil, fmt.Errorf("extension %s timed out or cancelled: %w", cfg.ID, runCtx.Err())
	case waitErr = <-waitCh:
	}

	data := stdoutBuf.buf.Bytes()
	if len(data) > maxOut {
		return nil, fmt.Errorf("extension stdout exceeded %d byte cap", maxOut)
	}
	if waitErr != nil {
		return nil, fmt.Errorf("extension exited with error: %w", waitErr)
	}

	var resp JSONRPCResponse
	if err := json.Unmarshal(bytes.TrimSpace(data), &resp); err != nil {
		return nil, fmt.Errorf("decode extension JSON-RPC response: %w", err)
	}
	if resp.JSONRPC != "2.0" {
		return nil, fmt.Errorf("invalid JSON-RPC version %q", resp.JSONRPC)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("extension RPC error (%d): %s", resp.Error.Code, sanitizeErrorString(resp.Error.Message))
	}
	if len(resp.Result) == 0 {
		return nil, errors.New("extension returned empty JSON-RPC result")
	}
	return resp.Result, nil
}

func killProcessGroup(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil || cmd.Process.Pid <= 0 {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	_ = cmd.Process.Kill()
}

type limitedBytesBuffer struct {
	buf bytes.Buffer
	max int
}

func (l *limitedBytesBuffer) Write(p []byte) (int, error) {
	if l.max <= 0 {
		return len(p), nil
	}
	rem := l.max - l.buf.Len()
	if rem > 0 {
		if len(p) > rem {
			_, _ = l.buf.Write(p[:rem])
		} else {
			_, _ = l.buf.Write(p)
		}
	}
	return len(p), nil
}

func sanitizeErrorString(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

func ComputeFileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
