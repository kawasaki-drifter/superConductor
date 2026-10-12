#!/usr/bin/env sh
# MUTANT (G-CODEt, 24CODE-P14, 24CODE-P15 ruling 1) — revert's own post-staleness-read re-check of
# session identity never fires: `superseded` is hardcoded false instead of comparing the session
# captured at revert's entry against the engine's CURRENT one. This is the exact defect 24CODE-P14
# names: revert's own unlocked write (the staleness-check read through readWorkspaceFile, which D-4's
# gate-build lever can pause for arbitrarily long, then codeagent.Revert's write) never rechecks that
# the session it is running under is still the one open — a session superseded by a concurrent
# POST /v1/code/workspace while revert sat paused mid-flight does not stop revert's write from
# landing, silently, 200-shaped, with nothing in the response naming what happened. Same shape
# 24CODE-P12/G-CODEq close for apply's insert step, now reproduced on revert's own write path.
#
# A real ship-able bug: a future refactor that "simplifies" revert by inlining the staleness-read and
# the recheck into one pass and drops the second comparison as apparently redundant with the first.
#
# .gate is the broad TestCode$ anchor (same reasoning g-codep/g-codeq already use): GCODEt's control
# and race branches share workspace/apply/revert state across the subtest body, and TestCode$ runs
# every t.Run in sequence so the affected subtest's PASS->FAIL is still observed cleanly.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codet: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	e.mu.Lock()
	superseded := e.session != session
	e.mu.Unlock()
	if superseded {
		return wireApplyResult{}, fmt.Errorf("revert: the workspace session ended or was replaced while this revert was running")
	}'''
replacement = '''	e.mu.Lock()
	superseded := false // MUTANT g-codet: revert never rechecks its session
	e.mu.Unlock()
	if superseded {
		return wireApplyResult{}, fmt.Errorf("revert: the workspace session ended or was replaced while this revert was running")
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codet: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codet' "${target}" || { echo "g-codet: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
