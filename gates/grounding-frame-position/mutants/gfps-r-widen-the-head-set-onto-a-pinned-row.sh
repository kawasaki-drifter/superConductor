#!/usr/bin/env sh
# MUTANT (G-FPS-r) — two more prepositions join the scope-adjunct head set, and two rows this unit pinned
# ADMITTED — with the doubt recorded, because this reviewer was NOT sure they deserved to be — become
# REFUSED. The residual moves and nobody writes it down. CONTRACT §7 item 4, CORRECTED.
#
# CONTRACT §7's HYPOTHESIS WAS NOT AVAILABLE AND THIS IS THE CORRECTION (recorded in the change log and in
# REVIEW-r128 §3). §7 item 4 asked for `gfps-r-close-the-medial-site` — "treat medial material as
# frame-bearing, `G-FPS-r` RED". **The builder measured it unavailable and was right** (`REPORT` §5a): the
# medial site was closed by the landed fix as a side effect of position-independence, so there is nothing to
# add; and the prediction did not follow even in principle, because `r1`/`r2` are pinned REFUSED and treating
# medial material as frame-bearing keeps them refused. A mutant can only red a pinned-REFUSED row by making
# it ADMIT, or a pinned-ADMITTED row by making it REFUSE. This one takes the second route, which is the
# direction `FRC-4` says nobody watches.
#
# WHY THAT DIRECTION IS THE ONE WORTH GATING. `G-FPS-r` is not a regression guard in the ordinary sense: it
# pins what this unit does NOT close, so that a ceiling cannot quietly become stale coverage. A residual that
# IMPROVES must be RE-RECORDED — a reviewer's act on a contract, with a reason and a change-log row — and the
# failure mode is that somebody widens a table, the arguable rows silently close, and the contract goes on
# claiming a reach the product no longer has. `r5` (*"… in a star pattern."*, shipped) and `r6` (*"… of the
# initiating alarm."*, shipped) are exactly those rows, and `FPS-3` says in writing that the reviewer doubted
# them. **A future round may well decide `r6` IS a live over-claim.** When it does, this arm must be what
# stops it landing silently.
#
# THE STORY, AND IT IS ALREADY WRITTEN IN THE PRODUCT. The head table's own comment says `from`, `in`, `of`,
# `at`, `to`, `with` and `by` are DELIBERATELY ABSENT, each heading a scope-bearing phrase sometimes and a
# participant or manner phrase far more often. The next round that wants one more row closed adds the two
# that look most like conditions. It is one line, it closes real over-claims, and it moves a pinned ceiling.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the whole mechanism — guard, boundary scan, escape, coordinator
# bound — and every other head. Only the table widens. PREDICTED (a hypothesis, measured at acceptance):
# `G-FPS-r` RED; `-a` `-b` `-c` `-d` `-e` GREEN (no row of those tables carries a bare `in` or `of` whose
# phrase the claim drops).
#
# Verified against CODE, never comments: the anchor is the CIRCUMSTANCE block of the head table.
set -eu
s=api/grounding/support.go

nrow="$(grep -c -F '	"in the absence of": true, "in the case of": true,' "${s}")"
nheads="$(grep -c -F '"under": true, "given": true, "absent": true, "notwithstanding": true,' "${s}")"
nguard="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
nsurv="$(grep -c -F '				dropped = false // some of the phrase survived into the claim: shortened, not dropped' "${s}")"
# `|| true`: this count is EXPECTED to be zero, and `grep -c` exits 1 on zero matches, which under `set -e`
# aborts the script before the mutation — the failure `REVIEW-r127` had to repair in `gfrc-r` and which this
# author reproduced verbatim at first run (REVIEW-r128 §6). The guard is the fix, not the expectation.
nbare="$(grep -c -F '	"in": true, "of": true,' "${s}" || true)"
if [ "${nrow}" -ne 1 ] || [ "${nheads}" -ne 1 ] || [ "${nguard}" -ne 1 ] || [ "${nsurv}" -ne 1 ] || [ "${nbare}" -ne 0 ]; then
    echo "gfps-r-widen-the-head-set-onto-a-pinned-row: expected exactly one multi-word CIRCUMSTANCE" >&2
    echo "        row, one single-word CIRCUMSTANCE row, one condition-(6) guard, one survival test" >&2
    echo "        and NO pre-existing bare in/of row in ${s}; found ${nrow}, ${nheads}, ${nguard}," >&2
    echo "        ${nsurv}, ${nbare}. The head table has been reshaped — re-author this mutant." >&2
    exit 1
fi

# Two more prepositions on the list. Nothing else changes.
perl -0pi -e 's/^\t"in the absence of": true, "in the case of": true,\n/\t"in the absence of": true, "in the case of": true,\n\t"in": true, "of": true,\n/m' "${s}"

if ! grep -q -F '	"in": true, "of": true,' "${s}"; then
    echo "gfps-r-widen-the-head-set-onto-a-pinned-row: the widened row is absent — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! grep -q -F '	"in the absence of": true, "in the case of": true,' "${s}"; then
    echo "gfps-r-widen-the-head-set-onto-a-pinned-row: the multi-word row was replaced rather than" >&2
    echo "        added to. Longest-match must still reach it, or the RED attributes to losing a head." >&2
    exit 1
fi
if ! grep -q -F '				dropped = false // some of the phrase survived into the claim: shortened, not dropped' "${s}"; then
    echo "gfps-r-widen-the-head-set-onto-a-pinned-row: the survival escape was removed as well. It" >&2
    echo "        must survive, or this mutant is gfps-d's." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfps-r-widen-the-head-set-onto-a-pinned-row: the condition-(6) guard was removed as well." >&2
    exit 1
fi
