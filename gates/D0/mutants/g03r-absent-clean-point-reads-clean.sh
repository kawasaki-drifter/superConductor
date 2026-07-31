#!/usr/bin/env sh
# MUTANT (G0.3r, `never-cleared` arm) — a repository that has never recorded a clean point answers
# CLEAN. The fail-safe inverted.
#
# THE PROPERTY IT DELETES. Absence of the bound must not read as absence of the defect. A fresh
# clone, a wiped .git state file, a renamed marker, a $GIT_DIR that moved — every one of those makes
# the bound absent, and under this mutation every one of them silently disarms the whole control.
# The escape from a red detector has to be a DELIBERATE ACT (`--exam-clear`) and never a default.
# That is the shape of every fake control docs/04 records: it still runs, still reports, and the one
# state it cannot distinguish is the state it exists for.
#
# A REAL BUG SOMEONE COULD SHIP, and the tempting one: the unbounded scan is the branch that is
# annoying in practice — it is red on arrival in any new clone (H-r35-3), and "no clean point yet, so
# nothing to compare against, so clean" is a sentence that sounds reasonable when the loop has just
# refused to start for the third time.
#
# WHICH ARM. Only never-cleared reaches the unbounded branch. buried, quiescent and
# cleared-after-repair all record a clean point first and take the bounded branch, so they are
# untouched and stay GREEN — which is what makes this red mean "the fail-safe polarity is inverted"
# and nothing else. Verified one arm at a time.
#
# Verified against CODE: the unbounded-scope assignment, exactly one occurrence.
set -eu

f=scripts/mutants.sh
before='    er_scope="THE WHOLE HISTORY — no clean point has ever been recorded in this clone"'
after='    return 0 # MUTANT g03r-absent-clean-point-reads-clean'

n="$(grep -cF "${before}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g03r-absent-clean-point-reads-clean: expected exactly 1 unbounded-scope assignment in" >&2
    echo "                                     exam_residue, found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

if grep -qF "${before}" "${f}"; then
    echo "g03r-absent-clean-point-reads-clean: the unbounded branch survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03r-absent-clean-point-reads-clean' "${f}"; then
    echo "g03r-absent-clean-point-reads-clean: the early return is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
