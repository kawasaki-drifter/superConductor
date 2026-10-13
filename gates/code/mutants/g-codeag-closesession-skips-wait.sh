#!/usr/bin/env sh
# MUTANT (G-CODEag, D-10, 24CODE-P28) — closeSession's own taskCheckRunning wait never runs: a TASK's
# own in-flight run_check (the same real sandboxed subprocess an operator-direct check drives) is
# neither waited out nor refused — close proceeds immediately and removes the mirror the subprocess is
# still mid-write into. Reproduces 24CODE-P28's own "wait, don't race" clause at this call site.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEad/G-CODEz/G-CODEaf sibling mutant uses.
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
anchor = '''	var endingDone chan struct{}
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
	if e.session != nil {
		_ = e.sessions.Close(e.session)
		e.session = nil
		e.sessionID = ""
		e.applies = nil
	}
	return nil
}'''
replacement = '''	var endingDone chan struct{}
	if false { // MUTANT g-codeag-closesession-skips-wait: the taskCheckRunning wait never runs.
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
	if e.session != nil {
		_ = e.sessions.Close(e.session)
		e.session = nil
		e.sessionID = ""
		e.applies = nil
	}
	return nil
}'''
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
