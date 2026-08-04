#!/usr/bin/env sh
# MUTANT for G-STG-i (the boot sweep does not delete the operator's staging path — 24STAGE-P3, the
# too-strong direction at the LIFECYCLE seam).
#
# THE DEFECT: the shred tidies up after itself. `os.RemoveAll(dir)` once every artefact is destroyed — one
# line, and it is the single most plausible thing anybody would add to this function. "The staging dir is
# empty now; remove it." It even makes stagingPlaintextGone answer `true` more cheaply.
#
# What it costs is what prover pass 38 measured happening BY ACCIDENT through the symlink case: the
# operator's --provision-staging-dir is gone after the first boot, so every subsequent provision/ingest
# fails permanently with `422 ingest refused (fail-closed): sqlite3.OperationalError: unable to open
# database file` — blaming the ingestion program for the daemon's deletion, at every boot, silently, because
# the shred returned nil and the log.Printf guard never fired.
#
# WHY IT IS THIS GATE'S MUTANT AND NOT G-STG-g's: it reds G-STG-i's CASE 1 — an ORDINARY directory — which
# is the half nothing else in the unit observes. G-STG-a/c/g/h all populate a staging dir and ask whether the
# mission's bytes are gone; a destruction that also unlinks the directory passes every one of them. The only
# assertion in this unit that the operator's own path is still there after the product has run is G-STG-i,
# and this is the defect that deletes it.
#
# EFFECT: scd boots with --provision-staging-dir <an ordinary dir>; the directory is gone afterwards
# -> G-STG-i RED (case 1, and case 2 with it).
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-i: $f missing" >&2; exit 1; }

anchor='	survivors = append(survivors, sc.refusals...)'
if ! grep -qxF "${anchor}" "$f"; then
    echo "mutant g-stg-i: the report assembly not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	survivors = append(survivors, sc.refusals...)\E#\t// MUTANT g-stg-i: the staging dir is empty now, so tidy it away. This is the operator'"'"'s configured\n\t// path, and removing it bricks every subsequent provision/ingest — silently, at every boot.\n\t_ = os.RemoveAll(dir)\n\tsurvivors = append(survivors, sc.refusals...)#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-i' "$f" || { echo "mutant g-stg-i: marker not present after mutation" >&2; exit 1; }
grep -qxF '	_ = os.RemoveAll(dir)' "$f" ||
    { echo "mutant g-stg-i: the RemoveAll is not in the source — the mutation did not land" >&2; exit 1; }
# It must be inside ShredStagingDir, on the path the boot sweep and the zeroize BOTH take, and nowhere else.
if [ "$(grep -c 'os.RemoveAll(' "$f")" -ne 1 ]; then
    echo "mutant g-stg-i: expected exactly one os.RemoveAll call site, found $(grep -c 'os.RemoveAll(' "$f")" >&2
    exit 1
fi
# The DESTRUCTION itself must be untouched — this mutant adds a deletion, it does not remove a shred. If the
# artefacts stopped being shredded the gate would red for 24STAGE-P1's reason instead of this one.
grep -qF 'if err := shredClassified(sc.root, e); err != nil {' "$f" ||
    { echo "mutant g-stg-i: over-applied — the plaintext loop no longer shreds." >&2; exit 1; }
# RE-ANCHORED 2026-08-04 (r61): THE OVER-APPLY SELF-CHECK ROTTED, NOT THE MUTATION. This line used to
# read `grep -qxF '\t\t\tsc.plaintext = append(sc.plaintext, entry)'`. 24SPILL-P19's census moved the
# plaintext append OUT of the walk — the walk now collects `regulars` and the plaintext set is decided
# after it, one tab shallower and over `e`, not `entry` — so this check reported the mutant ROTTED while
# the RemoveAll it actually applies landed perfectly.
#
#   ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION.
grep -qxF '		sc.plaintext = append(sc.plaintext, e)' "$f" ||
    { echo "mutant g-stg-i: over-applied — the traversal no longer collects plaintext." >&2; exit 1; }

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-i: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-i applied: the shred removes the operator's staging directory once it has emptied it"
