#!/usr/bin/env sh
# MUTANT for G1.2j's BOTH-HALF ARM (read containment must not be bought by making the runner useless).
# The job's own corpus stops being readable.
#
# THE DEFECT: the cheapest green available for 24SBOX-P1 is to scope `file-read*` so tightly that the
# analysis job cannot read the corpus it was pointed at. The sandbox then contains everything, every denial
# arm passes, and the COMPUTE verb is dead — a runner contained by being useless. `gates/L1.2/CONTRACT.md`
# calls that out and G1.2c is the unit-level guard; this mutant is what proves G1.2j carries the LOCAL one,
# so that the finding arms above it are not passing vacuously.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: `corpusDir` is passed in by the caller and is the ONE path a job is
# supposed to read. Dropping its allowance is a plausible one-line tightening by someone closing 24SBOX-P1
# — the profile still reads the interpreter's trees and its own scratch, so the interpreter still BOOTS and
# the job still runs; it just silently cannot open the operator's corpus. Nothing else in the unit observes
# that: G1.2a/b/d/e/f/h probe network, writes, timeouts, RSS and tracebacks, none of which need the corpus.
#
# RUN ON THE BOX: sh scripts/mutants.sh --apply-live gates/L1.2   (G1.2j is //go:build livegate)
#
# EFFECT: the probe's corpusDir target comes back DENIED -> G1.2j RED on its BOTH-HALF ARM, with every
# denial arm still passing (which is exactly the shape this mutant exists to make impossible to ship).
set -eu

f="services/sandbox/sandbox.go"
[ -f "${f}" ] || { echo "mutant g12j-scope-to-nothing: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'addBothSpellings(&reads, corpusDir)' "${f}")" != "1" ]; then
    echo "mutant g12j-scope-to-nothing: the corpusDir read allowance is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	addBothSpellings(&reads, corpusDir)\E#\t_ = corpusDir // MUTANT g12j-scope-to-nothing: the job cannot read the corpus it was pointed at#' "${f}"

# --- Verify against CODE -------------------------------------------------------------------------------
grep -qF 'MUTANT g12j-scope-to-nothing' "${f}" || { echo "mutant g12j-scope-to-nothing: marker absent" >&2; exit 1; }
if grep -qF 'addBothSpellings(&reads, corpusDir)' "${f}"; then
    echo "mutant g12j-scope-to-nothing: the corpus read allowance SURVIVES — the mutation did not land" >&2
    exit 1
fi

# Over-application: everything else must stand, or this stops being the both-half mutant. In particular the
# scratch read must survive — if BOTH allowed arms failed, the gate would still red, but it would no longer
# distinguish "over-tightened by one path" from "reads nothing at all", and the second is not shippable.
if ! grep -qF 'addBothSpellings(&reads, scratchDir)' "${f}"; then
    echo "mutant g12j-scope-to-nothing: over-applied — the scratchDir read allowance was disturbed" >&2
    exit 1
fi
if ! grep -qF 'addBothSpellings(&reads, workDir)' "${f}"; then
    echo "mutant g12j-scope-to-nothing: over-applied — the script's own dir was disturbed, so the job cannot" >&2
    echo "  be READ in order to be run and the failure would be a silent SIGABRT, not a denial" >&2
    exit 1
fi
if ! grep -qF 'for _, p := range interpreterSystemRoots {' "${f}"; then
    echo "mutant g12j-scope-to-nothing: over-applied — the interpreter's system roots were disturbed" >&2
    exit 1
fi
if ! grep -qF 'addBothSpellings(&writes, scratchDir)' "${f}"; then
    echo "mutant g12j-scope-to-nothing: over-applied — the writable set was disturbed, and the probe WRITES" >&2
    echo "  its report to scratch; without it the gate reds for having no report at all" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, in this file only.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g12j-scope-to-nothing: the mutation's diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation replaces exactly the corpusDir read allowance:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/sandbox/ 2>&1); then
    echo "mutant g12j-scope-to-nothing: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g12j-scope-to-nothing applied: the sandboxed job can no longer read its own corpus"
