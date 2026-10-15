#!/usr/bin/env sh
# MUTANT (G-CODEad check-in-flight half, D-10, 24CODE-P24) — streamTask's own check-running guard
# never refuses: the `if e.checkRunning` guard inside streamTask's check-and-set is defeated, so a
# `/v1/code/task` call always proceeds even while an operator-direct check sits mid-flight through the
# real sandbox — the one call site that is NOT behind apply's/revert's whole-body actMu hold, same
# seam `24CODE-P24`'s task-side half singles out.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEad sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codead-task-skips-checkrunning: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if e.checkRunning { // D-10 (24CODE-P24): a check is a mirror writer too — same refusal, sibling flag.
		e.actMu.Unlock()
		writeCodeCheckRunningRefusal(w)
		return
	}'''
replacement = '''	if false { // MUTANT g-codead-task-skips-checkrunning: the checkRunning guard never runs.
		e.actMu.Unlock()
		writeCodeCheckRunningRefusal(w)
		return
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codead-task-skips-checkrunning: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codead-task-skips-checkrunning' "${target}" || { echo "g-codead-task-skips-checkrunning: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
