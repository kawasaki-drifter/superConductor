#!/usr/bin/env sh
# MUTANT (G2.1e) — the Kind closed set accepts any string.
#
# "A closed set that accepts anything is not a closed set — it is documentation." A pack adds
# kinds by extending the core deliberately, never by the core waving through any string. This
# neuters Kind.known() to `return true`, so New accepts Kind("detection"). G2.1e must go RED.
# The shippable defect: someone "opens up kinds so packs don't have to touch the core."
#
# Verified against CODE: the closed-set case line is gone. Explicit if/then. (Class.known keeps
# its own `case Measured, ...` line, so this greps the Kind case specifically.)
set -eu

perl -0pi -e 's/func \(k Kind\) known\(\) bool \{\n\tswitch k \{\n\tcase Question, Answer, Report, Computation:\n\t\treturn true\n\t\}\n\treturn false\n\}/func (k Kind) known() bool {\n\treturn true\n}/' api/envelope/envelope.go

if grep -qE 'case Question, Answer, Report, Computation:' api/envelope/envelope.go; then
    echo "g21e: Kind.known() still enumerates the closed set — mutation did not apply" >&2
    exit 1
fi
exit 0
