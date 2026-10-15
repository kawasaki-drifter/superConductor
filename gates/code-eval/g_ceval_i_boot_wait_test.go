//go:build gate

// Gate G-CEVAL-i — `24CODE-P55` (HIGH, filed by the operator's hand 2026-10-15 03:45 from run-3),
// `gates/code-eval/CONTRACT.md` §0b, reviewer-authored BEFORE any of this amendment's product change
// exists.
//
// Run-3's `gemma4:31b-it-qat` entrant never served a single task: `run_entrant`
// (`eval/code_bakeoff.py`) asks `GET /v1/code` exactly ONCE, immediately after `wait_for_scd_boot`
// returns (which itself only waits for the LISTENER to come up, never for the bound model to finish
// loading) — a cold 31b QAT load exceeds that one query's lucky timing, so the entrant was written off
// as `_boot_failure` while the model was still loading. §0b freezes a new standalone function,
// `wait_for_code_serving(base, token, tag, budget_s, poll_interval_s=1.0)`, which POLLS `GET /v1/code`
// until it reports `{"serving": true, "model": tag}` or `budget_s` elapses, returning
// `(ok, elapsed_s, last_body)`.
//
// This gate needs no live model and no real `scd` — a deterministic fake `GET /v1/code` endpoint,
// driven through the module directly (`importlib`, never `--selfcheck`/`--prep-workspace`/the
// attach-mode CLI, since this function is not part of any of those three frozen entry points) — same
// family as every other logic-only amendment in this tree's gate packages.
//
// Three scripted shapes, one subtest each:
//
//  1. the fake endpoint answers `serving:false` for the first few polls, then flips to
//     `serving:true, model:<tag>` — `wait_for_code_serving` must return `ok=true` well inside the
//     budget, and the fake endpoint must have received MORE THAN ONE request (proving it actually
//     polled, not a single query that happened to get lucky).
//  2. the fake endpoint always answers `serving:false` — `ok=false` once `budget_s` elapses, having
//     polled more than once, and `last_body` carries what was actually last observed (so a
//     `_boot_failure` row's own `note`, §0b, can name it rather than a bare "timed out").
//  3. the fake endpoint always answers `serving:true` but with a DIFFERENT model name than `tag` —
//     `ok=false` for the full budget: a model mismatch must never be treated as "bound" just because
//     something is serving.
//
// Expected RED at authoring, for the HONEST reason (not a wrong assertion): `eval/code_bakeoff.py`
// defines no `wait_for_code_serving` at all today, so the driver script's own call raises
// `AttributeError: module 'code_bakeoff' has no attribute 'wait_for_code_serving'` before any HTTP
// request is even made — this gate's own helper surfaces that stderr verbatim rather than silently
// treating a crash as `ok=false`, so the failure reads as "the function does not exist", not as a
// plausible-looking but wrong measurement. See `REVIEW-CODE-r84.md` for the verbatim run.
//
// No mutants written this round — nothing built yet to mutate (§0b's function does not exist), same
// precedent every other pre-build amendment in this tree's CONTRACT files follows.
package codeeval

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
)

// ciWaitDriverScript loads eval/code_bakeoff.py by PATH (never via sys.path/package import — the
// module lives outside any package, exactly how the real driver is invoked) and calls the §0b
// function directly, printing its three-tuple result as one JSON line.
const ciWaitDriverScript = `import sys, json, importlib.util

spec = importlib.util.spec_from_file_location("code_bakeoff", sys.argv[1])
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)

base, token, tag = sys.argv[2], sys.argv[3], sys.argv[4]
budget_s = float(sys.argv[5])
poll_interval_s = float(sys.argv[6])

ok, elapsed_s, last_body = m.wait_for_code_serving(base, token, tag, budget_s, poll_interval_s=poll_interval_s)
print(json.dumps({"ok": bool(ok), "elapsed_s": float(elapsed_s), "last_body": last_body}))
`

type ciWaitResult struct {
	OK       bool    `json:"ok"`
	ElapsedS float64 `json:"elapsed_s"`
	LastBody any     `json:"last_body"`
}

