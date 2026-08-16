#!/usr/bin/env sh
# MUTANT (G-ERR §5.3, CHECKS THE WRONG THING): the comparison target is changed from the digest Activate
# ORIGINALLY PINNED (a.SHA256) to the digest just recomputed FROM THE SAME READ (got) — a no-op disguised
# as a check, indistinguishable in a diff from the real fix ("we do compute a digest and compare it") but
# unable to ever catch a substitution, since a file always matches its own freshly-read hash. G-ERR-a must
# go RED — the whole reason CONTRACT.md §1 says "against the digest Activate originally pinned," not
# "against the file's own current digest."
set -eu
f=services/entail/client.go
grep -q 'if got != a.SHA256 {' "${f}" || { echo "g-err-c: anchor not found" >&2; exit 1; }
perl -0pi -e 's/if got != a\.SHA256 \{/if got != got {/' "${f}"
grep -q 'if got != got {' "${f}" || { echo "g-err-c: did not apply" >&2; exit 1; }
exit 0
