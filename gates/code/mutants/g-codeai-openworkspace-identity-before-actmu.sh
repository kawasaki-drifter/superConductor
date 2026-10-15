#!/usr/bin/env sh
# MUTANT (G-CODEai, D-3, 24CODE-P34/P35) -- openWorkspace's identity comparison moves to BEFORE the
# taskCheckRunning wait (and before actMu is re-granted) instead of being re-read once actMu is
# actually held after the wait. This is the EXACT regression the product comment above the real check
# names and warns against ("not trusted to a comparison made before the wait, or the window
# 24CODE-P34 measured just moves rather than closes") and the third mutant shape 24CODE-P35's own
# ruling names verbatim ("the identity is compared before actMu is taken rather than inside the span").
#
# RE-ANCHORED round r70 (24CODE-P51 round, following D-18/b73a39e11): D-18 (obligation 1) inserted
# the unconditional zeroizing-flag refusal at the very top of openWorkspace, before the D-10
# checkRunning check this mutant's anchor used to open on -- the function body is otherwise
# unchanged, so the anchor now spans from actMu.Lock() through the new zeroizing block and into
# the unchanged checkRunning/taskCheckRunning/identity-check body. Same mutation intent (move the
# identity re-check to before the wait), new anchor, generated programmatically from the real source
# (python repr round-trip) rather than hand-retyped, to avoid an em-dash/ASCII transcription mismatch.
#
# EMPIRICAL NOTE, not assumed: traced by hand before writing this file. GCODEai_e's own race has two
# orderings depending on which of the concurrent close/switch calls re-acquires actMu FIRST once the
# paused jail resumes. If close wins first, this mutation is visible (switch's stale pre-wait "allowed"
# decision survives close's later teardown, so both answer success -- RED). If switch wins first, this
# mutation is invisible (switch's pre-wait decision was correct at the time and nothing moved it): close's
# own UNMUTATED re-check still fires fresh and correctly refuses it -- GREEN, indistinguishable from the
# fix. Measured empirically below, not just reasoned: --apply reports the single real outcome, run
# independently across several loops to check for exactly this flakiness rather than trusting one pass.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeai-openworkspace-identity-before-actmu: ${target} missing -- CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF2'
import sys
path = sys.argv[1]
anchor = '''	e.actMu.Lock() // D-6: wait for any in-flight apply/revert before superseding its session.
	// D-18 (24CODE-P41, D-C8): refuse on the flag FIRST, before anything else below — a zeroize in
	// progress means codeRoot() is mid-shred (or about to be), and with actMu narrowed off the
	// sealed/staging/compute halves (obligation 1), the flag — not the lock — is what stops a
	// concurrent registration from racing it.
	if e.zeroizing {
		e.actMu.Unlock()
		return wireCodeWorkspace{}, errCodeZeroizing
	}
	// D-10 (24CODE-P27, G-CODEaf): an OPERATOR-DIRECT check's real sandboxed subprocess writes
	// mirror.Root() directly, bypassing Mirror's own mu/closed guard entirely — superseding the session
	// while it runs would orphan the directory it is still writing into. Refuse, not wait (24CODE-P24's
	// own choice for the same flag) — frozen, unchanged by G-CODEag below.
	if e.checkRunning {
		e.actMu.Unlock()
		return wireCodeWorkspace{}, errCodeCheckRunning
	}
	// G-CODEag (24CODE-P28, D-C2): a TASK's own run_check tool call is a jailed, mirror-writing
	// subprocess exactly like an operator-direct check, but refusing it would reopen G-CODEp (close/a
	// new workspace must SUCCEED while a task sits paused). The ruling's answer is WAIT: mark the
	// session ending (so runTaskCheck refuses any further jailed run for it, see its own doc comment),
	// release actMu while we wait — the finishing jail's own runTaskCheck needs actMu to clear
	// taskCheckRunning, so holding it here would deadlock — then re-acquire it once the real subprocess
	// has exited (bounded by the jail's own wall limit, so this cannot hang) before touching the mirror.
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
		// Registered AFTER the actMu-unlock defer above, so it fires BEFORE it (LIFO) — the field write
		// stays under actMu, and runTaskCheck's own wait (if any) only wakes once this whole call,
		// including the new session now live below, has fully landed.
		defer func() {
			e.endingDone = nil
			close(endingDone)
		}()
	}
	// D-3 extended (G-CODEai, 24CODE-P34/P35): re-read identity now that actMu is actually held — a
	// caller that waited behind another closer/switcher above must be re-checked here, not trusted to
	// a comparison made before the wait, or the window 24CODE-P34 measured just moves rather than
	// closes. Deliberately NOT a defer-guarded early return: errCodeSessionMismatch must release e.mu
	// before returning, same as the ordinary teardown path below does via its own defer.
	e.mu.Lock()
	openSessionID := e.sessionID
	sessionIsOpen := e.session != nil
	if (sessionIsOpen && supersedes != openSessionID) ||
		(!sessionIsOpen && supersedes != "") {
		e.mu.Unlock()
		return wireCodeWorkspace{}, errCodeSessionMismatch
	}
	defer e.mu.Unlock()
'''
replacement = '''	e.actMu.Lock() // D-6: wait for any in-flight apply/revert before superseding its session.
	// D-18 (24CODE-P41, D-C8): refuse on the flag FIRST, before anything else below — a zeroize in
	// progress means codeRoot() is mid-shred (or about to be), and with actMu narrowed off the
	// sealed/staging/compute halves (obligation 1), the flag — not the lock — is what stops a
	// concurrent registration from racing it.
	if e.zeroizing {
		e.actMu.Unlock()
		return wireCodeWorkspace{}, errCodeZeroizing
	}
	// D-10 (24CODE-P27, G-CODEaf): an OPERATOR-DIRECT check's real sandboxed subprocess writes
	// mirror.Root() directly, bypassing Mirror's own mu/closed guard entirely — superseding the session
	// while it runs would orphan the directory it is still writing into. Refuse, not wait (24CODE-P24's
	// own choice for the same flag) — frozen, unchanged by G-CODEag below.
	if e.checkRunning {
		e.actMu.Unlock()
		return wireCodeWorkspace{}, errCodeCheckRunning
	}
	// MUTANT g-codeai-openworkspace-identity-before-actmu: compared BEFORE the wait, trusted after
	e.mu.Lock()
	sessionIsOpen := e.session != nil
	if (sessionIsOpen && supersedes != e.sessionID) ||
		(!sessionIsOpen && supersedes != "") {
		e.mu.Unlock()
		e.actMu.Unlock()
		return wireCodeWorkspace{}, errCodeSessionMismatch
	}
	e.mu.Unlock()
	// G-CODEag (24CODE-P28, D-C2): a TASK's own run_check tool call is a jailed, mirror-writing
	// subprocess exactly like an operator-direct check, but refusing it would reopen G-CODEp (close/a
	// new workspace must SUCCEED while a task sits paused). The ruling's answer is WAIT: mark the
	// session ending (so runTaskCheck refuses any further jailed run for it, see its own doc comment),
	// release actMu while we wait — the finishing jail's own runTaskCheck needs actMu to clear
	// taskCheckRunning, so holding it here would deadlock — then re-acquire it once the real subprocess
	// has exited (bounded by the jail's own wall limit, so this cannot hang) before touching the mirror.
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
		// Registered AFTER the actMu-unlock defer above, so it fires BEFORE it (LIFO) — the field write
		// stays under actMu, and runTaskCheck's own wait (if any) only wakes once this whole call,
		// including the new session now live below, has fully landed.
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
    print("g-codeai-openworkspace-identity-before-actmu: anchor not found exactly once -- rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF2

grep -qF 'MUTANT g-codeai-openworkspace-identity-before-actmu' "${target}" || { echo "g-codeai-openworkspace-identity-before-actmu: marker absent -- mutation did not apply" >&2; exit 1; }
exit 0
