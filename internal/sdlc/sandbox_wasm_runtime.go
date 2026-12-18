package sdlc

import (
	"context"
	"fmt"
)

type WASMExecutor struct{}

func (w *WASMExecutor) Health(_ context.Context, cfg ExtensionConfig) (ExtensionHealthResult, error) {
	if err := ValidateExtensionConfig(cfg); err != nil {
		return ExtensionHealthResult{}, err
	}
	if _, err := VerifyFileSHA256(cfg.BinaryPath, cfg.SHA256); err != nil {
		return ExtensionHealthResult{}, err
	}
	return ExtensionHealthResult{
		Health:          HealthUnsupportedInMode,
		Reason:          "WASM extension runtime is not bundled in pure-stdlib offline build; use stdio_jsonrpc or builtin_local.",
		ReadOnly:        true,
		GrantsReadiness: false,
	}, nil
}

func (w *WASMExecutor) Observe(_ context.Context, cfg ExtensionConfig, anchor Anchor) (Observation, error) {
	if err := ValidateExtensionConfig(cfg); err != nil {
		return Observation{}, err
	}
	if _, err := VerifyFileSHA256(cfg.BinaryPath, cfg.SHA256); err != nil {
		return Observation{}, err
	}
	obs := Observation{
		SchemaVersion:     ObservationSchemaVersion,
		ExtensionID:       cfg.ID,
		ExtensionKind:     RuntimeWASMJSONRPC,
		ReadOnly:          true,
		GrantsReadiness:   false,
		AuthorityBoundary: AuthorityBoundary,
		Anchor:            anchor,
		Health:            HealthUnsupportedInMode,
		HealthReason:      fmt.Sprintf("WASM runtime unavailable for %s in pure-stdlib build (digest verified).", cfg.ID),
	}
	obs.EnsureNonNilSlices()
	if err := ValidateObservation(&obs); err != nil {
		return Observation{}, err
	}
	return obs, nil
}
