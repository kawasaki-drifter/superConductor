#!/usr/bin/env sh
# MUTANT (G-L4.2b, POSITIVE half) — the vocabulary check refuses EVERYTHING, even the real six.
#
# G-L4.2b's negative half (refuse off-vocab) is satisfied VACUOUSLY by a Load that refuses every
# capability. This mutant IS that Load: the check fires unconditionally (if true), so even a manifest
# declaring router's canonical six (reason/code/embed/rerank/guard/asr) is refused. That is why the
# gate's positive assertion — "the vocabulary check must ADMIT the closed set, not reject everything"
# — is load-bearing. A real inverted-check regression. TestGL42b_OffVocabularyCapabilityRefused must
# go RED at the first check (the six-capability pack is refused).
#
# `c` stays referenced in the Errorf, so this compiles. Verified against CODE. Explicit if/then.
set -eu

perl -pi -e 's/if !validCaps\[c\] \{/if true {/' services/plugin/manifest.go

# Witness against CODE: the real vocabulary predicate is gone (replaced by an always-true guard).
if grep -q '!validCaps\[c\]' services/plugin/manifest.go; then
    echo "g-l42b-rejects-real-six: the vocabulary predicate is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
