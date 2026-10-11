#!/usr/bin/env sh
# MUTANT (X10j) — pass non-measured claims' text into the compose call's prompt. CONTRACT.md §5's own
# named X10j mutant shape.
#
# Targets compose.go's composeBody: drops the `c.state == SpanMeasured` half of the statement-selection
# filter, so every drafted candidate (including the unconditional bait claim, which never grounds) is
# offered to the composer — exactly the leak the scripted canary's own contamination check (CONTRACT.md
# §2a) exists to trip.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/compose.go")
src = p.read_text()

anchor = (
    "\tfor i, c := range base {\n"
    "\t\tif c.draftedNew && c.state == SpanMeasured {\n"
    "\t\t\tmeasuredIdx = append(measuredIdx, i)\n"
    "\t\t}\n"
    "\t}\n"
)
if src.count(anchor) != 1:
    raise SystemExit(f"x10j-leak-nonmeasured-into-prompt: expected exactly one occurrence of the measuredIdx filter, found {src.count(anchor)}")

replacement = (
    "\tfor i, c := range base {\n"
    "\t\tif c.draftedNew { // MUTANT: the SpanMeasured check is dropped — every drafted claim leaks in\n"
    "\t\t\tmeasuredIdx = append(measuredIdx, i)\n"
    "\t\t}\n"
    "\t}\n"
)
src = src.replace(anchor, replacement, 1)
p.write_text(src)

onDisk = p.read_text()
if "every drafted claim leaks in" not in onDisk:
    raise SystemExit("x10j-leak-nonmeasured-into-prompt: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/compose.go >/dev/null 2>&1; then
  echo "x10j-leak-nonmeasured-into-prompt: services/agent/compose.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
