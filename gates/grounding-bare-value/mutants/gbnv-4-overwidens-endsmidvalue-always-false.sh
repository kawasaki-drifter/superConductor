#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 4 — THE FIX OVER-WIDENS: EVERY BARE-NUMBER LINE BECOMES A BOUNDARY EVEN
# MID-VALUE). endsMidValue itself is gutted to always report "not mid-value" — the function that exists
# solely to say "wait, don't split here" never says it.
#
# THE STORY. A future editor "fixes" endsMidValue in place rather than at its splitLines call site — same
# net effect as gbnv-2's naive degenerate, reached by mutating the callee instead of the caller. CONTRACT
# §5 records these as two distinct entries precisely so a fix that takes a different shape and happens to
# fail only one of them is not conflated with the other.
#
# PREDICTED (CONTRACT §5 item 4, "indistinguishable from mutant 2 in this unit's own arms") and MEASURED
# (this round, direct edit-and-run before this script existed): identical outcome to gbnv-2 — -a/-b/-c
# GREEN, -d RED.
#
# Verified against CODE, never comments: the anchor is endsMidValue's own full body.
set -eu
s=api/grounding/support.go

n="$(grep -c -F 'func endsMidValue(prev string) bool {' "${s}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "gbnv-4-overwidens-endsmidvalue-always-false: expected exactly one endsMidValue in ${s}; found" >&2
    echo "        ${n}. Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PY'
import sys
path = sys.argv[1]
old = (
    "func endsMidValue(prev string) bool {\n"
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
    "\t\t\t// allowed as an internal separator; falls through to no-op\n"
    "\t\tdefault:\n"
    "\t\t\treturn false\n"
    "\t\t}\n"
    "\t}\n"
    "\tif !hasDigit {\n"
    "\t\treturn false\n"
    "\t}\n"
    "\treturn !endsInLabelledValue(prev, last)\n"
    "}\n"
)
new = (
    "func endsMidValue(prev string) bool {\n"
    "\treturn false\n"
    "}\n"
)
with open(path) as f:
    text = f.read()
if text.count(old) != 1:
    sys.exit(f"gbnv-4-overwidens-endsmidvalue-always-false: expected exactly one occurrence, found {text.count(old)}")
text = text.replace(old, new, 1)
with open(path, "w") as f:
    f.write(text)
PY

if ! grep -q -F 'func endsInLabelledValue(prev, lastField string) bool {' "${s}"; then
    echo "gbnv-4-overwidens-endsmidvalue-always-false: endsInLabelledValue itself was removed as well. It" >&2
    echo "        must SURVIVE unused — the RED must attribute to endsMidValue no longer CALLING it." >&2
    exit 1
fi
gutted="$(awk '/^func endsMidValue\(prev string\) bool \{$/{f=1} f{print} f && /^\}$/{exit}' "${s}" | wc -l | tr -d ' ')"
if [ "${gutted}" -ne 3 ]; then
    echo "gbnv-4-overwidens-endsmidvalue-always-false: endsMidValue is not the expected 3-line gutted body" >&2
    echo "        (found ${gutted} lines) — mutation did not apply as expected." >&2
    exit 1
fi
