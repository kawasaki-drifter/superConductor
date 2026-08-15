#!/usr/bin/env sh
# MUTANT (G-FPP-e) — THE RECORDED CEILING, CLOSED THE NAIVE WAY, AND WHAT IT COSTS ON THE WIRE. Two ordinary
# prepositions — `at` and `from` — are added to the scope-adjunct head table, and the veto starts refusing
# claims the product SERVES `measured` and cited today.
#
# THE STORY, AND EVERY ROUND OF THIS ARC HAS ALREADY WRITTEN IT DOWN. `scopeAdjunctHeads` is a LIST; its own
# comment says so; `CONTRACT` §6 residual 5 carries it, `REPORT-24GROUND-P16-builder.md` §4 measured seven of
# seven unlisted heads still admitted trailing, and `REPORT-24GROUND-P17-builder.md` HOLE 2 measured it a
# third time from the other direction. The obvious repair for a list that misses things is to add the missing
# things. `at` and `from` are the two most obviously "missing" prepositions in the corpus vocabulary, the
# change is one line, and it greens nothing that was failing — it just quietly starts refusing.
#
# WHAT IT COSTS, WHICH IS THE WHOLE POINT OF THE ARM. `G-FPP-e2` is `cmd/scd/verbs_gate.go:240` — the claim
# `gates/verb-cite` proposes against the CITE-3 chunk, SERVED `measured` and cited on the wire — and it drops
# a trailing `at the second bridge`. `G-FPP-e4` is `gates/grounding-frame-class` `G-FRC-e3`, a source phrase
# (`from the Denver depot`) the table's comment says is DELIBERATELY absent for exactly this reason. Both go
# REFUSED. That is `docs/01` §7's over-refusal wall reached by a change that reads like an improvement, and
# `FPP-2` — the floor is WHICH material, never where, how much, or how marked — is what it breaks.
#
# WHY IT IS THIS AND NOT "REFUSE EVERY COMMA-LESS PREPOSITIONAL OPENING" (`CONTRACT` §7 item 3's wording).
# Measured while authoring: NO row of `G-FPP-e` opens with a preposition — six open with `The`, one with
# `Valve A`, and `e3` opens with the subordinator `Once` and carries a comma — so that mutation cannot reach
# this arm at all; it reds `G-FPP-d`, which is the arm the mutant beside this one covers by a different and
# smaller change. The prediction was wrong about the mechanism, and the correction is recorded in
# REVIEW-r129 §3 rather than papered over by renaming the file.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the retained-token bound, the condition-(6) and condition-(5)
# guards, the coordinator bound, the empty-phrase skip and the survival test. The head table is WIDENED, never
# emptied — the four original rows are asserted present — so a RED attributes to over-refusal on content and
# not to the veto having been switched off.
#
# PREDICTED (a hypothesis, measured at acceptance and recorded in REVIEW-r129): `G-FPP-e` RED (rows e2 and
# e4); `-a`, `-b`, `-c`, `-d` and `-r` GREEN, because on every one of their chunks an `at`/`from` phrase is
# truncated by the retained-token bound to the head alone and skipped as structure.
#
# Verified against CODE, never comments: the anchor is the table declaration and its four class rows.
set -eu
s=api/grounding/support.go

ntable="$(grep -c -F 'var scopeAdjunctHeads = map[string]bool{' "${s}" || true)"
ncirc="$(grep -c -F '"under": true, "given": true, "absent": true, "notwithstanding": true,' "${s}" || true)"
nrestr="$(grep -c -F '"for": true, "excluding": true, "except for": true, "other than": true,' "${s}" || true)"
nauth="$(grep -c -F '"per": true, "as per": true, "pursuant to": true, "in accordance with": true,' "${s}" || true)"
nbound="$(grep -c -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}" || true)"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}" || true)"
if [ "${ntable}" -ne 1 ] || [ "${ncirc}" -ne 1 ] || [ "${nrestr}" -ne 1 ] || [ "${nauth}" -ne 1 ] \
   || [ "${nbound}" -ne 1 ] || [ "${nscope}" -ne 1 ]; then
    echo "gfpp-e-widen-the-head-set-onto-the-served-floor: expected exactly one head table with its" >&2
    echo "        CIRCUMSTANCE, RESTRICTION and AUTHORITY rows, one retained-token bound and one" >&2
    echo "        condition-(6) guard in ${s}; found ${ntable}, ${ncirc}, ${nrestr}, ${nauth}," >&2
    echo "        ${nbound}, ${nscope}. The veto has been reshaped — re-author this mutant." >&2
    exit 1
fi

# The two prepositions the table's own comment excludes on purpose, admitted to it.
perl -0pi -e 's/var scopeAdjunctHeads = map\[string\]bool\{\n/var scopeAdjunctHeads = map[string]bool\{\n\t\/\/ MUTANT: the recorded head-set ceiling, closed by enumeration.\n\t"at": true, "from": true,\n\n/' "${s}"

if ! grep -q -F '	"at": true, "from": true,' "${s}"; then
    echo "gfpp-e-widen-the-head-set-onto-the-served-floor: the widened rows are absent — mutation did" >&2
    echo "        not apply." >&2
    exit 1
fi
if ! grep -q -F '"under": true, "given": true, "absent": true, "notwithstanding": true,' "${s}"; then
    echo "gfpp-e-widen-the-head-set-onto-the-served-floor: the CIRCUMSTANCE row was destroyed. The table" >&2
    echo "        must be WIDENED, not replaced, so the RED attributes to over-refusal." >&2
    exit 1
fi
if ! grep -q -F '"per": true, "as per": true, "pursuant to": true, "in accordance with": true,' "${s}"; then
    echo "gfpp-e-widen-the-head-set-onto-the-served-floor: the AUTHORITY row was destroyed." >&2
    exit 1
fi
if ! grep -q -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}"; then
    echo "gfpp-e-widen-the-head-set-onto-the-served-floor: the retained-token bound was removed as well." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfpp-e-widen-the-head-set-onto-the-served-floor: the condition-(6) guard was removed as well." >&2
    exit 1
fi
