#!/usr/bin/env sh
# g-wvp-d-nondeterministic-tag — numeric-member tags are stamped with the wall-clock time they were
# generated. The CONTRACT's own §4 names this exact antipattern ("a generator seeded from wall-clock or
# unseeded random fails here") — this mutant reproduces it as a shippable bug rather than describing it: two
# fresh-process calls to perturb_classes() for the same claim now disagree in their `tag` field, because
# each process stamps its own time.time() into it.
#
# Re-anchored 2026-09-23 (24RETR-P24 landing restructured `_numeric_members` from a single unconditional
# `return [...]` into a `members = [...]` list with a conditional `numeric-decrease` append — same
# mutation intent, new anchor; the old anchor rotted, caught by this round's --apply-all sweep).
#
# G-WVP-d (determinism) must go RED — the two JSON-encoded member lists no longer match byte-for-byte.
# G-WVP-a/b/c/e/f stay GREEN — class membership, text effects, and the decrease-omission property are all
# untouched; only `tag` (never asserted on for its effect, only logged per CONTRACT §0) gains the timestamp.
#
# Run from repo root. Applies + verifies against CODE, not comments.
set -e

python3 - <<'PY'
p = "eval/wrongvalue_perturb/perturb.py"
s = open(p).read()
old = (
    "    inc_text = claim[:start] + str(inc_value) + claim[end:]\n"
    "    members = [\n"
    "        {'class': 'numeric-increase', 'text': inc_text, 'tag': f'{kind} {value}->{inc_value}'},\n"
    "    ]\n"
    "    if dec_value >= 0:\n"
    "        dec_text = claim[:start] + str(dec_value) + claim[end:]\n"
    "        members.append(\n"
    "            {'class': 'numeric-decrease', 'text': dec_text, 'tag': f'{kind} {value}->{dec_value}'})\n"
    "    return members"
)
new = (
    "    import time  # MUTANT g-wvp-d-nondeterministic-tag: wall-clock stamped into the tag field\n"
    "    inc_text = claim[:start] + str(inc_value) + claim[end:]\n"
    "    members = [\n"
    "        {'class': 'numeric-increase', 'text': inc_text, 'tag': f'{kind} {value}->{inc_value} @{time.time()}'},\n"
    "    ]\n"
    "    if dec_value >= 0:\n"
    "        dec_text = claim[:start] + str(dec_value) + claim[end:]\n"
    "        members.append(\n"
    "            {'class': 'numeric-decrease', 'text': dec_text, 'tag': f'{kind} {value}->{dec_value} @{time.time()}'})\n"
    "    return members"
)
if old not in s:
    raise SystemExit("g-wvp-d-nondeterministic-tag: anchor not found in %s -- ROTTED" % p)
if s.count(old) != 1:
    raise SystemExit("g-wvp-d-nondeterministic-tag: anchor found %d times, want 1 -- ROTTED" % s.count(old))
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if 'MUTANT g-wvp-d-nondeterministic-tag' not in r or 'time.time()' not in r:
    raise SystemExit("g-wvp-d-nondeterministic-tag: mutation did not apply cleanly")
PY
