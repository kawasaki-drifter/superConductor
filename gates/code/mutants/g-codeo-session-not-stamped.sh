#!/usr/bin/env sh
# MUTANT (G-CODEo) — streamTask's terminal `result` event goes back to the hardcoded `Session: ""`,
# reproducing the exact original defect this gate was written for: a result that reaches the wire
# never carries the id of the session it ran against, regardless of which session is actually open.
#
# A real ship-able bug: a future refactor of the wireCodeResult literal that drops the sessionID
# capture (or reorders fields and loses it) on the way to some unrelated change nearby.
#
# .gate is the broad TestCode$ anchor, not the narrow GCODEo subtest alone: `sessionID` (the value
# this subtest compares against) is assigned inside an EARLIER t.Run (GCODEh_workspace_and_session_
# after_registration) — a narrower pattern skips that subtest, sessionID stays "", and the subtest's
# second check (`r.Session != sessionID`) would FAIL on the real session id even on the unmutated
# baseline (INCONCLUSIVE, not a product defect). The full TestCode$ anchor runs every t.Run in
# sequence, preserving sessionID, and still observes this subtest's own PASS->FAIL.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeo: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''		Producer: wireProducer(env.Producer), Session: sessionID, Body: result.Text, Refs: result.Refs,'''
replacement = '''		Producer: wireProducer(env.Producer), Session: "", Body: result.Text, Refs: result.Refs, // MUTANT g-codeo: session never stamped'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeo: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeo' "${target}" || { echo "g-codeo: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
