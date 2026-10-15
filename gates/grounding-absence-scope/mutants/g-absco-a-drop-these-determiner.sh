#!/usr/bin/env sh
# MUTANT (G-ABSSCO-a) -- drop the "these"/"this" demonstrative determiners from absenceScopeNounRE,
# leaving "the"/"those" standing. "No successor to the appliance is mentioned in these documents."
# (G-ABSSCO-a's own claim) no longer matches the scope-noun regex -- the demonstrative determiner is
# gone -- so assertsAbsence returns false, the cap never fires, and the claim ships class=measured, cited,
# unverifiable from one chunk: exactly 24GROUND-P59's own measured defect, restored for this one
# determiner. G-ABSSCO-b ("the source material") and G-ABSSCO-c ("the supplied documents") both use "the"
# and stay capped; G-ABSSCO-d (the mirror control) is untouched by this axis-2 narrowing.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c '(?:the|these|those|this)' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-absco-a-drop-these-determiner: expected exactly one '(?:the|these|those|this)' determiner" >&2
    echo "                                 group in ${f}; found ${n}. absenceScopeNounRE has been" >&2
    echo "                                 reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\(\?:the\|these\|those\|this\)/(?:the|those|this)/' "${f}"

if grep -qF '(?:the|these|those|this)' "${f}"; then
    echo "g-absco-a-drop-these-determiner: the original determiner group survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '(?:the|those|this)' "${f}"; then
    echo "g-absco-a-drop-these-determiner: the narrowed determiner group is missing -- mutation did not" >&2
    echo "                                 apply as expected." >&2
    exit 1
fi
exit 0
