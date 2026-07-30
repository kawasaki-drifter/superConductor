#!/usr/bin/env sh
# MUTANT for G-STG-b, second half (a failure does NOT abandon the rest).
#
# THE DEFECT: the shred returns on the first artefact it cannot destroy. Reported honestly — so it passes
# the first half of G-STG-b — and every artefact after that one is left readable on durable storage. It is
# the ordinary way to write this loop, and CONTRACT.md §3 forbids it for the reason core/cryptoshred runs
# every half after a failure: an artefact that cannot be unlinked is not a reason to leave the one beside
# it readable, and a refusal cannot name every survivor unless every path was tried.
#
# EFFECT: the artefacts ordered after the unshreddable one survive with their canary -> G-STG-b RED on the
# "survived alongside" check.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-b2: $f missing" >&2; exit 1; }

if ! grep -qF 'survivors = append(survivors, err)' "$f"; then
    echo "mutant g-stg-b2: the shred's error branch not found — the mutant has ROTTED; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q			survivors = append(survivors, err)\E#\t\t\treturn err // MUTANT g-stg-b2: the first survivor aborts the destruction — everything after it stays readable#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-b2' "$f" || { echo "mutant g-stg-b2: marker not present after mutation" >&2; exit 1; }
# A COUNT, not an absence — see g-stg-b-the-sweep-reports-nil-over-a-survivor: the prunable loop collects
# into the same slice with the identical line, so only the PLAINTEXT loop's occurrence may disappear.
if [ "$(grep -cF 'survivors = append(survivors, err)' "$f")" != "1" ]; then
    echo "mutant g-stg-b2: the collect-and-continue branch survives — the mutation did not land" >&2
    grep -nF 'survivors = append(survivors, err)' "$f" >&2
    exit 1
fi
if ! grep -qF 'return err // MUTANT g-stg-b2' "$f"; then
    echo "mutant g-stg-b2: the early return was not written" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-b2: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-b2 applied: the staging shred stops at the first artefact it cannot destroy"
