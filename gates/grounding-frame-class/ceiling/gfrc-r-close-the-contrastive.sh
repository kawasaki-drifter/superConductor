#!/usr/bin/env sh
# CEILING PROBE (G-FRC-r) — MOVED HERE 2026-10-13 (REVIEW-r285), MEASURED VACUOUS, NOT A SCRIPT BUG.
#
# THIS WAS A `mutants/` MUTANT UNTIL TODAY (`gfrc-r-close-the-contrastive`, accepted at the unit's own
# authoring and re-authored once already, REVIEW-r128 §4). It is moved here because re-running it this
# round (fixing the TEXT-ANCHOR rot `24GROUND-P56`'s FCB-3 carve-out caused — see git history on this
# file) surfaced that the mutation no longer reds `G-FRC-r`, and the cause is NOT a stale anchor: it is a
# real interaction between this mutation and `frameOperatorsScoped`'s own FCB-3 trailing-position
# exemption, measured directly (a standalone `api/grounding` test calling `frameGuard`/`ChunkBacksClaim`
# on the two witnesses, both before and after this file's own mutation — see REVIEW-r285 for the full
# trace).
#
# THE MECHANISM, MEASURED. `G-FRC-r`'s pinned witness `r1` is *"The pump delivers 300 litres per minute,
# but the sensor was faulty."* ⊢ *"The pump delivers 300 litres per minute."* — a COMMA precedes `but`,
# so `frameClauseSplit` puts it in the TRAILING segment (`rest`), not `lead`. `frameOperatorsScoped`'s own
# FCB-3 logic (24GROUND-P56, added AFTER this mutant was last re-authored) then asks two questions of a
# trailing segment's own operators: (1) does the segment share any token with the claim
# (`frameClauseOverlapsClaim`) — no, `rest` is about the SENSOR, the claim is about the PUMP's flow rate;
# (2) if not, is the operator a member of `conditionClassOperators` — and `but` is NOT in that table (it
# is a CONTRASTIVE coordinator, a different one of `24GROUND-P14`'s six frame classes entirely; only
# CONDITION-class operators are carried across a no-overlap trailing boundary). So `but` is silently
# DROPPED from `required` regardless of whether `frameOperators` (the table this mutation edits) lists it
# — the FCB-3 exemption, by design, no longer lets a bare `frameOperators` entry reach a non-overlapping
# trailing clause unless it is ALSO in `conditionClassOperators`.
#
# WHY THIS IS NOT THE SAME CASE AS `e2` (`contentFloorCases`, `gates/grounding-support`'s per-clause
# witness), WHICH THIS MUTATION STILL REDS CORRECTLY: `e2`'s witness — *"Valve A will open but valve B
# will not open."* — has NO comma, so the whole sentence is `lead`, FCB-3's trailing-position exemption
# never triggers, and the bare `frameOperators["but"]` edit this file makes is sufficient. The two
# witnesses that were "two arms red for one edit" at this mutant's original authoring (REVIEW-r127/r128)
# have DIVERGED: one is still reachable through a single-table edit, the pinned residual `r1` is not.
#
# WHAT WOULD CLOSE THIS CEILING: adding `"but": true` to `conditionClassOperators` AS WELL AS
# `frameOperators`. Deliberately NOT done here: `conditionClassOperators` is semantically the CONDITION
# class (if/unless/once/pending/subject-to/...), and `but` is the CONTRASTIVE class — forcing it into that
# table to make one test pass is the mechanism-shaped mutation this unit's own §0 discipline (gprj's
# sibling contract) warns against, not "the contrastive coordinator becomes frame material" as plainly
# stated. The HONEST reading is that FCB-3 added an UNDOCUMENTED SECOND GATE a future fix for the
# contrastive class would also have to clear, and that coupling — not this probe — is what is worth a
# reviewer's or operator's attention if the contrastive class is ever revisited.
#
# `e2`'s own mutant-pass status is unaffected: `gfrc-e-declare-every-unlisted-token-frame-bearing` (a
# DIFFERENT mutation, declaring every token frame-bearing rather than naming `but` specifically) still
# reds `G-FRC-e` directly, and this file's ORIGINAL two-arm claim ("G-FRC-r reds AND G-FRC-e reds with
# it") was never re-verified against `contentFloorCases`' OWN mutant; this probe only speaks to `G-FRC-r`.
#
# Run standalone to reproduce the measurement (it will report VACUOUS, which is the point):
#   sh scripts/mutants.sh --apply gates/grounding-frame-class/ceiling/gfrc-r-close-the-contrastive.sh
set -eu
s=api/grounding/support.go

butInLexicon() {
    perl -0ne 'exit(/var frameOperators = map\[string\]bool\{(?:(?!\n\}\n).)*"but": true(?:(?!\n\}\n).)*\n\}/s ? 0 : 1)' "${s}"
}

nrow="$(grep -c '^	"if": true, "unless": true, "once": true, "provided": true, "providing": true,$' "${s}" || true)"
nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}" || true)"
nand="$(grep -c '"and": true' "${s}" || true)"
nor="$(grep -c '"or": true' "${s}" || true)"
if [ "${nrow}" -lt 1 ] || [ "${nadj}" -ne 1 ]; then
    echo "gfrc-r-close-the-contrastive: expected at least one CONDITION block head and exactly one" >&2
    echo "        condition-(5) guard in ${s}; found ${nrow} and ${nadj}. The lexicon has been" >&2
    echo "        reshaped — re-author this probe." >&2
    exit 1
fi
if butInLexicon; then
    echo "gfrc-r-close-the-contrastive: 'but' is ALREADY an entry of the frame lexicon — re-author." >&2
    exit 1
fi

perl -0pi -e 's/(var frameOperators = map\[string\]bool\{(?:(?!\n\}\n).)*?)\t"if": true, "unless": true, "once": true, "provided": true, "providing": true,\n/${1}\t"but": true,\n\t"if": true, "unless": true, "once": true, "provided": true, "providing": true,\n/s' "${s}"

if ! grep -q '^	"but": true,$' "${s}"; then
    echo "gfrc-r-close-the-contrastive: the contrastive row is not in the lexicon — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! butInLexicon; then
    echo "gfrc-r-close-the-contrastive: 'but' is present in the file but NOT as an entry of the frame" >&2
    echo "        lexicon — the anchor matched somewhere else and the mutation did not do what it says." >&2
    exit 1
fi
if [ "$(grep -c '^	"but": true,$' "${s}" || true)" -ne 1 ]; then
    echo "gfrc-r-close-the-contrastive: the contrastive row was added more than once — re-author." >&2
    exit 1
fi
if [ "$(grep -c '"and": true' "${s}")" -ne "${nand}" ] || [ "$(grep -c '"or": true' "${s}")" -ne "${nor}" ]; then
    echo "gfrc-r-close-the-contrastive: another coordinator was closed alongside 'but' — re-author." >&2
    exit 1
fi
exit 0
