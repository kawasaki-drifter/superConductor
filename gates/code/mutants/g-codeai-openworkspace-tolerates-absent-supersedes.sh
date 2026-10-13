#!/usr/bin/env sh
# MUTANT (G-CODEai, D-3/D-C3/D-C4, 24CODE-P34/P35) — openWorkspace's identity check reverts from the
# TOTAL form (`sessionIsOpen && supersedes != openSessionID`) to the partial form `46901372d` first
# tried and `2144cc070` reverted: `sessionIsOpen && supersedes != "" && supersedes != openSessionID`.
# Under the partial form, a bare `{"path":...}` sent while a session is open is tolerated again
# (supersedes=="" short-circuits the mismatch) instead of refused 422 — the exact defect this unit's
# whole D-C3/D-C4 saga, and `b48`'s product flip, exist to close.
#
# A real ship-able bug: a future "simplify the condition" refactor that treats an empty `supersedes` as
# "caller didn't care" rather than "caller didn't name what they meant to replace."
#
# .gate is the broad TestCode$ anchor, not the narrow subtest name: measured (not assumed) — the narrow
# `^TestCode$/GCODEai_workspace_switch_refuses_missing_supersedes_while_open$` form reports INCONCLUSIVE
# even on the unmutated tree, because this subtest's own setup call relies on state a PRECEDING subtest
# in the full 58-subtest sequence leaves behind; run in isolation it never reaches a clean no-session
# state. Same reasoning g-codep's own mutant already recorded for a different deep-in-sequence subtest.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeai-openworkspace-tolerates-absent-supersedes: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	e.mu.Lock()
	openSessionID := e.sessionID
	sessionIsOpen := e.session != nil
	if (sessionIsOpen && supersedes != openSessionID) ||
		(!sessionIsOpen && supersedes != "") {
		e.mu.Unlock()
		return wireCodeWorkspace{}, errCodeSessionMismatch'''
replacement = '''	e.mu.Lock()
	openSessionID := e.sessionID
	sessionIsOpen := e.session != nil
	if (sessionIsOpen && supersedes != "" && supersedes != openSessionID) || // MUTANT g-codeai-openworkspace-tolerates-absent-supersedes: partial form, absent tolerated
		(!sessionIsOpen && supersedes != "") {
		e.mu.Unlock()
		return wireCodeWorkspace{}, errCodeSessionMismatch'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeai-openworkspace-tolerates-absent-supersedes: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeai-openworkspace-tolerates-absent-supersedes' "${target}" || { echo "g-codeai-openworkspace-tolerates-absent-supersedes: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
