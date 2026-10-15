#!/usr/bin/env sh
# MUTANT (X10h) — accept a composed sentence whose tag names a number with no corresponding measured
# claim, by silently dropping the unresolvable number and serving the sentence anyway.
# CONTRACT.md §5's own named X10h mutant shape.
#
# Targets compose.go's resolveComposedLine AND composedSentenceVerified together — mutating
# resolveComposedLine ALONE is not enough to turn X10h red (measured, this round): the clean-case
# canary's own `[5]` line names ONLY an invalid number, so skipping it still leaves zero resolved
# citations, and composedSentenceVerified's own "len(cites)==0 -> refuse" floor independently catches
# it, same lever as X10b/g's own mutant. This mutant instead makes BOTH changes: an unresolvable number
# is silently skipped (never fatal to the line), and a composed line left with NO citations at all is
# now treated as VACUOUSLY VERIFIED rather than refused — exactly the "nothing to check against, so
# admit it" failure shape this project's own anti-vacuity discipline (gates/README.md) exists to catch.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/compose.go")
src = p.read_text()

anchor1 = (
    "\tfor _, n := range line.Numbers {\n"
    "\t\tidx, found := numberToIdx[n]\n"
    "\t\tif !found {\n"
    "\t\t\treturn nil, nil, false\n"
    "\t\t}\n"
    "\t\tidxs = append(idxs, idx)\n"
    "\t}\n"
)
if src.count(anchor1) != 1:
    raise SystemExit(f"x10h-unknown-tag-admitted: expected exactly one occurrence of resolveComposedLine's number loop, found {src.count(anchor1)}")
replacement1 = (
    "\tfor _, n := range line.Numbers {\n"
    "\t\tidx, found := numberToIdx[n]\n"
    "\t\tif !found {\n"
    "\t\t\tcontinue // MUTANT: an unknown tag number is silently skipped, not fatal to the line\n"
    "\t\t}\n"
    "\t\tidxs = append(idxs, idx)\n"
    "\t}\n"
)
src = src.replace(anchor1, replacement1, 1)

anchor2 = (
    "func composedSentenceVerified(cites []string, text string, b backing) bool {\n"
    "\tif len(cites) == 0 {\n"
    "\t\treturn false\n"
    "\t}\n"
)
if src.count(anchor2) != 1:
    raise SystemExit(f"x10h-unknown-tag-admitted: expected exactly one occurrence of composedSentenceVerified's anti-vacuity floor, found {src.count(anchor2)}")
replacement2 = (
    "func composedSentenceVerified(cites []string, text string, b backing) bool {\n"
    "\tif len(cites) == 0 {\n"
    "\t\treturn true // MUTANT: nothing to verify against is treated as vacuously verified\n"
    "\t}\n"
)
src = src.replace(anchor2, replacement2, 1)

p.write_text(src)

onDisk = p.read_text()
if "silently skipped, not fatal to the line" not in onDisk or "vacuously verified" not in onDisk:
    raise SystemExit("x10h-unknown-tag-admitted: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/compose.go >/dev/null 2>&1; then
  echo "x10h-unknown-tag-admitted: services/agent/compose.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
