//go:build gate && livegate

// Gate G-CODEbi — `D-27` (`24CODE-P62` item 2), filed by the operator's hand 2026-10-15 11:25 from
// the same 8-request live probe that found item 1 (`G-CODEbc`'s widening, `g_code_bc_bd_test.go`),
// reviewer-authored BEFORE any of this unit's product fix exists.
//
// `D-25`/`D-26` (`G-CODEbg`/`G-CODEbh`, both already ACCEPTED) made a FAILING check's reply carry a
// sanitized diagnosis instead of a one-size-fits-all sentence. Nothing made a PASSING check's reply
// carry anything at all: every branch of `wrapperFor` (`services/codeagent/check.go`) ends its
// success path with a bare `sys.exit(0)`, no `print` call anywhere before it, so `runCheckResult`'s
// `Stdout` and `Notice` both come back empty. The measured consequence: the model ran
// `python.unittest` against its own fix, the suite passed for the first time on this tree, and the
// model's next turn still had no way to know the suite had passed — the reply said nothing.
//
// MEASURED while authoring this gate, not assumed: a first draft checked `bgInvoke`'s own
// `Notice+"\n"+Stdout` haystack for non-emptiness, same convention G-CODEbg/G-CODEbh use. That draft
// was WRONG and would have been a vacuous gate (docs/04 #9) — `runCheckHandler`
// (`services/codeagent/tools.go`) always passes `Stdout` through `guard.Spotlight` before marshalling
// the reply, REGARDLESS of outcome, and `Spotlight("")` still returns a non-empty, several-line
// `[SYSTEM: ... UNTRUSTED-<128-bit-token> ...]` fence — so the "is the reply non-empty" check passed
// even against the current, unfixed, truly-silent success path. Caught only by actually running the
// draft and reading its own PASS. `biInvoke` below UNWRAPS the spotlight fence via `guard.Unspotlight`
// FIRST and tests the RECOVERED text, never the raw wire field, so a frame with nothing real inside it
// reads as empty, as it should.
//
// Reuses `bgRealRegistry`/`bgSeed` from `g_code_bg_test.go` unchanged — same package, no new lever,
// same real-jail construction (`sandbox.NewRunner()`, real `sandbox-exec`+`python3`) G-CODEbg/G-CODEbh
// already require. One subtest per check id, each seeded with a script that PASSES outright; the
// property is that the RECOVERED text the model actually gets to read is non-empty on a passing run —
// never asserting the exact wording, which is the builder's own choice, same "observe the effect, not
// a proxy" discipline D-25/D-26 already set for the failure side.
//
// Expected RED at authoring, verified directly against the current, unfixed `wrapperFor` (see
// `REVIEW-CODE-r84.md` for the verbatim run): all three subtests fail because the recovered text is
// empty.
//
// No mutants written this round — nothing built yet to mutate (D-27's fix does not exist), same
// precedent every other pre-build amendment in this package follows.
package code

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"superconductor/services/agent"
	"superconductor/services/guard"
)

// biInvoke calls "run_check" and returns outcome plus the RECOVERED (un-spotlit) text the model
// actually gets to read — Notice (never framed by runCheckHandler) concatenated with Stdout's
// unwrapped content, never the raw framed wire field, which is non-empty by construction regardless
// of what, if anything, real diagnosis it carries (see header comment).
func biInvoke(t *testing.T, reg *agent.ToolRegistry, checkID, script string) (outcome, recovered string) {
	t.Helper()
	args, err := json.Marshal(map[string]any{"check_id": checkID, "script": script})
	if err != nil {
		t.Fatalf("marshal args: %v", err)
	}
	out, err := reg.Invoke(context.Background(), "run_check", args)
	if err != nil {
		t.Fatalf("G-CODEbi INCONCLUSIVE: reg.Invoke(run_check) returned a Go error rather than a tool "+
			"reply: %v", err)
	}
	var reply struct {
		Outcome string `json:"outcome"`
		Stdout  string `json:"stdout"`
		Notice  string `json:"notice"`
	}
	if err := json.Unmarshal(out, &reply); err != nil {
		t.Fatalf("G-CODEbi INCONCLUSIVE: run_check reply is not the expected JSON shape: %v (body: %s)", err, out)
	}
	stdout, ok := guard.Unspotlight(reply.Stdout)
	if !ok {
		t.Fatalf("G-CODEbi INCONCLUSIVE: run_check's \"stdout\" field is not validly spotlight-framed "+
			"(runCheckHandler always wraps it via guard.Spotlight): %q", reply.Stdout)
	}
	return reply.Outcome, strings.TrimSpace(reply.Notice + "\n" + stdout)
}

