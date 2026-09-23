#!/usr/bin/env sh
# g-wvp-b-decrease-reuses-increase — the numeric-decrease branch is relabelled but computes the SAME
# arithmetic as numeric-increase (dec_value = value + delta, not value - delta). This is docs/04
# antipattern #2 (a class NAME asserted, not the class's own effect measured) as a shippable bug: the
# member's `class` field says "numeric-decrease" but the number it produces never goes down.
#
# REPAIRED 2026-09-23 (reviewer, this round): the original anchor,
# "dec_value = max(floor, value - delta)", rotted when the builder's `24RETR-P23` fix removed the floor
# clamp entirely (unconditional subtraction, per CONTRACT.md §5 -- no floor is mandated). Re-anchored on
# the current unconditional line; same mutation intent (decrease reuses increase's arithmetic), unchanged.
#
# G-WVP-b (decrease effect) must go RED — the "decrease" text is byte-identical to the increase text and
# its number is not less than the original.
# G-WVP-a (reachability) stays GREEN — both class names still appear in the union.
#
# Run from repo root. Applies + verifies against CODE, not comments.
set -e

python3 - <<'PY'
p = "eval/wrongvalue_perturb/perturb.py"
s = open(p).read()
old = "    dec_value = value - delta"
new = ("    dec_value = value + delta  "
       "# MUTANT g-wvp-b-decrease-reuses-increase: decrease branch reuses the increase branch's arithmetic")
if old not in s:
    raise SystemExit("g-wvp-b-decrease-reuses-increase: anchor not found in %s" % p)
if s.count(old) != 1:
    raise SystemExit("g-wvp-b-decrease-reuses-increase: anchor found %d times, want 1 -- ROTTED" % s.count(old))
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if 'MUTANT g-wvp-b-decrease-reuses-increase' not in r or 'dec_value = value + delta' not in r:
    raise SystemExit("g-wvp-b-decrease-reuses-increase: mutation did not apply cleanly")
PY
