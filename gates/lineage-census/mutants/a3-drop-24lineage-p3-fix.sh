#!/usr/bin/env sh
# MUTANT a3-drop-24lineage-p3-fix (gates/lineage-census, 24LINEAGE-P3 acceptance): revert the round-3 DENY
# widening (ling-flash|ring-flash on the existing ling-mini|ring-1t line; minimax-([a-z]+-)?[0-9]; step-3 /
# step1x) back to the pre-fix DENY: the defect g_lin_a3_sibling_spellings_test.go exists to catch.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script
# was reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the
# FILE and against `git diff`, never against a comment.
#
# RE-DERIVED 2026-09-20 (D-8 grammar-anchor landing, 21955173e): the original anchor no longer occurs -- the
# adjudicator ruled D-8 grammar-anchor (not the reviewer's recommended keep-enumerating), so the code this
# mutant was written against (an enumerated ling-mini|ring-1t on DENY_LONG, a hand-widened
# minimax-([a-z]+-)?[0-9]) was itself replaced before landing, not just reworded around. Re-derived onto the
# actual shipped lines: narrow the grammar-anchored minimax rule back to the literal "-m<digit>" shape and
# the grammar-anchored ling/ring rule back to the two literal tags 24CONF-P7 named, and drop the step line
# entirely (step was wholly new in 24LINEAGE-P3 -- there is no pre-fix step rule to revert to). Leaves the
# yi/bge/gte lines untouched, so `TestGLin_a2_BareOllamaTagsAreCaught` stays green under this mutant and only
# `TestGLin_a3_SiblingOllamaTagsAreCaught` (this gate) goes red -- the defect is scoped to the sibling widening,
# not the tier below it. Verified via --apply-all this round (build/sweep-r160.out showed this mutant,
# alongside `a`/`a2`, FAILED TO APPLY against the landed code).
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant a3-drop-24lineage-p3-fix: ${f} is missing" >&2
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
    "DENY_SHORT=\"${DENY_SHORT}|(^|[^[:alnum:]])minimax-m[0-9]\"\n"
    "DENY_SHORT=\"${DENY_SHORT}|ling-mini|ring-1t\"\n"
)
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant a3-drop-24lineage-p3-fix: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant a3-drop-24lineage-p3-fix: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or old in r:
    sys.exit("mutant a3-drop-24lineage-p3-fix: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant a3-drop-24lineage-p3-fix: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant a3-drop-24lineage-p3-fix applied: ${f}"
