#!/usr/bin/env sh
# MUTANT (G-CODEaa, D-6, D-9, 24CODE-P17 ruling 1, H-code-k discharge) — streamTask releases actMu
# right after the supersede re-check, BEFORE the record append, instead of holding it through. Same
# shape as g-codet-revert-releases-lock-before-write.sh / g-codev-apply-releases-lock-before-write.sh
# on streamTask's own call site: this is the exact gap H-code-k named before D-9's lock-span fix
# existed — "the re-check and its record(ctx, env) call are two separate steps with no lock spanning
# them, so a workspace reopen or a close could complete in the gap."
#
# A real ship-able bug: a future refactor that notices the record append can be slow (it is, in the
# live composition) and moves the unlock earlier "so a slow append doesn't block an unrelated close" —
# not realising the lock-span itself, not any single recheck, is what 24CODE-P17 ruling 1 actually
# requires.
#
# .gate: the broad TestCode$ anchor, matching every other lock-span mutant in this unit — GCODEaa's
# own two subtests share session/record state with earlier t.Run blocks in the same TestCode body.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeaa-record-outside-lock: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	e.mu.Lock()
	superseded := e.session != session
	e.mu.Unlock()
	if superseded {
		e.actMu.Unlock()
		sw.event("error", map[string]string{"error": "code: the workspace session ended or was replaced " +
			"while this task was running — the result is discarded, not recorded or served"})
		return
	}

	// THE RECORD, before the one channel this verb has (C9, 24REC-P4).
	if rerr := e.record(ctx, env); rerr != nil {
		e.actMu.Unlock()
		sw.event("error", map[string]string{"error": "code: the result could not be recorded, so it is " +
			"not served: " + rerr.Error()})
		return
	}
	e.actMu.Unlock()
'''
replacement = '''	e.mu.Lock()
	superseded := e.session != session
	e.mu.Unlock()
	if superseded {
		e.actMu.Unlock()
		sw.event("error", map[string]string{"error": "code: the workspace session ended or was replaced " +
			"while this task was running — the result is discarded, not recorded or served"})
		return
	}
	e.actMu.Unlock() // MUTANT g-codeaa-record-outside-lock: H-code-k's lock-span is cut short.

	// THE RECORD, before the one channel this verb has (C9, 24REC-P4).
	if rerr := e.record(ctx, env); rerr != nil {
		sw.event("error", map[string]string{"error": "code: the result could not be recorded, so it is " +
			"not served: " + rerr.Error()})
		return
	}
'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeaa-record-outside-lock: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeaa-record-outside-lock' "${target}" || { echo "g-codeaa-record-outside-lock: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
