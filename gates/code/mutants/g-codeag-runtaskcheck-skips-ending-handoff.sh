#!/usr/bin/env sh
# MUTANT (G-CODEag, D-10, 24CODE-P28) — runTaskCheck's own hand-off wait at the bottom never runs: once
# a task's own run_check exits, control returns to the agent loop immediately instead of blocking until
# the ending closer's teardown has landed. A SECOND run_check from the same task can then reach the real
# sandbox and start writing the mirror while closeSession/openWorkspace is still mid-teardown of it —
# reproduces 24CODE-P28's own second clause ("no further jailed run may start once ending has begun")
# as a defect distinct from the plain wait, the same reasoning CONTRACT.md's own "ending refuses a new
# run" subtest exists to catch.
#
# .gate: the broad TestCode$ anchor (the ending-refuses-a-new-run subtest lives in TestCode).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeag-runtaskcheck-skips-ending-handoff: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if ending != nil {
		select {
		case <-ending:
		case <-time.After(e.endingWaitBound()):
		}
	}

	return result, err
}'''
replacement = '''	if false { // MUTANT g-codeag-runtaskcheck-skips-ending-handoff: never waits for the closer's teardown.
		select {
		case <-ending:
		case <-time.After(e.endingWaitBound()):
		}
	}

	return result, err
}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeag-runtaskcheck-skips-ending-handoff: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeag-runtaskcheck-skips-ending-handoff' "${target}" || { echo "g-codeag-runtaskcheck-skips-ending-handoff: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
