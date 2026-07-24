#!/usr/bin/env sh
# g24b-neuter-screener — the injection screener flags NOTHING.
#
# docs/04 / docs/02 S.1 defect: a screener that never fires makes containment cosmetic. The known-injection
# fixture ingests, but with no tag — so the flag S.1 requires "travels" from ingestion never exists. This is
# the FIRST end of the seam g24b guards (CONTRACT.md §3 (b): "a screener that never flags ... makes the
# containment cosmetic"). Reds the positive half; the clean half is unaffected (clean text was "" anyway).
#
# Run from repo root. Applies + verifies against CODE (not a comment). Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "ingestion/screen.py"
s = open(p).read()
old = "    hits = [name for name, pat in _SIGNATURES if pat.search(text)]"
new = "    hits = []  # MUTANT g24b-neuter-screener: screen fires on nothing"
if old not in s:
    raise SystemExit("g24b-neuter-screener: target line not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
# verify against the mutated CODE, not the intent
r = open(p).read()
if new not in r or old in r:
    raise SystemExit("g24b-neuter-screener: mutation did not apply cleanly")
PY
