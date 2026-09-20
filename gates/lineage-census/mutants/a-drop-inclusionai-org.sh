#!/usr/bin/env sh
# MUTANT a-drop-inclusionai-org (gates/lineage-census, 24LINEAGE-P2 acceptance): delete the inclusionAI org token, so Ling/Ring published under it are no longer a family member.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script was
# reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the FILE
# and against `git diff`, never against a comment.
#
# RE-DERIVED 2026-09-19 (r158/24CONF-P7, post-acceptance mutant sweep): dropping only the "inclusionai" org
# token stopped reding TestGLin_a_PublishedNamesAreCaught -- VACUOUS, measured via --apply-all. Cause: the
# same 24CONF-P7 round added DISTINCTIVE tier tokens "ling-mini"/"ring-1t" (for the bare-ollama-tag gap,
# 24CONF-P7 item 3), and both fixture rows for this family ("inclusionAI/Ling-mini-2.0",
# "inclusionAI/Ring-1T") contain those substrings -- so the org token is now fully backstopped for every
# published name currently on file, the same "a named mutant can be backstopped outside its own scope"
# shape as REVIEW-r149's numericGuard/G-BNV finding. No un-backstopped inclusionAI name is on file to
# re-target the org-token-alone claim at (adding one without a verified publication would be fabricating
# census data, which this unit exists to prevent doing). Widened to drop the family's entire current token
# set -- org id AND both product-line tokens -- so the mutant again tests a real, fixture-backed defect: the
# census forgets the inclusionAI family outright. Same shape as the sibling a-drop-zhipu-family mutant.
#
# RE-DERIVED 2026-09-20 (D-8 grammar-anchor landing, 21955173e): anchor `old2` no longer occurs -- D-8 moved
# the ling/ring product-line tokens out of DENY_LONG's enumerated "ling-mini|ring-1t" entirely and into a
# grammar-anchored DENY_SHORT line, `(^|[^[:alnum:]])(ling|ring)-[[:alnum:]][[:alnum:].-]*`, which still
# backstops both fixture rows on its own (it matches "Ling-mini-2.0" and "Ring-1T" as substrings). Same
# defect shape as the 2026-09-19 re-derivation, one layer later: re-targeted `old2`/`new2` at that grammar
# line instead of the enumeration it replaced. Verified via --apply-all this round (build/sweep-r160.out
# showed both this mutant and its `a2`/`a3` siblings FAILED TO APPLY against the landed grammar-anchor code).
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant a-drop-inclusionai-org: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old1 = "seed-oss|inclusionai|rednote"
new1 = "seed-oss|rednote"
old2 = '\nDENY_SHORT="${DENY_SHORT}|(^|[^[:alnum:]])(ling|ring)-[[:alnum:]][[:alnum:].-]*"'
new2 = ''
s = open(p, encoding="utf-8").read()
for old, new, want in ((old1, new1, 1), (old2, new2, 1)):
    n = s.count(old)
    if n != want:
        sys.exit("mutant a-drop-inclusionai-org: anchor %r occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (old, n, want))
    t = s.replace(old, new)
    if t == s:
        sys.exit("mutant a-drop-inclusionai-org: replacement of %r is a no-op" % (old,))
    s = t
open(p, "w", encoding="utf-8").write(s)
r = open(p, encoding="utf-8").read()
if r != s or new1 not in r or old2 in r:
    sys.exit("mutant a-drop-inclusionai-org: the mutation did not land in the file")
# NOTE: does not additionally grep the whole file for "ling-mini"/"ring-1t" -- both remain in
# scripts/lineage.sh's own explanatory comment (naming the family it excludes), which is a
# mention, not a binding, and this unit's own G-LIN-b half says mentioning is free (docs/04 #5:
# a grep cannot tell code from prose). The anchor-count check above is the real verification.
PY
if git diff --quiet -- "${f}"; then
    echo "mutant a-drop-inclusionai-org: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant a-drop-inclusionai-org applied: ${f}"
