#!/usr/bin/env sh
# MUTANT (G-CODEai, D-3, 24CODE-P34/P35) — closeSession's identity check never fires: `reqSession` is
# compared against nothing, so closeSession reverts to the EXACT original defect the prover measured
# ("closeSession's teardown unconditionally closes whatever e.session currently is"). A close naming a
# stale or wrong session id now tears down whatever is actually open instead of being refused 422.
#
# A real ship-able bug: a future refactor that inlines the decode-then-compare and drops the comparison
# itself (e.g. "we already validate session elsewhere" reasoning that turns out to be wrong), or that
# widens the early-return guard above it and swallows this one along with it.
#
# This single mutation also makes GCODEai_e (the concurrent close/workspace-switch race) deterministically
# RED regardless of which caller wins the actMu race: with the identity check gone, close ALWAYS succeeds
# (204), so whichever of close/switch is second to land still succeeds too — "both answered success" is
# exactly GCODEai_e's own forbidden outcome, and it cannot depend on scheduling because closeSession no
# longer has any losing path.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeai-close-skips-identity: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	e.mu.Lock()
	openSessionID := e.sessionID
	if reqSession != "" && reqSession != openSessionID {
		e.mu.Unlock()
		return errCodeSessionMismatch
	}
	defer e.mu.Unlock()
	if e.session != nil {
		_ = e.sessions.Close(e.session)'''
replacement = '''	e.mu.Lock()
	openSessionID := e.sessionID
	_ = openSessionID
	if false { // MUTANT g-codeai-close-skips-identity: the reqSession comparison never fires
		e.mu.Unlock()
		return errCodeSessionMismatch
	}
	defer e.mu.Unlock()
	if e.session != nil {
		_ = e.sessions.Close(e.session)'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeai-close-skips-identity: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeai-close-skips-identity' "${target}" || { echo "g-codeai-close-skips-identity: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
