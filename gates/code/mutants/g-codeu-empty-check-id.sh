#!/usr/bin/env sh
# MUTANT (G-CODEu, 24CODE-P3 item 6, 24CODE-P15 ruling 2) — wrapCodeToolsForCheckID's run_check
# interceptor stops capturing the args it already parsed: `lastCheckID` is left untouched, so
# checks[].check_id goes back to the pre-fix constant "" regardless of which check actually ran.
# This is the exact defect 24CODE-P3 item 6 names on its SECOND field: a name (here, the check's own
# id) pointing at nothing, docs/04 #3 reproduced independently of the refs[] half G-CODEu's other
# mutant (g-codeu-wrong-digest) covers — the two fields are set by two unrelated code paths
# (readRefFromMirror vs wrapCodeToolsForCheckID) and either can regress without the other.
#
# A real ship-able bug: a future refactor that moves the arg-parsing into a shared helper and forgets
# to thread the `*lastCheckID` out-param through, parsing the id and then silently discarding it.
#
# .gate: widened to the broad TestCode$ anchor (24CODE-P38, repairing the 14 Oct full sweep's
# INCONCLUSIVE verdict). GCODEu's own setup opens a fresh workspace with a bare `{"path":...}` — no
# `supersedes` — which 24CODE-P34/P35's total identity rule (D-C4) now refuses whenever a session is
# already open. Run in isolation (the narrow pattern this file used before), TestCode's shared
# top-level session (opened by the file's own setup before any t.Run) is still open, so GCODEu's
# setup call 422s before the check this gate measures ever runs; in the full TestCode$ run, the
# immediately preceding subtest (G-CODEv) closes its own session as its last line, so GCODEu's setup
# lands clean.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeu-empty-check-id: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''				if err := json.Unmarshal(args, &a); err == nil {
					*lastCheckID = a.CheckID
				}'''
replacement = '''				if err := json.Unmarshal(args, &a); err == nil {
					_ = a.CheckID // MUTANT g-codeu-empty-check-id: lastCheckID is never updated
				}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeu-empty-check-id: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeu-empty-check-id' "${target}" || { echo "g-codeu-empty-check-id: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
