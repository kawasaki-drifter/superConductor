#!/usr/bin/env sh
# MUTANT (G-SBLF-a) — frontedLeadIsBaselineCondition, the helper D-14's fix introduces, is made to always
# return false: its real body (tokenise the lead segment, find the scope-adjunct head at position 0, check
# the following word against baselineConditionMarkers) is left in place and computed, but the function
# returns `false` unconditionally instead of the computed value. This is the DATA-FLOW twin of
# gsblf-a-delete-the-carve-out: instead of short-circuiting the CALL SITE's guard, it guts the HELPER
# ITSELF, so a caller reading dropsFrontedAdjunct's guard line sees nothing wrong — the bug is one hop
# away, in a function whose name promises a real check and delivers nothing. This is the exact
# "a name pointing at nothing" shape `docs/04` antipattern #3 names.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the whole computation inside frontedLeadIsBaselineCondition
# (fields, clean, n := scopeAdjunctHeadLen(...)) — only the final `return` statement's expression changes.
# dropsFrontedAdjunct's own guard line is untouched. PREDICTED: G-SBLF-a RED (all four rows revert to
# REFUSED — the guard's second conjunct is never true, so the carve-out never fires); G-SBLF-b/-c GREEN,
# unchanged (b's rows already resolve the helper to false via a genuine marker mismatch, so forcing it to
# false changes nothing for them; c never calls dropsFrontedAdjunct's drop path at all).
#
# Verified against CODE, never comments: the anchor is the helper's own return statement.
set -eu
s=api/grounding/support.go

nret="$(grep -c -F '	return n > 0 && n < len(clean) && baselineConditionMarkers[clean[n]]' "${s}")"
nguard="$(grep -c -F '	if hasValueFlag && frontedLeadIsBaselineCondition(sentence[:i]) {' "${s}")"
if [ "${nret}" -ne 1 ] || [ "${nguard}" -ne 1 ]; then
    echo "gsblf-a-helper-always-false: expected exactly one helper return line and one call-site guard" >&2
    echo "        line in ${s}; found ${nret}, ${nguard}. The discriminator has been reshaped — re-author" >&2
    echo "        this mutant." >&2
    exit 1
fi

perl -pi -e 's/\treturn n > 0 && n < len\(clean\) && baselineConditionMarkers\[clean\[n\]\]/\treturn false \&\& n > 0 \&\& n < len(clean) \&\& baselineConditionMarkers[clean[n]]/' "${s}"

if grep -q -F '	return n > 0 && n < len(clean) && baselineConditionMarkers[clean[n]]' "${s}"; then
    echo "gsblf-a-helper-always-false: the original return expression survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	return false && n > 0 && n < len(clean) && baselineConditionMarkers[clean[n]]' "${s}"; then
    echo "gsblf-a-helper-always-false: the false-forced return is absent — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	if hasValueFlag && frontedLeadIsBaselineCondition(sentence[:i]) {' "${s}"; then
    echo "gsblf-a-helper-always-false: the call-site guard was changed as well. It must SURVIVE, so the" >&2
    echo "        RED attributes to the helper's own body, not to its caller." >&2
    exit 1
fi
