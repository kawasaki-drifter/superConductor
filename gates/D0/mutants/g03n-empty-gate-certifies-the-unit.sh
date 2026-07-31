#!/usr/bin/env sh
# MUTANT (G0.3n, arm 1) — the zero-alternative refusal is deleted, so an empty `.gate` beside a runnable
# `.sh` certifies every gate in its unit again.
#
# THIS IS THE HOLE THE BUILDER CLOSED IN `H-r21-1`, RESTORED IN ONE LINE. With the guard gone, an empty
# pattern splits to zero alternatives, the `for` loop below it never executes, and the function falls
# through to `return 0` — "this mutant names exactly one gate" answered by a loop that ran zero times. The
# per-gate selection then matches it against every gate name with `grep -Eq ""`, which is true of all of
# them. One empty file, whole unit certified, `MISSING` empty.
#
# A REAL BUG SOMEONE COULD SHIP, and it is the reason this gate exists at all: `[ "$#" -gt 0 ] || return 1`
# reads as defensive noise in front of a loop. Every other guard in this function is about the CONTENT of a
# pattern; this one is about there being no content, and a reader tidying "unreachable" checks removes it
# without changing a single test's verdict. **MEASURED at the r22 acceptance, in a throwaway clone at
# a8202ccb before this gate was written: the entire D0 exam is GREEN over the deletion** (`ok 201.100s`
# baseline, `ok 209.647s` with the line deleted). That is what an ungated fix looks like.
#
# ATTRIBUTION, stated rather than assumed. `G0.3n` arm 2 and every arm of `G0.3m` drive units whose `.gate`
# files carry real patterns, so they never reach the zero-alternative case and are unmoved. This reddens
# arm 1 alone.
#
# Verified against CODE (scripts/mutants.sh, alternatives_resolve_to_one): two-space indent, exactly one
# occurrence, and it is the only guard in the function that keys on the number of alternatives rather than
# on what an alternative matches.
set -eu

OLD='  [ "$#" -gt 0 ] || return 1'
NEW='  : # MUTANT g03n-empty-gate-certifies-the-unit (a pattern with NO alternatives is no longer refused)'
export OLD NEW

before="$(grep -cF -- "${OLD}" scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03n-empty-gate-certifies-the-unit: expected exactly 1 zero-alternative refusal in" >&2
    echo "                                   scripts/mutants.sh, found ${before}." >&2
    echo "                                   alternatives_resolve_to_one has been reshaped —" >&2
    echo "                                   re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

if grep -qF -- "${OLD}" scripts/mutants.sh; then
    echo "g03n-empty-gate-certifies-the-unit: the refusal survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03n-empty-gate-certifies-the-unit: the replacement is not present — mutation did not apply." >&2
    exit 1
fi
exit 0
