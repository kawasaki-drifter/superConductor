#!/usr/bin/env sh
# MUTANT (G-ERR §5.1, THE SHIPPED DEFECT REPRODUCED): spawnLocked's digest comparison is made inert on
# every (re)spawn, exactly reverting the fix to the pre-24ENTAIL-P1 shape — Activate's attestation holds
# only at construction, and a respawn silently re-execs whatever is now at the pinned path. G-ERR-a must go
# RED (the tampered respawn's answer governs the veto again); G-ERR-b/-c are expected to stay green (a
# no-op check breaks nothing about legitimate self-heal).
set -eu
f=services/entail/client.go
grep -q 'if got != a.SHA256 {' "${f}" || { echo "g-err-a: anchor not found" >&2; exit 1; }
perl -0pi -e 's/if got != a\.SHA256 \{/if got != a.SHA256 \&\& false {/' "${f}"
grep -q 'if got != a.SHA256 && false {' "${f}" || { echo "g-err-a: did not apply" >&2; exit 1; }
exit 0
