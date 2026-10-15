#!/usr/bin/env sh
# MUTANT (G-CODEac, D-9, 24CODE-P17 ruling 3, H-code-b discharge) — streamTask's record-fail check is
# dropped: the record append still runs, but a failure is ignored rather than ending the stream in an
# `error` event. The handler falls through and serves the terminal `result` anyway, exactly the
# defect H-code-b named before D-9's lever existed to make the failure reachable at all ("nothing
# before this gate could make the task's own record append fail on command, so the claim 'a record
# append that fails serves nothing' was read off the source's call ORDER, never observed actually
# firing for a failure").
#
# A real ship-able bug: a refactor that changes `if rerr := e.record(...); rerr != nil { ...; return }`
# to a fire-and-forget call (`_, _ = e.record(...)`) — plausible if a reviewer mistakes the record
# append for a best-effort side channel rather than the gating step C9/24REC-P4 require it to be.
#
# .gate: the broad TestCode$ anchor, matching every other record mutant in this unit.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeac-task-serves-despite-record-fail: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	// THE RECORD, before the one channel this verb has (C9, 24REC-P4).
	if rerr := e.record(ctx, env); rerr != nil {
		e.actMu.Unlock()
		sw.event("error", map[string]string{"error": "code: the result could not be recorded, so it is " +
			"not served: " + rerr.Error()})
		return
	}
	e.actMu.Unlock()
'''
replacement = '''	// MUTANT g-codeac-task-serves-despite-record-fail: a failed record append never stops the serve.
	_, _ = e.record(ctx, env)
	e.actMu.Unlock()
'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeac-task-serves-despite-record-fail: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeac-task-serves-despite-record-fail' "${target}" || { echo "g-codeac-task-serves-despite-record-fail: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
