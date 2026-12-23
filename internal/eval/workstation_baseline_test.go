package eval

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestWorkstationBaselineAndEstateScale(t *testing.T) {
	ctx := context.Background()
	report, err := RunWorkstationBaseline(ctx, t.TempDir(), "test-candidate")
	if err != nil {
		t.Fatalf("RunWorkstationBaseline: %v", err)
	}
	if report.SchemaVersion != WorkstationBaselineSchemaVersion {
		t.Fatalf("unexpected schema version %q", report.SchemaVersion)
	}
	if len(report.EstateTiers) != 4 {
		t.Fatalf("expected 4 estate scale tiers (1/10/550/4000), got %d", len(report.EstateTiers))
	}

	for _, tier := range report.EstateTiers {
		t.Logf("TIER %-28s orgs=%2d repos=%4d equiv=%v list_p95=%6.2fms read_p95=%6.2fms goroutine_delta=%d",
			tier.Tier, tier.OrganizationCount, tier.RepositoryCount, tier.EquivalencePreserved,
			tier.HorizonListLatency.P95Ms, tier.ControlReadLatency.P95Ms, tier.GoroutineDelta)
		if !tier.EquivalencePreserved {
			t.Errorf("control repository equivalence broken at tier %s", tier.Tier)
		}
		if tier.GoroutineDelta > report.Targets.MaxGoroutineLeakCount {
			t.Errorf("goroutine leak at tier %s: delta=%d > max=%d", tier.Tier, tier.GoroutineDelta, report.Targets.MaxGoroutineLeakCount)
		}
	}

	for _, b := range report.Budgets {
		if !b.Passed {
			t.Errorf("workstation budget %q failed: measured=%.2f %s budget<=%.2f %s",
				b.Name, b.Measured, b.Unit, b.Budget, b.Unit)
		}
	}

	sanitized, err := SanitizeBaselineExport(report)
	if err != nil {
		t.Fatalf("SanitizeBaselineExport: %v", err)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && strings.Contains(string(sanitized), home) {
		t.Fatal("SanitizeBaselineExport must not leak user home directory")
	}
	if strings.Contains(string(sanitized), "\u2014") {
		t.Fatal("workstation baseline export must not contain U+2014 em-dashes")
	}
}
