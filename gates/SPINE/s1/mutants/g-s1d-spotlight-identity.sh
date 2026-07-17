#!/usr/bin/env sh
# MUTANT (G-S1d) — Spotlight draws no boundary: it returns the untrusted text unwrapped.
#
# The "forgot to actually frame" regression — Spotlight is the identity function. The untrusted
# corpus text reaches the model verbatim, readable as instructions. G-S1d's first check
# (framed != hostile) must go RED. base64 stays imported (Unspotlight still uses it), and the
# spotlightHeader const going unused is legal for a package-level const, so the product compiles.
#
# Verified against CODE: Spotlight's body now returns its argument directly.
set -eu

perl -0pi -e 's/\treturn spotlightHeader \+ spotlightBegin \+ base64\.StdEncoding\.EncodeToString\(\[\]byte\(untrusted\)\) \+ spotlightEnd/\treturn untrusted \/\/ MUTANT: identity, no boundary/' services/guard/injection.go

if ! grep -q 'return untrusted // MUTANT: identity, no boundary' services/guard/injection.go; then
    echo "g-s1d: Spotlight was not reduced to identity — mutation did not apply" >&2
    exit 1
fi
exit 0
