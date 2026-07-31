#!/usr/bin/env sh
# MUTANT (G0.3r, `cleared-after-repair` arm) — `--exam-clear` reports success and records NOTHING,
# so the scan is never bounded and the detector is permanently red.
#
# WHY THIS IS A SEPARATE MUTANT FROM g03r-residue-asks-head-only.sh, AND NOT A DUPLICATE OF IT.
# 24RUN-P12 has two failure directions and they are opposite. That mutant perturbs the REACH — the
# detector fails to look far enough back. This one perturbs the BOUND — the detector looks back
# forever and can never be told it has been dealt with. Both are "the range is wrong"; only one of
# them is caught by the buried arm. N perturbable clauses need N mutants.
#
# A REAL BUG SOMEONE COULD SHIP, and the more likely of the two: a clean-point writer that fails
# silently (unwritable git dir, a typo'd path, a $GIT_DIR that moved) still prints EXAM CLEAN POINT
# RECORDED. The consequence is a guard that can never go green in THIS repository — cf0d1d0a is in
# main's ancestry and history is not being rewritten — and a guard that can never go green is a
# guard everyone learns to pass with --force. That is a control destroyed by being always-on, which
# is the same disease as a control destroyed by being always-off.
#
# WHICH ARM. The write is the only thing that distinguishes cleared-after-repair (bound present,
# residue in ancestry, must read CLEAN) from never-cleared (no bound, residue in ancestry, must read
# RED). buried and quiescent are unaffected — buried is red either way and quiescent has no residue
# anywhere — so this mutant reds exactly the arm it is aimed at. Verified one arm at a time.
#
# Verified against CODE: the clean-point write, exactly one occurrence.
set -eu

f=scripts/mutants.sh
before='  if ! printf '\''%s\n'\'' "${ec_head}" > "${ec_file}"; then'
after='  if ! printf '\''%s\n'\'' "${ec_head}" > /dev/null; then # MUTANT g03r-clear-is-ignored'

n="$(grep -cF "${before}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g03r-clear-is-ignored: expected exactly 1 clean-point write in exam_clear," >&2
    echo "                       found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

if grep -qF "${before}" "${f}"; then
    echo "g03r-clear-is-ignored: the clean-point write survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03r-clear-is-ignored' "${f}"; then
    echo "g03r-clear-is-ignored: the discarded write is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
