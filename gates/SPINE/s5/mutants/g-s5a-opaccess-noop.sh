#!/usr/bin/env sh
# MUTANT (G-S5a) — op-access does nothing: the toggleable layers ignore opAccess and stay on.
#
# The mode bit is read but discarded — ContentRefusal and OutputRedaction return active whatever
# the state. op-access is then a lie: an authenticated cleared operator flips it and the refusals
# and redaction do not lift. G-S5a must go RED; G-S5b (protective layers on) and G-S5c (default
# mode enforces everything) both stay green.
#
# Verified against CODE: the line following the toggleable-layer case now returns true, and the
# `return !opAccess` toggle is gone.
set -eu

perl -0pi -e 's/\tcase ContentRefusal, OutputRedaction:\n\t\treturn !opAccess/\tcase ContentRefusal, OutputRedaction:\n\t\treturn true \/\/ MUTANT: ignores opAccess/' services/guard/opaccess.go

if ! grep -A1 'case ContentRefusal, OutputRedaction:' services/guard/opaccess.go | grep -q 'return true // MUTANT: ignores opAccess'; then
    echo "g-s5a: the toggle was not forced always-on — mutation did not apply" >&2
    exit 1
fi
exit 0
