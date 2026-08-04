#!/usr/bin/env sh
# MUTANT for G-STG-j (the shred is bounded by INODE, not by PATH — 24STAGE-P4, the CONTAINMENT AXIS).
#
# THE DEFECT, restored exactly as it shipped at 150d7a3: a regular file joins sc.plaintext on the strength of
# being a regular file, and nothing asks how many names it has. Measured by prover pass 39 with os.Link
# instead of os.Symlink — one character in the plant: ShredStagingDir returned <nil>, the operator's file
# OUTSIDE the staging directory was overwritten with random bytes, Gone was (true,<nil>), and
# /v1/operator/zeroize answered 200 {"zeroized":true} over it — on every zeroize AND at every boot,
# unauthenticated.
#
# It is the whole of the row, in four lines, and it is the shape anyone writes: `IsRegular()` is not WRONG
# about a hard link, it is RIGHT, so the classification the 24STAGE-P3 fix installed reads as sufficient.
#
# The comments above the deleted block — which name 24STAGE-P4 and say why the check sits exactly there — are
# left in place ON PURPOSE. A self-check that read them would report success over a shred with no bound at
# all, which is docs/04 #5 and is how the reviewer's own mutant #5 was once fooled.
#
# EFFECT: the operator's file at ../operator/notes.txt is overwritten with random bytes and the Shred reports
# nil -> G-STG-j RED.
# RE-ANCHORED 2026-08-04 (r61) — 24SPILL-P19's CENSUS. containmentRefusal is no longer asked inside the
# walk about a PATH and an os.FileInfo: "are all of this object's names inside this root" is a question
# about the WHOLE tree, so it is asked AFTER the walk, over the collected `regulars`, with the tallied name
# count and the census's own completeness. The signature, the arguments, the indentation and the `break`
# (now a `continue`) all moved. THE MUTATION IS UNCHANGED IN SUBSTANCE: the traversal stops asking how many
# names the bytes have, so the bound is a PATH again — 24STAGE-P4 as it shipped.
#
# `_ = censusComplete` is not decoration. With the block gone, that variable's only reader goes with it and
# the mutation would NOT COMPILE; a mutant that does not build is evidence of nothing.
set -eu

f="services/knowledge/staging_shred.go"
[ -f "${f}" ] || { echo "mutant g-stg-j: ${f} missing" >&2; exit 1; }

anchor='		if refusal := containmentRefusal(root, e, nameCensus[e.id], censusComplete); refusal != nil {'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-stg-j: the containment check at the plaintext append not found — the mutant has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		if refusal := containmentRefusal(root, e, nameCensus[e.id], censusComplete); refusal != nil {\E\n\Q			sc.refusals = append(sc.refusals, refusal)\E\n\Q			continue // NOT plaintext this destruction may touch. See containmentRefusal.\E\n\Q		}\E\n#\t\t_ = censusComplete // MUTANT g-stg-j: 24STAGE-P4 restored — the bound is a PATH again and a second name for these bytes is invisible.\n#' "${f}"

# --- Verification: the deleted thing must be GONE, and nothing else may have moved ---------------------
grep -qF 'MUTANT g-stg-j' "${f}" || { echo "mutant g-stg-j: marker not present after mutation" >&2; exit 1; }
# A DELETION mutant, so it carries the post-check H-p3-7 asks for: a deletion that did not happen looks
# exactly like one that did, and that is how g-reopen-d rotted SILENTLY for a whole round.
if grep -qF 'containmentRefusal(root, e, nameCensus' "${f}"; then
    echo "mutant g-stg-j: the containment check SURVIVES — the mutation did not land." >&2
    exit 1
fi
# ...and the APPEND it used to guard must still be there, or this mutant reds the gate by shredding NOTHING
# rather than by shredding through a hard link. It is the mutation's own subject line, not another gate's.
if [ "$(grep -cF 'sc.plaintext = append(sc.plaintext, e)' "${f}")" != "1" ]; then
    echo "mutant g-stg-j: the plaintext append is not present exactly once — the mutation over-applied." >&2
    exit 1
fi
# GUARD THE DIFF, not the content of neighbouring lines (the rot class the builder diagnosed at
# REPORT-24STAGE-P4-24SWEEP-P3-builder.md §4, and it is right): four lines removed, one added, nothing else
# in this file touched. Anchored on HEAD, so it moves with the product and pins no defect.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "4" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-j: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation REMOVES exactly the four-line containment block and ADDS one marker comment:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

# --- SITE 2: the DESTRUCTION stops asking how many names the object has (obligation 12, 24STAGE-P6) -----
#
# RE-AUTHORED 2026-07-30 (24STAGE-P6 acceptance, reviewer's, and it is not a repair of a broken mutant — a
# SECOND SITE arrived). This mutant was one deletion and it MEASURED GREEN at a61d5b2, correctly: obligation 12
# re-decides the link count on the OPEN DESCRIPTOR, so a hard link handed to shredFile by an unbounded
# traversal is refused there instead. THE LAW (REVIEW-24STAGE-P5-accept.md §2): a mutant that removes only PART
# of a multi-decision fix MEASURES GREEN — the other decisions contain it. The builder measured which one holds
# this arm and handed the table over (REPORT-24STAGE-P6-builder.md §4): D3, the link count on the descriptor.
#
# THE DEFECT AT THIS SITE, and it is the shape anyone writes: descriptorRefusal asks whether the object it
# opened is a REGULAR FILE — which is exactly right and exactly what 24STAGE-P3 asked for — and stops there.
# `IsRegular()` is not wrong about a hard link; it is RIGHT about it, which is the whole reason 24STAGE-P4 was
# a HIGH. The prose above the function still explains at length why O_NOFOLLOW cannot replace this check; it is
# left standing ON PURPOSE (docs/04 #5), because a self-check that read it would certify a destruction with no
# containment bound at all.
s="services/knowledge/seal_db.go"
[ -f "${s}" ] || { echo "mutant g-stg-j: ${s} missing" >&2; exit 1; }

anchor2='	names, ok := hardLinkCount(fi)'
if ! grep -qxF "${anchor2}" "${s}"; then
    echo "mutant g-stg-j: descriptorRefusal's link count is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	names, ok := hardLinkCount(fi)\E\n.*?\Qdirectory the product owns", path, names)\E\n\Q	}\E\n#\t// MUTANT g-stg-j: the descriptor is checked for being a REGULAR FILE and nothing else — 24STAGE-P4 at the destruction.\n#s' "${s}"

