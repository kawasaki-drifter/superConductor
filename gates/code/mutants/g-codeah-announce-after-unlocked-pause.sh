#!/usr/bin/env sh
# MUTANT (G-CODEah, D-12, 24CODE-P32/24CODE-P33) — the taskCheckRunning announcement moves to AFTER an
# UNLOCKED pause instead of being made under the lock BEFORE any unlock: actMu is released right after
# the supersede check, the check-announce pause lever fires with no lock held at all (same reopened gap
# as the sibling split-two-locks mutant), and — unlike that sibling, which re-acquires actMu before
# writing the flag — this version never re-locks at all: taskCheckRunning/taskCheckDone are written
# completely unguarded once the pause releases. 24CODE-P33's own fix-shape text names this as mutant
# (2): "announce after the pause instead of before it" — the announcement is pushed to the far side of
# the (now unlocked) pause, outside actMu's protection entirely, rather than landing inside the one
# atomic span the fix requires.
#
# A real ship-able bug: dropping synchronization on a flag write that other goroutines read under a
# lock — compiles clean, races under `-race`, and (like the sibling mutant) turns what the original
# defect needed a forced-sequence prover run to reach into a deterministically observable window once
# the lever's own multi-second pause sits inside the unlocked gap.
#
# .gate: TestCode$ — the broad anchor every sibling G-CODEz/G-CODEaa..ag mutant in this unit uses; the
# GCODEah close and workspace-switch subtests live under TestCode.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeah-announce-after-unlocked-pause.sh
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeah-announce-after-unlocked-pause: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	e.actMu.Lock()
	e.mu.Lock()
	superseded := e.session != session
	e.mu.Unlock()
	if superseded {
		e.actMu.Unlock()
		return nil, fmt.Errorf("code: the workspace session ended or was replaced — refusing a new jailed run")
	}

	e.checkAnnouncePause()

	done := make(chan struct{})
	e.taskCheckRunning = true
	e.taskCheckDone = done
	e.actMu.Unlock()'''
replacement = '''	e.actMu.Lock()
	e.mu.Lock()
	superseded := e.session != session
	e.mu.Unlock()
	if superseded {
		e.actMu.Unlock()
		return nil, fmt.Errorf("code: the workspace session ended or was replaced — refusing a new jailed run")
	}
	e.actMu.Unlock() // MUTANT g-codeah-announce-after-unlocked-pause: unlocked before the pause, never relocked.

	e.checkAnnouncePause()

	done := make(chan struct{})
	e.taskCheckRunning = true // unguarded write — no lock held here at all.
	e.taskCheckDone = done'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeah-announce-after-unlocked-pause: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeah-announce-after-unlocked-pause' "${target}" || { echo "g-codeah-announce-after-unlocked-pause: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
