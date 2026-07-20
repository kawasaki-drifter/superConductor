#!/usr/bin/env sh
# MUTANT (G-VSUB-a) — THE LAUNDERING DEFECT, reproduced. AssembleAnswer's structural downgrade of an
# uncited MEASURED claim to Ungrounded (services/agent/answer.go, property 2) is made a PASS-THROUGH:
# `class = envelope.Ungrounded` becomes `class = c.Class`, so a measured claim whose only citation is a
# corpus-ABSENT id keeps its `measured` class even though every citation was dropped. That is exactly
# the laundering the four classes exist to prevent (docs/00 §3): a claim grounded in nothing ships as
# sourced. The fixture proposes such a claim (CONTRACT §fixture, docs/08 §3); with the downgrade neutered
# it comes back `measured`, and NO claim in the terminal envelope is `ungrounded`.
#
# G-VSUB-a observes the EFFECT at the SSE terminal envelope (∃ claim class:"ungrounded"), so it goes RED:
# the absent-cited measured claim was laundered instead of downgraded. `c` and `envelope` stay used
# (envelope.Measured on the same line, envelope.New below), so services/agent STILL BUILDS — the gate
# catches the laundering by the missing `ungrounded` claim on the wire, not by a build break.
set -eu

perl -pi -e 's#class = envelope\.Ungrounded#class = c.Class#' services/agent/answer.go

# Verify against CODE (comments are not evidence): the downgrade must now be a no-op, original form gone.
if ! grep -qF 'class = c.Class' services/agent/answer.go; then
    echo "gvsub-a-downgrade-noop: mutation did not apply — downgrade not neutered" >&2
    exit 1
fi
if grep -qF 'class = envelope.Ungrounded' services/agent/answer.go; then
    echo "gvsub-a-downgrade-noop: original downgrade 'class = envelope.Ungrounded' still present" >&2
    exit 1
fi
exit 0
