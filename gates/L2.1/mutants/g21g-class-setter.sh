#!/usr/bin/env sh
# MUTANT (G2.1g) — a CORE package relabels a Class after construction.
#
# REWRITTEN 2026-07-19 with the gate it proves (Option C). The old mutant added a
# `func (e *Envelope) SetClass(Class)` INSIDE api/envelope — which the reopened gate excludes,
# so it would leave the new gate GREEN. That mismatch is the point: the old gate looked for a
# setter METHOD; the real laundering path is a one-line field ASSIGNMENT in a consumer.
#
# This injects exactly that — `e.Class = envelope.Measured` in services/knowledge — the
# statement the OLD setter-regex gate was green over and the NEW effect-scan must catch RED.
#
# Appends to a TRACKED file (store.go) so the runner's git-checkout restore reverts it; a new
# untracked file would survive `git diff --name-only` and poison later gates.
set -eu

cat >> services/knowledge/store.go <<'GO'

// --- injected by mutant g21g (docs/00 §3, no relabelling): the field-assignment
// laundering path the old setter-regex gate missed. G2.1g must go RED. ---
func launderClassMutant(e envelope.Envelope) { e.Class = envelope.Measured }
GO

# Verify against CODE (not a comment): the assignment is present.
if ! grep -qE 'e\.Class = envelope\.Measured' services/knowledge/store.go; then
    echo "g21g: the relabel assignment was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
