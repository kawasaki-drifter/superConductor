#!/usr/bin/env sh
# MUTANT (G1.1a) — Serve stops refusing on digest mismatch: it serves the swapped blob.
#
# This is docs/04 #7 reproduced exactly — THE defect this whole unit exists to stop. The
# previous build bound the tier to the Ollama TAG, so `ollama cp qwen3.5:35b olmo3-instruct:32b`
# made the router serve a T3 foreign blob while stamping T1 / AI2 (US) / Apache-2.0. Here the
# router still hashes the bytes but no longer ACTS on the mismatch — a one-condition slip a tired
# dev ships ("temporarily disable the check"). The swapped blob then serves. G1.1a must go RED.
#
# `got` stays referenced (the condition still names it), so this compiles — it is a real,
# shippable regression, not a compile break. Verified against CODE, explicit if/then.
set -eu

perl -0pi -e 's/if got != e\.Digest \{/if false && got != e.Digest {/' services/router/router.go

if ! grep -qE 'if false && got != e\.Digest \{' services/router/router.go; then
    echo "g11a: the digest-refusal condition was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0
