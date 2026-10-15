//go:build gate && livegate

// Gate G-CODEbg — D-24 item 3 (`24CODE-P58`), ruled `D-C14` (`ops/conductor/DECISIONS-LOG.md`,
// operator's session hand, 2026-10-15 08:40, delegated), reviewer-authored BEFORE any of this
// amendment's product change exists.
//
// `gates/code/CONTRACT.md` D-24's own text left item 3 (whether sandbox stderr should reach the
// model) UNGATED at r79 — gating it would have gated a product change that directly contradicted
// `docs/01-ARCHITECTURE.md` §8's frozen "never a raw traceback" invariant, which this role may not
// relax on its own read. `D-C14` resolves the conflict: the model gets back a DIAGNOSIS, not a
// terminal. `wrapperFor`'s own generated Python (`services/codeagent/check.go`) must catch its own
// exception and report, on the stdout side (never by surfacing `cappedWriter`'s swallowed stderr --
// that stays "NEVER surfaced", verbatim, satisfying `docs/01` §8 unchanged):
//
//  1. the exception TYPE and its top-level message, ONE LINE, no frames, no file paths, no source
//     lines (e.g. "ValueError: boom", not a Python traceback);
//  2. for `python.unittest`, the counts "ran N, failures F, errors E" plus the first failure's test
//     name and its one-line assertion message;
//  3. a "truncated" marker when the one line exceeds a named cap (this amendment picks 512 bytes,
//     the ruling's own suggested value).
//
// This gate observes the EFFECT at the one channel the model actually reads: `reg.Invoke(ctx,
// "run_check", ...)`'s returned JSON reply (the same `runCheckResult` wire shape `runCheckHandler`
// marshals, `services/codeagent/tools.go`) -- never a specific Go field inside `sandbox.Result` or
// `codeagent`'s internals, which plumbing choice is the builder's own. A REAL jail
// (`sandbox.NewRunner()`, real `sandbox-exec`+`python3`, same construction `gates/L1.2`'s own live
// test uses) is required so the raising script produces a GENUINE, frame-bearing Python traceback on
// its own -- never a hand-faked stand-in for what the interpreter actually emits.
//
// Expected RED at authoring, verified directly against the current, unfixed `wrapperFor`/`RunCheck`:
// today EVERY non-OK outcome collapses to the single hardcoded sentence
// "the generated code raised an error and produced no result" (`services/sandbox/sandbox.go:405`) --
// no exception type, no message, no counts, ever. All three subtests below FAIL for that reason; see
// REVIEW-CODE-r80.md for the verbatim run.
//
// No mutants written this round -- nothing built yet to mutate (D-24 item 3's fix does not exist),
// same precedent every other pre-build amendment in this file follows.
//
// WIDENED round 82/r82 (`24CODE-P61`, prover pass 22, falsifying this gate's own already-ACCEPTED
// (r81) G-CODEbg(b)): `wrapperFor`'s PythonUnittest branch takes unittest's failure text's literal
// LAST line (`tb_text.rstrip().splitlines()[-1]`), which for any dict/list/multi-line-string
// `assertEqual` -- i.e. any comparison on structured data, not a contrived shape -- is a
// `difflib`-rendered diff-marker fragment (a bare `+`/`-`/`?` line), never the exception type or
// message. `bgUnittestSource`'s own fixture only exercises a bare-SCALAR `assertEqual`, the one
// shape with no diff block, so the original RED-to-GREEN measurement at r80/r81 never drove this
// path. Per this role's own §4/§6 ("adding a gate at acceptance is legitimate only when the
// acceptance itself exposed a hole in the protocol" -- and the same tree's own r77 precedent, WIDEN
// rather than re-author when a second measurement shows the frozen bar was insufficient): widening,
// not re-authoring, since property 2 itself ("the first failure's test name and its one-line
// assertion message") is unchanged -- only the fixture shape it was ever measured against was too
// narrow. New subtest below; same helpers, no new lever. Verified RED against the real, already-
// ACCEPTED G-CODEbg build (b77's `acf322e56`/b78's `553922b5e`, neither of which touched this
// extraction): reply's last line is a bare difflib caret-marker fragment, carrying no
// "AssertionError" anywhere. See REVIEW-CODE-r82.md for the verbatim run. No mutant added this round
// -- the underlying defect this widening exposes is still unfixed, so a mutant restoring today's
// `splitlines()[-1]` would be indistinguishable from the code as it already stands; add one once the
// extraction is fixed, same precedent as every other pre-fix amendment in this file.
//
// WIDENED AGAIN round 85/r85 (`24CODE-P65`, prover pass 23, falsifying the r83 ACCEPTED fix
// (`a1e85cf35`) that closed `24CODE-P61`'s dict-mismatch shape): that fix's reverse-scan skip-set
// (`" +-?"` leading characters) recovers the `AssertionError:` line only when every line of the
// mismatch text AFTER it is diff-marker-prefixed -- true for a dict (`difflib.ndiff`, no trailing bare
// lines) but false for a set (`assertSetEqual` emits NO diff block at all, just bare mismatched
// elements on their own trailing lines) or a plain short list (`assertSequenceEqual`'s "First
// differing element N:" report puts two bare values on trailing lines BEFORE its own diff block,
// which the scan correctly skips, reaching the bare value stopped on instead of the exception line
// above both). Two new subtests below, `TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue`
// and `TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue`, same helpers, no new lever.
// Verified RED against the real, already-ACCEPTED (r83) build: extraction yields the bare values `4`
// and `9` respectively, matching `24CODE-P65`'s own measured examples exactly (cross-checked first in
// plain CPython 3 via a disposable scratch repro outside `gates/**`, deleted before this commit,
// `git status --porcelain -- gates cmd services api core scripts superConductor` clean before and
// after, modulo the pre-existing untracked `b81` builder WIP this round did not touch). All four
// pre-existing `G-CODEbg` subtests still PASS, confirming the widening is additive, no rot. No mutant
// added this round -- the underlying defect is still unfixed, same precedent as every other pre-fix
// widening in this file; add one once `wrapperFor`'s extraction locates the actual exception line by
// its own declared shape (e.g. scanning for `^\w+(Error|Exception):`) rather than by a closed set of
// leading characters a bare trailing value will always evade.
package code

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"superconductor/services/agent"
	"superconductor/services/codeagent"
	"superconductor/services/sandbox"
)

