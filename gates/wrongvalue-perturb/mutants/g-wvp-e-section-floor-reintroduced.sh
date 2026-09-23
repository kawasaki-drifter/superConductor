#!/usr/bin/env sh
# g-wvp-e-section-floor-reintroduced — reintroduces the exact defect prover pass 197 measured
# (AUDIT-FINDINGS-2026-09-23-PROVER197.md Finding 1): a section-specific floor of 1 clamps the decrease
# value back up, so at value=1 the "decrease" member is byte-identical to the TRUE claim -- a wrong-value
# negative that is not a negative at all.
#
# G-WVP-e (boundary) must go RED — section-at-floor-1's decrease text is byte-identical to the input.
# G-WVP-a/b/c/d stay GREEN — the interior fixtures (section 5, year 2013) never touch this floor.
#
# Run from repo root. Applies + verifies against CODE, not comments.
set -e

python3 - <<'PY'
p = "eval/wrongvalue_perturb/perturb.py"
s = open(p).read()
old = "    dec_value = value - delta"
new = ("    dec_value = value - delta\n"
       "    if kind == 'section':  # MUTANT g-wvp-e-section-floor-reintroduced: reintroduces the section-floor collision\n"
       "        dec_value = max(1, dec_value)")
if old not in s:
    raise SystemExit("g-wvp-e-section-floor-reintroduced: anchor not found in %s" % p)
if s.count(old) != 1:
    raise SystemExit("g-wvp-e-section-floor-reintroduced: anchor found %d times, want 1 -- ROTTED" % s.count(old))
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if 'MUTANT g-wvp-e-section-floor-reintroduced' not in r or "max(1, dec_value)" not in r:
    raise SystemExit("g-wvp-e-section-floor-reintroduced: mutation did not apply cleanly")
PY
