#!/usr/bin/env sh
# MUTANT (G1.3b) — LIVE. Neuter the §2.3 digest check so a swapped model is SERVED.
#
# This is the mutant that makes the whole LIVE milestone COUNT. If G1.3b stays green with the
# digest check disabled, then "tier bound to the weights on real Ollama" is cosmetic — the exact
# failure docs/04 #7 records (a T3 model served under a T1 stamp).
#
# Target: services/router/router.go — `if got != e.Digest {`  ->  `if false && got != e.Digest {`
# (never true, so Serve never refuses on mismatch; the swapped blob is served).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L1.3/mutants/g13b-neuter-digest.sh
# (livegate: the runner must build the gate with -tags livegate and needs Ollama + the loadout.)
set -eu

perl -0pi -e 's/\tif got != e\.Digest \{/\tif false && got != e.Digest {/' services/router/router.go

# Verify against CODE (docs/04 #5: never grep a comment).
if ! grep -q 'if false && got != e\.Digest {' services/router/router.go; then
    echo "g13b: the digest check was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0