// bgCap is this amendment's own named truncation cap -- the reviewer's pick, per the ruling's own
// suggestion ("512 bytes suggested").
const bgCap = 512

func bgLimits() sandbox.Limits {
	return sandbox.Limits{Wall: 10 * time.Second, MaxRSSKB: 1024 * 1024, MaxOutput: 64 * 1024}
}

// bgRealRegistry builds a REAL Workspace+Mirror+ChangeSet+RegisterTools registry wired to a REAL
// jail (sandbox.NewRunner(), never a fake/counting stand-in -- this gate's whole point is observing
// what the real interpreter's own exception produces). root is a SOURCE dir the caller has already
// seeded with files (NewMirror copies it ONCE, at construction -- the same seed-before-construct
// order atauavRealRegistry already uses elsewhere in this package); the returned registry's
// "run_check" tool runs them inside the mirror.
func bgRealRegistry(t *testing.T, root string) (*agent.ToolRegistry, *codeagent.Mirror) {
	t.Helper()
	runner, err := sandbox.NewRunner()
	if err != nil {
		t.Fatalf("G-CODEbg INCONCLUSIVE: sandbox.NewRunner refused: %v", err)
	}
	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	m, err := codeagent.NewMirror(ws, t.TempDir(), 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	cs, err := codeagent.NewChangeSet(ws)
	if err != nil {
		t.Fatalf("NewChangeSet: %v", err)
	}
	reg := agent.NewToolRegistry()
	if err := codeagent.RegisterTools(reg, ws, m, cs, runner, bgLimits(), func(codeagent.ToolEvent) {}); err != nil {
		t.Fatalf("RegisterTools: %v", err)
	}
	return reg, m
}

// bgSeed writes name (relative to root) with content, inside the SOURCE dir RegisterTools' Workspace
// was built against -- codeagent's own mirror sync picks it up (the same seeding pattern
// atauavRealRegistry/awaxSeededFixture already use elsewhere in this package).
func bgSeed(t *testing.T, root, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
		t.Fatalf("seed %s: %v", name, err)
	}
}

