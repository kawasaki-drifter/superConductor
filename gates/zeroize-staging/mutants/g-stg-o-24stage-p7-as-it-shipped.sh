#!/usr/bin/env sh
# MUTANT for G-STG-o (the object the destruction WRITES must be the object the traversal CLASSIFIED —
# obligation 11, CONTRACT.md §12, OPEN-FINDINGS 24STAGE-P7). THE DEFECT AS IT SHIPPED: the destruction loop
# hands `shredFile` the pathname the walk assembled, and nothing else.
#
# THE DEFECT: `O_NOFOLLOW` constrains ONLY THE FINAL COMPONENT of a pathname. Every intermediate directory is
# re-resolved by the kernel at open(2) time, so a directory swapped ANYWHERE above a collected artefact points
# the same name at somewhere else entirely — and `descriptorRefusal` never asks whether the descriptor is the
# object the traversal admitted, only *is it regular* and *has it one name*, both of which the operator's own
# file answers perfectly.
#
# MEASURED by the prover (pass 42, HEAD 2b80fce, with all six earlier rotations of the containment fix green):
# the operator's 69,206,067-byte file OUTSIDE the staging root overwritten with crypto/rand — observed IN
# FLIGHT — then unlinked, with cryptoshred.Shred returning <nil> and StagingHalf.Gone() returning
# (true, <nil>), while the refusal the operator reads says verbatim "it was NOT followed (whatever is at the
# far end is untouched)".
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is one struct literal collapsing back to the call that shipped for
# four rounds of this unit — `shredTarget(destructionTarget{name: e.path, display: e.path})` is exactly what
# `shredFile(path)` still constructs at seal_db.go:114 for the five un-traversed call sites, so the mutation
# is a caller written the way every other caller in the file is written.
#
# BOTH HALVES AT ONCE, and that is deliberate rather than lazy: the builder's own hole H-p7-1 records that
# G-STG-o measures GREEN with EITHER half deleted, and this reviewer re-measured it (REVIEW §3). This mutant
# is therefore the ONE mutation that reds G-STG-o, and the two single-half mutations are gated separately by
# G-STG-p and G-STG-q — a gate is not certified by a mutant that reds it for half a reason.
#
# EFFECT: the swapped intermediate component redirects the open, the operator's file outside the staging root
# is overwritten and unlinked -> G-STG-o RED on its first arm, with the anti-vacuity control still green.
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
[ -f "${f}" ] || { echo "mutant g-stg-o-as-shipped: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'return shredTarget(destructionTarget{root: root, name: e.rel, display: e.path, want: &e.id})' "${f}")" != "1" ]; then
    echo "mutant g-stg-o-as-shipped: the destruction's target construction is not where this mutant expects" >&2
    echo "  it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	return shredTarget(destructionTarget{root: root, name: e.rel, display: e.path, want: &e.id})\E#\treturn shredTarget(destructionTarget{name: e.path, display: e.path}) // MUTANT g-stg-o-as-shipped: destroy whatever the collected PATHNAME resolves to now#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-stg-o-as-shipped' "${f}" || { echo "mutant g-stg-o-as-shipped: marker absent" >&2; exit 1; }
if grep -qF 'destructionTarget{root: root, name: e.rel' "${f}"; then
    echo "mutant g-stg-o-as-shipped: the pin is still routed to the destruction — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'shredTarget(destructionTarget{name: e.path, display: e.path})' "${f}")" != "1" ]; then
    echo "mutant g-stg-o-as-shipped: the pathname-only target was not installed exactly once" >&2
    exit 1
fi
# The identity must be UNCONSULTED for this artefact: `want` is what identityRefusal keys on, so a literal
# that still carried it would refuse and the operator's file would survive for the wrong reason.
if grep -qF 'want: &e.id' "${f}"; then
    echo "mutant g-stg-o-as-shipped: the classified identity is still handed to the destruction" >&2
    exit 1
fi

# Over-application, in both directions:
#  - the PIN ITSELF must still be taken, because sc.root is what pruneClassified and the mutated loop's
#    siblings use; a mutant that removed os.OpenRoot would red four other gates and name none of them.
if ! grep -qF 'pinned, perr := os.OpenRoot(root)' "${f}"; then
    echo "mutant g-stg-o-as-shipped: over-applied — the scan's pin was disturbed" >&2
    exit 1
fi
#  - the five earlier containment bounds must be untouched, because G-STG-o's fixture is built to SATISFY
#    every one of them (a regular file, one name, one filesystem, inside the root) and a mutant that also
#    disabled any of them would red G-STG-g/h/j/n instead.
if ! grep -qF 'if refusal := containmentRefusal(root, e, nameCensus[e.id], censusComplete); refusal != nil {' "${f}"; then
    echo "mutant g-stg-o-as-shipped: over-applied — the link-count bound (24STAGE-P4) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if refusal := filesystemRefusal(root, p, info, rootDev); refusal != nil {' "${f}"; then
    echo "mutant g-stg-o-as-shipped: over-applied — the filesystem bound (24STAGE-P5) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'case info.Mode().IsRegular():' "${f}"; then
    echo "mutant g-stg-o-as-shipped: over-applied — the entry-type classification (24STAGE-P3) was disturbed" >&2
    exit 1
fi
#  - and the anti-vacuity direction: an ordinary artefact must still be collected and destroyed, so the
#    plaintext set and the destruction loop must both survive.
if ! grep -qF 'sc.plaintext = append(sc.plaintext, e)' "${f}"; then
    echo "mutant g-stg-o-as-shipped: over-applied — the plaintext set was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if err := shredClassified(sc.root, e); err != nil {' "${f}"; then
    echo "mutant g-stg-o-as-shipped: over-applied — the destruction loop was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file and nothing in any other product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-o-as-shipped: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the destruction's target construction:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-o-as-shipped: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-o-as-shipped applied: the destruction names its object by a pathname again"
