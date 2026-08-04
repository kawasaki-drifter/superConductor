#!/usr/bin/env sh
# MUTANT for G-STG-p (reaching an object inside the pinned root is not reaching THE object — obligation 11's
# IDENTITY half, CONTRACT.md §12a, OPEN-FINDINGS 24STAGE-P7). HALF THE FIX, and it is the half the prover's
# row asked for by name: *"drop the identity comparison and trust the collected path"*.
#
# THE DEFECT: the destruction keeps the pin and stops proving WHICH object it reached through it. os.Root
# RESOLVES IN-ROOT SYMLINKS ITSELF, so `O_NOFOLLOW` is a NO-OP through the pin (measured by the builder,
# c726748c) — a final component swapped for a link to another in-root artefact is followed happily. The
# wrong object is overwritten, the LINK is unlinked, the Lstat oracle sees an absence, and the sweep reports
# `nil` while the mission plaintext it classified is readable at the name the rename left it under.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: this is the fix as a reader would most plausibly trim it. The pin looks
# like the strong half — it refuses every escape — and `want`/`identityRefusal` reads like belt and braces.
# The builder's own hole H-p7-1 records that G-STG-o measures GREEN with either half deleted, which means
# for one round this half WAS effectively dead code as far as the exam could tell. G-STG-p is what stops
# that being true, and this mutant is what proves G-STG-p can tell.
#
# EFFECT: the in-root final-component swap redirects the overwrite, the victim survives at survivor.txt and
# the sweep returns nil -> G-STG-p RED on its finding arm, with its anti-vacuity control still green.
# G-STG-o is expected to stay GREEN under this mutation and that is the point of the new gate, not a fault
# in the old one (the pin refuses G-STG-o's out-of-root swap on its own).
set -eu

# RE-ANCHORED 2026-08-04 (r61): THE OVER-APPLY SELF-CHECKS ROTTED, NOT THE MUTATION. This script's mutation
# — the destruction's target construction — is untouched by 24SPILL-P19/P22/P23 and still applies exactly.
# What stopped it was the guard-the-diff block below, which asserts that the bounds this mutant must NOT
# disturb are still in place: it named `containmentRefusal(root, p, info)` and the in-walk
# `sc.plaintext = append(sc.plaintext, entry)`, and the census moved both. The checks now name them as they
# now stand.
#
#   ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION.


f="services/knowledge/staging_shred.go"
[ -f "${f}" ] || { echo "mutant g-stg-p-no-identity: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'return shredTarget(destructionTarget{root: root, name: e.rel, display: e.path, want: &e.id})' "${f}")" != "1" ]; then
    echo "mutant g-stg-p-no-identity: the destruction's target construction is not where this mutant expects" >&2
    echo "  it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	return shredTarget(destructionTarget{root: root, name: e.rel, display: e.path, want: &e.id})\E#\treturn shredTarget(destructionTarget{root: root, name: e.rel, display: e.path}) // MUTANT g-stg-p-no-identity: the pin is trusted to have reached THE object#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-stg-p-no-identity' "${f}" || { echo "mutant g-stg-p-no-identity: marker absent" >&2; exit 1; }
if grep -qF 'want: &e.id' "${f}"; then
    echo "mutant g-stg-p-no-identity: the classified identity is still handed to the destruction — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'shredTarget(destructionTarget{root: root, name: e.rel, display: e.path})' "${f}")" != "1" ]; then
    echo "mutant g-stg-p-no-identity: the identity-free target was not installed exactly once" >&2
    exit 1
fi

# Over-application: THE PIN MUST SURVIVE, in the scan and on the destruction's own target. This mutant's
# entire claim is that the pin ALONE is not enough — if the pin went too it would be
# g-stg-o-24stage-p7-as-it-shipped under another name, and it would red G-STG-o instead of G-STG-p.
if ! grep -qF 'pinned, perr := os.OpenRoot(root)' "${f}"; then
    echo "mutant g-stg-p-no-identity: over-applied — the scan's pin was disturbed" >&2
    exit 1
fi
if ! grep -qF 'shredTarget(destructionTarget{root: root,' "${f}"; then
    echo "mutant g-stg-p-no-identity: over-applied — the destruction no longer resolves through the pin" >&2
    exit 1
fi
# identityRefusal itself must stand: what is deleted is the CLAIM being made, not the function. A mutant
# that gutted the function would also silence pruneClassified's own comparison, which G-STG-p does not test.
if ! grep -qF 'func (t destructionTarget) identityRefusal(fi os.FileInfo) error {' services/knowledge/seal_db.go; then
    echo "mutant g-stg-p-no-identity: over-applied — identityRefusal was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if got != e.id {' "${f}"; then
    echo "mutant g-stg-p-no-identity: over-applied — pruneClassified's identity comparison was disturbed" >&2
    exit 1
fi
# ...and the anti-vacuity direction: ordinary artefacts must still be classified and destroyed.
if ! grep -qF 'sc.plaintext = append(sc.plaintext, e)' "${f}"; then
    echo "mutant g-stg-p-no-identity: over-applied — the plaintext set was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-p-no-identity: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation drops exactly the classified identity from the destruction's target:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-p-no-identity: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-p-no-identity applied: the destruction trusts the pin to have reached the right object"
