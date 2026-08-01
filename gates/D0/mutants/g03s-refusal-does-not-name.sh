#!/usr/bin/env sh
# MUTANT (G0.3s, `buried-refuses` arm — its NAMING assertion) — the closing act still consults the
# detector and still refuses; it just does not say what it refused over. The operator is told there
# is a problem and given nothing to `git show`.
#
# WHY THIS IS A SEPARATE MUTANT FROM g03s-clear-asks-head-only.sh. "Conditioned on the verdict" and
# "names what it acts on" are two perturbable clauses of the same row, and N clauses need N mutants.
# That mutant deletes the conditioning, so the refusal never happens at all; this one leaves the
# conditioning fully intact — the refusal fires, the exit code is right, and only the RENDERING is
# gone. A gate that asserted the exit code alone would be satisfied by this, and the whole content
# of the second clause would be unobserved.
#
# A REAL BUG SOMEONE COULD SHIP. It is the cheapest possible refusal to write, it reads as tidy
# (point the operator at the tool whose job is naming things), and it is wrong for a reason this
# project has already paid for: `exam_residue` had ALREADY rendered sha, subject and mutant name for
# every hit, and the closing act throwing that away is what the row filed. With H-r35-4 — no reason,
# no author, no time recorded anywhere — the output of this act is the only artefact there is, so a
# refusal that names nothing leaves the operator to re-derive the residue set by hand at exactly the
# moment the loop is stopped and they are trying to restart it.
#
# WHICH ARM. `buried-refuses`'s second assertion, and `partial-dismissal-refuses`'s naming assertion
# with it — both observe the SAME clause on the SAME refusal path, so reddening both is one property
# failing in the two places it is asserted, not over-application. The success path's rendering is a
# DIFFERENT call site and is deliberately untouched: `buried-dismissal-records` stays GREEN, which
# is what proves this mutant perturbs the refusal's naming and not the helper it shares.
# Measured one arm at a time: clean-records / head-refuses / head-refuses-even-when-named /
# buried-dismissal-records GREEN; buried-refuses and partial-dismissal-refuses RED, each on its
# naming assertion and not on its exit-code assertion.
#
# Verified against CODE: the refusal's rendering call, exactly one occurrence (the success path
# renders ec_retired, not ec_unnamed).
set -eu

f=scripts/mutants.sh
before='    exam_render_hits "${ec_unnamed}" "           " >&2'
after='    echo "           (residues were found; run --exam-residue to see them)" >&2 # MUTANT g03s-refusal-does-not-name'

n="$(grep -cF 'exam_render_hits "${ec_unnamed}"' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g03s-refusal-does-not-name: expected exactly 1 rendering of the unaccounted residues in" >&2
    echo "                            exam_clear, found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

if grep -qF 'exam_render_hits "${ec_unnamed}"' "${f}"; then
    echo "g03s-refusal-does-not-name: the refusal's rendering survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03s-refusal-does-not-name' "${f}"; then
    echo "g03s-refusal-does-not-name: the anonymous refusal is not present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'exam_render_hits "${ec_retired}"' "${f}"; then
    echo "g03s-refusal-does-not-name: the SUCCESS path's rendering was removed too — this mutant" >&2
    echo "                            must perturb the refusal alone. Re-author this mutant." >&2
    exit 1
fi
exit 0
