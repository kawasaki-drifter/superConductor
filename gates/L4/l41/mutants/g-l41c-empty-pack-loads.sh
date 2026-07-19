#!/usr/bin/env sh
# MUTANT (G-L4.1c) — Load no longer refuses a zero-tool pack.
#
# docs/04 #6 reproduced one layer up from L1.1's G1.1b: v1 verified/loaded an EMPTY set and reported
# success. This deletes the len(m.tools)==0 guard, so an all-declaration, no-tool pack (capabilities
# and scopes but nothing behind them) Loads clean — a capability surface with no tools, reported as
# loaded. TestGL41c_EmptyPackRefused must go RED (Load returns nil error on the hollow pack).
#
# Verified against CODE: the empty guard is gone (its condition no longer appears). Explicit if/then.
set -eu

perl -0pi -e 's/\t\/\/ docs\/04 #6[^\n]*\n\tif len\(m\.tools\) == 0 \{.*?\n\t\}\n//s' services/plugin/manifest.go

if grep -q 'len(m.tools) == 0' services/plugin/manifest.go; then
    echo "g-l41c: the empty-pack guard is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
