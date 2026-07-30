#!/usr/bin/env sh
# MUTANT for G-STG-e (the SHIPPED BINARY sweeps the staging dir at boot — 24STAGE-P1).
#
# THE DEFECT: the boot sweep does not run. This is HEAD~2: from the finding, verbatim, "nothing at boot
# ever sweeps it — provisionStagingDir occurs in exactly one function in the whole product, no boot sweep,
# no Close, no zeroize". A mission's corpus promoted onto durable storage by a run that DIED between the
# promote and its reopen then survives every subsequent restart, indefinitely, on a box whose threat model
# is capture with power maintained (docs/00 §1).
#
# The guard is `if false &&` rather than a deletion of the block so that the mutation is one anchored
# hunk and the restore cannot leave half of it behind. The EFFECT is the deletion's: the sweep does not
# execute, which is what the gate observes on the real binary.
#
# EFFECT: a sealed scd boot with --provision-staging-dir leaves the prior run's mission plaintext readable
# in the staging dir -> G-STG-e RED.
set -e
f="cmd/scd/main.go"
[ -f "$f" ] || { echo "mutant g-stg-e: $f missing" >&2; exit 1; }

# Anchored on TWO lines, because `if *provisionStagingDir != "" {` occurs twice in this file — the boot
# sweep and the fourth half's registration — and a mutant that lands on the wrong one certifies the wrong
# thing. The pair below occurs exactly once; that is asserted, not assumed.
#
# RE-ANCHORED 2026-07-30 (24STAGE-P5 acceptance, reviewer). The boot sweep no longer calls
# `knowledge.ShredStagingDir` directly: obligation 9 (D5) routes it through the composition that assembles
# the report — `cryptoshred.Shred(knowledge.StagingHalf(*provisionStagingDir))` — so the old anchor stopped
# applying and this mutant silently certified nothing. The MUTATION is unchanged: the sweep does not run.
n="$(grep -c 'if serr := cryptoshred.Shred(knowledge.StagingHalf(\*provisionStagingDir)); serr != nil {' "$f")"
if [ "${n}" -ne 1 ]; then
    echo "mutant g-stg-e: expected exactly one boot-sweep call site in $f, found ${n} — the mutant has ROTTED; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if *provisionStagingDir != "" {\E\n\s*\Qif serr := cryptoshred.Shred(knowledge.StagingHalf(*provisionStagingDir)); serr != nil {\E#\tif false \&\& *provisionStagingDir != "" { // MUTANT g-stg-e: NOTHING sweeps the staging dir at boot — a prior mission survives every restart\n\t\tif serr := cryptoshred.Shred(knowledge.StagingHalf(*provisionStagingDir)); serr != nil {#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-e' "$f" || { echo "mutant g-stg-e: marker not present after mutation" >&2; exit 1; }
if ! grep -qF 'if false && *provisionStagingDir != "" {' "$f"; then
    echo "mutant g-stg-e: the boot sweep is still reachable — the mutation did not land" >&2
    exit 1
fi
# The fourth half's registration must be UNTOUCHED: it is a different obligation with its own gates, and a
# mutant that disabled both would red G-STG-e for a reason it did not name.
if ! grep -qF 'shredHalves = append(shredHalves, knowledge.StagingHalf(*provisionStagingDir))' "$f"; then
    echo "mutant g-stg-e: the fourth half's registration was collaterally removed — over-applied" >&2
    exit 1
fi
if [ "$(grep -c 'if false &&' "$f")" -ne 1 ]; then
    echo "mutant g-stg-e: the guard was applied more than once — over-applied" >&2
    exit 1
fi

# The gate BUILDS scd itself, but a mutated tree that does not compile would red it for the wrong reason.
if ! buildout=$(go build -tags gate ./cmd/scd/ 2>&1); then
    echo "mutant g-stg-e: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-e applied: the shipped binary no longer sweeps the staging dir at boot"