// bgInvoke calls "run_check" and returns the decoded runCheckResult wire fields the model actually
// reads -- notice and stdout concatenated into one haystack, since which field the builder's fix puts
// the diagnosis in is its own plumbing choice, not this gate's to prescribe.
func bgInvoke(t *testing.T, reg *agent.ToolRegistry, checkID, script string) (outcome, haystack string) {
	t.Helper()
	args, err := json.Marshal(map[string]any{"check_id": checkID, "script": script})
	if err != nil {
		t.Fatalf("marshal args: %v", err)
	}
	out, err := reg.Invoke(context.Background(), "run_check", args)
	if err != nil {
		t.Fatalf("G-CODEbg INCONCLUSIVE: reg.Invoke(run_check) returned a Go error rather than a tool "+
			"reply: %v", err)
	}
	var reply struct {
		Outcome string `json:"outcome"`
		Stdout  string `json:"stdout"`
		Notice  string `json:"notice"`
	}
	if err := json.Unmarshal(out, &reply); err != nil {
		t.Fatalf("G-CODEbg INCONCLUSIVE: run_check reply is not the expected JSON shape: %v (body: %s)", err, out)
	}
	return reply.Outcome, reply.Notice + "\n" + reply.Stdout
}

// bgNoRawFrames asserts the haystack carries none of a Python traceback's own distinguishing marks
// -- never a weaker "doesn't say Traceback" check alone, since a frame line ("File \"...\", line N,
// in <module>") or an absolute mirror path leaking through would still be a terminal leaking, even
// spelled without the literal word "Traceback".
func bgNoRawFrames(t *testing.T, label, haystack, mirrorRoot string) {
	t.Helper()
	if strings.Contains(haystack, "Traceback") {
		t.Errorf("%s FAILED (D-24 item 3/D-C14): reply leaks the literal word \"Traceback\" -- a raw "+
			"traceback is a terminal leaking through \"no terminal, ever\" (docs/01 §8). Reply: %q", label, haystack)
	}
	if strings.Contains(haystack, `File "`) {
		t.Errorf("%s FAILED (D-24 item 3/D-C14): reply leaks a Python frame line (`File \"...\"`) -- "+
			"no frames, per D-C14's own ruling. Reply: %q", label, haystack)
	}
	if strings.Contains(haystack, mirrorRoot) {
		t.Errorf("%s FAILED (D-24 item 3/D-C14): reply leaks the mirror's own absolute filesystem "+
			"path (%q) -- no file paths, per D-C14's own ruling. Reply: %q", label, mirrorRoot, haystack)
	}
}

// =============================================================================
// G-CODEbg (a) — a raising python.run script: the reply names the exception TYPE and its top-level
// message, one line, and leaks no frame/path.
// =============================================================================

