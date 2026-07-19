#!/usr/bin/env sh
# MUTANT (G-L4.2d, POSITIVE half) — the scope door refuses EVERY scope, even the real three.
#
# G-L4.2d's negative half (refuse corpus:write) is satisfied VACUOUSLY by a door that refuses every
# scope. This mutant IS that door: the check fires unconditionally (if true), so even a manifest
# declaring corpus:read is refused. That is why the gate's positive assertion — "the door must ADMIT
# the closed vocabulary, not reject everything" — is load-bearing. A real inverted-check regression.
# TestGL42d must go RED at the first check (the corpus:read pack is refused).
#
# `s` stays referenced in the Errorf, so this compiles. Verified against CODE. Explicit if/then.
set -eu

perl -pi -e 's/if !validScopes\[s\] \{/if true {/' services/plugin/manifest.go

# Witness against CODE: the real scope predicate is gone (replaced by an always-true guard).
if grep -q '!validScopes\[s\]' services/plugin/manifest.go; then
    echo "g-l42d-rejects-all-scopes: the scope predicate is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
