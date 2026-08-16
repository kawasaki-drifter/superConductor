#!/usr/bin/env sh
# MUTANT (G-ACT): the digest comparison is made inert, so a tampered artifact is NOT caught by hash and
# activation proceeds past verification. The mismatch is then only caught (if at all) by a later spawn
# failure with a different error — so G-ACT, which requires the refusal to be a DIGEST MISMATCH, reds.
set -eu
f=services/entail/activate.go
grep -q "if got != a.SHA256 {" "${f}" || { echo "g-act: anchor not found" >&2; exit 1; }
perl -0pi -e 's/if got != a\.SHA256 \{/if got != a.SHA256 \&\& false {/' "${f}"
grep -q "if got != a.SHA256 && false {" "${f}" || { echo "g-act: did not apply" >&2; exit 1; }
exit 0
