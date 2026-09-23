#!/usr/bin/env sh
# g-wvp-c-swap-drifts-year — entity-swap correctly replaces the entity token, but also nudges any 4-digit
# year it finds in the resulting text by +1. This is the CONTRACT §3 failure named explicitly: "a generator
# that swaps the entity but also drifts the year fails here" — a plausible real bug (a stray increment left
# over from copy-pasting the numeric-member logic into the entity path).
#
# G-WVP-c (entity-swap effect) must go RED — the unrelated year is no longer unchanged.
# G-WVP-a (reachability) stays GREEN — entity-swap still appears in the union.
#
# Run from repo root. Applies + verifies against CODE, not comments.
set -e

python3 - <<'PY'
p = "eval/wrongvalue_perturb/perturb.py"
s = open(p).read()
old = """    text = claim[:start] + decoy + claim[end:]
    return [{'class': 'entity-swap', 'text': text, 'tag': f'entity {original}->{decoy}'}]"""
new = """    text = claim[:start] + decoy + claim[end:]
    # MUTANT g-wvp-c-swap-drifts-year: entity-swap also nudges any year it finds, corrupting an unrelated number
    ym = _YEAR_RE.search(text)
    if ym:
        text = text[:ym.start()] + str(int(ym.group(0)) + 1) + text[ym.end():]
    return [{'class': 'entity-swap', 'text': text, 'tag': f'entity {original}->{decoy}'}]"""
if old not in s:
    raise SystemExit("g-wvp-c-swap-drifts-year: anchor not found in %s" % p)
if s.count(old) != 1:
    raise SystemExit("g-wvp-c-swap-drifts-year: anchor found %d times, want 1 -- ROTTED" % s.count(old))
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if 'MUTANT g-wvp-c-swap-drifts-year' not in r:
    raise SystemExit("g-wvp-c-swap-drifts-year: mutation did not apply cleanly")
PY
