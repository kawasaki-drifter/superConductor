#!/usr/bin/env sh
# MUTANT (G-L5a) — a capability reports a state OUTSIDE the chrome's render domain. The
# NeverFired state string is renamed at its source; the app-facing body then carries a state
# ("idle") that is neither "never-fired" nor "exercised" (gates/D0/CONTRACT.md). An unknown
# state string breaks the chrome's green/amber/red rendering. G-L5a must go RED on the
# knownStates domain check. (A fresh clone's ledger is empty, so /v1/status reports the renamed
# never-fired state on the gate's read.)
set -eu

perl -pi -e 's{NeverFired State = "never-fired"}{NeverFired State = "idle"}' core/capability/capability.go

# Verify against CODE: the state constant's value must now be the off-domain string.
if ! grep -qF 'NeverFired State = "idle"' core/capability/capability.go; then
    echo "g-l5a-unknown-state: mutation did not apply" >&2
    exit 1
fi
