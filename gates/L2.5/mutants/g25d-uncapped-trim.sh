#!/usr/bin/env sh
# MUTANT (G25d) — Trim is UNBOUNDED: the FinalMax cap is removed and the whole ordered set is returned.
#
# This is the v1 defect verbatim: an unbounded result set leaving the read path (docs/01 §7, docs/02
# L2.5 — the /picture endpoint that shipped with no limit cap). Dropping the `len > FinalMax` guard and
# returning `ordered` is a natural "the caller will slice it" mistake; it compiles and returns a correct
# order — just too much of it. G25d (a long list is cut to exactly the first FinalMax=5) must go RED:
# 8 in, 8 out, want 5.
#
# Verified against CODE: keyed on the `if len(ordered) > FinalMax {` cap and its `ordered[:FinalMax]`
# body in funnel.go, not on any comment (docs/04 #5). FinalMax stays declared (still read by the gate),
# so this compiles; the red is the observed unbounded output.
set -eu

perl -0777 -pi -e 's/\tif len\(ordered\) > FinalMax \{\n\t\treturn ordered\[:FinalMax\]\n\t\}\n\treturn ordered\n/\treturn ordered \/\/ MUTANT g25d: cap removed; unbounded result set leaves the read path\n/' services/knowledge/funnel.go

if grep -qF 'return ordered[:FinalMax]' services/knowledge/funnel.go; then
    echo "g25d: the FinalMax cap is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'return ordered // MUTANT g25d' services/knowledge/funnel.go; then
    echo "g25d: the uncapped return was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
