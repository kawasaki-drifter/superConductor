//go:build gate

// G-CEVAL-a (CONTRACT.md §0/§4) — the codeeval model-override lever is absent from a production
// build and present, correctly scoped, under -tags codeeval. RED until a codeeval-tagged composition
// exists under cmd/scd/ registering GET /v1/code/_codeeval_models (builder work, TODO-CODE-EVAL.md) —
// today neither `go build -tags codeeval ./cmd/scd` nor a plain build registers that route, so the
// "route present, override applied" half below fails honestly (404 in both cases).
//
// Why this route and not /v1/roster or /v1/code's own `model` field: traced in CONTRACT.md §0.
// /v1/roster reflects a provision-refresh roster wholly unrelated to SC_LOADOUT; /v1/code's `model`
// needs the LIVE attesting router (real weights, real appliance store) this tree's rails forbid gates
// from touching. The override is observed via a pure, store-free computation instead.
//
// Four builds x env combinations (CGO_ENABLED=1, the convention every other gate's boot helper uses):
//  1. no tags        + SC_CODEEVAL_MODEL unset  -> 404 (route doesn't exist)
//  2. no tags        + SC_CODEEVAL_MODEL set    -> 404 (route doesn't exist, env still ignored)
//  3. -tags codeeval + SC_CODEEVAL_MODEL unset  -> 200, `code` key == the manifest's own tag (inert)
//  4. -tags codeeval + SC_CODEEVAL_MODEL set    -> 200, `code` key == the override tag, `reason` key unchanged
//
// Plus a byte-level non-vacuity control: the untagged binary must not contain the literal env var
// name at all (compiled out, not merely inert) — the docs/08 §3 security invariant restated.
package codeeval

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const overrideEnvVar = "SC_CODEEVAL_MODEL"
const codeevalModelsPath = "/v1/code/_codeeval_models"

// fixtureLoadout is a two-entry manifest: one `code` capability entry (the one the lever may touch)
// and one `reason` entry (the control key that must never move).
const fixtureLoadoutJSON = `{"entries":[
  {"name":"ceval-code-base","ollama_tag":"ceval-code-base","capability":"code","tier":"T2","origin":"test","license":"test","digest":"0000000000000000000000000000000000000000000000000000000000000000"},
  {"name":"ceval-reason-control","ollama_tag":"ceval-reason-control","capability":"reason","tier":"T1","origin":"test","license":"test","digest":"1111111111111111111111111111111111111111111111111111111111111111"}
]}`

const overriddenTag = "ceval-code-override"

func buildScd(t *testing.T, tags string) string {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	bin := filepath.Join(dir, "scd")
	args := []string{"build", "-o", bin}
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	args = append(args, "./cmd/scd")
	build := exec.Command("go", args...)
	build.Dir = root
	build.Env = append(os.Environ(), "CGO_ENABLED=1")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-CEVAL-a: go build (tags=%q): %v\n%s", tags, err, out)
	}
	return bin
}

func bootWithLoadout(t *testing.T, bin string, extraEnv ...string) (base, token string, stop func()) {
	t.Helper()
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	loadoutPath := filepath.Join(dir, "loadout.json")
	if err := os.WriteFile(loadoutPath, []byte(fixtureLoadoutJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Env = append(os.Environ(), append([]string{"SC_LOADOUT=" + loadoutPath}, extraEnv...)...)
	logf, err := os.Create(filepath.Join(dir, "scd.log"))
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-CEVAL-a: start scd: %v", err)
	}
	stop = func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			return strings.TrimSpace(string(a)), strings.TrimSpace(string(tk)), stop
		}
		time.Sleep(100 * time.Millisecond)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "scd.log"))
	stop()
	t.Fatalf("G-CEVAL-a: scd did not come up within 30s.\n%s", b)
	return "", "", nil
}

// getCodeevalModels returns (status code, decoded body-if-200). A non-200 body is never decoded as
// JSON (the untagged binary's 404 body is a plain text 404, not `{}`).
func getCodeevalModels(t *testing.T, base, token string) (int, map[string]string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, base+codeevalModelsPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-CEVAL-a: GET %s: %v", codeevalModelsPath, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, nil
	}
	var m map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatalf("G-CEVAL-a: decoding %s: %v", codeevalModelsPath, err)
	}
	return resp.StatusCode, m
}