func TestGCodebg_SanitizedTypeAndMessageNoFrames(t *testing.T) {
	root := t.TempDir()
	bgSeed(t, root, "raise_it.py", "def inner():\n    raise ValueError(\"boom distinctive message\")\n\ninner()\n")
	reg, m := bgRealRegistry(t, root)

	outcome, haystack := bgInvoke(t, reg, "python.run", "raise_it.py")

	if outcome != string(sandbox.Errored) {
		t.Fatalf("G-CODEbg(a) INCONCLUSIVE: want outcome %q for a raising script, got %q (reply: %q)",
			sandbox.Errored, outcome, haystack)
	}
	if !strings.Contains(haystack, "ValueError") {
		t.Fatalf("G-CODEbg(a) FAILED (D-24 item 3/D-C14): reply does not name the exception TYPE "+
			"(\"ValueError\") at all -- today's one-size-fits-all sentence carries no diagnosis. Reply: %q", haystack)
	}
	if !strings.Contains(haystack, "boom distinctive message") {
		t.Fatalf("G-CODEbg(a) FAILED (D-24 item 3/D-C14): reply does not carry the exception's own "+
			"top-level message (\"boom distinctive message\"). Reply: %q", haystack)
	}
	bgNoRawFrames(t, "G-CODEbg(a)", haystack, m.Root())
}

// =============================================================================
// G-CODEbg (b) — python.unittest: the reply carries "ran N, failures F, errors E" plus the first
// failure's test name and its one-line assertion message.
// =============================================================================

const bgUnittestSource = `import unittest

class T(unittest.TestCase):
    def test_a_passes(self):
        self.assertEqual(1, 1)

    def test_b_fails(self):
        self.assertEqual(1, 2, "distinctive assertion failure text")

if __name__ == "__main__":
    unittest.main()
`

var bgCountsPattern = regexp.MustCompile(`(?i)ran\D{0,10}2.{0,80}?fail\w*\D{0,10}1.{0,80}?error\w*\D{0,10}0`)

func TestGCodebg_UnittestCountsAndFirstFailure(t *testing.T) {
	root := t.TempDir()
	bgSeed(t, root, "test_calc.py", bgUnittestSource)
	reg, m := bgRealRegistry(t, root)

	outcome, haystack := bgInvoke(t, reg, "python.unittest", "test_calc.py")

	if outcome != string(sandbox.Errored) {
		t.Fatalf("G-CODEbg(b) INCONCLUSIVE: want outcome %q for a module with one failing test, got %q "+
			"(reply: %q)", sandbox.Errored, outcome, haystack)
	}
	if !bgCountsPattern.MatchString(haystack) {
		t.Fatalf("G-CODEbg(b) FAILED (D-24 item 3/D-C14): reply does not carry the run counts "+
			"(\"ran N, failures F, errors E\" -- D-C14's own named format, want ran=2 failures=1 errors=0) "+
			"in that relative order. Reply: %q", haystack)
	}
	if !strings.Contains(haystack, "test_b_fails") {
		t.Fatalf("G-CODEbg(b) FAILED (D-24 item 3/D-C14): reply does not name the FIRST FAILING test "+
			"(\"test_b_fails\") -- a model cannot tell which of its tests broke. Reply: %q", haystack)
	}
	if !strings.Contains(haystack, "distinctive assertion failure text") {
		t.Fatalf("G-CODEbg(b) FAILED (D-24 item 3/D-C14): reply does not carry the first failure's own "+
			"one-line assertion message. Reply: %q", haystack)
	}
	bgNoRawFrames(t, "G-CODEbg(b)", haystack, m.Root())
}

// bgDictMismatchSource (`24CODE-P61`) fails on a dict-vs-dict assertEqual -- the single most common
// real-world test-assertion shape beyond a bare scalar, and the one unittest's own
// assertDictEqual/_getAssertEqualityFunc machinery renders as a multi-line difflib diff block AFTER
// the "AssertionError: ..." line, rather than one line.
const bgDictMismatchSource = `import unittest

class T(unittest.TestCase):
    def test_dict_mismatch(self):
        self.assertEqual({"a": 1, "b": 2, "c": 3}, {"a": 1, "b": 99, "c": 3})

if __name__ == "__main__":
    unittest.main()
`

func TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment(t *testing.T) {
	root := t.TempDir()
	bgSeed(t, root, "test_dict.py", bgDictMismatchSource)
	reg, m := bgRealRegistry(t, root)

	outcome, haystack := bgInvoke(t, reg, "python.unittest", "test_dict.py")

	if outcome != string(sandbox.Errored) {
		t.Fatalf("G-CODEbg(b)/24CODE-P61 INCONCLUSIVE: want outcome %q for a module with one failing "+
			"test, got %q (reply: %q)", sandbox.Errored, outcome, haystack)
	}
	if !strings.Contains(haystack, "AssertionError") {
		t.Fatalf("G-CODEbg(b)/24CODE-P61 FAILED (24CODE-P61): reply does not name the exception TYPE "+
			"(\"AssertionError\") for a dict-vs-dict assertEqual failure -- unittest's own failure text "+
			"for any non-scalar comparison carries a multi-line difflib diff block AFTER the "+
			"AssertionError line, so taking the LITERAL LAST line of that text (today's extraction) "+
			"yields a bare diff-marker fragment (a lone \"+\"/\"-\"/\"?\" line) instead of the exception "+
			"itself. Reply: %q", haystack)
	}
	if !strings.Contains(haystack, "test_dict_mismatch") {
		t.Fatalf("G-CODEbg(b)/24CODE-P61 FAILED (24CODE-P61): reply does not name the FIRST FAILING "+
			"test (\"test_dict_mismatch\"). Reply: %q", haystack)
	}
	bgNoRawFrames(t, "G-CODEbg(b)/24CODE-P61", haystack, m.Root())
}

// bgSetMismatchSource (`24CODE-P65`) fails on a set-vs-set assertEqual -- unittest's own
// assertSetEqual renders NO difflib block at all ("Items in the first set but not the second:\n4\n
// Items in the second set but not the first:\n3\n" -- the mismatched elements on their own bare
// trailing lines), so the reverse-scan skip-set `" +-?"` 24CODE-P61 added never has anything to skip
// past: it reaches the bare element value first.
const bgSetMismatchSource = `import unittest

class T(unittest.TestCase):
    def test_set_mismatch(self):
        self.assertEqual({1, 2, 3}, {1, 2, 4})

if __name__ == "__main__":
    unittest.main()
`

func TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue(t *testing.T) {
	root := t.TempDir()
	bgSeed(t, root, "test_set.py", bgSetMismatchSource)
	reg, m := bgRealRegistry(t, root)

	outcome, haystack := bgInvoke(t, reg, "python.unittest", "test_set.py")

	if outcome != string(sandbox.Errored) {
		t.Fatalf("G-CODEbg(b)/24CODE-P65 INCONCLUSIVE: want outcome %q for a module with one failing "+
			"test, got %q (reply: %q)", sandbox.Errored, outcome, haystack)
	}
	if !strings.Contains(haystack, "AssertionError") {
		t.Fatalf("G-CODEbg(b)/24CODE-P65 FAILED (24CODE-P65): reply does not name the exception TYPE "+
			"(\"AssertionError\") for a set-vs-set assertEqual failure -- unittest's own mismatch report "+
			"here has no difflib block at all, just bare mismatched elements on their own trailing "+
			"lines, so taking the last non-diff-marker line (today's extraction) lands on a bare digit "+
			"instead of the exception. Reply: %q", haystack)
	}
	if !strings.Contains(haystack, "test_set_mismatch") {
		t.Fatalf("G-CODEbg(b)/24CODE-P65 FAILED (24CODE-P65): reply does not name the FIRST FAILING "+
			"test (\"test_set_mismatch\"). Reply: %q", haystack)
	}
	bgNoRawFrames(t, "G-CODEbg(b)/24CODE-P65", haystack, m.Root())
}

