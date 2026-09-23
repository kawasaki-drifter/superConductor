#!/usr/bin/env sh
# g-wvp-a-entityswap-never-fires — perturb_classes() stops returning entity-swap members at all: the class
# stays named in the CONTRACT and in _ACRONYM_DECOYS/_TITLECASE_DECOYS, but the union call site never
# includes _entity_members(claim)'s output. This is 24RETR-P22's own defect shape reproduced as a shippable
# bug: a class that exists in prose/regex/name but never actually fires for any claim.
#
# G-WVP-a (reachability) must go RED — the union across the fixture never contains "entity-swap".
# G-WVP-b (decrease effect) stays GREEN — numeric members are untouched.
#
# Run from repo root. Applies + verifies against CODE, not comments.
set -e

python3 - <<'PY'
p = "eval/wrongvalue_perturb/perturb.py"
s = open(p).read()
old = "    return _numeric_members(claim) + _entity_members(claim)"
new = ("    return _numeric_members(claim)  "
       "# MUTANT g-wvp-a-entityswap-never-fires: entity-swap class dropped from the union entirely")
if old not in s:
    raise SystemExit("g-wvp-a-entityswap-never-fires: anchor not found in %s" % p)
if s.count(old) != 1:
    raise SystemExit("g-wvp-a-entityswap-never-fires: anchor found %d times, want 1 -- ROTTED" % s.count(old))
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if 'MUTANT g-wvp-a-entityswap-never-fires' not in r or '_entity_members(claim)' in r.split('def perturb_classes')[1]:
    raise SystemExit("g-wvp-a-entityswap-never-fires: mutation did not apply cleanly")
PY
