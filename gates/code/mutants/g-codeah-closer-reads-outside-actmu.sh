#!/usr/bin/env sh
# MUTANT (G-CODEah, D-12, 24CODE-P32/24CODE-P33) — closeSession reads e.taskCheckRunning BEFORE
# acquiring e.actMu at all, and uses that unguarded snapshot (rather than a fresh read taken inside the
# lock) to decide whether to wait for a task's own run_check. runTaskCheck's announcement is still made
# correctly, under actMu, by the real (unmutated) runTaskCheck — the defect is purely on the READER
# side: a session can be mid-way through registering a jailed run (taskCheckRunning about to flip
# false→true) at the exact instant closeSession takes its snapshot, so closeSession decides "nothing is
# running" on stale information, skips the wait-for-task-done branch entirely, and tears the session
# down the moment it finally gets actMu — while the real jailed subprocess runTaskCheck just announced
# is still alive. 24CODE-P33's own fix-shape text names this as mutant (3): "a closer reads
# taskCheckRunning outside actMu."
#
# A real ship-able bug: reading a mutex-guarded field before taking the mutex — compiles clean, races
# under `-race`, and reopens exactly the hazard G-CODEag's own closer-waits-not-refuses contract exists
# to close (24CODE-P28), from the reader's side instead of the writer's.
#
# .gate: TestCode$ — the broad anchor every sibling G-CODEz/G-CODEaa..ag mutant in this unit uses; the
# GCODEah close subtest (the one that actually exercises closeSession) lives under TestCode.
#
# RE-ANCHORED 24CODE-P38: the original anchor matched `closeSession() error` (no param); D-C4's
# G-CODEai fix (24CODE-P34/P35) added the `reqSession string` parameter, so the signature line no
# longer matched anywhere and the whole block rotted. Signature updated; the rest of the targeted
# block (down through `if e.taskCheckRunning {`) is unchanged from the original mutation.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeah-closer-reads-outside-actmu.sh
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeah-closer-reads-outside-actmu: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''func (e *codeEngine) closeSession(reqSession string) error {
	e.actMu.Lock() // D-6: wait for any in-flight apply/revert before ending its session.
	// D-10 (24CODE-P27, G-CODEaf): same refusal as openWorkspace above — an OPERATOR-DIRECT check's
	// real subprocess is still writing directly into the mirror this call is about to remove. Frozen,
	// unchanged by G-CODEag below. A caller that must end the session unconditionally regardless of a
	// running check (the zeroize shred effect, main.go) calls endSessionForZeroize instead, not this.
	if e.checkRunning {
		e.actMu.Unlock()
		return errCodeCheckRunning
	}
	// G-CODEag (24CODE-P28, D-C2): see openWorkspace's own comment for the full argument — a task's own
	// run_check is waited out, not refused or raced, bounded by the jail's wall limit.
	var endingDone chan struct{}
	if e.taskCheckRunning {'''
replacement = '''func (e *codeEngine) closeSession(reqSession string) error {
	staleTaskCheckRunning := e.taskCheckRunning // MUTANT g-codeah-closer-reads-outside-actmu: read before actMu.Lock().
	e.actMu.Lock() // D-6: wait for any in-flight apply/revert before ending its session.
	// D-10 (24CODE-P27, G-CODEaf): same refusal as openWorkspace above — an OPERATOR-DIRECT check's
	// real subprocess is still writing directly into the mirror this call is about to remove. Frozen,
	// unchanged by G-CODEag below. A caller that must end the session unconditionally regardless of a
	// running check (the zeroize shred effect, main.go) calls endSessionForZeroize instead, not this.
	if e.checkRunning {
		e.actMu.Unlock()
		return errCodeCheckRunning
	}
	// G-CODEag (24CODE-P28, D-C2): see openWorkspace's own comment for the full argument — a task's own
	// run_check is waited out, not refused or raced, bounded by the jail's wall limit.
	var endingDone chan struct{}
	if staleTaskCheckRunning {'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeah-closer-reads-outside-actmu: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeah-closer-reads-outside-actmu' "${target}" || { echo "g-codeah-closer-reads-outside-actmu: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
