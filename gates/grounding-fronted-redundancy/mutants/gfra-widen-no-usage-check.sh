#!/usr/bin/env sh
# MUTANT (G-FRA-widen-no-usage-check) — CONTRACT §6 item 2 (corrected at acceptance, change-log #2).
# Deletes mainClauseRenamesLead's final loop, the one that requires the CLAIM to actually use the
# main-clause's own renaming tokens before treating the fronted segment as redundant. Without it, the
# carve-out fires whenever the sentence SHAPE matches (a short bare NP closed by a second comma, sharing
# no vocabulary with the fronted lead) regardless of what the claim itself says — "treating ANY claim
# that drops a fronted segment as safe ... regardless of whether the rest of the claim still matches the
# sentence," exactly CONTRACT §6 item 2's own description of the risk.
#
# MEASURED BEFORE THIS SCRIPT WAS WRITTEN (reviewer, acceptance pass, same day): against the ORIGINAL two
# controls (ctl-relocated/ctl-dropped) this widening is UNREALIZABLE — both are refused by mechanisms
# CONTRACT §0 already measured as independent of dropsFrontedAdjunct, confirmed again directly (even an
# unconditional `return true` leaves them refused). G-FRA-ctl-no-referent was added this same pass
# (CONTRACT change-log #2) specifically because it is the one row whose refusal routes THROUGH this exact
# loop — it has no form of the renaming anywhere in its claim text, so only this check, not any other
# guard, keeps it refused.
#
# Verified against CODE, never comments: the anchor is the exact loop from
# REPORT-grounding-fronted-redundancy-builder.md's mainClauseRenamesLead (api/grounding/support.go,
# 517fa0193).
#
# PREDICTED EFFECT: G-FRA-ctl-no-referent goes RED (wrongly admitted). G-FRA-bare / G-FRA-the-bare /
# G-FRA-ctl-relocated / G-FRA-ctl-dropped stay green — the first two because they already pass this loop
# today (their claims already use the renaming), the second two because they are refused by mechanisms
# independent of this function entirely (MEASURED, not assumed, per the note above).
set -eu
s=api/grounding/support.go

anchor='	for _, t := range renaming {
		if !claimSet[t] {
			return false // the claim did not use this renaming either: nothing established the referent
		}
	}
	return true
}'

replacement='	// MUTANT gfra-widen-no-usage-check: claim-usage requirement removed, carve-out now unconditional.
	return true
}'

# 24CONF-P38: the precondition anchors on the SAME full multi-line block the replacement step below
# matches against, not a bare single-line idiom count (`if !claimSet[t] {` is common Go shape, and
# G-CLD's secondDisjunctByFullName — accepted into this same file the same day — introduced a second,
# textually-identical line inside an unrelated function; a one-line count tripped a false "reshaped"
# abort though this mutant's actual, unique, multi-line anchor was untouched). Checking count-of-the-
# full-anchor here is exactly what python3's own replace step already verifies — one check, not two that
# can drift.
#
# POSTCONDITION, same fix applied a second place (reviewer, mutant pass, 24GROUND-P50 round): the
# original tail of this script re-checked success with the SAME bare one-line idiom (`if !claimSet[t] {`)
# the precondition fix above had already moved away from. G-CLD's secondDisjunctByFullName (api/grounding/
# support.go ~2852) made that idiom non-unique in the file BEFORE this script's mutation ever runs, so
# even a correct, successful replacement of THIS block (mainClauseRenamesLead's loop) still leaves one
# textually-identical line in the file — the bare grep found CLD's unrelated line and reported "the
# original usage-check survived" on a mutation that had, in fact, applied. MEASURED: --apply-all failed
# this mutant with the tree already correctly mutated (confirmed via `git diff` before the forced
# restore). The postcondition now asks the same exact-count question the precondition and the replace
# step already answer — anchor absent, replacement present — inside the one python pass, rather than a
# second, cruder bash check that can drift from it exactly as the precondition already had.
python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
n = text.count(anchor)
if n != 1:
    sys.stderr.write(
        "gfra-widen-no-usage-check: expected the claimSet usage-check block exactly once in " + path +
        "; found " + str(n) + ".\n        The fix has been reshaped — re-author this mutant.\n"
    )
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
text2 = open(path).read()
if anchor in text2:
    sys.stderr.write("gfra-widen-no-usage-check: the original usage-check block survived.\n")
    sys.exit(1)
if replacement not in text2:
    sys.stderr.write("gfra-widen-no-usage-check: mutation did not apply.\n")
    sys.exit(1)
PYEOF
