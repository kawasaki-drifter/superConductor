#!/usr/bin/env sh
# MUTANT (G-SHRED-d) — THE PARTIAL SHRED NAMES THE HALF THAT DIED.
#
# The survivor is recorded under `halves[0].Name` instead of the half the loop is actually on: the
# wrong-half-named class, which is what a loop that reaches outside its own iteration produces.
#
# Every OTHER gate in this file survives it, because every other gate's failing half IS the first one. Only
# G-SHRED-d puts a destroyed half in front of a surviving one, and that arrangement is not an exotic
# fixture — it is the box: the SE key is deleted first and the wrapped blob second, so "the key died and
# the blob is still on disk" is the ordinary partial outcome.
#
# What it costs the operator is the whole point of naming halves at all. The two have OPPOSITE
# consequences: a destroyed key with a surviving blob is a shredded mission with litter on the disk, a
# surviving key with a destroyed blob is a mission that is still fully there. This mutation reports the
# second when the first happened, and sends someone hunting for a key that is genuinely gone while the
# recoverable half sits unmentioned. "Zeroize failed" would be more honest than a confident wrong name.
#
# G-SHRED-d must go RED.
set -eu

perl -0pi -e 's#\Qcase !gone:\E\n(\s*)\Qsurvivors = append(survivors, survivor{name: name, cause: derr}) // derr may be nil: THE finding\E#case !gone:\n$1survivors = append(survivors, survivor{name: halves[0].Name, cause: derr})#' \
    core/cryptoshred/cryptoshred.go

# Verify against CODE.
if ! grep -qF 'survivor{name: halves[0].Name, cause: derr}' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-d-names-the-wrong-half: mutation did not apply — the survivor is still named for its own half" >&2
    exit 1
fi

# Over-application, positionally: the OTHER three arms still name `name`, so this stays a defect about
# WHICH half is reported rather than a rewrite of the reporting — the unwired-half arm (G-SHRED-g),
# G-SHRED-e's arm, and the destroyed-with-an-error arm.
if [ "$(grep -cF 'survivors = append(survivors, survivor{name: name,' core/cryptoshred/cryptoshred.go)" != "3" ]; then
    echo "g-shred-d-names-the-wrong-half: over-applied — the other survivor arms were disturbed (expected exactly three left)" >&2
    exit 1
fi
# ...and the refusal must still be a refusal: `case !gone` is untouched, only the name it records.
if ! grep -qF 'case !gone:' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-d-names-the-wrong-half: over-applied — the still-there arm (G-SHRED-a) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "g-shred-d-names-the-wrong-half: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
