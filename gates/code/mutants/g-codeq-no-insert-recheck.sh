#!/usr/bin/env sh
# MUTANT (G-CODEq, 24CODE-P12) — apply's record-insert step never rechecks that the session it ran
# under is still the CURRENT one: the `if e.session == session` guard around the `e.applies[applyID]
# = ...` insert is replaced with an unconditional insert. This is the exact pre-fix defect
# `24CODE-P12` named: a stale session's apply record lands in whichever `e.applies` map happens to
# be live when the insert finally runs, so a later revert naming that apply_id restores the stale
# session's pre-apply bytes into a workspace a DIFFERENT, currently-open session owns.
#
# A real ship-able bug: a future refactor that "simplifies" the recheck away because it looks
# redundant with checkSession's own earlier check at the top of apply (it is not redundant — this is
# exactly the gap between the pointer captured before the unlocked disk work and the engine's state
# after it).
#
# .gate is the broad TestCode$ anchor, same reasoning as g-codep/g-codeo: GCODEq's own subtest is
# self-contained (opens its own workspaces), but TestCode$ runs every t.Run in sequence so a mis-split
# -run regex across an alternation is not a risk.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeq: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''		if e.session == session {
			if e.applies == nil {
				e.applies = map[string]codeApplyRecord{}
			}
			e.applies[applyID] = codeApplyRecord{rec: rec, after: after, session: e.sessionID}
		}'''
replacement = '''		if true { // MUTANT g-codeq: the recheck never fires
			if e.applies == nil {
				e.applies = map[string]codeApplyRecord{}
			}
			e.applies[applyID] = codeApplyRecord{rec: rec, after: after, session: e.sessionID}
		}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeq: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeq' "${target}" || { echo "g-codeq: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