// bgShortListMismatchSource (`24CODE-P65`) fails on a plain, SHORT list-vs-list assertEqual -- no
// pprint multi-line rendering involved, the single most ordinary assertEqual shape beyond a scalar.
// assertSequenceEqual's own "First differing element N:" report puts the two bare differing values on
// their own trailing lines BEFORE the real difflib diff block that follows, so the reverse scan walks
// past the (diff-marker-prefixed) block correctly, reaches the first bare value from the end, and
// stops there -- never reaching the "AssertionError:"/"Lists differ:" line above both.
const bgShortListMismatchSource = `import unittest

class T(unittest.TestCase):
    def test_list_mismatch(self):
        self.assertEqual([1, 2, 3, 4, 5, 6, 7, 8], [1, 2, 3, 4, 5, 6, 7, 9])

if __name__ == "__main__":
    unittest.main()
`

func TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue(t *testing.T) {
	root := t.TempDir()
	bgSeed(t, root, "test_list.py", bgShortListMismatchSource)
	reg, m := bgRealRegistry(t, root)

	outcome, haystack := bgInvoke(t, reg, "python.unittest", "test_list.py")

	if outcome != string(sandbox.Errored) {
		t.Fatalf("G-CODEbg(b)/24CODE-P65 INCONCLUSIVE: want outcome %q for a module with one failing "+
			"test, got %q (reply: %q)", sandbox.Errored, outcome, haystack)
	}
	if !strings.Contains(haystack, "AssertionError") {
		t.Fatalf("G-CODEbg(b)/24CODE-P65 FAILED (24CODE-P65): reply does not name the exception TYPE "+
			"(\"AssertionError\") for a short plain list-vs-list assertEqual failure -- "+
			"assertSequenceEqual's own \"First differing element N:\" report puts bare differing "+
			"values on trailing lines ahead of its own (correctly-skipped) diff block, so the reverse "+
			"scan stops on the first bare value instead of reaching the exception line above it. "+
			"Reply: %q", haystack)
	}
	if !strings.Contains(haystack, "test_list_mismatch") {
		t.Fatalf("G-CODEbg(b)/24CODE-P65 FAILED (24CODE-P65): reply does not name the FIRST FAILING "+
			"test (\"test_list_mismatch\"). Reply: %q", haystack)
	}
	bgNoRawFrames(t, "G-CODEbg(b)/24CODE-P65", haystack, m.Root())
}

// =============================================================================
// G-CODEbg (c) — a message longer than the named cap (512 bytes) is truncated, with a marker saying
// so, never silently cut or silently let through whole.
// =============================================================================

func TestGCodebg_LongMessageTruncated(t *testing.T) {
	root := t.TempDir()
	long := strings.Repeat("x", bgCap+200)
	bgSeed(t, root, "raise_long.py", "raise ValueError(\""+long+"\")\n")
	reg, m := bgRealRegistry(t, root)

	outcome, haystack := bgInvoke(t, reg, "python.run", "raise_long.py")

	if outcome != string(sandbox.Errored) {
		t.Fatalf("G-CODEbg(c) INCONCLUSIVE: want outcome %q, got %q (reply: %q)", sandbox.Errored, outcome, haystack)
	}
	if strings.Contains(haystack, long) {
		t.Fatalf("G-CODEbg(c) FAILED (D-24 item 3/D-C14): the full %d-byte message passed through "+
			"WHOLE, past the named %d-byte cap, with no truncation at all.", len(long), bgCap)
	}
	if !strings.Contains(strings.ToLower(haystack), "truncat") {
		t.Fatalf("G-CODEbg(c) FAILED (D-24 item 3/D-C14): the over-cap message was cut (good) but the "+
			"reply carries no \"truncated\" marker -- a model reading a silently shortened line cannot "+
			"tell it is incomplete. Reply: %q", haystack)
	}
	bgNoRawFrames(t, "G-CODEbg(c)", haystack, m.Root())
}
