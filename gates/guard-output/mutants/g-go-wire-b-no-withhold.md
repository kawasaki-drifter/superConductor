# Mutant: g-go-wire-b-no-withhold
**Target:** G-GO-wire-b (unsafe operator-facing output is withheld AT THE WIRE).
**Defect:** in `verbEngine.screenAndMaybeBlock`, disable the `if outcome.Blocked` branch so a blocked
outcome never emits the `screened` event and never returns true — the `result` (answer) emits regardless.
**Why RED:** an unsafe T3 operator-facing answer now streams its `result` instead of being withheld.
G-GO-wire-b drives SC_GATE_GUARD=unsafe SC_GATE_TIER=T3 and asserts the `result` is ABSENT + a `screened`
event present → RED. This is the whole point of the wiring: the block must reach the wire. Certified RED 2026-07-27.
