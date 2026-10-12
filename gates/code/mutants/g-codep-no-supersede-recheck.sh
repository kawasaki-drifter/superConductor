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
	e.mu.Unlock()'''
replacement = '''	e.mu.Lock()
	superseded := false // MUTANT g-codep: the re-check never fires
	e.mu.Unlock()'''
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
