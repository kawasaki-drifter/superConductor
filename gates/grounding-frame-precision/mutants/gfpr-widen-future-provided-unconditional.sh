#!/usr/bin/env sh
# MUTANT (gfpr-widen-future-provided-unconditional) — CONTRACT §6 item 4 (FPR-3/FPR-4). Widens both new
# cases to `return false` unconditionally -- i.e. "future"/"provided" are NEVER treated as frame-bearing,
# regardless of what follows them -- rather than consulting the next token as the fix does.
#
# PREDICTED EFFECT: G-FPR-ctl-future/G-FPR-ctl-provided (the genuine IRREALIS/CONDITION readings) go RED
# (wrongly ADMITTED) because frameOperatorSenseActive now returns false for every occurrence, including
# the ones that must stay refused. G-FPR-future/G-FPR-provided (future_admit/provided_admit) stay green:
# their own rows already measure `false` under the real fix (next token is "of"/"for"), so forcing
# `false` unconditionally changes nothing for them -- proving the fix is not "stop checking future/
# provided at all" wearing a narrower disguise.
#
# Sliced out of the LIVE file the same way gfpr-revert-future-provided-cases.sh is, to avoid a hand-typed
# anchor mismatching the source's em-dash comment prose -- verified against CODE, never comments.
set -eu
s=api/grounding/support.go

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    text = f.read()

start_marker = '\tcase "future":'
end_marker = '\tdefault:\n\t\treturn true\n'

n = text.count(start_marker)
if n != 1:
    sys.stderr.write(
        "gfpr-widen-future-provided-unconditional: expected exactly one `case \"future\":` in " + path +
        "; found " + str(n) + ".\n        The fix has been reshaped -- re-author this mutant.\n"
    )
    sys.exit(1)

si = text.index(start_marker)
try:
    ei = text.index(end_marker, si)
except ValueError:
    sys.stderr.write(
        "gfpr-widen-future-provided-unconditional: could not find the trailing `default: return true` "
        "after `case \"future\":` -- re-author this mutant.\n"
    )
    sys.exit(1)

span = text[si:ei]
if '"provided"' not in span:
    sys.stderr.write(
        "gfpr-widen-future-provided-unconditional: the span between `case \"future\":` and `default:` no "
        "longer contains the \"provided\" case -- re-author this mutant.\n"
    )
    sys.exit(1)

replacement = (
    "\tcase \"future\", \"provided\":\n"
    "\t\t// MUTANT gfpr-widen-future-provided-unconditional: forced to false regardless of the next token\n"
    "\t\treturn false\n"
)
text = text[:si] + replacement + text[ei:]

with open(path, "w", encoding="utf-8") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gfpr-widen-future-provided-unconditional: forced to false regardless of the next token' "${s}"; then
    echo "gfpr-widen-future-provided-unconditional: mutation did not apply." >&2
    exit 1
fi
if grep -q 'toks\[i+n\] == "of"' "${s}"; then
    echo "gfpr-widen-future-provided-unconditional: the future discriminator survived." >&2
    exit 1
fi
if grep -q 'toks\[i+n\] == "for"' "${s}"; then
    echo "gfpr-widen-future-provided-unconditional: the provided discriminator survived." >&2
    exit 1
fi
