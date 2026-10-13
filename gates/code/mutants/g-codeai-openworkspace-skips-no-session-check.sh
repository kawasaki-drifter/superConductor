#!/usr/bin/env sh
# MUTANT (G-CODEai, D-3, 24CODE-P35) — openWorkspace's "no session open" leg of the identity check is
# dropped: a registration naming a non-empty `supersedes` while NOTHING is open is silently accepted
# instead of refused 422. Only the `sessionIsOpen` leg survives, so the two-sided rule ("must match
# while open; must be absent while closed") degrades to one-sided.
#
# A real ship-able bug: a future reviewer reading this as "well, there's nothing to supersede, so why
# would an extra `supersedes` field matter" and dropping the second disjunct as noise — exactly the
# `24CODE-P35` scenario (d) GCODEai_d exists to catch (a caller's own stale id/race leftover sailing
# through unobserved because no CURRENT session happened to be open to conflict with it).
#
# .gate is the broad TestCode$ anchor, not the narrow subtest name: measured (not assumed) — the narrow
# form reports INCONCLUSIVE even on the unmutated tree, because GCODEai_d's own no-session-open
# precondition depends on state a PRECEDING subtest in the full 58-subtest sequence leaves behind; run
# in isolation it never reaches that state. Same reasoning as the sibling mutant above.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeai-openworkspace-skips-no-session-check: ${target} missing — CODE unbuilt." >&2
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
	if sessionIsOpen && supersedes != openSessionID { // MUTANT g-codeai-openworkspace-skips-no-session-check: the !sessionIsOpen leg dropped
		e.mu.Unlock()
		return wireCodeWorkspace{}, errCodeSessionMismatch'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeai-openworkspace-skips-no-session-check: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeai-openworkspace-skips-no-session-check' "${target}" || { echo "g-codeai-openworkspace-skips-no-session-check: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
