#!/usr/bin/env sh
# MUTANT for G-STG-m (a boot sweep that FAILED must say so — 24STAGE-P5 obligation 9), on the shipped binary.
#
# THE DEFECT: the sweep runs, it refuses an artefact it cannot process, and its error goes nowhere. The
# appliance comes up cleanly, serves a new mission, and nothing anywhere tells the operator that a prior
# mission's plaintext is still sitting under the staging path. That is 24STAGE-P1's outcome reached from the
# other end — not "no sweep" (g-stg-e) but a sweep whose verdict is discarded — and it is docs/04 #1: a report
# about a destruction standing in for the destruction, with the report deleted.
#
# It is the idiom this project has already shipped twice on the irreversible path: `_ = shred()` at
# provision.go:58 and `_ = os.Remove(wrappedPath)` are 24ZERO-P2, and A04 cannot see either of them because it
# scans the justfile, the pre-commit config and scripts/ for the SHELL form. This is the Go form, at the one
# call site that runs unauthenticated at every boot with no operator in the loop.
#
# The guard is written as `serr != nil && false` rather than `_ = ` because `if serr := …; false {` leaves serr
# declared and unused, which is a COMPILE failure, and a compile-fail RED certifies nothing.
#
# EFFECT: scd comes up (correctly) and its log says NOTHING about the artefact the sweep refused -> G-STG-m RED
# on its "the failure must be said" assertion.
set -eu

f="cmd/scd/main.go"
[ -f "${f}" ] || { echo "mutant g-stg-m-fails-silently: ${f} missing" >&2; exit 1; }

n="$(grep -c 'if serr := cryptoshred.Shred(knowledge.StagingHalf(\*provisionStagingDir)); serr != nil {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "mutant g-stg-m-fails-silently: expected exactly one boot-sweep call site in ${f}, found ${n} — the" >&2
    echo "  mutant has ROTTED; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		if serr := cryptoshred.Shred(knowledge.StagingHalf(*provisionStagingDir)); serr != nil {\E#\t\tif serr := cryptoshred.Shred(knowledge.StagingHalf(*provisionStagingDir)); serr != nil \&\& false { // MUTANT g-stg-m-fails-silently: the sweep runs and its verdict is DISCARDED#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-stg-m-fails-silently' "${f}" || { echo "mutant g-stg-m-fails-silently: marker not present" >&2; exit 1; }
if ! grep -qF 'serr != nil && false {' "${f}"; then
    echo "mutant g-stg-m-fails-silently: the report is still reachable — the mutation did not land." >&2
    exit 1
fi

# Over-application, and it is the whole distinction this mutant rests on: THE SWEEP MUST STILL RUN. If the
# call went too, this would be g-stg-e's mutation (nothing sweeps at boot) and the ordinary artefact beside the
# refused one would survive as well — G-STG-m asserts that it does NOT.
if ! grep -qF 'cryptoshred.Shred(knowledge.StagingHalf(*provisionStagingDir))' "${f}"; then
    echo "mutant g-stg-m-fails-silently: over-applied — the sweep itself was removed (that is g-stg-e)" >&2
    exit 1
fi
if grep -qF 'if false && *provisionStagingDir != "" {' "${f}"; then
    echo "mutant g-stg-m-fails-silently: over-applied — the boot seam's guard was disabled (that is g-stg-e)" >&2
    exit 1
fi
if ! grep -qF 'shredHalves = append(shredHalves, knowledge.StagingHalf(*provisionStagingDir))' "${f}"; then
    echo "mutant g-stg-m-fails-silently: over-applied — the fourth half's registration was disturbed" >&2
    exit 1
fi
# The destruction itself is a different unit's code with its own gates and mutants.
if [ -n "$(git diff --name-only HEAD -- services/knowledge/)" ]; then
    echo "mutant g-stg-m-fails-silently: over-applied — services/knowledge was modified" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-m-fails-silently: the mutation's diff against HEAD is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build -tags gate ./cmd/scd/ 2>&1); then
    echo "mutant g-stg-m-fails-silently: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-m-fails-silently applied: the boot sweep's refusal is discarded"
