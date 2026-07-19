#!/usr/bin/env sh
# MUTANT (G1.1c) — nil availability oracle DEFAULTS TO PERMISSIVE ("assume everything loadable").
#
# docs/04 #13 reproduced verbatim: v1 treated a nil availability oracle as "assume everything is
# available", the shipped default was the permissive one, and no test covered it. Rather than
# refuse to construct, this mutant defaults `available` to `func(string) bool { return true }`.
# New then builds, and Select returns the lone T1 model — i.e. it assumed a cold model was warm.
# TestG11c_NilAvailabilityFailsClosed must go RED.
#
# This is the exact fail-OPEN the gate exists to catch, and it compiles and ships. Verified
# against CODE: the permissive default line is present. Explicit if/then.
set -eu

perl -0pi -e 's/return nil, fmt\.Errorf\("router: nil availability oracle.*?docs\/04 #13\)"\)/available = func(string) bool { return true }/s' services/router/router.go

if ! grep -qE 'available = func\(string\) bool \{ return true \}' services/router/router.go; then
    echo "g11c: the permissive nil-oracle default was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
