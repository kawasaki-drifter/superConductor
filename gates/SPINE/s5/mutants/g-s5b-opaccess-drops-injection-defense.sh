#!/usr/bin/env sh
# MUTANT (G-S5b) — op-access also turns OFF injection defence ("unrestricted" taken too far).
#
# The dangerous read of the mode: "op-access means unrestricted, so drop the guardrails too." A
# case is inserted so InjectionDefense follows opAccess and goes inactive under the mode. This is
# the exact failure that turns unrestricted ACCESS into an unrestricted SYSTEM — the adversary
# hijacks the box precisely when defences are dropped in a tight spot. G-S5b must go RED; G-S5a
# (the two real toggles still lift) and G-S5c (default mode has everything on) stay green.
#
# Verified against CODE: an explicit `case InjectionDefense:` now precedes the toggleable case.
set -eu

perl -0pi -e 's/\tswitch l \{\n\tcase ContentRefusal, OutputRedaction:/\tswitch l {\n\tcase InjectionDefense:\n\t\treturn !opAccess \/\/ MUTANT: op-access drops injection defence\n\tcase ContentRefusal, OutputRedaction:/' services/guard/opaccess.go

if ! grep -q 'case InjectionDefense:' services/guard/opaccess.go; then
    echo "g-s5b: the injection-defence toggle case was not inserted — mutation did not apply" >&2
    exit 1
fi
exit 0
