#!/usr/bin/env sh
# g-wvp-d-nondeterministic-tag — numeric-member tags are stamped with the wall-clock time they were
# generated. The CONTRACT's own §4 names this exact antipattern ("a generator seeded from wall-clock or
# unseeded random fails here") — this mutant reproduces it as a shippable bug rather than describing it: two
# fresh-process calls to perturb_classes() for the same claim now disagree in their `tag` field, because
# each process stamps its own time.time() into it.
#
# G-WVP-d (determinism) must go RED — the two JSON-encoded member lists no longer match byte-for-byte.
# G-WVP-a/b/c stay GREEN — class membership and text effects are untouched; only `tag` (never asserted on
# for its effect, only logged per CONTRACT §0) gains the timestamp.
#
# Run from repo root. Applies + verifies against CODE, not comments.
set -e

python3 - <<'PY'
p = "eval/wrongvalue_perturb/perturb.py"
s = open(p).read()
old = """    return [
        {'class': 'numeric-increase', 'text': inc_text, 'tag': f'{kind} {value}->{inc_value}'},
        {'class': 'numeric-decrease', 'text': dec_text, 'tag': f'{kind} {value}->{dec_value}'},
    ]"""
new = """    import time  # MUTANT g-wvp-d-nondeterministic-tag: wall-clock stamped into the tag field
    return [
        {'class': 'numeric-increase', 'text': inc_text, 'tag': f'{kind} {value}->{inc_value} @{time.time()}'},
        {'class': 'numeric-decrease', 'text': dec_text, 'tag': f'{kind} {value}->{dec_value} @{time.time()}'},
    ]"""
if old not in s:
    raise SystemExit("g-wvp-d-nondeterministic-tag: anchor not found in %s" % p)
if s.count(old) != 1:
    raise SystemExit("g-wvp-d-nondeterministic-tag: anchor found %d times, want 1 -- ROTTED" % s.count(old))
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if 'MUTANT g-wvp-d-nondeterministic-tag' not in r or 'time.time()' not in r:
    raise SystemExit("g-wvp-d-nondeterministic-tag: mutation did not apply cleanly")
PY
