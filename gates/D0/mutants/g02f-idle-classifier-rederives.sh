#!/usr/bin/env sh
# MUTANT (G0.2f) — the convergence classifier re-derives the comparison, and lies about convergence.
#
# THIS IS NOT AN ENFORCEMENT LIE, IT IS A CONVERGENCE LIE, and it is reached on the LEGITIMATE path.
# The reviewer is ALLOWED to land gates/, so the builder guard never inspects that commit. With the
# comparison re-derived here, a reviewer round that lands `gates/D0/café_test.go` — a real gate, real
# work — is classified "landed no source". CONVERGE_AFTER of those and drive.sh prints
#
#     "CONVERGED — the frontier is a fixed point."
#
# It is not a fixed point; it is a filename. That is docs/04 #1 (a green verdict for a run that never
# happened) reached through the driver that enforces all the others, and it is the same shape
# run_agent's own header records for session outages.
#
# A REAL BUG SOMEONE COULD SHIP: it is what the line said until 4be26bf8, and the failure is silent
# and terminal — the loop stops and reports success.
#
# It must NOT red the `prose-only` arm: a docs-only round IS idle, and a classifier that calls
# everything source never converges at all.
#
# Verified against CODE: the classifier's gates/ branch, exactly one occurrence.
set -eu

before='    if gates_touched --range "$round_start" "$round_end"; then'
n="$(grep -cF "${before}" drive.sh)"
if [ "${n}" -ne 1 ]; then
    echo "g02f-idle-classifier-rederives: expected exactly 1 classifier condition in drive.sh," >&2
    echo "                                found ${n}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's{    if gates_touched --range "\$round_start" "\$round_end"; then}{    if git diff --name-only "\$round_start" "\$round_end" | grep -q '"'"'^gates/'"'"'; then # MUTANT g02f-idle-classifier-rederives}' drive.sh

if grep -qF "${before}" drive.sh; then
    echo "g02f-idle-classifier-rederives: the gates_touched call survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g02f-idle-classifier-rederives' drive.sh; then
    echo "g02f-idle-classifier-rederives: the inline grep is not present — mutation did not apply" >&2
    exit 1
fi
if ! bash -n drive.sh 2>/dev/null; then
    echo "g02f-idle-classifier-rederives: the mutated driver is not valid shell" >&2
    exit 1
fi
exit 0
