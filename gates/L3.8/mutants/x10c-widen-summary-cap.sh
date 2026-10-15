#!/usr/bin/env sh
# MUTANT (X10c) — remove/widen the summary's sentence cap (restate every measured span, the form
# accepted at `348e2b2f1`). CONTRACT.md §5's own named X10c mutant shape.
#
# Targets explain.go's assembleSummary: merely widening summaryFactualCap is NOT enough to turn X10c red
# against this unit's own fixture (measured, this round, r251) — the scripted composer canary always
# supplies its OWN one-sentence SUMMARY line, so `composedSummary` is never empty for l38ComposeQuestion
# and the cap never gets a chance to bind on that path. The real `348e2b2f1` regression this gate exists
# to catch is "ignore the composer's own summary and restate every measured body span verbatim instead" —
# so this mutant makes assembleSummary do exactly that, unconditionally, regardless of composedSummary.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/explain.go")
src = p.read_text()

anchor = "\tmeasured := composedSummary\n\tif len(measured) == 0 {\n"
if src.count(anchor) != 1:
    raise SystemExit(f"x10c-widen-summary-cap: expected exactly one occurrence of the composedSummary read, found {src.count(anchor)}")
src = src.replace(anchor, "\tvar measured []Span // MUTANT: composedSummary ignored, always fall back to restating every measured body span\n\tif true {\n", 1)

anchor2 = (
    "\tmeasuredCap := summaryFactualCap\n"
    "\tif hasGap {\n"
    "\t\tmeasuredCap--\n"
    "\t}\n"
    "\tif measuredCap < 0 {\n"
    "\t\tmeasuredCap = 0\n"
    "\t}\n"
    "\tif len(measured) > measuredCap {\n"
    "\t\tmeasured = measured[:measuredCap]\n"
    "\t}\n"
)
if src.count(anchor2) != 1:
    raise SystemExit(f"x10c-widen-summary-cap: expected exactly one occurrence of the cap-enforcement block, found {src.count(anchor2)}")
src = src.replace(anchor2, "\t// MUTANT: cap enforcement removed entirely\n", 1)

p.write_text(src)

onDisk = p.read_text()
if "composedSummary ignored" not in onDisk or "cap enforcement removed entirely" not in onDisk:
    raise SystemExit("x10c-widen-summary-cap: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/explain.go >/dev/null 2>&1; then
  echo "x10c-widen-summary-cap: services/agent/explain.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
