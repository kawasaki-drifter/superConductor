#!/usr/bin/env sh
# MUTANT for G-STOREn, ARM 3 — THE ROW IS READ AS "THE SYMLINK ROW" AND THE CHECK IS NARROWED TO MATCH.
# OPEN-FINDINGS 24SEC-3 (MED, prover pass 58), builder hole H-24SEC-3-4, gates/STORE/CONTRACT.md.
#
# Third of G-STOREn's three mutants, one per arm. The other two perturb the two ACTS (the presence stat
# and the load-time open); this one perturbs the QUESTION that presence act asks, and it is the only one
# of the three that leaves arms 1 and 2 green.
#
# THE DEFECT: `!info.Mode().IsRegular()` becomes `info.Mode()&os.ModeSymlink != 0`. The store still
# refuses a symlink at a content-addressed name — every word of 24SEC-3's headline measurement is still
# closed, both symlink arms of the gate stay GREEN, and the row that authorised the fix reads as fully
# discharged. What comes back is the DIRECTORY: `os.Lstat` on a directory entry reports Size() well above
# zero (64–96 bytes on APFS), so the size clause does not catch it, and `Available` reports TRUE for an
# artefact `VerifyArtefact` then refuses.
#
# WHY THAT IS A REAL DEFECT AND NOT A TIDY-UP: it is docs/04 #6 — a manifest naming a blob that is not a
# blob reads as loadable — and it breaks 23STORE-F1/F2's *whatever is Available is Openable* at the blob
# level, one level below G-STOREf's blobless-manifest guard. It was the state of the product before
# 24SEC-3 and the builder measured it (REPORT-24SEC-3-builder.md §3: `Available` over a planted directory
# was `true`, and is now `false`). The routing oracle disagreeing with the load-time act is the whole of
# what a presence oracle must never do.
#
# WHY IT IS THE LIKELIEST REGRESSION THIS FIX HAS, and it is a defect a careful engineer ships: 24SEC-3's
# title, its row, its gate and every paragraph of `statBlob`'s doc comment are about SYMLINKS. Narrowing
# a broad check to the case its evidence names looks like precision. It is not: the property is that the
# directory entry at this name must BE the blob, and *not a symlink* is a strictly weaker statement than
# *is a regular file* — it admits directories, sockets and devices, each of which some future provisioning
# accident can leave at a content-addressed path.
#
# WHAT IT MUST NOT RED, and this is the attribution the arm was added to buy: arms 1 and 2 of G-STOREn
# (the symlink is still refused, by the narrowed check, so Available is still false and the load-time open
# still gets O_NOFOLLOW), and every one of the thirteen sibling gates. It reds arm 3's DIRECTORY
# assertions and nothing else. The FIFO assertions in arm 3 also stay green under it, because a fifo
# Lstats as 0 bytes and G-STOREh's size clause refuses it independently — the gate says so in its own
# comment rather than taking credit for it. MEASURED in a clone with -v at the 24SEC-3 acceptance.
set -eu

s="services/inference/ollama_store.go"
[ -f "${s}" ] || { echo "mutant gstoren-narrowed-kind: ${s} missing" >&2; exit 1; }

# Anchored on the SITE first. `if !info.Mode().IsRegular() {` appears once in this file today; anchoring on
# the enclosing function as well is what stops this landing in a future second one.
if [ "$(grep -cF 'func (s *OllamaStore) statBlob(digest string) (os.FileInfo, error) {' "${s}")" != "1" ]; then
    echo "mutant gstoren-narrowed-kind: statBlob is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	if !info.Mode().IsRegular() {' "${s}")" != "1" ]; then
    echo "mutant gstoren-narrowed-kind: the entry-kind refusal is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	info, err := os.Lstat(path)' "${s}")" != "1" ]; then
    echo "mutant gstoren-narrowed-kind: statBlob's link-blind stat is not where this mutant expects it —" >&2
    echo "  this mutant LEAVES it standing on purpose and must know it is there; re-author it" >&2
    exit 1
fi

# `#` as the s/// delimiter, NOT `{}`: both the pattern and the replacement carry an unbalanced `{` (they
# are the head of an if-block), and perl's brace-delimited form counts them. Measured — the `{}` form
# died with "Substitution pattern not terminated", which is at least a LOUD failure; a delimiter the text
# contained silently would be the one that mutates nothing and reports success (docs/04 #3).
perl -0pi -e 's#\Q	if !info.Mode().IsRegular() {\E\n#\tif info.Mode()&os.ModeSymlink != 0 { // MUTANT gstoren-narrowed-kind: 24SEC-3 is the symlink row, so refuse symlinks\n#' "${s}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# statBlob's doc comment states the property this mutation breaks, in the sentence immediately above the
# mutated line — "requiring a REGULAR entry is what turns its answer into the property: the directory
# entry at this name must itself be the blob" — and it survives verbatim. So does the refusal string one
# line below, which still says "a content-addressed name must BE the blob, not point at one" while the
# predicate above it no longer asks that. Nothing below reads a comment.
grep -qF 'MUTANT gstoren-narrowed-kind' "${s}" || {
    echo "mutant gstoren-narrowed-kind: marker absent" >&2; exit 1; }
if grep -qxF '	if !info.Mode().IsRegular() {' "${s}"; then
    echo "mutant gstoren-narrowed-kind: the regular-file refusal SURVIVES — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'info.Mode()&os.ModeSymlink != 0' "${s}")" != "1" ]; then
    echo "mutant gstoren-narrowed-kind: the narrowed refusal was not installed exactly once" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE STAT STAYS LINK-BLIND. If Lstat went too, arms 1 and 2 would red as well and this mutant would
#     say nothing about arm 3 — the exact attribution the arm was added for.
if ! grep -qxF '	info, err := os.Lstat(path)' "${s}"; then
    echo "mutant gstoren-narrowed-kind: over-applied — statBlob's Lstat was disturbed; this mutant" >&2
    echo "  narrows the QUESTION and must leave the ACT alone" >&2
    exit 1
fi
# (b) The load-time half of 24SEC-3, which is arm 1's and arm 2's other witness.
if ! grep -qxF '	f, _, err := artefact.OpenRegularNoFollow(path)' "${s}"; then
    echo "mutant gstoren-narrowed-kind: over-applied — verifyBlob's no-follow open was disturbed" >&2
    exit 1
fi
# (c) G-STOREh's size clause. If it went, the FIFO assertions would red for a reason that is not this
#     mutant's, and G-STOREh would red alongside.
if ! grep -qF 'if err != nil || info.Size() == 0 {' "${s}"; then
    echo "mutant gstoren-narrowed-kind: over-applied — G-STOREh's Size()>0 clause was disturbed" >&2
    exit 1
fi
# (d) 24SEC-2's guards.
if ! grep -qF 'escapes the store'"'"'s blob directory' "${s}"; then
    echo "mutant gstoren-narrowed-kind: over-applied — blobPath's containment refusal (G-STOREk) was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if ! grep -qF 'func validateDigest(digest string) error {' "${s}"; then
    echo "mutant gstoren-narrowed-kind: over-applied — the shape rule (G-STOREl/G-STOREm) was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gstoren-narrowed-kind: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant gstoren-narrowed-kind: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the entry-kind predicate:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstoren-narrowed-kind: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstoren-narrowed-kind applied: only a symlink is refused, so a directory is a blob again"
