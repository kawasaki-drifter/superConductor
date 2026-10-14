#!/usr/bin/env sh
# MUTANT (G-CODEai, D-3, 24CODE-P34/P35) — closeSession's identity comparison moves to BEFORE the
# taskCheckRunning wait (and before actMu is held across it) instead of being re-read once actMu is
# actually granted. This is the third mutant shape `24CODE-P35`'s own ruling names verbatim ("the
# identity is compared before actMu is taken rather than inside the span"), applied to closeSession
# rather than openWorkspace — a sibling mutant at the same spot (`g-codeai-openworkspace-identity-
# before-actmu.sh`) was tried first and measured VACUOUS 3/3 trials against GCODEai_e's real fixture
# (recorded in REVIEW-CODE-r50.md): openWorkspace consistently wins the actMu re-acquisition race once
# the paused jail resumes, so its own early-decided "allowed" never goes stale before it acts. Moving
# the SAME kind of early decision to closeSession instead exploits exactly that consistent ordering:
# closeSession decides "session A is open, matches" before the wait, openWorkspace (unmutated) then
# wins reacquisition, tears down A and opens FRESH session B, and closeSession's now-stale decision —
# never re-read — unconditionally closes WHATEVER is open when it finally gets actMu, which is B, not
# A. That is `24CODE-P34`'s own exact measured loss (the fresh session silently nilled by a stale
# close), reproduced by construction rather than by chance.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeai-close-identity-before-actmu: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	e.actMu.Lock() // D-6: wait for any in-flight apply/revert before ending its session.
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
		endingDone = make(chan struct{})
		e.endingDone = endingDone
		taskDone := e.taskCheckDone
		e.actMu.Unlock()

		select {
		case <-taskDone:
		case <-time.After(e.endingWaitBound()):
		}

		e.actMu.Lock()
	}
	defer e.actMu.Unlock()
	if endingDone != nil {
		defer func() {
			e.endingDone = nil
			close(endingDone)
		}()
	}
	// D-3 extended (G-CODEai, 24CODE-P34/P35): re-read identity now that actMu is actually held — see
	// openWorkspace's own identical comment for why this cannot be a check made before the wait above.
	e.mu.Lock()
	openSessionID := e.sessionID
	if reqSession != "" && reqSession != openSessionID {
		e.mu.Unlock()
		return errCodeSessionMismatch
	}
	defer e.mu.Unlock()
'''
replacement = '''	e.actMu.Lock() // D-6: wait for any in-flight apply/revert before ending its session.
	// D-10 (24CODE-P27, G-CODEaf): same refusal as openWorkspace above — an OPERATOR-DIRECT check's
	// real subprocess is still writing directly into the mirror this call is about to remove. Frozen,
	// unchanged by G-CODEag below. A caller that must end the session unconditionally regardless of a
	// running check (the zeroize shred effect, main.go) calls endSessionForZeroize instead, not this.
	if e.checkRunning {
		e.actMu.Unlock()
		return errCodeCheckRunning
	}
	// MUTANT g-codeai-close-identity-before-actmu: compared BEFORE the wait, trusted after
	e.mu.Lock()
	if reqSession != "" && reqSession != e.sessionID {
		e.mu.Unlock()
		e.actMu.Unlock()
		return errCodeSessionMismatch
	}
	e.mu.Unlock()
	// G-CODEag (24CODE-P28, D-C2): see openWorkspace's own comment for the full argument — a task's own
	// run_check is waited out, not refused or raced, bounded by the jail's wall limit.
	var endingDone chan struct{}
	if e.taskCheckRunning {
		endingDone = make(chan struct{})
		e.endingDone = endingDone
		taskDone := e.taskCheckDone
		e.actMu.Unlock()

		select {
		case <-taskDone:
		case <-time.After(e.endingWaitBound()):
		}

		e.actMu.Lock()
	}
	defer e.actMu.Unlock()
	if endingDone != nil {
		defer func() {
			e.endingDone = nil
			close(endingDone)
		}()
	}
	e.mu.Lock()
	defer e.mu.Unlock()
'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeai-close-identity-before-actmu: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeai-close-identity-before-actmu' "${target}" || { echo "g-codeai-close-identity-before-actmu: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
