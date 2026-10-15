#!/usr/bin/env sh
# MUTANT for G-POST-cold, the control (a box booted with NO -mission-key-file serves
# custody=="unsealed", network=="unknown", mission_id=="" on the first request).
#
# THE DEFECT: the cold/unsealed branch reports custody=="pbkdf2" instead of "unsealed" — the exact
# docs/04 #2/#6 fabrication shape (claiming a mechanism was used to seal a store that was, in fact,
# never sealed at all). A box that never provisioned a mission would display "PBKDF2 custody" on the
# rail/status strip, which is a stronger, false claim about what protects the data at rest. This mutant
# touches ONLY the cold branch's own assignment (main.go:860) — the sealed branch's se/pbkdf2 choice two
# dozen lines above is untouched, so G-POST-sealed is not affected by this mutation.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/main.go"

unique='		custody = "unsealed"'
if ! grep -qF "${unique}" "${f}"; then
  echo "mutant g-post-cold-fabricate-pbkdf2: cold-branch custody assignment not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -pi -e 's/^\t\tcustody = "unsealed"$/\t\tcustody = "pbkdf2"/' "${f}"

if grep -qF "${unique}" "${f}"; then
  echo "mutant g-post-cold-fabricate-pbkdf2: the honest unsealed assignment is still present — the mutation did not apply" >&2
  exit 1
fi
if ! grep -qF '		custody = "pbkdf2"' "${f}"; then
  echo "mutant g-post-cold-fabricate-pbkdf2: the fabricated pbkdf2 assignment is not present after mutation — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: the cold/unsealed boot branch now reports custody==\"pbkdf2\" instead of \"unsealed\""
