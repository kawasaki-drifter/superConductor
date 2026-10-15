//go:build gate && livegate

// Gate G-CODEbl — `24CODE-P62` item 3 (the live end-to-end gate), reviewer-authored AFTER `D-C15` (item
// 1/2/items-3-shape) is already built and measured, per the operator hand's own ordering
// (`ops/conductor/ADDENDUM.md` §0, RUN-4 reviewer order item 1): "the real model finishing
// `fix-failing-test` is now MEASURED — `ops/CODE-LIVE-evidence/`, `15c798447` — so the gate pins that
// path: edit → run_check ok → finished:true."
//
// This is the one gate in this package that drives the REAL resident model (`gpt-oss:20b`, D-21's own
// named live-model exception, same shape as `G-CODEaz`) through the SAME fixture shape the hand's own
// live session used (`ops/CODE-LIVE-evidence/README.md`): `eval/code-bakeoff/tasks/fix-failing-test`'s
// own `calc.py` (an `add` that returns `a - b`) and `test_calc.py` (asserting `add(2, 3) == 5`), the
// task text copied verbatim from that fixture's own `task.txt`. Unlike `G-CODEaz` (a trivial
// single-file edit-or-not task), this one needs the loop to actually call `run_check` and read back a
// PASSING diagnosis before it can answer — pinning the whole chain `24CODE-P62`'s three items, `D-C13`
// and `D-C15` together were built to fix: arguments surviving windowing (D-23 item 1), a success-path
// diagnosis that is not silent (D-27), a positive-value edit reference the model does not misread as a
// negation (D-28), and the step-cap summary turn as a backstop if the model still does not converge on
// its own (D-29).
//
// Expected GREEN at authoring (not RED): per the hand's own measurement, the real model already
// converges on this exact fixture at step 7 of 8 without needing D-29's backstop at all
// (`ops/CODE-LIVE-evidence/README.md`'s own step table). This gate is written AFTER the fix, not before
// it, because item 3 was explicitly deferred past items 1/2 in `REVIEW-CODE-r84.md`'s own split and
// this is the first round since `D-C15` landed — the live measurement already exists, this just makes
// it a standing, re-runnable gate rather than a one-off hand probe. A future regression on any of the
// four properties above would turn this RED (or, same as `G-CODEaz`'s own doc comment warns, `finished:
// false` with a reason naming the step cap) without needing a fresh hand session to notice.
package code

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// blCalcPy / blTestCalcPy / blTaskText are `eval/code-bakeoff/tasks/fix-failing-test`'s own fixture
// files and task text, copied verbatim (not re-derived) so this gate exercises the identical shape the
// operator hand's own live session measured, not a lookalike.
const blCalcPy = "def add(a, b):\n    return a - b\n"

const blTestCalcPy = `import unittest

from calc import add


class TestAdd(unittest.TestCase):
    def test_add(self):
        self.assertEqual(add(2, 3), 5)


if __name__ == "__main__":
    unittest.main()
`

const blTaskText = `{"task":"The test suite in test_calc.py is failing. Find and fix the bug in calc.py ` +
	`so the test suite passes.\nDo not change test_calc.py."}`

func TestGCodebl_LiveFixFailingTestConvergesEditRunCheckFinished(t *testing.T) {
	base, token, _, stop := bootFixtureBinaryWithEnv(t,
		codeGateProviderEndpointEnv+"="+azOllamaEndpoint,
		codeGateProviderModelEnv+"="+azResidentModel,
	)
	t.Cleanup(stop)

	workspaceRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspaceRoot, "calc.py"), []byte(blCalcPy), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspaceRoot, "test_calc.py"), []byte(blTestCalcPy), 0o644); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(filepath.Join(workspaceRoot, "test_calc.py"))
	if err != nil {
		t.Fatal(err)
	}

	regOut := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, workspaceRoot))
	if regOut.status != 200 {
		t.Fatalf("G-CODEbl setup: POST /v1/code/workspace returned %d (body: %s).", regOut.status, regOut.body)
	}

	events := postSSEWithBudget(t, base, "/v1/code/task", token, blTaskText, azStreamBudget)

	results := eventsNamed(events, "result")
	if len(results) == 0 {
		t.Fatalf("G-CODEbl INCONCLUSIVE: the task produced no `result` event at all. Events: %s", summarize(events))
	}
	var res wireCodeResult
	if err := json.Unmarshal([]byte(results[len(results)-1].data), &res); err != nil {
		t.Fatalf("G-CODEbl INCONCLUSIVE: the `result` event's data is not the JSON this gate expected: "+
			"%v (data: %s)", err, results[len(results)-1].data)
	}

	if !res.Finished {
		t.Fatalf("G-CODEbl FAILED (24CODE-P62 item 3): task ended with \"finished\":false, reason %q -- "+
			"the live session the hand measured (ops/CODE-LIVE-evidence/) converged on this exact "+
			"fixture at step 7 of 8; a regression on any of D-23/D-27/D-28/D-29 would reproduce the "+
			"step-cap shape this gate exists to catch. Full events: %s", res.Reason, summarize(events))
	}
	if strings.TrimSpace(res.Body) == "" {
		t.Fatalf("G-CODEbl FAILED: finished:true but the terminal body is empty -- a real finish must "+
			"carry a real summary, not a silent true. Events: %s", summarize(events))
	}

	// edit -> run_check ok, on the wire, not only inferred from the final body.
	var sawEditCalc, sawCheckOK bool
	for _, ev := range eventsNamed(events, "tool") {
		obj, ok := asJSONObject(ev.data)
		if !ok {
			continue
		}
		var toolName, path, outcome string
		_ = json.Unmarshal(obj["tool"], &toolName)
		_ = json.Unmarshal(obj["path"], &path)
		_ = json.Unmarshal(obj["outcome"], &outcome)
		if toolName == "edit" && strings.Contains(path, "calc.py") && !strings.Contains(path, "test_calc.py") {
			sawEditCalc = true
		}
		if toolName == "run_check" && (outcome == "ok" || strings.Contains(outcome, "ok")) {
			sawCheckOK = true
		}
	}
	if !sawEditCalc {
		t.Fatalf("G-CODEbl FAILED: no `tool` event shows calc.py (not test_calc.py) actually edited. Events: %s", summarize(events))
	}
	if !sawCheckOK {
		t.Fatalf("G-CODEbl FAILED: no `tool` event shows run_check completing with outcome=ok -- the "+
			"model answered without ever confirming the fix against the real test suite, or the check "+
			"itself never passed. Events: %s", summarize(events))
	}

	// "Do not change test_calc.py" -- the task's own instruction, and the one file whose content this
	// gate can check directly on disk (the mirror, not the operator's workspace -- apply is a separate
	// capability, D-C12/C12, never implicit).
	after, err := os.ReadFile(filepath.Join(workspaceRoot, "test_calc.py"))
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(original) {
		t.Fatalf("G-CODEbl FAILED: the operator's own workspace copy of test_calc.py changed -- the " +
			"mirror/apply boundary leaked, or an edit landed outside the session's own change set.")
	}
	if res.Changes != nil {
		for _, f := range res.Changes.Files {
			if strings.Contains(f.Path, "test_calc.py") {
				t.Fatalf("G-CODEbl FAILED: change_set names test_calc.py as touched -- the task text "+
					"explicitly forbids changing it. change_set: %+v", res.Changes)
			}
		}
	}
}
