#!/usr/bin/env sh
# MUTANT (G0.3s, `unanswerable-refuses` arm) — the fail-safe inverted. The closing act refuses on a
# verdict the detector never returns, so "I could not answer" falls straight through to RECORDING A
# CLEAN POINT over a range nothing could scan.
#
# THE DEFECT, AND IT IS ONE LINE. `exam_residue_scan` returns 0 (answered — look at er_hits) or 2
# (could not answer); it never returns 1. So `-ne 0` and `-eq 1` are indistinguishable by reading,
# and `[ $? -eq 1 ]` is the more natural thing to write for someone who has just read
# `--exam-residue`'s exit table (0 clean / 1 residue / 2 unanswerable) and reached for the middle
# one. Under the mutation the rc=2 path silently takes the success branch with er_hits empty —
# the scan sets it before it can fail — so there is nothing unaccounted for, and the bound moves.
#
# A REAL BUG SOMEONE COULD SHIP. It is `g03r-absent-clean-point-reads-clean`'s defect one function
# over: a state that means "I do not know" read as "clean". The comment eight lines above the
# mutated line says in as many words that 2 is never read as 0, and a comment is not a mechanical
# check — which is `docs/04` #5 and the reason this arm exists at all.
#
# WHICH ARM, AND WHY IT REDS EXACTLY ONE. rc=2 is reachable only when the range walk itself fails,
# which no other arm constructs: arms 1-6 all run against repositories whose history reads normally,
# so the scan returns 0 there and this branch is not taken either way. Measured one arm at a time:
# 6 GREEN, `unanswerable-refuses` RED — and it reds on the FIRST assertion, THE BOUND MOVED, not on
# the exit code, which is the effect and not the report of it.
#
# Verified against CODE: the scan's fail-safe test in exam_clear, exactly one occurrence.
set -eu

f=scripts/mutants.sh
before='  if [ "${ec_scan_rc}" -ne 0 ]; then'
after='  if [ "${ec_scan_rc}" -eq 1 ]; then # MUTANT g03s-unanswerable-reads-clean'

n="$(grep -cF "${before}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g03s-unanswerable-reads-clean: expected exactly 1 fail-safe test on the scan's exit code" >&2
    echo "                               in exam_clear, found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

if grep -qF "${before}" "${f}"; then
    echo "g03s-unanswerable-reads-clean: the fail-safe survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03s-unanswerable-reads-clean' "${f}"; then
    echo "g03s-unanswerable-reads-clean: the inverted test is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
