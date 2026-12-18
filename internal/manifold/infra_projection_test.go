package manifold

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInfraComponentBucketingCorrelationEdgesAndSDLCSummaryProjection(t *testing.T) {

	cases := map[string]string{
		"terraform/prod/main.tf":       "terraform/prod",
		"terraform/main.tf":            "terraform",
		"k8s/api/deployment.yaml":      "k8s/api",
		"helm/charts/Chart.yaml":       "helm/charts",
		".buildkite/pipeline.yml":      ".buildkite/pipelines",
		".github/workflows/ci.yml":     ".github/workflows",
		"cmd/app/main.go":              "cmd/app",
		"go.mod":                       "repo/root",
	}
	for in, want := range cases {
		if got := ComponentIDForPath(in); got != want {
			t.Fatalf("ComponentIDForPath(%q) = %q, want %q", in, got, want)
		}
	}
	if ClassifyLayer("terraform/prod") != "surface" || ClassifyLayer(".buildkite/pipelines") != "verification" {
		t.Fatalf("unexpected layer classification: tf=%q bk=%q", ClassifyLayer("terraform/prod"), ClassifyLayer(".buildkite/pipelines"))
	}

	dir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		full := append([]string{"-C", dir, "-c", "commit.gpgSign=false", "-c", "tag.gpgSign=false"}, args...)
		cmd := exec.Command("git", full...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Darkmatter Test",
			"GIT_AUTHOR_EMAIL=test@example.invalid",
			"GIT_COMMITTER_NAME=Darkmatter Test",
			"GIT_COMMITTER_EMAIL=test@example.invalid",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
	}
	writeF := func(rel, body string) {
		t.Helper()
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	runGit("init", "-b", "main")
	writeF("go.mod", "module example.com/infraapp\n\ngo 1.24\n")
	writeF("cmd/api/main.go", "package main\n// RAW_SOURCE_SENTINEL_NEVER_EXPORT\nfunc main(){}\n")
	writeF("docker/api/Dockerfile", "FROM golang:1.24\nCOPY cmd/api/main.go /app/\n")
	writeF(".github/workflows/ci.yml", "name: CI\njobs:\n  build:\n    steps:\n      - run: go test ./cmd/api/...\n")
	writeF("terraform/prod/main.tf", "resource \"aws_s3_bucket\" \"x\" {}\n")
	runGit("add", ".")
	runGit("commit", "-m", "feat: add app, docker, terraform, and CI workflow")

	eng := NewEngine()
	mf, err := eng.BuildManifold(context.Background(), ManifoldOptions{RepoRoot: dir})
	if err != nil {
		t.Fatalf("BuildManifold failed: %v", err)
	}
	hasInfraEdge := false
	hasCIEdge := false
	for _, e := range mf.Edges {
		if e.Kind == "infra_provisions" && e.From == "docker/api" && e.To == "cmd/api" {
			hasInfraEdge = true
		}
		if e.Kind == "ci_validates" && e.From == ".github/workflows" && e.To == "cmd/api" {
			hasCIEdge = true
		}
	}
	if !hasInfraEdge || !hasCIEdge {
		t.Fatalf("expected infra_provisions and ci_validates edges, got %+v", mf.Edges)
	}

	bundle, err := eng.ExportProjectionBundle(context.Background(), ExportProjectionOptions{
		RepoRoot:           dir,
		IncludeSDLCSummary: true,
	})
	if err != nil {
		t.Fatalf("ExportProjectionBundle failed: %v", err)
	}
	raw, err := MarshalProjectionBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "RAW_SOURCE_SENTINEL_NEVER_EXPORT") {
		t.Fatal("raw source code leaked into ExportProjectionBundle!")
	}
	validated, err := ValidateProjectionBundle(raw)
	if err != nil {
		t.Fatalf("ValidateProjectionBundle failed: %v", err)
	}

	foundSDLCUnit := false
	for _, u := range validated.Units {
		if u.UnitKind == "sdlc_summary" {
			foundSDLCUnit = true
			var sd SDLCSummaryProjectionV1
			if err := json.Unmarshal(u.Payload, &sd); err != nil {
				t.Fatalf("decode sdlc_summary unit: %v", err)
			}
			if !sd.ReadOnly || sd.GrantsReadiness {
				t.Fatalf("sdlc_summary unit must have read_only=true, grants_readiness=false: %+v", sd)
			}
			if sd.Summary.InfraProvisionsEdges == 0 || sd.Summary.CIValidatesEdges == 0 {
				t.Fatalf("expected infra/ci edge counts in sdlc_summary: %+v", sd.Summary)
			}
		}
	}
	if !foundSDLCUnit {
		t.Fatal("expected sdlc_summary unit when IncludeSDLCSummary=true")
	}
}