// =============================================================================
// G-CODEbi (a) — python.unittest: a module whose single test PASSES must get back a non-empty,
// success-shaped reply naming the run count, not silence.
// =============================================================================

const biUnittestPassSource = `import unittest


class T(unittest.TestCase):
    def test_a_passes(self):
        self.assertEqual(1, 1)


if __name__ == "__main__":
    unittest.main()
`

func TestGCodebi_UnittestPassReportsSuccessNotSilence(t *testing.T) {
	root := t.TempDir()
	bgSeed(t, root, "test_pass.py", biUnittestPassSource)
	reg, _ := bgRealRegistry(t, root)

	outcome, recovered := biInvoke(t, reg, "python.unittest", "test_pass.py")

	if outcome != "ok" {
		t.Fatalf("G-CODEbi(a) INCONCLUSIVE: want outcome \"ok\" for a module with one passing test, "+
			"got %q (recovered reply: %q)", outcome, recovered)
	}
	if recovered == "" {
		t.Fatalf("G-CODEbi(a) FAILED (D-27/24CODE-P62 item 2): a PASSING python.unittest check's " +
			"reply carries no real diagnosis at all once the spotlight framing is stripped away — the " +
			"model has no way to learn the suite passed, exactly the \"ran once, passed, model never " +
			"learns\" shape the finding measured live.")
	}
	if !strings.Contains(recovered, "1") {
		t.Fatalf("G-CODEbi(a) FAILED (D-27/24CODE-P62 item 2): a PASSING python.unittest check's "+
			"recovered reply (%q) does not name the run count (want the digit \"1\" for one test run "+
			"somewhere in it)", recovered)
	}
}

// =============================================================================
// G-CODEbi (b) — python.syntax: syntactically valid source must get back a non-empty reply.
// =============================================================================

func TestGCodebi_SyntaxPassReportsSuccessNotSilence(t *testing.T) {
	root := t.TempDir()
	bgSeed(t, root, "valid.py", "def add(a, b):\n    return a + b\n")
	reg, _ := bgRealRegistry(t, root)

	outcome, recovered := biInvoke(t, reg, "python.syntax", "valid.py")

	if outcome != "ok" {
		t.Fatalf("G-CODEbi(b) INCONCLUSIVE: want outcome \"ok\" for syntactically valid source, got "+
			"%q (recovered reply: %q)", outcome, recovered)
	}
	if recovered == "" {
		t.Fatalf("G-CODEbi(b) FAILED (D-27/24CODE-P62 item 2): a PASSING python.syntax check's reply " +
			"carries no real diagnosis at all once the spotlight framing is stripped away — the model " +
			"has no success signal distinct from \"nothing came back yet\".")
	}
}

// =============================================================================
// G-CODEbi (c) — python.run: a script that exits cleanly with NO stdout of its own must still get
// back a non-empty reply (a success signal, not merely whatever stdout happened to exist).
// =============================================================================

func TestGCodebi_RunPassWithNoStdoutStillReportsSuccessNotSilence(t *testing.T) {
	root := t.TempDir()
	bgSeed(t, root, "quiet.py", "x = 1 + 1\n")
	reg, _ := bgRealRegistry(t, root)

	outcome, recovered := biInvoke(t, reg, "python.run", "quiet.py")

	if outcome != "ok" {
		t.Fatalf("G-CODEbi(c) INCONCLUSIVE: want outcome \"ok\" for a script that exits cleanly, got "+
			"%q (recovered reply: %q)", outcome, recovered)
	}
	if recovered == "" {
		t.Fatalf("G-CODEbi(c) FAILED (D-27/24CODE-P62 item 2): a PASSING python.run check whose " +
			"script prints nothing of its own still comes back with no real diagnosis once the " +
			"spotlight framing is stripped away — the model cannot tell \"ran and exited 0\" apart " +
			"from \"never ran at all\".")
	}
}
