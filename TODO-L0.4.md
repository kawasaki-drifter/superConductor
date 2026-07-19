# TODO-L0.4 — flight recorder + heal-loop hysteresis (deterministic half)

Gate: `gates/L0/l04/g_l04_hysteresis_test.go` (RED-by-signature). Contract: `gates/L0/CONTRACT.md` §L0.4.
Home frozen by reviewer: `core/repair-broker` (package `repair`), file to add: `flightrecorder.go`.

## To build (frozen signatures — implement to these)
- [x] `type Firing struct { ID PlaybookID; At time.Time }`
- [x] `type FlightRecorder struct { /* unexported */ }`
- [x] `func NewFlightRecorder(n int, window time.Duration) *FlightRecorder`
- [x] `func (r *FlightRecorder) Record(f Firing)`
- [x] `func (r *FlightRecorder) Escalated() bool`

## Predicate (from contract §5.6)
Escalated == true IFF SOME SINGLE playbook id has >= n recorded firings whose timestamps
ALL fall within a span of length <= window. Per-playbook; sliding window over sorted times.
- G-a Restart 0/+2m/+4m (span 4m) → true
- G-b Restart 0/+2m (2<n) → false
- G-c Restart 0/+6m/+13m (span 13m>10m) → false
- G-d Restart×2 + ThermalGovern×2 (per-id 2<n) → false

## Not mine (deferred by contract — do NOT stub)
- LIVE half (real oscillating service, appliance real-fault pass)
- concurrency safety (race, LIVE pass)
- aging/reset (trailing window) — unfrozen policy
- on-disk audit FORMAT — proxy; observed transitively

## HOLES
- (none yet — signatures are clear and self-consistent with the four gates)
