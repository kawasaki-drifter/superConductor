package codeagent

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"superconductor/services/sandbox"
)

// CheckID is the closed set. The schema enum (the wire's job, a later round) is the FIRST line —
// off-list unconstructable. checkAllowList, read by RunCheck, is the SECOND, independent of the
// switch in wrapperFor that builds a check's source: it must refuse an id that is syntactically a
// CheckID but not on the allow-list, even one wrapperFor would otherwise recognize — an allow-list
// tested only against an id absent from the recognized set is docs/04 #9's vacuous guard, verbatim.
type CheckID string

const (
	PythonSyntax   CheckID = "python.syntax"
	PythonUnittest CheckID = "python.unittest"
	PythonRun      CheckID = "python.run"
)

var checkAllowList = map[CheckID]bool{
	PythonSyntax:   true,
	PythonUnittest: true,
	PythonRun:      true,
}

// NewCheckRunner returns the L1.2 jail, UNCHANGED (sandbox.NewRunner, frozen, gates/L1.2
// unamended).
func NewCheckRunner() (sandbox.Runner, error) {
	return sandbox.NewRunner()
}

// RunCheck runs id against scriptRel — a mirror-relative path, confined by the SAME rule as
// Workspace.Resolve (C1) — through runner, inside mirror, bounded by lim. id is checked against the
// allow-list BEFORE anything else runs, including before the wrapper source is built. The Python
// wrapper handed to runner.Run is FIXED per CheckID; scriptRel's resolved path is a quoted string
// literal argument to that fixed wrapper, never text that becomes code. runner.Run is called with
// corpusDir == scratchDir == mirror.Root() — the workspace profile (read = mirror + interpreter,
// write = mirror) the frozen sandbox profile already produces when both arguments name the same
// directory, with zero new Seatbelt profile code.
func RunCheck(ctx context.Context, runner sandbox.Runner, id CheckID, mirror *Mirror, scriptRel string, lim sandbox.Limits) (sandbox.Result, error) {
	if !checkAllowList[id] {
		return sandbox.Result{}, fmt.Errorf("codeagent: check id %q is not on the v1 allow-list", id)
	}
	scriptPath, err := confine(mirror.root, scriptRel)
	if err != nil {
		return sandbox.Result{}, fmt.Errorf("codeagent: RunCheck: %w", err)
	}
	// A script that does not exist inside the mirror must be refused BEFORE wrapperFor/runner.Run
	// ever run, not discovered later as the sandbox's generic "Errored" (D-24, 24CODE-P58): the
	// model never learns the path itself was the problem. Name the requested path AND enumerate the
	// mirror's own current files, the same relative paths `list` already returns, so a model that
	// guessed wrong has enough information to retry without spending a step on `list` first.
	if _, statErr := os.Stat(scriptPath); statErr != nil {
		files, listErr := mirrorFiles(mirror)
		if listErr != nil {
			return sandbox.Result{}, fmt.Errorf("codeagent: RunCheck: script %q does not exist in the mirror", scriptRel)
		}
		return sandbox.Result{}, fmt.Errorf("codeagent: RunCheck: script %q does not exist in the mirror; current files: %s", scriptRel, strings.Join(files, ", "))
	}
	wrapper, err := wrapperFor(id, scriptPath)
	if err != nil {
		return sandbox.Result{}, fmt.Errorf("codeagent: RunCheck: %w", err)
	}
	return runner.Run(ctx, wrapper, mirror.Root(), mirror.Root(), lim)
}

// mirrorFiles returns every file path in mirror, relative to its root — the same walk listHandler
// (tools.go) performs, duplicated here rather than shared so this package-internal error path has
// no dependency on the agent-facing handler layer.
func mirrorFiles(mirror *Mirror) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(mirror.Root(), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(mirror.Root(), path)
		if err != nil {
			return err
		}
		paths = append(paths, rel)
		return nil
	})
	return paths, err
}

// scPreamble is the sanitizing machinery every wrapper prepends (D-25, `D-C14`'s ruling,
// `24CODE-P58` item 3): the wrapper owns the last `except`, so the interpreter's own uncaught-
// exception path never runs and cappedWriter's stderr capture stays "NEVER surfaced" (docs/01 §8)
// verbatim. `_sc_diag` turns an exception object into ONE LINE — type name + top-level message, no
// frames, no file paths (a `SyntaxError`/`PyCompileError`'s own `str()` embeds the real mirror path,
// so those two are special-cased to their structured fields instead). `_sc_cap` enforces the named
// 512-byte cap with a `[truncated]` marker rather than a silent cut.
const scPreamble = `import py_compile, sys


def _sc_one_line(s):
    for ln in s.splitlines():
        if ln.strip():
            return ln
    return s


def _sc_cap(s):
    b = s.encode("utf-8", "replace")
    if len(b) > 512:
        return b[:512].decode("utf-8", "ignore") + " [truncated]"
    return s


def _sc_diag(exc):
    if isinstance(exc, py_compile.PyCompileError):
        line = "{}: {}".format(exc.exc_type_name, exc.exc_value)
    elif isinstance(exc, SyntaxError):
        detail = "{} (line {})".format(exc.msg, exc.lineno) if exc.lineno else exc.msg
        line = "{}: {}".format(type(exc).__name__, detail)
    else:
        line = "{}: {}".format(type(exc).__name__, exc)
    return _sc_cap(_sc_one_line(line))
`

// wrapperFor returns the FIXED Python source for id, with scriptPath embedded only as a quoted
// string literal (strconv.Quote — never a raw concatenation that could let a crafted path spill out
// of its string into executable text). Every case runs its body inside a `try`/`except` that reports
// through `_sc_diag` on stdout (D-25) rather than letting the interpreter print its own traceback.
func wrapperFor(id CheckID, scriptPath string) (string, error) {
	quoted := strconv.Quote(scriptPath)
	switch id {
	case PythonSyntax:
		return scPreamble + fmt.Sprintf(`
try:
    py_compile.compile(%s, doraise=True)
except Exception as _sc_e:
    print(_sc_diag(_sc_e))
    sys.exit(1)
`, quoted), nil
	case PythonUnittest:
		return scPreamble + fmt.Sprintf(`import importlib.util, unittest

try:
    spec = importlib.util.spec_from_file_location("codeagent_check", %s)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    loader = unittest.TestLoader()
    suite = loader.loadTestsFromModule(mod)
    result = unittest.TestResult()
    suite.run(result)
    if result.wasSuccessful():
        sys.exit(0)
    outcomes = result.failures + result.errors
    test_case, tb_text = outcomes[0]
    last = _sc_one_line(tb_text.rstrip().splitlines()[-1]) if tb_text.strip() else ""
    print("ran {}, failures {}, errors {}: {} {}".format(
        result.testsRun, len(result.failures), len(result.errors), test_case, _sc_cap(last)))
    sys.exit(1)
except Exception as _sc_e:
    print(_sc_diag(_sc_e))
    sys.exit(1)
`, quoted), nil
	case PythonRun:
		return scPreamble + fmt.Sprintf(`
try:
    with open(%s) as _sc_f:
        _sc_src = _sc_f.read()
    exec(compile(_sc_src, "<check>", "exec"))
except Exception as _sc_e:
    print(_sc_diag(_sc_e))
    sys.exit(1)
`, quoted), nil
	default:
		return "", fmt.Errorf("codeagent: no wrapper for check id %q", id)
	}
}
