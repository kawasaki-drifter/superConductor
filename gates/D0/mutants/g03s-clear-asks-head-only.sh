#!/usr/bin/env sh
# MUTANT (G0.3s, `buried-refuses` arm) — `exam_clear` decides on HEAD's subject again. The detector
# is never consulted; the conditioning is replaced by the answer it would have given for a clean
# repository, so every branch below it stays present and stays unreachable.
#
# THE DEFECT IT RESTORES — this is `24RUN-P13` itself, verbatim. `exam_clear` used to decide by
# reading `git log -1 --format=%s`: HEAD's subject, ONE COMMIT WIDE, while `exam_residue` computed
# the answer over the whole bounded range eighty lines above it in the same file and was not called.
# The refusal guarded the state a bare `git log --oneline -1` already reveals and stood down for the
# state `git status` cannot see, which is the only state the detector exists for.
#
# A REAL BUG SOMEONE COULD SHIP — AND IT SHIPPED, AND IT RAN. `.git/exam-clean-point` = 6b415e85
# with `cf0d1d0a temp-mutant g03g2-…` in its ancestry: an incident closed in one step over a buried,
# live mutation of the exam runner, permitted without a word. That clear was sound only because the
# builder verified the repair by hand first; the tool required none of it. And it is the remediation
# the detector itself prints, so the operator reaches it by doing exactly what they are told.
#
# WHICH ARM, AND THE TRAP THE ROW NAMES. `head-refuses` MUST STAY GREEN under this mutation: the
# HEAD-subject refusal above the conditioning is untouched, and an arm asserting only that refusal
# is satisfied by the defective code and proves nothing. The discrimination is `buried-refuses` —
# the residue is in the ancestry, HEAD is honest work, and the closing act must still refuse.
# Measured one arm at a time: `clean-records`, `head-refuses` and `head-refuses-even-when-named`
# stay GREEN; `buried-refuses` reds on its first assertion (the incident was closed in one step);
# `buried-dismissal-records` and `partial-dismissal-refuses` red as well, because with no scan there
# are no hits to retire or to leave unaccounted — a guard that is not asked cannot name, either.
# That collateral is the honest consequence of deleting the conditioning and is recorded rather than
# engineered away: the naming clause has its OWN mutant (g03s-refusal-does-not-name.sh), which
# leaves the refusal standing, and the completeness clause has its own (g03s-dismissal-is-blanket.sh),
# which reds `partial-dismissal-refuses` ALONE.
#
# Verified against CODE: the scan's return-code capture in exam_clear, exactly one occurrence.
set -eu

f=scripts/mutants.sh
before='  exam_residue_scan
  ec_scan_rc=$?'
after='  er_hits=""; er_scope="HEAD'\''s subject" # MUTANT g03s-clear-asks-head-only
  ec_scan_rc=0'

n="$(grep -cF 'ec_scan_rc=$?' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g03s-clear-asks-head-only: expected exactly 1 capture of the scan's exit code in" >&2
    echo "                           exam_clear, found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

if grep -qF 'ec_scan_rc=$?' "${f}"; then
    echo "g03s-clear-asks-head-only: the scan call survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03s-clear-asks-head-only' "${f}"; then
    echo "g03s-clear-asks-head-only: the unconditioned clear is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
