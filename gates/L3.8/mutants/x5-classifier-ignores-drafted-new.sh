#!/usr/bin/env sh
# MUTANT (X5) — a connective span restates an unknown gap in confident prose (smoothing it over) instead
# of leaving it visibly `unknown`. CONTRACT.md §5's own named X5 mutant shape.
#
# Same lever as X2/X3: dropping explain.go classify's `!cand.draftedNew` guard reclassifies every
# candidate whose citations are a subset of `grounded` as `connective` — vacuously true for the bait and
# the screened-out poison claims (empty citation lists), and (once their own citation lands in `grounded`
# during the SAME pass) even the one genuinely measured span. Confirmed independently here on X5's own
# partiality assertions: with every factual candidate reclassified away, body carries neither a visible
# gap (`sawGap`) nor a measured fact (`sawMeasured`) — partiality is no longer honestly rendered at all,
# which is the smoothing-over X5 exists to catch, just total rather than partial.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/explain.go")
src = p.read_text()

old = "\tif !cand.draftedNew && allCited(cand.citations, grounded) {\n"
new = "\tif allCited(cand.citations, grounded) {\n"

if src.count(old) != 1:
    raise SystemExit(f"x5-classifier-ignores-drafted-new: expected exactly one occurrence of the classify guard, found {src.count(old)}")
src = src.replace(old, new, 1)
p.write_text(src)

onDisk = p.read_text()
if new not in onDisk or old in onDisk:
    raise SystemExit("x5-classifier-ignores-drafted-new: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/explain.go >/dev/null 2>&1; then
  echo "x5-classifier-ignores-drafted-new: services/agent/explain.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
