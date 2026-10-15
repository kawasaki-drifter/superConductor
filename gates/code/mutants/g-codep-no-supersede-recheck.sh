#!/usr/bin/env sh
# MUTANT (G-CODEp, 24CODE-P11, H-code-f) — streamTask's post-run re-check of session identity never
# fires: `superseded` is hardcoded false instead of comparing the session captured at entry against
# the engine's CURRENT one. This is the exact defect H-code-f named: a task whose session was closed
# or superseded mid-run (POST /v1/code/close, or a second POST /v1/code/workspace) would have its
# stale result recorded and served as an ordinary success, attributed to a workspace this engine no
# longer serves.
#
# A real ship-able bug: a future refactor that inlines or "simplifies" the two-line capture-then-
# compare (e.g. collapsing it into the record() call below, or deciding the lock round-trip is
# redundant) and drops the comparison itself rather than just its formatting.
#
# .gate is the broad TestCode$ anchor, matching g-codeo's own reasoning: GCODEp's four subtests are
# each self-contained (open their own workspace), but running only the narrow subtest names risks a
# go test -run regex that mis-splits on "/" across an alternation; TestCode$ runs every t.Run in
# sequence and still observes the two affected subtests' PASS->FAIL.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
#
# RE-AUTHORED round r25 (24CODE-P15's own b22 landed a SECOND, textually-identical capture-then-compare
# block in revert() — G-CODEt's own fix, D-4). The anchor below used to match streamTask's block alone;
# it now matches both, so --verify-applies correctly ROTTED it ("anchor not found exactly once"). Widened
# to include streamTask's own sw.event(...) follow-on line, which revert's block does not have (revert's
# follow-on returns a wireApplyResult, not an sw.event) — still the same single mutation (streamTask's
# re-check hardcoded false), now unique again. revert's own equivalent re-check is g-codet's mutant.
#
# RE-AUTHORED round r32 (24CODE-P17's D-9 record lever, built b30, wrapped streamTask's whole
# re-check-to-record span in the SAME actMu span openWorkspace/closeSession take, H-code-k discharge).
# The if-superseded branch now unlocks actMu before its sw.event call — a line the r25 anchor did not
# have — so --verify-applies correctly ROTTED it again. Widened to include that e.actMu.Unlock() line;
# still the same single mutation, still unique against revert's own (untouched, actMu-free) recheck.
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codep: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	e.mu.Lock()
	superseded := e.session != session
	e.mu.Unlock()
	if superseded {
		e.actMu.Unlock()
		sw.event("error", map[string]string{"error": "code: the workspace session ended or was replaced " +'''
replacement = '''	e.mu.Lock()
	superseded := false // MUTANT g-codep: the re-check never fires
	e.mu.Unlock()
	if superseded {
		e.actMu.Unlock()
		sw.event("error", map[string]string{"error": "code: the workspace session ended or was replaced " +'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codep: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codep' "${target}" || { echo "g-codep: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
