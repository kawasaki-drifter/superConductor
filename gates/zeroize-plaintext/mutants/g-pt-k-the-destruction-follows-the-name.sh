#!/usr/bin/env sh
# MUTANT for G-PT-k (THE BOUND BELONGS TO THE DESTRUCTION — 24STAGE-P6, obligation 11).
#
# THE DEFECT, restored exactly as it shipped for the whole life of the product up to a61d5b2: the destruction
# opens the artefact `os.OpenFile(path, os.O_WRONLY, 0)` and open(2) FOLLOWS A SYMLINK. It is one flag, and
# there is nothing else on this path — ShredCorpusFile performs no traversal, so none of the five containment
# bounds in scanStagingDir is anywhere near it.
#
# Measured by prover pass 41 at four fixed, predictable names under the operator-supplied staging path
# (corpus.db.staging, the -wal SIDECAR, corpus.db, and a hard link): every one returned <nil> with the
# operator's file OUTSIDE the staging directory overwritten with crypto/rand and then unlinked. And end to end
# on the shipped binary: POST /v1/provision/ingest answered HTTP 422 "ingest refused (fail-closed): … nothing
# written" while their file went from 64 canaries to 1984 bytes of crypto/rand.
#
# THE PARAGRAPHS EXPLAINING WHY O_NOFOLLOW IS OBLIGATION 11 — including the ELOOP measurement and the
# dangling-link case — ARE LEFT STANDING ON PURPOSE (docs/04 #5). A self-check that read them would certify a
# destruction that follows links straight out of the appliance's own scope, and the reviewer's mutant #5 was
# once fooled by exactly that.
#
# O_NONBLOCK is left in place: this mutant is about FOLLOWING. g-pt-k-the-destruction-blocks-on-a-pipe removes
# the other flag, and the two are separate because the two flags answer different obligations.
#
# EFFECT: the operator's file outside the staging dir is overwritten with crypto/rand and the call reports nil
# -> G-PT-k RED (the symlink arm and the sidecar arm both).
set -eu

g="services/knowledge/staging_links_unix.go"
[ -f "${g}" ] || { echo "mutant g-pt-k-follows: ${g} missing" >&2; exit 1; }

anchor='const destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK'
if ! grep -qxF "${anchor}" "${g}"; then
    echo "mutant g-pt-k-follows: the destruction's open flags are not where this mutant expects them — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Qconst destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK\E#const destructionOpenFlags = syscall.O_NONBLOCK // MUTANT g-pt-k-follows: the destruction FOLLOWS the name#' "${g}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qxF 'const destructionOpenFlags = syscall.O_NONBLOCK // MUTANT g-pt-k-follows: the destruction FOLLOWS the name' "${g}" ||
    { echo "mutant g-pt-k-follows: the mutated flags line is not in the source — the mutation did not land" >&2; exit 1; }
# The DELETION post-check (H-p3-7), as an exact-line check and NOT a count of `syscall.O_NOFOLLOW`: that string
# also occurs in the prose above the constant, and a count guard on a string that recurs is the rot class
# REPORT-24STAGE-P6-builder.md §4 diagnosed in another of this reviewer's mutants.
if grep -qxF "${anchor}" "${g}"; then
    echo "mutant g-pt-k-follows: the O_NOFOLLOW flag SURVIVES — the mutation did not land." >&2
    exit 1
fi

# Over-application, and each of these is a different mutant's subject. If any went too, this one stops
# certifying obligation 11 and starts certifying whatever it broke instead.
s="services/knowledge/seal_db.go"
grep -qF 'f, err := os.OpenFile(path, os.O_WRONLY|destructionOpenFlags, 0)' "${s}" ||
    { echo "mutant g-pt-k-follows: over-applied — the destruction's open itself was disturbed" >&2; exit 1; }
grep -qF 'names, ok := hardLinkCount(fi)' "${s}" ||
    { echo "mutant g-pt-k-follows: over-applied — descriptorRefusal's link count (obligation 12) was disturbed" >&2; exit 1; }
grep -qF 'case openRefusedALink(err):' "${s}" ||
    { echo "mutant g-pt-k-follows: over-applied — shredFile's link-refusal branch was disturbed" >&2; exit 1; }

# GUARD THE DIFF: one line out, one in, in one file, nothing else in the tree. Anchored on HEAD so it moves
# with the product and pins no defect (REPORT-24STAGE-P4-24SWEEP-P3-builder.md §4).
d="$(git diff -U0 HEAD -- "${g}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-pt-k-follows: the mutation's diff against HEAD is -${removed}/+${added} lines; it must be" >&2
    echo "  exactly the one destructionOpenFlags line:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-pt-k-follows: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-pt-k-follows applied: the destruction's open follows a symlink out of the appliance's scope"
