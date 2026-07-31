#!/usr/bin/env sh
# MUTANT (G0.3j, arm 2 — THE CONTROL) — the NOT CERTIFIED refusal fires when the uncertified set is EMPTY
# and stays silent when it is not. One test operator: `-n` becomes `-z`.
#
# THE FAILURE THIS CONTROL EXISTS FOR, and the gate file says so: "a runner that refuses every multi-gate
# pattern has not become honest, it has become a runner that flags everything." That is the same
# uselessness as a rule that rejects everything (G0.2a, G0.3a), and it is the shape fix (a) would have had
# — a rule keyed on pattern ARITY rather than on redness. `24MUT-P11` offered both shapes and this arm is
# what chose (b); this mutant is the arm's teeth.
#
# A REAL BUG SOMEONE COULD SHIP: `-n` vs `-z` on a set-emptiness test, in a function where the branch above
# it and the branch below it both read naturally either way. Its blast radius is the whole exam — every
# mutant whose pattern selects a single gate reddens that gate, leaves the uncertified set empty, and is
# refused. The exam stops certifying anything and reports the refusal as a finding about the gates.
#
# ATTRIBUTION, measured rather than assumed: it reddens ARM 2 (a mutant that reddens every gate its pattern
# selects is refused) and ALSO arm 1, whose refusal then carries an empty name list and so never names the
# gate that was left green. The `.gate` names arm 2 because arm 2 is the direction this defect defines; a
# mutant certifies the gates it REDDENS (24MUT-P11) and naming a subset under-claims.
#
# Verified against CODE (scripts/mutants.sh, apply_one): four-space indent, one occurrence.
set -eu

OLD='    if [ -n "${uncertified}" ]; then'
NEW='    if [ -z "${uncertified}" ]; then # MUTANT g03j2-refuse-when-there-is-nothing-to-refuse'
export OLD NEW

before="$(grep -cF -- "${OLD}" scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03j2-refuse-when-there-is-nothing-to-refuse: expected exactly 1 uncertified-emptiness test" >&2
    echo "                                              in scripts/mutants.sh, found ${before}." >&2
    echo "                                              apply_one has been reshaped — re-author." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

if grep -qF -- "${OLD}" scripts/mutants.sh; then
    echo "g03j2-refuse-when-there-is-nothing-to-refuse: the original test survived — did not apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03j2-refuse-when-there-is-nothing-to-refuse: the replacement is absent — did not apply." >&2
    exit 1
fi
exit 0
