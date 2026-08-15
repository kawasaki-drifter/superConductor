#!/usr/bin/env sh
# MUTANT (G-NUM): the guard matches on unit OR entailment instead of unit AND entailment, so a wrong value
# or an unentailed relation with the right unit now passes. The exact && -> || slip a reviewer could ship.
set -eu
f=api/grounding/support.go
grep -q "sq.unit == c.unit && entailsQuantity(sq, c)" "${f}" || { echo "g-num-and-to-or: anchor not found" >&2; exit 1; }
perl -0pi -e 's/sq\.unit == c\.unit && entailsQuantity\(sq, c\)/sq.unit == c.unit || entailsQuantity(sq, c)/' "${f}"
grep -q "sq.unit == c.unit || entailsQuantity(sq, c)" "${f}" || { echo "g-num-and-to-or: did not apply" >&2; exit 1; }
exit 0
