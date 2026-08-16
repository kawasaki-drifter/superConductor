#!/usr/bin/env sh
# MUTANT (G-DNW, direction 2 of CONTRACT.md §4): denialGuard widens from "marker attached to the claim's own
# span" to "marker present anywhere in the sentence" — the refuse-everything-on-this-axis degenerate
# CONTRACT.md §2 names explicitly. ctl-unrelated-marker's "false alarm" clause, nowhere near the claim's
# span, now trips the guard and the genuinely-stated claim is over-refused.
set -eu
f=api/grounding/support.go
grep -q "return !prefixDenies(before) && !postfixDenies(after)" "${f}" || { echo "g-dnw-marker-anywhere: anchor not found" >&2; exit 1; }
perl -0pi -e 's/return !prefixDenies\(before\) && !postfixDenies\(after\)/for _, w := range strings.Fields(strings.ToLower(before + " " + after)) {\n\t\tif isDenialMarker(strings.Trim(w, ".,;:—-")) {\n\t\t\treturn false\n\t\t}\n\t}\n\treturn true/' "${f}"
grep -q "for _, w := range strings.Fields(strings.ToLower(before" "${f}" || { echo "g-dnw-marker-anywhere: did not apply" >&2; exit 1; }
exit 0
