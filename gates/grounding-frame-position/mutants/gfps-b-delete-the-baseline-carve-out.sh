#!/usr/bin/env sh
# MUTANT (G-FPS-b) — SBL-1's carve-out inside condition 6 (`dropsScopeAdjunct`) is deleted: the guard that
# recognises a baseline/reference-condition qualifier on a flagged value is short-circuited to `false`, so
# EVERY scope adjunct on a flagged value — including the shipped sentence's own "under standard load" — falls
# straight through to the ordinary, unwidened drop test again.
#
# WHY THIS IS `G-FPS-b`'s OWN CERTIFYING MUTANT, ADDED AT THE RE-RECORDING (change log #4, D-13/D-14,
# `ops/conductor/DECISIONS-LOG.md`, delegated, 2026-09-21). `G-FPS-b` was re-recorded from REFUSED to ADMITTED
# for both `b1F_fronted_shipped` and `b1T_trailing_shipped`, because SBL-1/SBLF-1 (gates/grounding-scope-
# baseline, gates/grounding-scope-baseline-fronted) carve the baseline-qualifier class out of conditions 6 and
# 5 respectively. MEASURED before writing this mutant: deleting condition 6's WHOLE guard (the pre-existing
# `gfps-b-restore-the-leading-site-only-rule` mutation) is VACUOUS against the re-recorded `G-FPS-b`, because
# it removes the SBL-1 carve-out AND the base refusal together, and `b1T_trailing_shipped` — refused by
# neither before nor after — never moves. Deleting ONLY the carve-out (this mutant), leaving the base
# position-independent refusal intact, reproduces exactly the regression that would matter here: the shipped
# sentence's baseline qualifier stops being recognised as non-scope-bearing and is refused again.
#
# `b1T_trailing_shipped` is caught here (condition 6 is the only guard that reads it — it carries no comma, so
# condition 5/dropsFrontedAdjunct never runs on it at all). `b1F_fronted_shipped` is NOT expected to move under
# this mutation alone — its own, independent carve-out lives in `frontedLeadIsBaselineCondition` (condition 5),
# untouched here — but `census()` fails the whole subtest on ANY row mismatch, so one moving row is sufficient
# to red `G-FPS-b`.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: hasValueFlag's own computation, valueFlagWords,
# baselineConditionMarkers, condition 5's own independent guard, and every other condition — only the ONE
# guard line inside `dropsScopeAdjunct` is touched. This is the SAME mutation `gates/grounding-scope-
# baseline`'s own `gsbl-a-delete-the-carve-out` performs (same anchor, same shared source) — expected: the two
# gates observe the same mechanism through two independent fixture sets, which is depth, not duplication.
# PREDICTED: `G-FPS-b` RED (`b1T_trailing_shipped` reverts to REFUSED, mismatching its re-recorded ADMITTED
# requirement); `G-FPS-a`/`-c`/`-d`/`-e`/`-r` GREEN, unchanged (none of their rows carry a valueFlagWords flag).
#
# Verified against CODE, never comments: the anchor is the guard line itself.
set -eu
s=api/grounding/support.go

nguard="$(grep -c -F '		if hasValueFlag && i+n < len(clean) && baselineConditionMarkers[clean[i+n]] {' "${s}")"
nflag="$(grep -c -F '	hasValueFlag := false' "${s}")"
if [ "${nguard}" -ne 1 ] || [ "${nflag}" -lt 1 ]; then
    echo "gfps-b-delete-the-baseline-carve-out: expected exactly one condition-6 guard line and at least one" >&2
    echo "        hasValueFlag init in ${s}; found ${nguard}, ${nflag}. The discriminator has been reshaped —" >&2
    echo "        re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\t\tif hasValueFlag && i\+n < len\(clean\) && baselineConditionMarkers\[clean\[i\+n\]\] \{/\t\tif hasValueFlag \&\& false {/' "${s}"

if grep -q -F '		if hasValueFlag && i+n < len(clean) && baselineConditionMarkers[clean[i+n]] {' "${s}"; then
    echo "gfps-b-delete-the-baseline-carve-out: the guard condition survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '		if hasValueFlag && false {' "${s}"; then
    echo "gfps-b-delete-the-baseline-carve-out: the short-circuited guard is absent — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	if hasValueFlag && frontedLeadIsBaselineCondition(sentence[:i]) {' "${s}"; then
    echo "gfps-b-delete-the-baseline-carve-out: condition 5's own, independent guard was changed as well. It" >&2
    echo "        must SURVIVE, so the RED attributes to condition 6's carve-out alone." >&2
    exit 1
fi
