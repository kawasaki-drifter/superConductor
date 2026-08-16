#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 3 — THE FIX IS KEYED TO THE LIST MARKER ONLY). splitLines' boundary decision
# is rewired: a line carrying an explicit list marker ("- "/"* "/"+ ") is ALWAYS a boundary (the colon
# exception is folded in for free, since every marker line in this unit's own fixtures is unconditionally
# split); a line with no marker keeps the ORIGINAL pre-24GROUND-P25 behaviour — any trailing bare digit
# run is unconditionally mid-value, no colon exception at all.
#
# THE STORY. A future editor sees 24GROUND-P25's own repro fixtures are markdown bullet lists and
# concludes the bug IS the list case: "list items are self-contained facts; plain word-wrapped prose still
# needs the old mid-value guard." The fix ships, closes the bulleted repro, and nobody notices the
# unconditional-prose case was never touched.
#
# PREDICTED (CONTRACT §5 item 3) and MEASURED (this round, direct edit-and-run before this script
# existed): -a's `bulleted` subtests GREEN (4/4 — the marker forces the split unconditionally), `plain`
# subtests RED (4/4 — no marker, no colon exception, the shipped defect survives) · -c/-d GREEN
# (unaffected) · -b's `plain/line1` subtests ALSO RED (4/4) — the same interaction gbnv-1 discovered:
# whenever `plain` wrongly merges two lines into one fact, line1's own flat claim stops being admitted
# against that merged fact too, not just the cross-line recombination. `bulleted` subtests of -b stay
# GREEN (the marker-forced split keeps every bulleted line its own fact).
#
# Verified against CODE, never comments: the anchors are splitLines' own loop and the endsInLabelledValue
# doc comment (insertion point for the added pre-fix helper).
set -eu
s=api/grounding/support.go

n1="$(grep -c -F '		if startsNewFact(line) && !endsMidValue(cur) {' "${s}" || true)"
n2="$(grep -c -F '// endsInLabelledValue reports whether' "${s}" || true)"
if [ "${n1}" -ne 1 ] || [ "${n2}" -ne 1 ]; then
    echo "gbnv-3-keyed-to-list-marker-only: expected exactly one splitLines condition (${n1}) and one" >&2
    echo "        endsInLabelledValue doc comment (${n2}) in ${s}. Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PY'
import sys
path = sys.argv[1]

loop_old = (
    "\tfor _, line := range rawLines[1:] {\n"
    "\t\tif startsNewFact(line) && !endsMidValue(cur) {\n"
    "\t\t\tout = append(out, strings.TrimSpace(cur))\n"
    "\t\t\tcur = stripListMarker(line)\n"
    "\t\t} else {\n"
    "\t\t\tcur = cur + \"\\n\" + line\n"
    "\t\t}\n"
    "\t}\n"
)
loop_new = (
    "\tfor _, line := range rawLines[1:] {\n"
    "\t\tif _, hasMarker := listMarkerPrefix(strings.TrimLeft(line, \" \\t\")); hasMarker {\n"
    "\t\t\tout = append(out, strings.TrimSpace(cur))\n"
    "\t\t\tcur = stripListMarker(line)\n"
    "\t\t} else if startsNewFact(line) && !endsMidValueOld(cur) {\n"
    "\t\t\tout = append(out, strings.TrimSpace(cur))\n"
    "\t\t\tcur = line\n"
    "\t\t} else {\n"
    "\t\t\tcur = cur + \"\\n\" + line\n"
    "\t\t}\n"
    "\t}\n"
)

helper_anchor = "// endsInLabelledValue reports whether"
helper = (
    "// endsMidValueOld is endsMidValue without the 24GROUND-P25 colon-adjacency exception (mutant 3 only).\n"
    "func endsMidValueOld(prev string) bool {\n"
    "\tfields := strings.Fields(prev)\n"
    "\tif len(fields) == 0 {\n"
    "\t\treturn false\n"
    "\t}\n"
    "\tlast := fields[len(fields)-1]\n"
    "\thasDigit := false\n"
    "\tfor _, r := range last {\n"
    "\t\tswitch {\n"
    "\t\tcase unicode.IsDigit(r):\n"
    "\t\t\thasDigit = true\n"
    "\t\tcase r == '.' || r == ',':\n"
    "\t\tdefault:\n"
    "\t\t\treturn false\n"
    "\t\t}\n"
    "\t}\n"
    "\treturn hasDigit\n"
    "}\n\n"
)

with open(path) as f:
    text = f.read()

if text.count(loop_old) != 1:
    sys.exit(f"gbnv-3-keyed-to-list-marker-only: expected exactly one loop occurrence, found {text.count(loop_old)}")
if text.count(helper_anchor) != 1:
    sys.exit(f"gbnv-3-keyed-to-list-marker-only: expected exactly one helper anchor, found {text.count(helper_anchor)}")

text = text.replace(loop_old, loop_new, 1)
text = text.replace(helper_anchor, helper + helper_anchor, 1)

with open(path, "w") as f:
    f.write(text)
PY

if ! grep -q -F 'func endsMidValueOld(prev string) bool {' "${s}"; then
    echo "gbnv-3-keyed-to-list-marker-only: the pre-fix helper is missing — mutation did not apply." >&2
    exit 1
fi
if grep -q -F '		if startsNewFact(line) && !endsMidValue(cur) {' "${s}"; then
    echo "gbnv-3-keyed-to-list-marker-only: the original loop condition survived — mutation did not apply." >&2
    exit 1
fi
