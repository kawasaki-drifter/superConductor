#!/usr/bin/env sh
# MUTANT (G-L4.2b, negative half) — Load stops refusing off-vocabulary capabilities.
#
# docs/04 #7/#10 reproduced: router.Capability is a string type, so router.Capability("teleport")
# COMPILES — the residual stringly-typed hole. This neuters the vocabulary check (if false && ...),
# so a manifest declaring a capability outside router's closed six loads clean. This is the exact
# shape that "went green over a regression" in v1 (a tag bound to a value off the real set). The
# condition still names validCaps[c], so it compiles — a one-token slip ("temporarily disable the
# check"). TestGL42b_OffVocabularyCapabilityRefused must go RED (the rogue 'teleport' pack loads).
#
# Companion: g-l42b-rejects-real-six proves the ADMIT half. Verified against CODE. Explicit if/then.
set -eu

perl -pi -e 's/if !validCaps\[c\] \{/if false \&\& !validCaps[c] {/' services/plugin/manifest.go

if ! grep -q 'if false && !validCaps\[c\] {' services/plugin/manifest.go; then
    echo "g-l42b-accepts-off-vocab: the capability vocabulary check was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0
