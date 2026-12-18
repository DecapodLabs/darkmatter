package diligence

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildDiligenceRoom_SourceFreeZeroSecretAndNoEmDash(t *testing.T) {
	room := BuildDiligenceRoom(context.Background(), RoomInput{
		AirGapEnforced: true,
		Fixture:        true,
	})
	if room.SchemaVersion != DiligenceRoomSchemaVersion {
		t.Fatalf("unexpected schema: %q", room.SchemaVersion)
	}
	if !room.ZeroSourceCodeExposed || !room.ZeroSecretValues || !room.ZeroEmployeeSurveillance || room.GrantsReadiness || room.BypassesDecapodValidate {
		t.Fatalf("diligence room violated safety/honesty flags: %+v", room)
	}
	if !room.AirGapEnforced || room.ReposEvaluated != 2 || room.DossierDigestSHA256 == "" || room.AggregatedMerkleRoot == "" {
		t.Fatalf("unexpected room summary: %+v", room)
	}
	if strings.Contains(room.ExecutiveSummaryMD, "\u2014") {
		t.Fatalf("executive summary markdown emitted forbidden U+2014 em-dash")
	}
	for _, r := range room.Repos {
		if r.DependencySBOM.CVEFeedStatus != "unsupported_in_air_gap" {
			t.Fatalf("air-gap room must flag CVE feed unsupported_in_air_gap, got %q", r.DependencySBOM.CVEFeedStatus)
		}
		if !r.BusFactor.ZeroPersonalIdentifiers || !r.BusFactor.ZeroEmployeeSurveillance {
			t.Fatalf("bus factor must preserve zero PII / zero surveillance: %+v", r.BusFactor)
		}
		if r.ComplianceMerkle.MerkleRootSHA256 == "" || !r.ComplianceMerkle.OfflineVerifiable {
			t.Fatalf("missing compliance merkle root: %+v", r.ComplianceMerkle)
		}
	}
}

func TestAirGapStatusAndOfflineBundleVerification(t *testing.T) {
	dir := t.TempDir()
	bundleFile := filepath.Join(dir, "dactyl-sync-bundle.json")
	payload := []byte(`{"schema_version":"dactyl.bundle_sync.v1","units":[{"id":"u1"},{"id":"u2"}]}`)
	if err := os.WriteFile(bundleFile, payload, 0o600); err != nil {
		t.Fatalf("write bundle: %v", err)
	}
	sum := sha256.Sum256(payload)
	wantDigest := hex.EncodeToString(sum[:])

	status := BuildAirGapStatus(AirGapInput{
		AirGapEnforced:       true,
		SovereignRegion:      "eu-sovereign-vpc",
		BundlePath:           bundleFile,
		ExpectedBundleSHA256: wantDigest,
	})
	if !status.AirGapEnforced || status.ExternalNetworkEgressAllowed || !status.ZeroExternalCDNDeps || !status.ZeroExternalFonts || !status.ZeroExternalAPICalls {
		t.Fatalf("air-gap invariants violated: %+v", status)
	}
	if status.SovereignRegionBadge != "eu-sovereign-vpc" {
		t.Fatalf("unexpected region badge: %q", status.SovereignRegionBadge)
	}
	if status.OfflineBundle.Status != "verified" || !status.OfflineBundle.DigestMatched || status.OfflineBundle.ManifestUnitsCount != 2 {
		t.Fatalf("expected verified offline bundle with 2 units, got %+v", status.OfflineBundle)
	}
	if status.UnsupportedInAirGapCount == 0 || status.SupportedInAirGapCount == 0 {
		t.Fatalf("expected both supported and unsupported_in_air_gap connectors: %+v", status)
	}

	wrongDigest := strings.Repeat("0", 64)
	if _, err := VerifyOfflineBundle(bundleFile, wrongDigest); !errors.Is(err, ErrBundleDigestMismatch) {
		t.Fatalf("expected ErrBundleDigestMismatch, got %v", err)
	}

	linkPath := filepath.Join(dir, "symlink-bundle.json")
	if err := os.Symlink(bundleFile, linkPath); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if _, err := VerifyOfflineBundle(linkPath, wantDigest); !errors.Is(err, ErrInvalidOfflineBundle) {
		t.Fatalf("expected ErrInvalidOfflineBundle for symlink, got %v", err)
	}
}