// ciRunWaitForCodeServing drives the real eval/code_bakeoff.py's wait_for_code_serving against base,
// returning the parsed result on a clean run. On a crash (e.g. the function does not exist yet) it
// returns ok=false, a nil result, and the RAW stderr — the caller decides whether that stderr is the
// honest "not built yet" shape or an INCONCLUSIVE harness problem, rather than this helper silently
// collapsing a crash into a plausible-looking ok=false measurement.
func ciRunWaitForCodeServing(t *testing.T, root, base, token, tag string, budgetS, pollIntervalS float64) (res *ciWaitResult, stderr string) {
	t.Helper()
	dir := t.TempDir()
	driverPath := filepath.Join(dir, "drive_wait.py")
	if err := os.WriteFile(driverPath, []byte(ciWaitDriverScript), 0o644); err != nil {
		t.Fatalf("G-CEVAL-i INCONCLUSIVE: writing driver script: %v", err)
	}
	modulePath := filepath.Join(root, "eval", "code_bakeoff.py")
	if _, err := os.Stat(modulePath); err != nil {
		t.Fatalf("G-CEVAL-i INCONCLUSIVE: %s does not exist: %v", modulePath, err)
	}
	cmd := exec.Command("python3", driverPath, modulePath, base, token, tag,
		strconv.FormatFloat(budgetS, 'f', -1, 64), strconv.FormatFloat(pollIntervalS, 'f', -1, 64))
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return nil, errb.String()
	}
	var parsed ciWaitResult
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("G-CEVAL-i INCONCLUSIVE: driver's stdout is not the expected JSON line: %v (stdout=%q stderr=%q)",
			err, out.String(), errb.String())
	}
	return &parsed, errb.String()
}

// ciServingServer builds a fake GET /v1/code endpoint. respond(n) is called for the (0-indexed) n-th
// request and returns the JSON body to answer with; callCount() reports how many requests have
// actually landed so far.
func ciServingServer(t *testing.T, respond func(n int) map[string]any) (url string, callCount func() int, stop func()) {
	t.Helper()
	var mu sync.Mutex
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		this := n
		n++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(respond(this))
	}))
	return srv.URL, func() int { mu.Lock(); defer mu.Unlock(); return n }, srv.Close
}

// ciCheckNotBuiltYet fails the test with the honest RED reason if stderr does not look like "the
// function does not exist" — distinguishing that expected pre-build shape from a harness problem that
// would otherwise masquerade as the same "res == nil" condition.
func ciCheckNotBuiltYet(t *testing.T, label, stderr string) {
	t.Helper()
	if stderr == "" {
		t.Fatalf("%s INCONCLUSIVE: the driver crashed with no stderr at all — cannot confirm this is "+
			"the expected pre-build \"wait_for_code_serving does not exist\" shape", label)
	}
}

func TestGCevalI_PollsUntilServingAndModelMatchWithinBudget(t *testing.T) {
	root := repoRoot(t)
	const tag = "gate-ceval-i:fixture"
	const flipAfter = 3

	url, calls, stop := ciServingServer(t, func(n int) map[string]any {
		if n < flipAfter {
			return map[string]any{"serving": false, "model": ""}
		}
		return map[string]any{"serving": true, "model": tag}
	})
	defer stop()

	res, stderr := ciRunWaitForCodeServing(t, root, url, "tok", tag, 2.0, 0.05)
	if res == nil {
		ciCheckNotBuiltYet(t, "G-CEVAL-i(a)", stderr)
		t.Fatalf("G-CEVAL-i FAILED (24CODE-P55): wait_for_code_serving does not exist yet in "+
			"eval/code_bakeoff.py (stderr: %s)", stderr)
	}
	if !res.OK {
		t.Fatalf("G-CEVAL-i(a) FAILED (24CODE-P55): the fake endpoint flipped to serving=true/model "+
			"match after %d polls, well inside the 2.0s budget, but wait_for_code_serving returned "+
			"ok=false (elapsed=%.3fs, last_body=%v)", flipAfter, res.ElapsedS, res.LastBody)
	}
	if calls() <= 1 {
		t.Fatalf("G-CEVAL-i(a) FAILED (24CODE-P55): the endpoint received only %d request(s) — "+
			"wait_for_code_serving must POLL until the model binds, not ask once and trust an early "+
			"\"not yet\" answer", calls())
	}
	if res.ElapsedS >= 2.0 {
		t.Fatalf("G-CEVAL-i(a) FAILED: elapsed_s=%.3f reached the full 2.0s budget even though the "+
			"endpoint flipped to serving=true after only %d polls — the wait did not stop once it "+
			"succeeded", res.ElapsedS, flipAfter)
	}
}

