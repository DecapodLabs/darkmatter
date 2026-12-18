package scorecards

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

func TestScorecards_MinTierCeilingNeverFlattensUnobservedAndBriefingDeterminism(t *testing.T) {
	fixedNow := time.Date(2026, 12, 16, 2, 0, 0, 0, time.UTC)

	ov := BuildScorecardOverview(context.Background(), OverviewInput{
		Fixture:       true,
		AmnionEnabled: true,
		Now:           func() time.Time { return fixedNow },
	})

	if ov.SchemaVersion != OverviewSchemaVersion {
		t.Fatalf("expected schema %q, got %q", OverviewSchemaVersion, ov.SchemaVersion)
	}
	if !ov.ReadOnly || ov.GrantsReadiness || ov.BypassesDecapodValidate || !ov.NullNeverZero || !ov.ZeroSourceCodeClutter || !ov.ZeroEmployeeSurveillance {
		t.Fatalf("scorecard violated core invariants: %+v", ov)
	}
	if len(ov.DimensionsCatalog) != 6 {
		t.Fatalf("expected 6 rubric dimensions, got %d", len(ov.DimensionsCatalog))
	}
	if len(ov.Repos) != 2 {
		t.Fatalf("expected 2 fixture repos (observed + unobserved), got %d", len(ov.Repos))
	}

	var foundUnobs bool
	for _, rc := range ov.Repos {
		if rc.RepoID == "edge-billing-worker" {
			foundUnobs = true
			if rc.OverallTier != TierUnobserved {
				t.Fatalf("unobserved repo must be TierUnobserved, got %s", rc.OverallTier)
			}
			if rc.ExactChecksPassed != nil || rc.ExactChecksTotal != nil || rc.ExactRatioLabel != "unobserved (0/0)" {
				t.Fatalf("unobserved repo must preserve null denominators, got passed=%v total=%v label=%q",
					rc.ExactChecksPassed, rc.ExactChecksTotal, rc.ExactRatioLabel)
			}
		}
	}
	if !foundUnobs {
		t.Fatalf("missing edge-billing-worker fixture repo")
	}

	if len(ov.Groups) != 1 {
		t.Fatalf("expected 1 fixture group, got %d", len(ov.Groups))
	}
	if TierRank(ov.Groups[0].CeilingTier) > TierRank(TierUnobserved) {
		t.Fatalf("group ceiling flattened unobserved repo into %s!", ov.Groups[0].CeilingTier)
	}
	if TierRank(ov.FleetCeilingTier) > TierRank(TierUnobserved) {
		t.Fatalf("fleet ceiling flattened unobserved repo into %s!", ov.FleetCeilingTier)
	}

	if MinMaturityTier(TierPlatinum, TierUnobserved) != TierUnobserved {
		t.Fatalf("MinMaturityTier(platinum, unobserved) must be unobserved")
	}
	if MinMaturityTier(TierUnobserved, TierFailing) != TierFailing {
		t.Fatalf("MinMaturityTier(unobserved, failing) must be failing")
	}
	if MinMaturityTier(TierGold, TierSilver) != TierSilver {
		t.Fatalf("MinMaturityTier(gold, silver) must be silver")
	}

	briefA := CompileExecutiveBriefing(ov, BriefingOptions{
		Title:    "Q4 Boardroom Technical Review <script>alert(1)</script>",
		Audience: "boardroom",
	})
	briefB := CompileExecutiveBriefing(ov, BriefingOptions{
		Title:    "Q4 Boardroom Technical Review <script>alert(1)</script>",
		Audience: "boardroom",
	})
	if briefA.SchemaVersion != BriefingSchemaVersion || briefA.BriefingDigestSHA256 == "" || briefA.BriefingDigestSHA256 != briefB.BriefingDigestSHA256 {
		t.Fatalf("briefing digest must be deterministic: A=%q B=%q", briefA.BriefingDigestSHA256, briefB.BriefingDigestSHA256)
	}
	if !briefA.SecretFree || !briefA.ZeroSourceCodeClutter || !briefA.ZeroEmployeeSurveillance || briefA.GrantsReadiness || briefA.BypassesDecapodValidate {
		t.Fatalf("briefing violated invariants: %+v", briefA)
	}
	if strings.Contains(briefA.Markdown, "\u2014") || strings.Contains(briefA.PrintHTML, "\u2014") {
		t.Fatalf("briefing emitted forbidden U+2014 em-dash!")
	}
	if strings.Contains(briefA.PrintHTML, "<script>") {
		t.Fatalf("briefing HTML did not escape script tag!")
	}

	ovRemote := BuildScorecardOverview(context.Background(), OverviewInput{
		Repos: []RepoInput{
			{
				RepoID:          "scoped-repo",
				Anchor:          sdlc.Anchor{RepoID: "scoped-repo", CommitSHA: "5c8b2687567378e6e9ae02309d66317335411109", HashAlg: "sha1", Branch: "main"},
				ForceUnobserved: true,
			},
		},
		AmnionEnabled:      true,
		RemoteViewReadOnly: true,
		Now:                func() time.Time { return fixedNow },
	})
	for _, rc := range ovRemote.Repos {
		for _, rem := range rc.RemediationDrafts {
			if rem.CanQueueLocal {
				t.Fatalf("remote scorecard must NEVER allow can_queue_local=true")
			}
		}
	}
}