func TestPartnerView_AllowlistExpiryRevocationAndCrossTenantIsolation(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	room := BuildDiligenceRoom(context.Background(), RoomInput{Fixture: true})
	baseGrant := PartnerGrant{
		GrantID:       "grant_partner_1",
		PartnerOrgID:  "partner-alpha",
		OwnerOrgID:    "target-acq",
		AllowedRepos:  []string{"core-platform"},
		AllowedSlices: []PartnerSlice{SliceArchitectureSummary, SliceComplianceMerkle},
		IssuedAt:      now.Add(-1 * time.Hour),
		ExpiresAt:     now.Add(24 * time.Hour),
		Revoked:       false,
	}

	pv, err := BuildPartnerView(PartnerViewInput{
		Grant:           baseGrant,
		RequestedSlices: []string{"architecture_summary", "compliance_merkle"},
		ViewerOrgID:     "partner-alpha",
		Room:            room,
		Now:             func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("BuildPartnerView valid failed: %v", err)
	}
	if !pv.ZeroCrossTenantLeakage || !pv.ZeroSourceCodeExposed || !pv.ZeroSecretValues || pv.GrantsReadiness {
		t.Fatalf("partner view violated safety flags: %+v", pv)
	}
	if len(pv.Repos) != 1 || pv.Repos[0].RepoID != "core-platform" {
		t.Fatalf("cross-tenant/unauthorized repo leaked: %+v", pv.Repos)
	}
	if pv.Repos[0].ArchitectureSummary == nil || pv.Repos[0].ComplianceMerkle == nil || pv.Repos[0].PQCBOMSummary != nil {
		t.Fatalf("unexpected slice projection: %+v", pv.Repos[0])
	}

	for _, bad := range []string{"source_code", "secrets", "pq_cbom_summary"} {
		if _, err := BuildPartnerView(PartnerViewInput{
			Grant:           baseGrant,
			RequestedSlices: []string{bad},
			ViewerOrgID:     "partner-alpha",
			Room:            room,
			Now:             func() time.Time { return now },
		}); !errors.Is(err, ErrForbiddenPartnerSlice) {
			t.Fatalf("slice %q expected ErrForbiddenPartnerSlice, got %v", bad, err)
		}
	}

	if _, err := BuildPartnerView(PartnerViewInput{
		Grant:       baseGrant,
		ViewerOrgID: "rival-tenant",
		Room:        room,
		Now:         func() time.Time { return now },
	}); !errors.Is(err, ErrPartnerCrossTenantDenied) {
		t.Fatalf("foreign org expected ErrPartnerCrossTenantDenied, got %v", err)
	}
	if _, err := BuildPartnerView(PartnerViewInput{
		Grant:           baseGrant,
		RequestedRepoID: "ledger-engine",
		ViewerOrgID:     "partner-alpha",
		Room:            room,
		Now:             func() time.Time { return now },
	}); !errors.Is(err, ErrPartnerCrossTenantDenied) {
		t.Fatalf("unauthorized repo expected ErrPartnerCrossTenantDenied, got %v", err)
	}

	expiredGrant := baseGrant
	expiredGrant.ExpiresAt = now.Add(-1 * time.Minute)
	if _, err := BuildPartnerView(PartnerViewInput{
		Grant:       expiredGrant,
		ViewerOrgID: "partner-alpha",
		Room:        room,
		Now:         func() time.Time { return now },
	}); !errors.Is(err, ErrPartnerViewExpired) {
		t.Fatalf("expired grant expected ErrPartnerViewExpired, got %v", err)
	}

	revokedGrant := baseGrant
	revokedGrant.Revoked = true
	if _, err := BuildPartnerView(PartnerViewInput{
		Grant:       revokedGrant,
		ViewerOrgID: "partner-alpha",
		Room:        room,
		Now:         func() time.Time { return now },
	}); !errors.Is(err, ErrPartnerViewRevoked) {
		t.Fatalf("revoked grant expected ErrPartnerViewRevoked, got %v", err)
	}
}
