#!/usr/bin/env sh
# MUTANT (G-SEPROF): an EXPIRED profile is classified as VALID — no warning fires, the brick stays silent.
# G-SEPROF (expired must classify EXPIRED) reds.
set -eu
f=services/seal/profile.go
grep -q "		return ProfileExpired" "${f}" || { echo "g-seprof: anchor not found" >&2; exit 1; }
perl -0pi -e 's/\t\treturn ProfileExpired/\t\treturn ProfileValid/' "${f}"
grep -q "		return ProfileValid" "${f}" || { echo "g-seprof: did not apply" >&2; exit 1; }
exit 0
