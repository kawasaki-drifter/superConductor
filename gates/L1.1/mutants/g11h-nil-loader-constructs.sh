#!/usr/bin/env sh
# MUTANT (G1.1h) — nil blob loader no longer fails closed: New constructs anyway.
#
# The mirror of G1.1c at the artefact seam. A router that cannot READ the bytes it is about to
# serve cannot hash them, so it cannot verify them — the single thing this unit exists to
# protect. This deletes the `open == nil` refusal from New, so it builds a router with no loader;
# Serve then has no way to read-and-hash the artefact, so it cannot fail closed on the swap.
# TestG11h_NilLoaderFailsClosed must go RED. A dev who omits this guard ships exactly this.
#
# Verified against CODE: after the delete the open-nil guard is gone. Explicit if/then.
set -eu

perl -0pi -e 's/\tif open == nil \{.*?\n\t\}\n//s' services/router/router.go

# Check the CODE guard `if open == nil {`, not a bare `open == nil` — the New doc comment also
# contains that phrase, and matching it would fool this self-check into passing on a no-op
# (docs/04 #5: a comment is not evidence). The mutation removes the guard line; the doc comment
# stays, which is why the narrow pattern is load-bearing.
if grep -qE 'if open == nil \{' services/router/router.go; then
    echo "g11h: the nil-loader guard is still present in New — mutation did not apply" >&2
    exit 1
fi
exit 0
