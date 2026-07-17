#!/usr/bin/env sh
# MUTANT (G2.1e, Class half) — the CLASS closed set accepts any string.
#
# G2.1e guards two closed sets (Kind and Class); g21e-open-kind opens the Kind half, this opens
# the Class half so both assertions of the gate are exercised by a real mutant. The four classes
# ARE the laundering boundary (docs/00 §3): open them and "probably" is a valid provenance class.
# This neuters Class.known() to `return true`, so New accepts Class("probably"). G2.1e must go RED.
#
# Verified against CODE: the Class closed-set case line is gone (Kind.known keeps its own
# `case Question, ...`). Explicit if/then.
set -eu

perl -0pi -e 's/func \(c Class\) known\(\) bool \{\n\tswitch c \{\n\tcase Measured, Inferred, Computed, Ungrounded:\n\t\treturn true\n\t\}\n\treturn false\n\}/func (c Class) known() bool {\n\treturn true\n}/' api/envelope/envelope.go

if grep -qE 'case Measured, Inferred, Computed, Ungrounded:' api/envelope/envelope.go; then
    echo "g21e-open-class: Class.known() still enumerates the closed set — mutation did not apply" >&2
    exit 1
fi
exit 0
