#!/usr/bin/env sh
# MUTANT for G-PT-k's ANTI-VACUITY ARM (24STAGE-P6 — the bound may not be bought by refusing the ordinary
# case), and it is the mutant that keeps the other three honest.
#
# THE DEFECT: one character. `names > 1` becomes `names >= 1`, and every regular file on earth has at least one
# name, so the destruction refuses EVERYTHING — including the mission's own corpus at the exact paths the
# product itself constructs. Every containment property the other three mutants certify is then satisfied for
# free, because a destruction that destroys nothing never reaches outside anything.
#
# IT IS THE WORSE FAILURE, not the cautious one, and docs/00 §3 says so: an appliance that cannot complete a
# zeroize is 24STAGE-P1 with a better excuse. `provision_ingest.go:74` shreds a prior run's COMPLETE ingested
# corpus at the start of EVERY ingest, so this bricks the ingest path fail-closed and leaves the plaintext
# exactly where it was; `cmd/scd/main.go` runs the same helper at boot. An off-by-one in a comparison against a
# link count is also precisely the kind of edit a later round makes while "tightening" a bound.
#
# EFFECT: ShredCorpusFile refuses an in-bound corpus and all four of its sidecars -> G-PT-k RED (the
# anti-vacuity control), while the three containment arms would all still pass.
set -eu

s="services/knowledge/seal_db.go"
[ -f "${s}" ] || { echo "mutant g-pt-k-refuses-all: ${s} missing" >&2; exit 1; }

anchor='	if names > 1 {'
if [ "$(grep -cxF "${anchor}" "${s}")" != "1" ]; then
    echo "mutant g-pt-k-refuses-all: descriptorRefusal's link-count comparison is not where this mutant expects" >&2
    echo "  it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if names > 1 {\E#\tif names >= 1 { // MUTANT g-pt-k-refuses-all: off by one, so every artefact has too many names#' "${s}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qxF '	if names >= 1 { // MUTANT g-pt-k-refuses-all: off by one, so every artefact has too many names' "${s}" ||
    { echo "mutant g-pt-k-refuses-all: the mutated comparison is not in the source — the mutation did not land" >&2; exit 1; }
if grep -qxF "${anchor}" "${s}"; then
    echo "mutant g-pt-k-refuses-all: the original comparison SURVIVES — the mutation did not land." >&2
    exit 1
fi
# The refusal must still be the one this comparison guards, and it must still RETURN — otherwise the mutant
# stops being "it refuses everything" and becomes some other branch's subject.
grep -qF 'is a regular file with %d names (hard links)' "${s}" ||
    { echo "mutant g-pt-k-refuses-all: over-applied — the refusal itself was disturbed" >&2; exit 1; }
grep -qF 'names, ok := hardLinkCount(fi)' "${s}" ||
    { echo "mutant g-pt-k-refuses-all: over-applied — the link count read was disturbed" >&2; exit 1; }
grep -qxF 'const destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK' services/knowledge/staging_links_unix.go ||
    { echo "mutant g-pt-k-refuses-all: over-applied — obligation 11's open flags were disturbed" >&2; exit 1; }

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-pt-k-refuses-all: the mutation's diff against HEAD is -${removed}/+${added} lines; it must be" >&2
    echo "  exactly the one comparison:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-pt-k-refuses-all: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-pt-k-refuses-all applied: every artefact has too many names, so nothing is ever destroyed"