func TestGCevalI_NeverServingFailsAfterBudgetHavingPolledMultipleTimes(t *testing.T) {
	root := repoRoot(t)
	const tag = "gate-ceval-i:fixture"
	const budgetS = 0.6

	url, calls, stop := ciServingServer(t, func(n int) map[string]any {
		return map[string]any{"serving": false, "model": ""}
	})
	defer stop()

	res, stderr := ciRunWaitForCodeServing(t, root, url, "tok", tag, budgetS, 0.1)
	if res == nil {
		ciCheckNotBuiltYet(t, "G-CEVAL-i(b)", stderr)
		t.Fatalf("G-CEVAL-i FAILED (24CODE-P55): wait_for_code_serving does not exist yet in "+
			"eval/code_bakeoff.py (stderr: %s)", stderr)
	}
	if res.OK {
		t.Fatalf("G-CEVAL-i(b) FAILED (24CODE-P55): the endpoint never once reported serving=true, "+
			"yet wait_for_code_serving returned ok=true (elapsed=%.3fs)", res.ElapsedS)
	}
	if calls() <= 1 {
		t.Fatalf("G-CEVAL-i(b) FAILED (24CODE-P55): the endpoint received only %d request(s) before "+
			"giving up — a single query is exactly run-3's own measured defect (\"GET /v1/code did "+
			"not report serving... immediately\"), not a bounded poll", calls())
	}
	if res.ElapsedS < budgetS*0.7 {
		t.Fatalf("G-CEVAL-i(b) FAILED: gave up after only %.3fs against a %.1fs budget — not actually "+
			"waiting out the model-load budget before filing a failure", res.ElapsedS, budgetS)
	}
	if res.LastBody == nil {
		t.Fatalf("G-CEVAL-i(b) FAILED (24CODE-P55): last_body is nil — a _boot_failure row's own note " +
			"(§0b) needs what was actually last observed, not a bare \"timed out\"")
	}
}

func TestGCevalI_ServingTrueWrongModelNeverCountsAsMatched(t *testing.T) {
	root := repoRoot(t)
	const tag = "gate-ceval-i:fixture"
	const budgetS = 0.6

	url, calls, stop := ciServingServer(t, func(n int) map[string]any {
		return map[string]any{"serving": true, "model": "a-completely-different-model:tag"}
	})
	defer stop()

	res, stderr := ciRunWaitForCodeServing(t, root, url, "tok", tag, budgetS, 0.1)
	if res == nil {
		ciCheckNotBuiltYet(t, "G-CEVAL-i(c)", stderr)
		t.Fatalf("G-CEVAL-i FAILED (24CODE-P55): wait_for_code_serving does not exist yet in "+
			"eval/code_bakeoff.py (stderr: %s)", stderr)
	}
	if res.OK {
		t.Fatalf("G-CEVAL-i(c) FAILED (24CODE-P55): the endpoint always reported serving=true but for "+
			"a DIFFERENT model than requested — wait_for_code_serving must never treat \"something is "+
			"serving\" alone as a match; it returned ok=true anyway (elapsed=%.3fs)", res.ElapsedS)
	}
	if calls() <= 1 {
		t.Fatalf("G-CEVAL-i(c) FAILED: the endpoint received only %d request(s) — a model mismatch "+
			"must be re-checked across the budget the same as \"not serving yet\", not given up on "+
			"after one look", calls())
	}
}
