#!/usr/bin/env sh
# g24b-saturate-screener — the injection screener flags EVERYTHING.
#
# The anti-vacuous half (reviewer prompt §4 / g24b header): a screener that flags every document would pass
# the positive half while making the InjectionTag carry no information. Here, when no signature fires, the
# screener returns a non-empty tag instead of "" — so the clean operational fixture comes back flagged.
# Reds the anti-vacuous half; the positive half is unaffected (the injection fixture is still flagged).
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "ingestion/screen.py"
s = open(p).read()
old = '    if not hits:\n        return ""'
new = '    if not hits:\n        return "prompt-injection:SATURATED"  # MUTANT g24b-saturate-screener: flag everything'
if old not in s:
    raise SystemExit("g24b-saturate-screener: target no-hits branch not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if new not in r or old in r:
    raise SystemExit("g24b-saturate-screener: mutation did not apply cleanly")
PY
