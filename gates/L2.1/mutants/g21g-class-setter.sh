#!/usr/bin/env sh
# MUTANT (G2.1g) — a mutable Class setter appears.
#
# A mutable class is a laundering path with extra steps: measured -> inferred -> measured, and
# the citation trail never notices. Construction is the only place a class is set. This adds a
# `func (e *Envelope) SetClass(Class)` — the shippable defect the moment someone wants to
# "reclassify after the fact." G2.1g must go RED.
#
# Verified against CODE: grep for the setter method signature, explicit if/then.
set -eu

cat >> api/envelope/envelope.go <<'GO'

// --- injected by mutant g21g-class-setter (docs/00 §3, no mutable class) ---
func (e *Envelope) SetClass(c Class) { e.Class = c }
GO

if ! grep -qE 'func \(e \*Envelope\) SetClass\(' api/envelope/envelope.go; then
    echo "g21g: the SetClass setter was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
