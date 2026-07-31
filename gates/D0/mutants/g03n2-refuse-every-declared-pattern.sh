#!/usr/bin/env sh
# MUTANT (G0.3n, arm 2) — the CONTROL half. The arity test is inverted: an alternative that names EXACTLY
# ONE gate is the one thing refused, and everything else is credited.
#
# WHAT IT DEFENDS. Arm 1 asserts that an empty `.gate` certifies nothing, and arm 1 alone is satisfied by a
# coverage route that certifies nothing EVER — the same uselessness as a rule that rejects everything
# (G0.2a, G0.3a, and this reviewer's own recorded error, all three named in this directory's contract). A
# narrowing shipped one character too far turns every honest mutant in the tree into an accusation: 443
# recorded mutants, every one of them credited to nothing, every gate in the repository in `MISSING`, and
# `just mutants` exits 1 before and after — which is the standing warning that the exit code is not the
# observation.
#
# A REAL BUG SOMEONE COULD SHIP: `-eq` -> `-ne` in a two-token test, in a function whose whole subject is
# refusing things, written in the same pass as the refusal above it. It is the single most common way a
# guard is landed backwards, and the noise it would hide in is 39 long-standing `MISSING` gates.
#
# ATTRIBUTION — MEASURED, AND IT CORRECTED THE PREDICTION. This mutation reddens FOUR gates: `G0.3n` arm 2
# and ALL THREE arms of `G0.3m`. The reviewer predicted `G0.3m` arm 1 would stay green and was wrong, in
# the direction that matters: inverting the test does not merely refuse honest patterns, it CREDITS
# dishonest ones — the bare prefix `TestG95_` matches two gates, `-ne 1` is true of two, so the
# under-declared mutant is credited to both and arm 1's unit reads COVERED. One inverted comparison opens
# `24MUT-P12`'s hole and closes every honest mutant's evidence at the same time. Measured in a throwaway
# clone before this header was written; the wrong version of this paragraph is recorded in
# `REVIEW-r22-accept.md` rather than quietly deleted.
#
# The `.gate` names arm 2 of `G0.3n` — the control it was written for — which UNDER-claims what it
# reddens. That is the honest direction and the precedent is in this directory:
# `g03i2-any-mutant-covers-any-gate` reddens two arms and names one, for the reason recorded in its header
# (24MUT-P11: a mutant certifies the gates it makes RED).
#
# WHY NOT A HARDER BREAK (`return 1` at the top of the function): that is refuted by arm 1 as well, so it
# would certify nothing about the control. This mutation is chosen precisely because arm 1 stays GREEN
# under it — the empty `.gate` is still refused, by the zero-alternative guard one line above, which never
# reaches the arity test at all.
#
# Verified against CODE (scripts/mutants.sh, alternatives_resolve_to_one): four-space indent, exactly one
# occurrence of the per-alternative arity test.
set -eu

OLD='    [ "${ar_n}" -eq 1 ] || return 1'
NEW='    [ "${ar_n}" -ne 1 ] || return 1 # MUTANT g03n2-refuse-every-declared-pattern'
export OLD NEW

before="$(grep -cF -- "${OLD}" scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03n2-refuse-every-declared-pattern: expected exactly 1 per-alternative arity test in" >&2
    echo "                                    scripts/mutants.sh, found ${before}." >&2
    echo "                                    alternatives_resolve_to_one has been reshaped —" >&2
    echo "                                    re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

if grep -qF -- "${OLD}" scripts/mutants.sh; then
    echo "g03n2-refuse-every-declared-pattern: the arity test survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03n2-refuse-every-declared-pattern: the replacement is not present — mutation did not apply." >&2
    exit 1
fi
exit 0
