#!/usr/bin/env sh
# MUTANT (G-CODEag, D-10, 24CODE-P28) — closeSession's own taskCheckRunning wait never runs: a TASK's
# own in-flight run_check (the same real sandboxed subprocess an operator-direct check drives) is
# neither waited out nor refused — close proceeds immediately and removes the mirror the subprocess is
# still mid-write into. Reproduces 24CODE-P28's own "wait, don't race" clause at this call site.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEad/G-CODEz/G-CODEaf sibling mutant uses.
#
# RE-ANCHORED 24CODE-P38: the original anchor matched `closeSession() error` (no param) and a tail
# that ran straight from the endingDone handling into `e.mu.Lock(); defer e.mu.Unlock()`. D-C4's
# G-CODEai fix (24CODE-P34/P35) added the `reqSession string` parameter and inserted the re-read
# identity check between those two points, so the old anchor no longer matches anywhere. Narrowed to
# the unique prefix through the `if e.taskCheckRunning {` line itself (closeSession's own preceding
# comment text differs from openWorkspace's identical-looking sibling block, so this prefix alone is
# unique) — the mutation only needs to flip that one condition, not re-state the rest of the body.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeag-closesession-skips-wait: ${target} missing — CODE unbuilt." >&2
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
	if e.taskCheckRunning {
'''
replacement = '''func (e *codeEngine) closeSession(reqSession string) error {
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
	if false { // MUTANT g-codeag-closesession-skips-wait: the taskCheckRunning wait never runs.
'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeag-closesession-skips-wait: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeag-closesession-skips-wait' "${target}" || { echo "g-codeag-closesession-skips-wait: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