grep -qF 'MUTANT g-stg-j' "${s}" || { echo "mutant g-stg-j: marker not present in ${s}" >&2; exit 1; }
# The DELETION post-check (H-p3-7): the count must be GONE from this function. An exact-line check and not a
# count of the string, because staging_shred.go has its own `names, ok := hardLinkCount(info)` for the
# traversal — a count guard over a recurring idiom is the rot class REPORT-24STAGE-P6-builder.md §4 diagnosed.
if grep -qxF "${anchor2}" "${s}"; then
    echo "mutant g-stg-j: descriptorRefusal's link count SURVIVES — the mutation did not land." >&2
    exit 1
fi
if grep -qF 'is a regular file with %d names (hard links)' "${s}"; then
    echo "mutant g-stg-j: the descriptor's multiple-names refusal SURVIVES — the mutation did not land." >&2
    exit 1
fi
# Over-application, both directions. The entry-TYPE half of descriptorRefusal must remain (or the mutant reds
# by refusing nothing at all, which is a different gate's subject), and so must the refusal's early RETURN
# before the unlink (that one is g-stg-l-the-refused-artefact-is-unlinked-anyway's).
grep -qF 'if !fi.Mode().IsRegular() {' "${s}" ||
    { echo "mutant g-stg-j: over-applied — descriptorRefusal's entry-type check was disturbed" >&2; exit 1; }
grep -qF 'if refusal := descriptorRefusal(t.display, fi); refusal != nil {' "${s}" ||
    { echo "mutant g-stg-j: over-applied — shredFile no longer consults descriptorRefusal at all" >&2; exit 1; }
grep -qF 'if refusal := overwriteInfeasible(t.display, fi); refusal != nil {' "${s}" ||
    { echo "mutant g-stg-j: over-applied — the feasibility refusal (G-STG-l) was disturbed" >&2; exit 1; }
# GUARD THE DIFF for this file by ADDED lines only, and deliberately: the deleted block is two multi-line
# error MESSAGES, and pinning their line count pins prose that any contract amendment may reword — the guard
# would then accuse the fix (REPORT-24STAGE-P4-24SWEEP-P3-builder.md §4). The exact-line deletion checks above
# are what prove the mutation landed.
as="$(git diff -U0 HEAD -- "${s}" | grep -c '^+[^+]' || true)"
if [ "${as}" != "1" ]; then
    echo "mutant g-stg-j: the descriptor mutation ADDED ${as} lines, not the single marker comment:" >&2
    git diff -U0 HEAD -- "${s}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-j: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-j applied: neither the traversal nor the destruction asks how many names the bytes have"
