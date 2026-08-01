#!/usr/bin/env sh
# MUTANT (G0.3s, `partial-dismissal-refuses` arm) — naming ONE residue licenses the whole range. The
# membership test is replaced by a test on whether the operator named ANYTHING at all, so the escape
# stops being a completeness requirement and becomes `--force` with extra steps.
#
# THE DEFECT — a DIFFERENT CLAUSE from g03s-clear-asks-head-only.sh, and that is why it is a second
# mutant. That one perturbs WHETHER THE DETECTOR IS CONSULTED; this one leaves the conditioning
# entirely intact and perturbs WHAT COUNTS AS ACCOUNTING FOR WHAT IT FOUND. N perturbable clauses
# need N mutants, and a clear that consults the detector and then accepts any gesture toward it is
# not a weaker version of the first defect — it is the fix's own escape hatch eating the fix.
#
# A REAL BUG SOMEONE COULD SHIP, and the most likely of the four: "if the operator went to the
# trouble of naming commits, they have done the inspection" is an entirely reasonable-sounding
# shortcut, it passes every other arm of this gate, and it fails only when the operator names the
# residue they SAW and the bound retires the one they never did. Whatever they happened to look at
# then licenses everything — which is the thing `--dismiss` exists to make impossible.
#
# WHICH ARM, AND WHY IT REDS EXACTLY ONE. `buried-refuses` names nothing (ec_named_count is 0), so
# the mutated branch sends the residue to ec_unnamed exactly as the pristine code does and the arm
# stays GREEN. `buried-dismissal-records` names the ONLY residue, so both codes retire it and it
# stays GREEN. `head-refuses`/`head-refuses-even-when-named` return above this loop; `clean-records`
# has no hits to classify. Only `partial-dismissal-refuses` has TWO residues and names ONE, which is
# the whole point of that arm. Measured one arm at a time: 5 GREEN, 1 RED.
#
# Verified against CODE: the sha-membership case in exam_clear's classification loop, anchored on
# the retired-accumulator line, exactly one occurrence.
set -eu

f=scripts/mutants.sh
before='    case "${ec_dismiss}" in
      *"
${ec_line%% *}
"*)
        ec_retired="${ec_retired}${ec_line}
" ;;
      *)
        ec_unnamed="${ec_unnamed}${ec_line}
" ;;
    esac'
after='    # MUTANT g03s-dismissal-is-blanket — naming one licenses the range
    if [ "${ec_named_count}" -gt 0 ]; then
      ec_retired="${ec_retired}${ec_line}
"
    else
      ec_unnamed="${ec_unnamed}${ec_line}
"
    fi'

n="$(grep -cF '        ec_retired="${ec_retired}${ec_line}' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g03s-dismissal-is-blanket: expected exactly 1 retired-accumulator line in exam_clear's" >&2
    echo "                           classification loop, found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

if grep -qF 'case "${ec_dismiss}" in' "${f}"; then
    echo "g03s-dismissal-is-blanket: the membership test survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03s-dismissal-is-blanket' "${f}"; then
    echo "g03s-dismissal-is-blanket: the blanket test is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
