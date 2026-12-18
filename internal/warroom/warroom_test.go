package warroom

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/lenses"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
)

func TestWarRoom_LifecycleCauseUnknownPostmortemAndSecretRejection(t *testing.T) {
	fixedNow := time.Date(2026, 12, 16, 1, 0, 0, 0, time.UTC)
	st := NewStore(func() time.Time { return fixedNow })

	inq := lenses.BuildInquisitionCockpit(context.Background(), lenses.InquisitionInput{
		RepoID:  "repo-alpha",
		Fixture: true,
	})
	sid := st.SeedDefaultSession("repo-alpha", "org-acme", sdlc.Anchor{
		RepoID:      "repo-alpha",
		CommitSHA:   "5c8b2687567378e6e9ae02309d66317335411109",
		HashAlg:     "sha1",
		Branch:      "main",
		ComponentID: "api/gateway",
	}, &inq, nil, true)

	ses, err := st.GetSession(sid, ScopeFilter{CanMutateLocal: true})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if ses.SchemaVersion != SessionSchemaVersion || ses.GrantsReadiness || ses.BypassesDecapodValidate || !ses.ZeroRepoWrites {
		t.Fatalf("unexpected invariants: %+v", ses)
	}
	if !ses.CauseUnknown || ses.AttributionVerdict != "CauseUnknown" {
		t.Fatalf("expected CauseUnknown humility preserved from Inquisition, got verdict=%q cause_unknown=%t", ses.AttributionVerdict, ses.CauseUnknown)
	}
	if len(ses.Participants) < 2 {
		t.Fatalf("expected human + agent participants seeded, got %d", len(ses.Participants))
	}

	ses2, evCam, err := st.AppendEvent(sid, AppendEventRequest{
		Kind:    "camera_sync",
		ActorID: "alice@acme.invalid",
		Camera: &CameraFocus{
			Representation:    "spacetime",
			TargetComponentID: "api/gateway",
			TargetCommitSHA:   "5c8b2687567378e6e9ae02309d66317335411109",
			SpacetimeCursor:   3,
			FollowMode:        true,
		},
	})
	if err != nil {
		t.Fatalf("camera_sync: %v", err)
	}
	if ses2.Camera.Representation != "spacetime" || ses2.Camera.SpacetimeCursor != 3 {
		t.Fatalf("camera not synced: %+v", ses2.Camera)
	}

	_, _, err = st.AppendEvent(sid, AppendEventRequest{
		Kind:           "annotation_added",
		ActorID:        "alice@acme.invalid",
		AnnotationKind: "assumption_broken",
		Summary:        "Connection pool retry cap exceeded under burst.",
		Path:           "internal/gateway/pool.go",
		Line:           88,
		ComponentID:    "api/gateway",
	})
	if err != nil {
		t.Fatalf("annotation_added: %v", err)
	}

	polled, err := st.GetSession(sid, ScopeFilter{CanMutateLocal: true, SinceSeq: evCam.Seq})
	if err != nil {
		t.Fatalf("GetSession since_seq: %v", err)
	}
	if len(polled.Timeline) != 1 || polled.Timeline[0].Kind != "annotation_added" {
		t.Fatalf("expected 1 incremental annotation event, got %+v", polled.Timeline)
	}

	pmA := CompilePostmortem(polled, true)
	pmB := CompilePostmortem(polled, true)
	if pmA.SchemaVersion != PostmortemSchemaVersion || pmA.BundleDigestSHA256 == "" || pmA.BundleDigestSHA256 != pmB.BundleDigestSHA256 {
		t.Fatalf("postmortem digest must be deterministic: A=%q B=%q", pmA.BundleDigestSHA256, pmB.BundleDigestSHA256)
	}
	if !pmA.ZeroTranscript || !pmA.Blameless || !pmA.ZeroEmployeeSurveillance || pmA.GrantsReadiness || pmA.BypassesDecapodValidate {
		t.Fatalf("postmortem violated invariants: %+v", pmA)
	}
	if len(pmA.RegressionClaims) == 0 || len(pmA.AmnionTodoDrafts) == 0 {
		t.Fatalf("expected regression claims and Amnion todo drafts in postmortem")
	}

	canary := "DARKMATTER_SECRET_CANARY_WR_BLOCK"
	_, err = st.CreateSession(CreateSessionRequest{
		Title:  "Leaked " + canary,
		RepoID: "repo-alpha",
	})
	if !errors.Is(err, ErrSecretInputRejected) {
		t.Fatalf("expected ErrSecretInputRejected on canary title, got %v", err)
	}
	_, _, err = st.AppendEvent(sid, AppendEventRequest{
		Kind:    "annotation_added",
		ActorID: "alice",
		Summary: "Found token ghp_" + strings.Repeat("A", 36),
	})
	if !errors.Is(err, ErrSecretInputRejected) {
		t.Fatalf("expected ErrSecretInputRejected on ghp_ token in annotation, got %v", err)
	}

	listForb := st.ListSessions(ScopeFilter{
		RemoteViewReadOnly: true,
		ViewerOrgID:        "org-acme",
		AllowedRepos:       []string{"repo-beta"},
	})
	if len(listForb.Sessions) != 0 || listForb.CanMutateLocal {
		t.Fatalf("expected 0 sessions and can_mutate_local=false for unauthorized repo, got %+v", listForb)
	}
	if _, err := st.GetSession(sid, ScopeFilter{
		RemoteViewReadOnly: true,
		ViewerOrgID:        "org-acme",
		AllowedRepos:       []string{"repo-beta"},
	}); !errors.Is(err, ErrSessionForbidden) {
		t.Fatalf("expected ErrSessionForbidden for unauthorized repo, got %v", err)
	}

	remoteView, err := st.GetSession(sid, ScopeFilter{
		RemoteViewReadOnly: true,
		ViewerOrgID:        "org-acme",
		AllowedRepos:       []string{"repo-alpha"},
	})
	if err != nil {
		t.Fatalf("authorized remote GetSession: %v", err)
	}
	if !remoteView.RemoteViewReadOnly || remoteView.CanMutateLocal || !remoteView.ReadOnly {
		t.Fatalf("expected remote read-only posture, got %+v", remoteView)
	}
	for _, d := range remoteView.Postmortem.AmnionTodoDrafts {
		if d.CanQueueLocal {
			t.Fatalf("remote postmortem draft must NEVER allow can_queue_local=true")
		}
	}
}
