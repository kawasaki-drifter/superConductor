//go:build gate && livegate

// Gate G-CODEbh — `24CODE-P60`, filed by the operator's hand 2026-10-15 09:25 from a hand-booted
// re-probe of `fa8c5c6ae` (b76) plus direct `POST /v1/code/check` calls on the same session,
// reviewer-authored BEFORE any of this unit's product fix exists (per `docs/03-METHOD.md`'s own
// discipline and this role's §4: gate first, read the implementation only at acceptance).
//
// The finding's own measurement: with P54/P56/P58-items-1+2 built, gpt-oss:20b does the whole loop
// right (list -> read -> read -> `edit` applied -> `run_check python.unittest test_calc.py`) and the
// CHECK ITSELF fails inside the jail for reasons that have nothing to do with the model:
//
//  1. `python.unittest`'s wrapper (`wrapperFor`, `services/codeagent/check.go`) loads the test file
//     by its absolute path via `importlib.util.spec_from_file_location` — `sys.path[0]` is never set
//     to the mirror root, so a test file's own `from calc import add` (importing a SIBLING module
//     that lives right next to it in the same mirror) raises `ModuleNotFoundError`, even though the
//     sibling genuinely exists.
//  2. `python.syntax`'s wrapper calls `py_compile.compile(path, doraise=True)` with no `cfile`/
//     `dont_write_bytecode` override, so Python's own default PEP-3147 behavior writes a
//     `__pycache__/*.pyc` file INTO THE MIRROR — a READ-ONLY check (does this file parse?) silently
//     mutates the workspace it is checking, on every single call.
//
// This gate observes BOTH effects directly against a REAL jail (`sandbox.NewRunner()`, real
// `sandbox-exec`+`python3`), reusing `bgRealRegistry`/`bgSeed`/`bgInvoke` from `g_code_bg_test.go`
// unchanged — no new Go symbol in any other file, no new lever on anything this package does not
// already expose.
//
// Expected RED at authoring, verified directly against the current, unfixed `wrapperFor`:
// `TestGCodebh_UnittestImportsMirrorSibling` fails because the module-load step raises
// `ModuleNotFoundError` (visible through D-25's own just-accepted sanitized diagnosis — "ok" is
// never reached). `TestGCodebh_SyntaxCheckNeverWritesIntoTheMirror` fails too, but not quite the way
// the finding's own prose describes: on THIS box, Python's default bytecode-cache prefix
// (`sys.pycache_prefix`, Apple's system python3) points OUTSIDE the mirror (under
// `~/Library/Caches/com.apple.python/...`), so the sandbox profile DENIES the write instead of
// letting it land inside the mirror — `py_compile.compile` raises `PermissionError`, and a
// syntactically valid file fails the check outright (outcome "error", not "ok"). Either way the
// defect is the same: a read-only check attempts an uncontrolled bytecode write as a side effect,
// and whether that write lands inside the mirror (the finding's own measured environment) or is
// denied by the jail (this environment) is incidental to the fix the finding names — no bytecode
// write should be attempted at all. This gate checks for both failure shapes: outcome must be "ok"
// (catches the denied-write shape) and no `__pycache__` may appear under the mirror root (catches
// the landed-write shape, should some future jail profile allow it through). See
// `REVIEW-CODE-r81.md` for the verbatim run.
//
// No mutants written this round -- nothing built yet to mutate (this unit's fix does not exist),
// same precedent every other pre-build amendment in this file follows.
package code

import (
	"os"
	"path/filepath"
	"testing"
)

// =============================================================================
// G-CODEbh (a) — python.unittest: a test file that imports a SIBLING module already in the mirror
// must resolve the import and run the test, not fail the whole check on a false ModuleNotFoundError.
// =============================================================================

const bhCalcSource = "def add(a, b):\n    return a + b\n"

const bhTestSource = `import unittest
from calc import add


class T(unittest.TestCase):
    def test_add(self):
        self.assertEqual(add(2, 3), 5)


if __name__ == "__main__":
    unittest.main()
`

func TestGCodebh_UnittestImportsMirrorSibling(t *testing.T) {
	root := t.TempDir()
	bgSeed(t, root, "calc.py", bhCalcSource)
	bgSeed(t, root, "test_calc.py", bhTestSource)
	reg, _ := bgRealRegistry(t, root)

	outcome, haystack := bgInvoke(t, reg, "python.unittest", "test_calc.py")

	if outcome != "ok" {
		t.Fatalf("G-CODEbh(a) FAILED (24CODE-P60): a test file importing its own SIBLING module "+
			"already present in the mirror did not pass -- want outcome \"ok\", got %q (reply: %q). "+
			"The sibling module exists; a wrapper whose own import mechanics cannot see it, not the "+
			"model's code, is what failed this check.", outcome, haystack)
	}
}

// =============================================================================
// G-CODEbh (b) — python.syntax: a READ-ONLY check must never write into the mirror it is checking.
// =============================================================================

func TestGCodebh_SyntaxCheckNeverWritesIntoTheMirror(t *testing.T) {
	root := t.TempDir()
	bgSeed(t, root, "calc.py", bhCalcSource)
	reg, m := bgRealRegistry(t, root)

	outcome, haystack := bgInvoke(t, reg, "python.syntax", "calc.py")
	if outcome != "ok" {
		t.Fatalf("G-CODEbh(b) FAILED (24CODE-P60): a read-only syntax check on syntactically valid "+
			"source did not pass -- want outcome \"ok\", got %q (reply: %q). The check's OWN "+
			"incidental bytecode-cache write attempt, not the model's code, is what failed this "+
			"check.", outcome, haystack)
	}

	var pycacheFound string
	err := filepath.WalkDir(m.Root(), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "__pycache__" {
			pycacheFound = path
		}
		return nil
	})
	if err != nil {
		t.Fatalf("G-CODEbh(b) INCONCLUSIVE: walking the mirror after the check: %v", err)
	}
	if pycacheFound != "" {
		t.Fatalf("G-CODEbh(b) FAILED (24CODE-P60): a read-only python.syntax check wrote %q into the "+
			"mirror -- a check that only asks \"does this file parse?\" must never mutate the "+
			"workspace it is checking.", pycacheFound)
	}
}
