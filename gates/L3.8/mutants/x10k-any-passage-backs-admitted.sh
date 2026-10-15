#!/usr/bin/env sh
# MUTANT (X10k) — weaken composedSentenceVerified's conjunction ("EVERY cited passage must back the
# sentence") into a disjunction ("ANY cited passage backing it is enough"). CONTRACT.md §5's own named
# X10k mutant shape, recorded as a SHAPE until the builder added the "crossmerge" fixture case
# (REVIEW-r333) and the builder's own round (REPORT-24L38-P1-X10k-builder.md, `6e4889a6a`) turned
# X10k's gate green on the unmutated tree — writing the real file now, per that same discipline.
#
# Targets compose.go's composedSentenceVerified: instead of returning false the moment one cited
# passage fails to back the sentence, returns true the moment one cited passage backs it.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/compose.go")
src = p.read_text()

anchor = (
    "func composedSentenceVerified(cites []string, text string, b backing) bool {\n"
    "\tif len(cites) == 0 {\n"
    "\t\treturn false\n"
    "\t}\n"
    "\tfor _, id := range cites {\n"
    "\t\tif backed, _, _ := b.backs(id, text); !backed {\n"
    "\t\t\treturn false\n"
    "\t\t}\n"
    "\t}\n"
    "\treturn true\n"
    "}\n"
)
if src.count(anchor) != 1:
    raise SystemExit(f"x10k-any-passage-backs-admitted: expected exactly one occurrence of composedSentenceVerified's body, found {src.count(anchor)}")

mutated = (
    "func composedSentenceVerified(cites []string, text string, b backing) bool {\n"
    "\tif len(cites) == 0 {\n"
    "\t\treturn false\n"
    "\t}\n"
    "\t// MUTANT: ALL-rule weakened to ANY-rule — one backing passage is enough\n"
    "\tfor _, id := range cites {\n"
    "\t\tif backed, _, _ := b.backs(id, text); backed {\n"
    "\t\t\treturn true\n"
    "\t\t}\n"
    "\t}\n"
    "\treturn false\n"
    "}\n"
)
src = src.replace(anchor, mutated, 1)
p.write_text(src)

onDisk = p.read_text()
if "ALL-rule weakened to ANY-rule" not in onDisk:
    raise SystemExit("x10k-any-passage-backs-admitted: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/compose.go >/dev/null 2>&1; then
  echo "x10k-any-passage-backs-admitted: services/agent/compose.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
