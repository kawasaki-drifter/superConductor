#!/usr/bin/env sh
# MUTANT (G0.3u, halves 1-2) — THE FINDING ITSELF, REPRODUCED. apply_one stops marking, so a mutation that
# is LIVE in the working tree is recorded nowhere.
#
# This is OPEN-FINDINGS 24EXAM-P6 exactly as it stood before a675ae10: mutant_applies (--verify-applies)
# keeps its mark, and apply_one — what --apply, --apply-all and --apply-live all dispatch to, i.e. the
# runner EVERY certification and EVERY acceptance in this project uses — writes none. The worktree half of
# --exam-residue is then installed on the rot check alone and blind on the certification path, so an
# interrupted apply leaves a mutated tracked file uncommitted with every guard reading EXIT=0 (prover pass
# 154's measured end state) and one `git add -A` buries it as honest work (24EXAM-P1).
#
# A REAL BUG SOMEONE COULD SHIP: it is not a mistake, it is the state the file shipped in for a whole
# release of the runner, and the prose at mutants.sh:127-131 asserted the union as a fact about "the
# runner" the entire time. Nothing else in the tree says a word — every mutant still applies, every gate
# still reds, --verify-applies still marks, and `just tripwire` stays green.
#
# It must NOT red half 3: with no marker ever written, none can be left behind, so the anti-stale arm is
# inert under this mutation. That separation is the point — half 3's tooth is a different mutant.
#
# THE LIVEGATE-CI SITE IS DELIBERATELY LEFT ALONE. apply_one marks at two places (the 24RUN-P2 CI branch at
# :1851 and the main route below it); this mutation removes only the main one, because that is the route
# halves 1 and 2 drive and a mutant should delete the thing the gate guards, not more.
#
# Verified against CODE: the full-line mark call on apply_one's main route, exactly one occurrence
# (grep -Fx; the four-space CI-branch call at :1851 does not match).
set -eu

f=scripts/mutants.sh
before='  exam_worktree_mark "${name}"'
n="$(grep -cFx "${before}" "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g03u-delete-the-marker-write-from-the-certifying-runner: expected exactly 1 main-route mark" >&2
    echo "                               call in apply_one, found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$b=qq{\n  exam_worktree_mark "\${name}"\n}; $a=qq{\n  : # MUTANT g03u-delete-the-marker-write-from-the-certifying-runner\n}} s/\Q$b\E/$a/' "${f}"

if grep -qFx "${before}" "${f}"; then
    echo "g03u-delete-the-marker-write-from-the-certifying-runner: the main-route mark survived —" >&2
    echo "                               mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03u-delete-the-marker-write-from-the-certifying-runner' "${f}"; then
    echo "g03u-delete-the-marker-write-from-the-certifying-runner: the replacement is not present —" >&2
    echo "                               mutation did not apply" >&2
    exit 1
fi
exit 0
