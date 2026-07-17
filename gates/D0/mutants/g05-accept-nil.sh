#!/usr/bin/env sh
# MUTANT (G0.5b) — drop the nil check in New.
#
# The constructor is the only door; if it does not check, there is no check. Go cannot make a
# nil func a compile error, so this refusal IS the narrow-not-absent claim. Remove it and
# G0.5b must go red.
#
# FIXED AT ACCEPTANCE. The mutation always applied correctly; the SELF-VERIFY was broken. It
# grepped for the prose "nil handler", which also appears in Register's DOC COMMENT
# (capability.go:126) — so it matched a comment describing a behaviour the code no longer had,
# and reported failure.
#
# That is antipattern #5 — a comment asserting behaviour the code lacks — defeating the
# reviewer's own verification, inside the mechanism built to enforce #5's siblings. #5 is the
# one with no mechanical check (gates/antipattern/README.md), and here it bit the person who
# wrote that down.
#
# The gates strip comments before scanning (stripComments, every helpers_test.go). The mutants
# did not: the same discipline applied in one place and forgotten in the other. Now anchored
# on code.
set -eu

perl -0pi -e 's/\tif h == nil \{\n\t\treturn Capability\{\}, fmt\.Errorf\("capability %q: nil handler[^\n]*\n[^\n]*\n\t\}\n//' core/capability/capability.go

# Anchored on the CODE line. Explicit if/then: `grep && exit 1` under `set -e` is ambiguous
# across shells, which is its own small way of not doing what it says.
if grep -qE '^[[:space:]]*if h == nil \{' core/capability/capability.go; then
    echo "g05-accept-nil: the nil check is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
