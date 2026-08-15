#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 4 — THE FIX IS KEYED TO THE LITERAL "- " BULLET MARKER). `startsNewFact` stops
# treating a leading capital letter or digit as evidence of a new fact and recognises ONLY an explicit list
# marker (`listMarkerPrefix`). A markdown bullet list still segments correctly; a plain word-wrapped pair
# with no marker at all does not — it falls straight back to the pre-fix pooled behaviour.
#
# THE STORY. The finding's own witness shape ("- Valve A opens at 300 psi\n- Valve B opens at 900 psi") IS a
# bullet list, so a fix authored by staring only at that witness — the cheapest thing that turns it green —
# never has reason to touch the marker-less case, and `plain` is the rendering CONTRACT §3/the gate file's
# own comment (`g_seg_a_..._test.go:44-46`) name as existing FOR EXACTLY THIS.
#
# MEASURED, NOT PREDICTED. Run against the shipped fix (tree pinned to 8681be06, `git diff` non-empty,
# builds; `unicode/utf8` also removed, no longer used once the only DecodeRuneInString caller is deleted):
#
#   -a: bulleted subtests PASS (green, unaffected — the marker still drives the split), plain subtests FAIL
#   (RED — the cross-line recombination is admitted again, all four families) · -b/-d/-e green, unaffected ·
#   -c: bulleted subtests PASS, plain subtests FAIL (RED — the hedge pools across the line it does not
#   belong to again, all four families).
#
# THIS IS THE DISCRIMINATION `-a`/`-c` HAVING TWO RENDERINGS EACH BUYS: a mutant this narrow passes half of
# every arm's subtests and is still caught, because "plain" is not folded into "bulleted".
#
# Verified against CODE, never comments: the anchor is startsNewFact's own marker-then-case/digit body.
set -eu
s=api/grounding/support.go

nbody="$(grep -c -F '	r, _ := utf8.DecodeRuneInString(s)' "${s}" || true)"
if [ "${nbody}" -ne 1 ]; then
    echo "gseg-4-keyed-to-the-bullet-marker: expected exactly one startsNewFact case/digit fallback in" >&2
    echo "        ${s}; found ${nbody}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e '
s/\tif _, ok := listMarkerPrefix\(s\); ok \{\n\t\treturn true\n\t\}\n\tr, _ := utf8\.DecodeRuneInString\(s\)\n\treturn unicode\.IsUpper\(r\) \|\| unicode\.IsDigit\(r\)\n\}/\t_, ok := listMarkerPrefix(s)\n\treturn ok\n}/;
s/\t"unicode"\n\t"unicode\/utf8"\n/\t"unicode"\n/;
' "${s}"

if grep -q -F '	r, _ := utf8.DecodeRuneInString(s)' "${s}"; then
    echo "gseg-4-keyed-to-the-bullet-marker: the case/digit fallback survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	_, ok := listMarkerPrefix(s)' "${s}"; then
    echo "gseg-4-keyed-to-the-bullet-marker: the marker-only replacement is not present — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if grep -q -F '"unicode/utf8"' "${s}"; then
    echo "gseg-4-keyed-to-the-bullet-marker: the now-unused utf8 import survived — mutation did not fully" >&2
    echo "        apply (the build would fail on an unused import, misattributing the RED)." >&2
    exit 1
fi
if ! grep -q -F 'func listMarkerPrefix(s string) (string, bool) {' "${s}"; then
    echo "gseg-4-keyed-to-the-bullet-marker: listMarkerPrefix itself was removed as well. It must SURVIVE —" >&2
    echo "        this mutant narrows startsNewFact's OTHER branch, not the marker check." >&2
    exit 1
fi
