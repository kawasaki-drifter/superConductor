#!/usr/bin/env sh
# MUTANT (G-CODEag, D-10, 24CODE-P28) — endSessionForZeroize's own wait never runs: an operator-direct
# check's or a task's own run_check's real sandboxed subprocess, still mid-write into the mirror, is
# neither waited out nor refused on the zeroize path — zeroize answers {"zeroized":true} and shreds the
# root while the subprocess is still writing into it. Reproduces 24CODE-P28's own measured reproduction
# ("shredEffect calls closeSession then shreds unconditionally") on the now-fixed handler.
#
# RE-ANCHORED round r70 (24CODE-P51 round, following D-18/`b73a39e11`): D-18 removed the `handedOff`
# actMu-handback shape this mutant used to target (`endSessionForZeroize` now locks/defers-unlock
# `actMu` plainly, like every other entry point, and sets the `zeroizing` flag first) — the wait guard
# it defeats is the same `if e.checkRunning || e.taskCheckRunning {` condition, now a few lines earlier
# in the function. Same mutation intent, new anchor.
#
# .gate: TestGCodeagZeroize$, the new Test function this unit's zeroize subtests live in.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeag-zeroize-skips-wait: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''func (e *codeEngine) endSessionForZeroize() {
	e.actMu.Lock()
	e.zeroizing = true
	defer e.actMu.Unlock()
	var endingDone chan struct{}
	if e.checkRunning || e.taskCheckRunning {'''
replacement = '''func (e *codeEngine) endSessionForZeroize() {
	e.actMu.Lock()
	e.zeroizing = true
	defer e.actMu.Unlock()
	var endingDone chan struct{}
	if false { // MUTANT g-codeag-zeroize-skips-wait: zeroize never waits for an in-flight jailed run.'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeag-zeroize-skips-wait: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeag-zeroize-skips-wait' "${target}" || { echo "g-codeag-zeroize-skips-wait: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
