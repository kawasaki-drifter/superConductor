#!/usr/bin/env sh
# MUTANT (G-CODEad check-in-flight half, D-10, 24CODE-P24) — runCheck's deferred clear never resets
# `checkRunning` to false: once any check has run to completion, the flag sticks forever, and every
# subsequent apply/revert/task/check is refused 409 even though no check is actually in flight — the
# same "defer block present, the one assignment that actually releases the state is missing" shape
# g-codez-flag-never-clears already proved for D-8's taskRunning sibling, this time against the AFTER
# half of G-CODEad's own gate table ("AFTER it ends, reverting the earlier apply succeeds ordinarily —
# the flag must clear, not stick").
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEad sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codead-flag-never-clears: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	defer func() {
		e.actMu.Lock()
		e.checkRunning = false
		e.checkDone = nil
		e.actMu.Unlock()
		close(done) // G-CODEag, 24CODE-P28: lets endSessionForZeroize wait on this rather than refuse it.
	}()'''
replacement = '''	defer func() {
		e.actMu.Lock()
		_ = e.checkRunning // MUTANT g-codead-flag-never-clears: checkRunning is never reset to false.
		e.checkDone = nil
		e.actMu.Unlock()
		close(done) // G-CODEag, 24CODE-P28: lets endSessionForZeroize wait on this rather than refuse it.
	}()'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codead-flag-never-clears: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codead-flag-never-clears' "${target}" || { echo "g-codead-flag-never-clears: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
