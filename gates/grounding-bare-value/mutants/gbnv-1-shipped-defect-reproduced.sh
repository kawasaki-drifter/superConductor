#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 1 — THE SHIPPED DEFECT, REPRODUCED). endsMidValue stops consulting
# endsInLabelledValue at all: any trailing bare digit run is unconditionally mid-value again, exactly
# 24GROUND-P25's own reported shape before this unit's fix existed.
#
# THE STORY. A future editor "simplifies" endsMidValue back to its pre-24GROUND-P25 shape — the
# colon-adjacency helper looks like an edge-case special-casing nobody remembers the reason for, and
# deleting the one-line call back to `return true` still compiles and still reads as "ends in a bare
# number, so it's mid-value."
#
# PREDICTED (CONTRACT §5 item 1): -a RED (unchanged, 8/8), -b/-c/-d GREEN (unchanged).
# MEASURED (this round, before this script existed, by direct edit-and-run — not assumed): -a RED as
# predicted, AND -b ALSO RED (8 of 20 subtests: every family's own "line1" flat claim, in BOTH renderings,
# stops being admitted). CONTRACT §5 item 1's own prediction for -b was wrong. Why: with the fix reverted,
# splitLines never breaks either 2-line family into two facts at all — the whole 2-line chunk becomes ONE
# fact, and "line1"'s own flat claim (e.g. "Primary valve count: 4") is no longer admitted AGAINST that
# one merged 2-line fact by the underlying lexical check, not just the cross-line recombination this arm
# was written to catch. Recorded in CONTRACT.md §7 this same round.
#
# Verified against CODE, never comments: the anchor is endsMidValue's own body.
set -eu
s=api/grounding/support.go

n="$(grep -c -F '	return !endsInLabelledValue(prev, last)' "${s}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "gbnv-1-shipped-defect-reproduced: expected exactly one endsMidValue return in ${s}; found ${n}." >&2
    echo "        Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PY'
import sys
path = sys.argv[1]
old = "\treturn !endsInLabelledValue(prev, last)\n"
new = "\treturn true\n"
with open(path) as f:
    text = f.read()
if text.count(old) != 1:
    sys.exit(f"gbnv-1-shipped-defect-reproduced: expected exactly one occurrence of the anchor, found {text.count(old)}")
text = text.replace(old, new, 1)
with open(path, "w") as f:
    f.write(text)
PY

if grep -q -F '	return !endsInLabelledValue(prev, last)' "${s}"; then
    echo "gbnv-1-shipped-defect-reproduced: the colon-exception return survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func endsInLabelledValue(prev, lastField string) bool {' "${s}"; then
    echo "gbnv-1-shipped-defect-reproduced: endsInLabelledValue itself was removed as well. It must SURVIVE" >&2
    echo "        unused — the RED must attribute to endsMidValue no longer CALLING it, not a compile error." >&2
    exit 1
fi
