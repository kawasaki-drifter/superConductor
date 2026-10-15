#!/usr/bin/env sh
# MUTANT (gfpr-revert-future-provided-cases) — CONTRACT §6 item 3 (FPR-3/FPR-4). Deletes BOTH new switch
# cases ("future", "provided") from frameOperatorSenseActive, restoring the pre-amendment function: those
# two operators fall through to the `default: return true` arm, exactly as they did before this amendment,
# i.e. every occurrence is treated as frame-bearing regardless of what follows it.
#
# PREDICTED EFFECT: G-FPR-future/G-FPR-provided (future_admit/provided_admit) go RED again (wrongly
# REFUSED, as CONTRACT §4 measured before this amendment) because frameOperatorSenseActive("future", ...)
# and frameOperatorSenseActive("provided", ...) both revert to unconditional `true`. G-FPR-ctl-future/
# G-FPR-ctl-provided stay green: their own rows were already correctly REFUSED under the true IRREALIS/
# CONDITION sense, which `default: return true` also produces, so removing the cases changes nothing for
# them. Every pre-existing arm (G-FPR-hom/-adj/-ctl) is untouched -- this mutant does not touch the
# "states"/"reports"/"target" cases.
#
# Sliced out of the LIVE file between the literal `case "future":` header and the literal
# `default:\n\treturn true` that follows the "provided" case, rather than reproducing the comment prose
# verbatim (the source uses em-dash characters a hand-typed heredoc anchor would silently mismatch) --
# verified against CODE, never comments.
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
        "gfpr-revert-future-provided-cases: expected exactly one `case \"future\":` in " + path +
        "; found " + str(n) + ".\n        The fix has been reshaped -- re-author this mutant.\n"
    )
    sys.exit(1)

si = text.index(start_marker)
try:
    ei = text.index(end_marker, si)
except ValueError:
    sys.stderr.write(
        "gfpr-revert-future-provided-cases: could not find the trailing `default: return true` after "
        "`case \"future\":` -- re-author this mutant.\n"
    )
    sys.exit(1)

if '"provided"' not in text[si:ei]:
    sys.stderr.write(
        "gfpr-revert-future-provided-cases: the span between `case \"future\":` and `default:` no longer "
        "contains the \"provided\" case -- re-author this mutant.\n"
    )
    sys.exit(1)

replacement = "\t// MUTANT gfpr-revert-future-provided-cases: future/provided cases deleted\n"
text = text[:si] + replacement + text[ei:]

with open(path, "w", encoding="utf-8") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gfpr-revert-future-provided-cases: future/provided cases deleted' "${s}"; then
    echo "gfpr-revert-future-provided-cases: mutation did not apply." >&2
    exit 1
fi
if grep -q 'case "future":' "${s}"; then
    echo "gfpr-revert-future-provided-cases: the future case survived." >&2
    exit 1
fi
if grep -q 'case "provided":' "${s}"; then
    echo "gfpr-revert-future-provided-cases: the provided case survived." >&2
    exit 1
fi
