#!/usr/bin/env sh
# MUTANT (G-L3.3b) — the uncited-measured downgrade is deleted: a Measured claim with no surviving
# citation keeps its Measured class.
#
# Removing the `if class == envelope.Measured && len(kept) == 0 { class = envelope.Ungrounded }`
# branch means an uncited measured claim is emitted STILL classed Measured — presented to the record
# as corpus-grounded when nothing backs it. That is laundering (docs/00 §3): the honest move is to
# downgrade it to Ungrounded ("general reasoning — not grounded in your data"), never to show it as
# grounded and never to silently drop it. A real, shippable defect (a dropped act-on-the-check).
# G-L3.3b must go RED — the emitted class is Measured, not Ungrounded.
#
# The `envelope` package stays imported (envelope.New/Producer/Answer/Class remain), so this
# compiles: the gate goes red on the VALUE (a laundered class), not on a build error.
#
# Verified against CODE: the downgrade assignment `class = envelope.Ungrounded` is gone.
set -eu

perl -0pi -e 's/\t\tif class == envelope\.Measured && len\(kept\) == 0 \{\n\t\t\tclass = envelope\.Ungrounded\n\t\t\}\n//' services/agent/answer.go

if grep -qF 'class = envelope.Ungrounded' services/agent/answer.go; then
    echo "g-l33b: the downgrade branch is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
