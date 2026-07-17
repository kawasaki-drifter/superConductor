#!/usr/bin/env sh
# MUTANT (G-S1c) — a bypass parameter is added to Screen ("always on" becomes a flag).
#
# This is the exact defect the contract forbids: a `trusted` argument that skips screening. The
# code compiles fine as a product change — the danger is precisely that it looks reasonable. The
# gate's proof is STRUCTURAL: `var f func(string) guard.Verdict = guard.Screen` no longer type-
# checks once Screen grows a second parameter, so the s1 gate package fails to compile and
# TestGS1c goes RED. "Always on, in every mode" is enforced by the type, not a scan.
#
# Verified against CODE: Screen's signature now carries the second parameter.
set -eu

perl -0pi -e 's/func Screen\(text string\) Verdict \{/func Screen(text string, trusted bool) Verdict {\n\tif trusted {\n\t\treturn Verdict{}\n\t}/' services/guard/injection.go

if ! grep -q 'func Screen(text string, trusted bool) Verdict {' services/guard/injection.go; then
    echo "g-s1c: the bypass parameter was not added — mutation did not apply" >&2
    exit 1
fi
exit 0
