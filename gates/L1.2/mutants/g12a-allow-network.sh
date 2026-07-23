#!/usr/bin/env sh
# MUTANT (G1.2a) — network denied by ENFORCEMENT, not merely by absence.
#
# FINALIZED against the real source with FINDING-1's correction (REPORT-L1.2.md): the PLAN.md m-a
# ("drop / comment out `(deny network*)`") does NOT bite — network is already denied by
# `(deny default)`, so removing the redundant explicit clause leaves G1.2a GREEN. The builder was
# RIGHT. The mutation that proves the EFFECT is to actively ALLOW network: an explicit `(allow
# network*)` written LAST wins under Seatbelt's last-matching-rule, so the sandboxed probe reaches
# the live listener. If G1.2a still passes with network allowed, it observes absence, not enforcement.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/L1.2  (this runs under -tags "gate livegate")
set -eu

target=services/sandbox/sandbox.go
if [ ! -f "${target}" ]; then
    echo "g12a: ${target} missing — L1.2 unbuilt." >&2
    exit 1
fi

# Flip the profile's network clause from deny to allow (the clause is written last, so allow wins).
perl -i -pe 's/\Q(deny network*)\E/(allow network*)/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q '(allow network\*)' "${target}"; then
    echo "g12a: the allow-network substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
