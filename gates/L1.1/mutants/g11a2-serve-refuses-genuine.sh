#!/usr/bin/env sh
# MUTANT (G1.1a second half) — Serve refuses EVERYTHING, even the genuine artefact.
#
# G1.1a alone is satisfied vacuously by a Serve that refuses every blob — the verifier that
# never verifies looks identical to the one that always refuses. This mutant IS that Serve: the
# digest branch always fires, so even a blob whose bytes match its attested digest is refused.
# TestG11a2_DigestMatchServes must go RED, which is what proves G1.1a's "refuses the swap" is
# doing real verification and not just refusing indiscriminately.
#
# `got` stays referenced, so this compiles. Verified against CODE, explicit if/then.
set -eu

perl -0pi -e 's/if got != e\.Digest \{/if true || got != e.Digest {/' services/router/router.go

if ! grep -qE 'if true \|\| got != e\.Digest \{' services/router/router.go; then
    echo "g11a2: the digest branch was not forced-open — mutation did not apply" >&2
    exit 1
fi
exit 0