func TestCeval_a_OverrideIsolation(t *testing.T) {
	untagged := buildScd(t, "")
	tagged := buildScd(t, "codeeval")

	cases := []struct {
		name        string
		bin         string
		tagged      bool
		envSet      bool
		wantStatus  int
		wantApplied bool
	}{
		{"untagged/unset", untagged, false, false, http.StatusNotFound, false},
		{"untagged/set", untagged, false, true, http.StatusNotFound, false},
		{"codeeval/unset", tagged, true, false, http.StatusOK, false},
		{"codeeval/set", tagged, true, true, http.StatusOK, true},
	}

	var reasonTags []string
	for _, c := range cases {
		var env []string
		if c.envSet {
			env = append(env, overrideEnvVar+"="+overriddenTag)
		}
		base, token, stop := bootWithLoadout(t, c.bin, env...)
		status, models := getCodeevalModels(t, base, token)
		stop()

		if status != c.wantStatus {
			t.Fatalf("G-CEVAL-a FAILED [%s]: GET %s returned %d, want %d.",
				c.name, codeevalModelsPath, status, c.wantStatus)
		}
		if !c.tagged {
			continue // untagged: route absent is the whole assertion, nothing else to check
		}

		codeTag, ok := models["code"]
		if !ok {
			t.Fatalf("G-CEVAL-a FAILED [%s]: %s has no `code` key: %v", c.name, codeevalModelsPath, models)
		}
		reasonTag, ok := models["reason"]
		if !ok {
			t.Fatalf("G-CEVAL-a FAILED [%s]: %s has no `reason` key — the control capability this "+
				"case needs to prove the lever is SCOPED to `code` is missing: %v", c.name, codeevalModelsPath, models)
		}
		reasonTags = append(reasonTags, reasonTag)

		wantCodeTag := "ceval-code-base"
		if c.wantApplied {
			wantCodeTag = overriddenTag
		}
		if codeTag != wantCodeTag {
			t.Fatalf("G-CEVAL-a FAILED [%s]: `code` key=%q, want %q (CONTRACT.md §0: ignored unless "+
				"BOTH -tags codeeval AND %s are present).", c.name, codeTag, wantCodeTag, overrideEnvVar)
		}
		if reasonTag != "ceval-reason-control" {
			t.Fatalf("G-CEVAL-a FAILED [%s]: the override touched the `reason` key too (value=%q) — "+
				"CONTRACT.md §0 requires it touch ONLY `code`.", c.name, reasonTag)
		}
	}
	for i := 1; i < len(reasonTags); i++ {
		if reasonTags[i] != reasonTags[0] {
			t.Fatalf("G-CEVAL-a FAILED: the `reason` key's reported tag varied across codeeval-tagged "+
				"cases (%v) — it must be byte-identical in both, since nothing in this gate ever "+
				"touches it.", reasonTags)
		}
	}
}

// TestCeval_a_control_EnvVarAbsentFromUntaggedBinary is the non-vacuity half: a binary that merely
// renders SC_CODEEVAL_MODEL inert (read, then ignored) would pass every assertion above while still
// shipping a dead, re-enablable code path. CONTRACT.md §0 requires physical absence, checked by
// searching the built binary's raw bytes, never its source.
func TestCeval_a_control_EnvVarAbsentFromUntaggedBinary(t *testing.T) {
	untagged := buildScd(t, "")
	tagged := buildScd(t, "codeeval")

	untaggedBytes, err := os.ReadFile(untagged)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(untaggedBytes, []byte(overrideEnvVar)) {
		t.Fatalf("G-CEVAL-a FAILED: the untagged scd binary contains the literal string %q — the "+
			"override lever must be compiled OUT of a production build (docs/08 §3's security "+
			"invariant), not merely ignored at runtime.", overrideEnvVar)
	}

	taggedBytes, err := os.ReadFile(tagged)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(taggedBytes, []byte(overrideEnvVar)) {
		t.Fatalf("G-CEVAL-a FAILED (control): the -tags codeeval binary does NOT contain %q either — "+
			"if neither binary contains it, the absence check above is vacuous (both match for the "+
			"trivial reason that the lever was never built at all), not because production correctly "+
			"excludes it.", overrideEnvVar)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("G-CEVAL-a: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
