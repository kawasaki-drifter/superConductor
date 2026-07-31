#!/usr/bin/env sh
# MUTANT (G0.3m, arm 1) — the per-GATE loop stops consulting the pre-pass: a mutant whose `.gate` pattern
# names no single gate is credited to every gate its unanchored ERE happens to select, again.
#
# THIS IS 24MUT-P12 ITSELF, RESTORED. The fix is a pre-pass (`alternatives_resolve_to_one` over every
# `*.gate` in the unit) plus THIS THREE-LINE MEMBERSHIP TEST, which is the only place the pre-pass's answer
# changes a verdict. Delete it and the pre-pass still runs, still computes `undeclared`, still prints its
# diagnostic to stderr — and decides nothing. The runner goes back to reporting `all gates in gates/alpha
# have a recorded mutant that still applies` over a unit whose second gate is named by nothing, which is
# the prover's measured baseline (`.gate` = the bare prefix -> 9 MISSING; = the exact name -> 10 MISSING,
# the second gate listed).
#
# A REAL BUG SOMEONE COULD SHIP, and this one is louder than most: the deletion leaves a diagnostic that
# still fires and still says "credited to NONE", so the code READS as if the rule were live. A refactor
# that lifts the pre-pass into a reusable function, or that moves the membership test up beside the
# `.sh`-sibling filter, drops this `case` and the stderr text keeps asserting the property. docs/04:
# comments are not evidence, and neither is a diagnostic.
#
# ATTRIBUTION, stated rather than assumed. Arms 2 and 3 both drive units where `undeclared` is EMPTY — the
# `case` is a no-op there and they are unmoved by its deletion — so the red this produces is arm 1's and
# only arm 1's. That is the honest naming direction (24MUT-P11: a mutant certifies the gates it REDDENS).
#
# WHY THIS BLOCK AND NOT `alternatives_resolve_to_one`'s arity test: loosening the predicate is the wrong
# mutation for THIS arm, because a predicate can be loosened in ways that leave arm 3 red too. The `case`
# is the fix's one load-bearing consumer, so removing it removes the fix and nothing else.
#
# Verified against CODE (scripts/mutants.sh, verify_coverage's per-gate mutant loop): eight-space `case`,
# ten-space guard, eight-space `esac`, exactly one occurrence of the block.
set -eu

OLD='        case " ${undeclared} " in
          *" ${gf} "*) continue ;;
        esac'
NEW='        : # MUTANT g03m-drop-the-undeclared-guard (the pre-pass verdict no longer changes anything)'
export OLD NEW

before="$(perl -0ne 'my $o = $ENV{OLD}; my $c = () = /\Q$o\E/g; print "$c\n"' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03m-drop-the-undeclared-guard: expected exactly 1 undeclared-membership block in" >&2
    echo "                               scripts/mutants.sh, found ${before}. verify_coverage's" >&2
    echo "                               per-gate loop has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

after="$(perl -0ne 'my $o = $ENV{OLD}; my $c = () = /\Q$o\E/g; print "$c\n"' scripts/mutants.sh)"
if [ "${after}" -ne 0 ]; then
    echo "g03m-drop-the-undeclared-guard: the membership block survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03m-drop-the-undeclared-guard: the replacement is not present — mutation did not apply." >&2
    exit 1
fi
exit 0
