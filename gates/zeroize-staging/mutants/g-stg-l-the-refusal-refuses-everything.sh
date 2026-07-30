#!/usr/bin/env sh
# MUTANT for G-STG-l's ANTI-VACUITY CONTROL (a large but legitimate artefact is still destroyed and reported
# clean — 24STAGE-P5). The builder's defect class 4: "a bound achieved by never destroying".
#
# THE DEFECT: every non-empty artefact is unprocessable. The refusal is real, the message is honest, the
# artefact is left exactly where it is and named in the report — and the appliance can now never complete a
# zeroize. This is the direction in which a fix for this row goes wrong: the cheapest way to make an
# unbounded overwrite impossible is to stop overwriting, and every assertion about cost and every assertion
# about not-unlinking-what-was-not-overwritten is satisfied by it.
#
# It is the worse version of the finding rather than a cautious one, and the row it would resurrect is
# 24STAGE-P1 with a reason attached: a multi-gigabyte corpus is the ORDINARY case on this box (docs/00 §1 is
# 64 GB, docs/01 §1 a ~18-20 GB resident model) and provision_ingest.go:74 shreds a prior run's COMPLETE
# ingested corpus at the start of EVERY ingest — so this also bricks the ingest path, which is the other half
# of why the anti-vacuity clause is in the contract (CONTRACT.md §9).
#
# THE POINT OF THIS MUTANT is that the finding's own half — an unprocessable artefact is refused — is
# satisfied MORE strongly by the defect than by the fix. A gate that only asserted the refusal would be green
# here, and this project has shipped a check whose too-strong direction was never observed.
#
# EFFECT: the 512 MiB legitimate corpus is refused and left readable -> G-STG-l RED on its control subtest.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-stg-l-refuses-everything: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if need := fi.Size() - allocated; need > available {' "${f}")" != "1" ]; then
    echo "mutant g-stg-l-refuses-everything: the feasibility condition is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if need := fi.Size() - allocated; need > available {\E#\tif need := fi.Size() - allocated; true { // MUTANT g-stg-l-refuses-everything: nothing can be processed#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-stg-l-refuses-everything' "${f}" || { echo "mutant g-stg-l-refuses-everything: marker not present" >&2; exit 1; }
if grep -qF 'need > available {' "${f}"; then
    echo "mutant g-stg-l-refuses-everything: the volume comparison SURVIVES — the mutation did not land." >&2
    exit 1
fi

# Over-application: the refusal must still RETURN BEFORE THE UNLINK (that is g-stg-l-unlinked-anyway's
# subject), and the bounded window must be untouched — otherwise this mutant reds the gate on the finding's
# own arm rather than on the control, and certifies the wrong direction.
if ! grep -qF 'return refusal' "${f}"; then
    echo "mutant g-stg-l-refuses-everything: over-applied — the refusal's early return was disturbed" >&2
    exit 1
fi
if ! grep -qF 'window := int64(shredWindowBytes)' "${f}"; then
    echo "mutant g-stg-l-refuses-everything: over-applied — the bounded window (G-PT-j) was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-stg-l-refuses-everything: the mutation's diff against HEAD is -${removed}/+${added} lines;" >&2
    echo "  the intended mutation replaces exactly the feasibility condition:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-l-refuses-everything: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-l-refuses-everything applied: every non-empty artefact is now unprocessable"
