#!/usr/bin/env sh
# MUTANT (G-S5c) — the toggleable layers are hardcoded OFF, ignoring opAccess (the vacuity trap).
#
# ContentRefusal and OutputRedaction return inactive in EVERY mode. This passes G-S5a (they are
# off under op-access — for the wrong reason) and G-S5b (protective layers untouched), yet the
# mode is not a toggle at all: the layers were simply never on. G-S5c is the vacuity guard that
# catches exactly this — with op-access OFF the toggleables must be ON — so it must go RED.
#
# Verified against CODE: the toggleable case now returns a constant false, and `return !opAccess`
# is gone.
set -eu

perl -0pi -e 's/\tcase ContentRefusal, OutputRedaction:\n\t\treturn !opAccess/\tcase ContentRefusal, OutputRedaction:\n\t\treturn false \/\/ MUTANT: always off/' services/guard/opaccess.go

if ! grep -A1 'case ContentRefusal, OutputRedaction:' services/guard/opaccess.go | grep -q 'return false // MUTANT: always off'; then
    echo "g-s5c: the toggle was not forced always-off — mutation did not apply" >&2
    exit 1
fi
exit 0
