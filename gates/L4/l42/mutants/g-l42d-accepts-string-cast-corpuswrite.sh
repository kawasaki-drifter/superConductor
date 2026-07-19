#!/usr/bin/env sh
# MUTANT (G-L4.2d, negative half) — Load stops refusing an off-vocabulary data scope.
#
# docs/04 #4 / L2.2 reproduced by the exact route G-L4.2c cannot see: the missing CorpusWrite const
# stops corpus-write being NAMED, but DataScope is a string type, so plugin.DataScope("corpus:write")
# compiles. Load's door check is what refuses it. This neuters that check (if false && ...), so a
# manifest declaring a string-cast corpus:write loads clean — the L2.2 invariant defeated at the
# plugin layer, a one-token "temporarily disable the check" slip. TestGL42d must go RED (the rogue
# corpus:write pack loads).
#
# The condition still names validScopes[s], so it compiles. Companion: g-l42d-rejects-all-scopes
# proves the ADMIT half. Verified against CODE. Explicit if/then.
set -eu

perl -pi -e 's/if !validScopes\[s\] \{/if false \&\& !validScopes[s] {/' services/plugin/manifest.go

if ! grep -q 'if false && !validScopes\[s\] {' services/plugin/manifest.go; then
    echo "g-l42d-accepts-string-cast-corpuswrite: the scope door check was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0
