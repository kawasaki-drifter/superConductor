#!/usr/bin/env sh
# MUTANT a5-widen-to-enumeration (gates/lineage-census, 24LINEAGE-P4 / G-LIN-a5): narrow D-8's grammar-
# anchored minimax/ling-ring/step DENY_SHORT lines back to a literal enumeration of exactly the tags
# g_lin_a2_missed_spellings_test.go and g_lin_a3_sibling_spellings_test.go name (minimax-m2, minimax-text-01,
# minimax-vl-01, minimax-01, ling-mini, ring-1t, ling-flash, ring-flash, step-3, step1x) -- the SAME
# regression this arc has already hit twice (24CONF-P7, 24LINEAGE-P3): a fix that enumerates the tags it
# was shown instead of anchoring the shape. g_lin_a2_… and g_lin_a3_… must stay GREEN under this mutant
# (their exact named tags are all still enumerated); g_lin_a5_unenumerated_closure_test.go's eight
# never-named sibling tags (ling-2.0, ling-pro-1.5, ring-2t, ring-mini-2, minimax-audio-01, minimax-flash-2,
# step-9, step2x) must go RED -- that is the property this mutant exists to kill.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the
# script was reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified
# against the FILE and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant a5-widen-to-enumeration: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = (
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])minimax-[a-z-]*[0-9]\"\n"
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])(ling|ring)-[[:alnum:]][[:alnum:].-]*\"\n"
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])step-[0-9]+|(^|[^[:alnum:]])step[0-9]+[a-z]\"\n"
)
new = (
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])minimax-m[0-9]|(^|[^[:alnum:]])minimax-text-01|(^|[^[:alnum:]])minimax-vl-01|(^|[^[:alnum:]])minimax-01\"\n"
    "DENY_SHORT=\"${DENY_SHORT}|ling-mini|ring-1t|ling-flash|ring-flash\"\n"
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])step-3|(^|[^[:alnum:]])step1x\"\n"
)
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant a5-widen-to-enumeration: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant a5-widen-to-enumeration: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or old in r:
    sys.exit("mutant a5-widen-to-enumeration: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant a5-widen-to-enumeration: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant a5-widen-to-enumeration applied: ${f}"
