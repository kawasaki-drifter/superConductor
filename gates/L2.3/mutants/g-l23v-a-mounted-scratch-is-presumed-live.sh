#!/usr/bin/env sh
# MUTANT for G-L23v's ANTI-VACUITY half (the genuine orphan is released by the SAME call), and it is the
# CHEAPEST WRONG FIX for 24SWEEP-P3 — which is why it is the mutant that matters most in this pair.
#
# THE DEFECT: liveness inferred from MOUNTEDNESS. "A mounted volume might be in use, so leave it alone" is one
# `if`, it passes the finding's own half for free (the live scratch is mounted, so it survives), and it reads as
# caution. It is a second proxy standing in for the same lifetime property the volume NAME was standing in for —
# the whole diagnosis of 24SWEEP-P3 — and it undoes 24SWEEP-P1 and 24SWEEP-P2 in the same stroke: an orphan of a
# crashed predecessor is normally MOUNTED (the crash left it exactly as the mission had it), so the sweep now
# declines precisely the class it exists for, silently, at every boot.
#
# MEASURED COST OF A SWEEP THAT CANNOT SEE ITS SUBJECT, four prover passes: 345 -> 363 -> 372 -> 375 attached
# ram:// devices holding prior missions' decrypted plaintext, one sampled and remounted UNPRIVILEGED with the
# mission canary recovered verbatim by `strings`.
#
# WHY NO OTHER GATE CATCHES IT: G-L23t's orphan is attached and NOT mounted, so it is released here too and
# G-L23t stays green; G-L23u's subject is a foreign-named device, untouched. Only G-L23v holds the volume name
# and the RAM backing constant across a live scratch and a dead one and asks the sweep to tell them apart.
#
# EFFECT: the fixture's genuine orphan — mounted, `sc-`-named, nothing using it — is left attached and reported
# released by nothing -> G-L23v RED on the anti-vacuity assertion.
set -eu

f="services/knowledge/scratch_sweep_darwin.go"
[ -f "${f}" ] || { echo "mutant g-l23v: ${f} missing" >&2; exit 1; }

anchor='	for _, img := range images {'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-l23v-mounted: the sweep's device loop not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	for _, img := range images {\E#\tfor _, img := range images {\n\t\tif img.mountPoint != "" { // MUTANT g-l23v-mounted: liveness inferred from MOUNTEDNESS — a second proxy for the same lifetime question\n\t\t\tcontinue\n\t\t}#' "${f}"

# --- Verification, against CODE and by COUNT ------------------------------------------------------------
grep -qF 'MUTANT g-l23v-mounted' "${f}" || { echo "mutant g-l23v-mounted: marker not present after mutation" >&2; exit 1; }
# The inserted line is counted WITH its marker. Counting the bare idiom `if img.mountPoint != "" {` was this
# script's first form and it was WRONG: `released()` already contains that exact line, so the count was 2 and
# the mutant reported "the mutation did not land" over a mutation that HAD landed — a false accusation against
# its own mutation, in the verification half. The runner caught it (FAILED TO APPLY, reviewer error, recorded in
# REVIEW-24STAGE-P4-24SWEEP-P3-accept.md). A count is only evidence if the thing counted occurs nowhere else.
if [ "$(grep -cF 'if img.mountPoint != "" { // MUTANT g-l23v-mounted' "${f}")" != "1" ]; then
    echo "mutant g-l23v-mounted: the mounted-is-live filter is not in the sweep exactly once — the mutation did not land." >&2
    exit 1
fi
# ...and the sweep's own loop must still be there to have been filtered.
if [ "$(grep -cxF '	for _, img := range images {' "${f}")" != "1" ]; then
    echo "mutant g-l23v-mounted: the sweep's device loop is not present exactly once — the mutation over-applied." >&2
    exit 1
fi
# GUARD THE DIFF: a pure three-line insertion, nothing removed, nothing else in this file touched. This is the
# form that does not rot when the release verb or the ownership test legitimately changes.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ] || [ "${added}" != "3" ]; then
    echo "mutant g-l23v-mounted: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation INSERTS exactly three lines and removes none:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- services/knowledge/ramscratch_darwin.go; then
    echo "mutant g-l23v-mounted: over-applied — services/knowledge/ramscratch_darwin.go is modified relative to HEAD." >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-l23v-mounted: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-l23v-mounted applied: every mounted mission scratch is presumed live, so the orphan class is skipped"
