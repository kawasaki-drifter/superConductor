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
# RE-AUTHORED round r27 (24CODE-P16's own b24 landed D-6/D-7 in the same insert block: the inline
# `if e.session == session {` guard became a named `current := e.session == session` variable, reused
# again at `if current {` for the record-append block just below, and the inserted struct literal grew
# before/beforeExisted/afterExisted/changeSetID fields). The anchor below used to match the guard
# alone; --verify-applies correctly ROTTED it ("anchor not found exactly once") once the source
# reshaped around it. Re-targeted at the `current := ...` assignment itself — forcing it to `true`
# unconditionally reproduces the identical defect (the insert step never rechecks session identity)
# without needing to restate the struct literal's now-larger field list.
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
anchor = '''		current := e.session == session
		if current {'''
replacement = '''		current := true // MUTANT g-codeq: the recheck never fires
		if current {'''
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
