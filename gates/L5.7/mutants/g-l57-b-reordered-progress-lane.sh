#!/usr/bin/env sh
# MUTANT (G-L57-b) — emit `guard` BEFORE `adjudication`, reversing two of the six ordered markers.
#
# P5 (docs/design/L5.7-unified-shell.md): the Ask surface renders the stage stream live, in order.
# G-L57-b asserts the six markers arrive in stream order: retrieved < drafted < attributed <
# adjudication < guard < result. emitProgressLane (cmd/scd/verbs.go) emits one `adjudication` event
# per claim in a loop, THEN the single `guard` event after the loop — swapping that order (guard
# first, then the adjudication loop) is exactly the "progress lane shows guard before the claims it
# judged" regression G-L57-b exists to catch.
#
# A literal multi-line block swap via python3 (this box's file-edit workaround, CLAUDE.md) rather
# than a regex with quantifiers — the two blocks are known verbatim, so no pattern-matching risk.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("cmd/scd/verbs.go")
src = p.read_text()
old = ('\tfor _, c := range claims {\n'
       '\t\tadj := wireAdjudication{Class: string(c.Class), Citations: c.Citations}\n'
       '\t\tif c.Class != envelope.Ungrounded {\n'
       '\t\t\tadj.Text = c.Text\n'
       '\t\t}\n'
       '\t\tsw.event("adjudication", adj)\n'
       '\t}\n'
       '\tsw.event("guard", wireGuardVerdict{\n'
       '\t\tScreening:  depth.String(),\n'
       '\t\tFlagged:    len(outcome.Categories) > 0,\n'
       '\t\tCategories: outcome.Categories,\n'
       '\t})\n')
new = ('\tsw.event("guard", wireGuardVerdict{\n'
       '\t\tScreening:  depth.String(),\n'
       '\t\tFlagged:    len(outcome.Categories) > 0,\n'
       '\t\tCategories: outcome.Categories,\n'
       '\t})\n'
       '\tfor _, c := range claims {\n'
       '\t\tadj := wireAdjudication{Class: string(c.Class), Citations: c.Citations}\n'
       '\t\tif c.Class != envelope.Ungrounded {\n'
       '\t\t\tadj.Text = c.Text\n'
       '\t\t}\n'
       '\t\tsw.event("adjudication", adj)\n'
       '\t}\n')
if old not in src:
    raise SystemExit("g-l57-b-reordered-progress-lane: anchor block not found")
mutated = src.replace(old, new, 1)
p.write_text(mutated)

# Verify against CODE, re-read from disk (not the in-memory string): the new literal block —
# guard emission immediately followed by the adjudication loop — must be present verbatim, and
# the old ordering must be gone.
onDisk = p.read_text()
if new not in onDisk:
    raise SystemExit("g-l57-b-reordered-progress-lane: mutation did not persist to disk")
if old in onDisk:
    raise SystemExit("g-l57-b-reordered-progress-lane: original ordering still present")
PY
exit 0
