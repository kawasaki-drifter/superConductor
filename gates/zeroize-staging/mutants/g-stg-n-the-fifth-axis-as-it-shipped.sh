#!/usr/bin/env sh
# MUTANT for G-STG-n (the bound is a FILESYSTEM, not a directory tree — 24STAGE-P5 obligation 10, the fifth
# rotation of one diagnosis). THE DEFECT AS IT SHIPPED, and it needs no adversary.
#
# THE DEFECT: nothing asks which filesystem an entry is on. An operator mounts a volume — a DMG, a network
# share, a Time Machine disk, an external drive — anywhere under the path they gave the appliance. The mount
# point is an ORDINARY DIRECTORY, so filepath.Walk descends into it; the files on it are regular files, so
# §6's IsRegular is RIGHT about them; they have exactly one name, so §7's link count is right too; and
# withinDir is lexical, so it agrees. Every bound this file had said CONTAINED.
#
# MEASURED, unprivileged, no sudo, with the 24STAGE-P4 fix in place (builder hole H-p4-7, re-measured by the
# reviewer while authoring the gate): staging root dev=16777230, the operator's file on a mounted RAM volume
# dev=16777251 nlink=1 IsRegular=true — ShredStagingDir returned <nil>, stagingPlaintextGone answered
# (true,<nil>), and the file was OVERWRITTEN WITH RANDOM BYTES AND UNLINKED. /v1/operator/zeroize answers
# 200 {"zeroized":true} over a whole other volume it has just destroyed, on every zeroize AND at every boot,
# unauthenticated, with no operator in the loop.
#
# EFFECT: the operator's file on the mounted volume is destroyed and the sweep reports the staging dir clean
# -> G-STG-n RED.
set -eu

# RE-ANCHORED 2026-08-04 (r61): THE OVER-APPLY SELF-CHECK ROTTED, NOT THE MUTATION. This script's mutation
# — the filesystem bound (24STAGE-P5's fifth axis) — is untouched by 24SPILL-P19/P22/P23 and still applies
# exactly. What stopped it was the guard-the-diff block below, which asserts that the OTHER bounds this
# mutant must not disturb are still in place: it named `containmentRefusal(root, p, info)` and the in-walk
# `sc.plaintext = append(sc.plaintext, entry)`, and 24SPILL-P19's census moved both out of the walk. The
# checks now name them as they now stand — the bound they guard is the same one.
#
#   ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION.


f="services/knowledge/staging_shred.go"
[ -f "${f}" ] || { echo "mutant g-stg-n-as-shipped: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if refusal := filesystemRefusal(root, p, info, rootDev); refusal != nil {' "${f}")" != "1" ]; then
    echo "mutant g-stg-n-as-shipped: the filesystem bound is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		if p != root {\E#\t\tif false \&\& p != root { // MUTANT g-stg-n-as-shipped: nothing asks which FILESYSTEM the bytes are on#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-stg-n-as-shipped' "${f}" || { echo "mutant g-stg-n-as-shipped: marker not present" >&2; exit 1; }
if ! grep -qF 'if false && p != root {' "${f}"; then
    echo "mutant g-stg-n-as-shipped: the filesystem bound is still reachable — the mutation did not land." >&2
    exit 1
fi
if [ "$(grep -c 'if false &&' "${f}")" -ne 1 ]; then
    echo "mutant g-stg-n-as-shipped: the guard was applied more than once — over-applied" >&2
    exit 1
fi

# Over-application: the OTHER two axes must be untouched, because this gate's fixture is deliberately built to
# satisfy both — a regular file with exactly ONE name — and a mutant that also disabled them would red
# G-STG-n for a reason it did not name (and would red G-STG-j and G-STG-k as well).
if ! grep -qF 'if refusal := containmentRefusal(root, e, nameCensus[e.id], censusComplete); refusal != nil {' "${f}"; then
    echo "mutant g-stg-n-as-shipped: over-applied — the link-count bound (24STAGE-P4) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'case info.Mode().IsRegular():' "${f}"; then
    echo "mutant g-stg-n-as-shipped: over-applied — the entry-type classification (24STAGE-P3) was disturbed" >&2
    exit 1
fi
# ...and the anti-vacuity direction: the ordinary corpus in the staging ROOT must still be shredded, which
# means the walk and the plaintext set are untouched.
if ! grep -qF 'sc.plaintext = append(sc.plaintext, e)' "${f}"; then
    echo "mutant g-stg-n-as-shipped: over-applied — the plaintext set was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-n-as-shipped: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation disables exactly the per-entry filesystem check:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-n-as-shipped: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-n-as-shipped applied: the destruction spans filesystems again"
