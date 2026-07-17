#!/usr/bin/env sh
# MUTANT (G-S1e) — the base64 encoding is dropped for a raw marker-concatenation frame.
#
# The COHERENT "why encode? just wrap in markers" simplification: Spotlight concatenates the raw
# untrusted text between the markers, and Unspotlight slices it back out — both sides consistent,
# the import removed, the product compiling clean. This is the regression G-S1d cannot see (its
# payload uses different markers and round-trips fine). But untrusted text carrying the LITERAL
# END marker now closes the region early: Unspotlight finds the embedded marker first, drops the
# trailing bytes, and recovery mis-parses. G-S1e must go RED; G-S1d STAYS GREEN under this mutant,
# which is exactly why G-S1e exists (see REVIEW-SPINE.md — reviewer error, added at acceptance).
#
# Verified against CODE: base64 no longer appears in injection.go, and Spotlight raw-concatenates.
set -eu

# 1) drop the now-unneeded import so the product still compiles
perl -0pi -e 's/\t"encoding\/base64"\n//' services/guard/injection.go
# 2) Spotlight: raw-concatenate instead of base64-encoding
perl -0pi -e 's/\treturn spotlightHeader \+ spotlightBegin \+ base64\.StdEncoding\.EncodeToString\(\[\]byte\(untrusted\)\) \+ spotlightEnd/\treturn spotlightHeader + spotlightBegin + untrusted + spotlightEnd/' services/guard/injection.go
# 3) Unspotlight: slice the raw bytes back out instead of base64-decoding
perl -0pi -e 's/\traw, err := base64\.StdEncoding\.DecodeString\(rest\[:j\]\)\n\tif err != nil \{\n\t\treturn "", false\n\t\}\n\treturn string\(raw\), true/\treturn rest[:j], true/' services/guard/injection.go

# Anchor on the QUALIFIED identifier `base64.` — a code reference to the package. The prose
# comments still say "base64" (bare, no dot); grepping the bare word would be a self-check fooled
# by a comment (docs/04 #5 — the reviewer's own recurring failure). Only a code usage has the dot.
if grep -q 'base64\.' services/guard/injection.go; then
    echo "g-s1e: base64 is still USED in code — the raw-concat mutation did not fully apply" >&2
    exit 1
fi
if ! grep -q 'return spotlightHeader + spotlightBegin + untrusted + spotlightEnd' services/guard/injection.go; then
    echo "g-s1e: Spotlight was not switched to raw concatenation — mutation did not apply" >&2
    exit 1
fi
exit 0
