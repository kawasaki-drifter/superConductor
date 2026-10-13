#!/usr/bin/env sh
# MUTANT (G-CODEah, D-12, 24CODE-P32/24CODE-P33) — runTaskCheck's supersede-check-and-announce span is
# split back into two separate actMu critical sections, with the check-announce pause lever called in
# the GAP between them where no lock is held at all — exactly the shape 24CODE-P32 measured and
# 24CODE-P33 ruled on (the two-mutex version this unit's own fix replaced). Unlike the original,
# natural-scheduling-invisible two-instruction gap (3,300 trials, 0 hits — no syscall inside it), THIS
# gap now overlaps the lever's own multi-second pause, so a closer racing in during that window is no
# longer a scheduling accident: it is deterministic every run.
#
# A real ship-able bug: reverting an atomicity fix by re-introducing exactly the unlock/relock pair the
# fix removed. 24CODE-P33's own fix-shape text names this as mutant (1): "split the span back into two
# locks."
#
# .gate: TestCode$ — the broad anchor every sibling G-CODEz/G-CODEaa..ag mutant in this unit uses; the
# GCODEah close and workspace-switch subtests live under TestCode.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeah-split-two-locks.sh
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeah-split-two-locks: ${target} missing — CODE unbuilt." >&2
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
	e.actMu.Unlock() // MUTANT g-codeah-split-two-locks: span split back into two locks, gap reopened.

	e.checkAnnouncePause()

	e.actMu.Lock()
	done := make(chan struct{})
	e.taskCheckRunning = true
	e.taskCheckDone = done
	e.actMu.Unlock()'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeah-split-two-locks: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeah-split-two-locks' "${target}" || { echo "g-codeah-split-two-locks: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
