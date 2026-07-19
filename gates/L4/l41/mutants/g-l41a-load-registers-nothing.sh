#!/usr/bin/env sh
# MUTANT (G-L4.1a) — Load computes the Grant but NEVER registers the pack's tools.
#
# docs/04 #3 reproduced at the pack seam: "populate the registry from a manifest" becomes a Load
# that returns a Grant with no error while the registry stays EMPTY — the manifest's tool names
# point at nothing. This is the exact defect a field-check cannot see and G-L4.1a exists to catch:
# it deletes the register loop, so after Load the registry has no names and nothing is invokable.
# A plausible refactor slip ("the Grant is what callers wanted; the registration got dropped").
# TestGL41a_LoadPopulatesRegistryInvokable must go RED (Names() is empty, not [alpha bravo]).
#
# The validate-then-register PRE-CHECK sweep is left intact, so `r` and `fmt` stay referenced and
# this compiles — a real, shippable regression, not a compile break. Verified against CODE below.
set -eu

perl -0pi -e 's/\tfor _, t := range m\.tools \{\n\t\tif err := r\.Register\(t\); err != nil \{.*?\n\t\}\n\n\treturn newGrant\(m\), nil/\treturn newGrant(m), nil/s' services/plugin/manifest.go

# Witness against CODE (not a comment): the only r.Register call is gone.
if grep -q 'r\.Register(' services/plugin/manifest.go; then
    echo "g-l41a: the register loop is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
