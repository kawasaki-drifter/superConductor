#!/usr/bin/env sh
# MUTANT (G0.3k, arm 2 — THE CONTROL) — `gate_tests` stops trimming the declaration at the end of the
# identifier, so every enumerated "gate name" carries the rest of the signature with it.
#
# THE FAILURE THIS CONTROL EXISTS FOR. The `24MUT-P6` fix widens what the scanner accepts, and the way a
# widening fails is by emitting names that are not gates: the caller word-splits `gate_tests`' output and
# asks, for each token, which recorded `.gate` names it. `*testing.T)` and `{}` are named by nothing, so a
# fully covered unit is reported MISSING and the reviewer is sent to write mutants for gates that do not
# exist. A check that cries wolf gets its output skimmed, which is how the real MISSING line stops being
# read — the runner's own comment says so, one function away.
#
# A REAL BUG SOMEONE COULD SHIP: the extraction is two adjacent `sub()` calls, one stripping the `func `
# prefix and one stripping everything from the first non-identifier character. With the anchor newly
# allowing leading blanks, the second looks like it is doing the first one's job and deleting it is the
# obvious tidy-up. It is the only thing standing between an AST-grade scanner and garbage gate names.
#
# ATTRIBUTION. This reddens ARM 2. Arm 1 stays GREEN under it, and for a reason worth stating: the tokens
# it does emit for the indented file still begin with the gate's identifier, so arm 1's `MISSING` name
# assertion is satisfied and no covered verdict is printed — the defect arm cannot substitute for the
# control, which is the whole point of having both.
#
# Verified against CODE (scripts/mutants.sh, gate_tests): six-space indent, one occurrence.
set -eu

OLD='      sub(/[^A-Za-z0-9_].*$/, "", name)'
NEW='      # MUTANT g03k2-the-name-keeps-the-signature (the identifier trim is gone)'
export OLD NEW

before="$(grep -cF -- "${OLD}" scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03k2-the-name-keeps-the-signature: expected exactly 1 identifier trim in scripts/mutants.sh," >&2
    echo "                                    found ${before}. gate_tests has been reshaped — re-author." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

if grep -qF -- "${OLD}" scripts/mutants.sh; then
    echo "g03k2-the-name-keeps-the-signature: the identifier trim survived — did not apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03k2-the-name-keeps-the-signature: the replacement is not present — did not apply." >&2
    exit 1
fi
exit 0
