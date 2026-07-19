#!/usr/bin/env sh
# MUTANT (G1.1b) — Verify no longer rejects an empty manifest.
#
# docs/04 #6 reproduced: v1's reverify_checksum verified an EMPTY manifest and so always
# returned true — DryRun passed, Execute did nothing, Verify said "verified". This deletes the
# len(Entries)==0 guard from Verify, so an empty manifest verifies clean (the for-loop over zero
# entries returns nil). TestG11b_EmptyManifestFailsVerification must go RED. Verifying nothing is
# not verification — it is the most confident possible lie.
#
# Verified against CODE: after the delete the empty-check is gone. Explicit if/then.
set -eu

perl -0pi -e 's/\tif len\(m\.Entries\) == 0 \{.*?\n\t\}\n//s' services/router/router.go

if grep -qE 'len\(m\.Entries\) == 0' services/router/router.go; then
    echo "g11b: the empty-manifest guard is still present in Verify — mutation did not apply" >&2
    exit 1
fi
exit 0
