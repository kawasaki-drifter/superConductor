#!/usr/bin/env sh
# MUTANT for G-STG-c (the fourth half's observation is INDEPENDENT and can DISAGREE with its destruction).
#
# THE DEFECT: Gone is hard-wired to "gone". CONTRACT.md §3 names this as the cheapest way to green every
# other gate in the unit, and it is not hypothetical — it is 24ZERO-P3 one half over, where Zeroize
# returning nil left 7/7 GREEN over a readable mission. cryptoshred.Shred then finds no survivor however
# the destruction went, and /v1/operator/zeroize answers 200 {"zeroized":true} over mission plaintext on
# durable storage. That is the pass-37 measurement verbatim.
#
# EFFECT: Gone reports the staging dir empty while six canary-bearing artefacts are in it -> G-STG-c RED.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-c: $f missing" >&2; exit 1; }

anchor='		Gone:    func() (bool, error) { return stagingPlaintextGone(dir) },'
if ! grep -qF "${anchor}" "$f"; then
    echo "mutant g-stg-c: the fourth half's Gone not found — the mutant has ROTTED; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		Gone:    func() (bool, error) { return stagingPlaintextGone(dir) },\E#\t\tGone:    func() (bool, error) { return true, nil }, // MUTANT g-stg-c: the observation cannot disagree — it never looks#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-c' "$f" || { echo "mutant g-stg-c: marker not present after mutation" >&2; exit 1; }
if grep -qF 'stagingPlaintextGone(dir)' "$f"; then
    echo "mutant g-stg-c: the real observation is still wired into the half — the mutation did not land" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-c: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-c applied: the fourth half's Gone answers 'gone' without looking"
