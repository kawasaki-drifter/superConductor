# TODO — `core/heal` (BUILD-QUEUE Phase 5 / Track B: the self-heal loop)

Gate: `gates/heal/g_heal_loop_test.go` (G-HEAL-a…d). Contract: `gates/heal/CONTRACT.md`.
Frontier is the builder's move per `REVIEW-heal-preregister.md`: build `core/heal`; gate is
RED-by-non-compile until it lands.

## The seam the gate freezes (implement exactly)
- `package heal` at `core/heal/`, imported `heal "superconductor/core/heal"`.
- `type Outcome struct { Class supervisor.Class; Playbook repair.PlaybookID; Remediated bool; Escalated bool; Err error }`
- `type Loop struct{…}`
- `func NewLoop(broker *repair.Broker, recorder *repair.FlightRecorder, clock func() time.Time) *Loop`
- `func (l *Loop) Step(ctx context.Context, s supervisor.Signal) Outcome`

## The four effects (from docs/01 §5, items 1–7; CONTRACT §effects)
- G-HEAL-a: classify+select flow through the loop. throttle→DegenerateByThrottle/ThermalGovern;
  down→Down/Restart; healthy→Healthy/no-playbook/not-remediated.
- G-HEAL-b: a throttle NEVER selects restart (docs/02 L0.2). Guaranteed by `repair.Select`.
- G-HEAL-c: remediation allow-list-gated (§5.4). Non-allow-listed selected playbook → Remediated=false,
  Err!=nil, action did NOT run (observe effect, docs/04 #14). Allow-listed → Remediated=true, ran.
- G-HEAL-d: oscillation escalates (§5.6) via injected clock + FlightRecorder; controls (beyond window /
  split across playbooks / healthy) must NOT escalate — all handled by `FlightRecorder.Escalated()`.

## Pipeline (Step): Classify(s) → if Healthy: nothing, read Escalated. Else: Select(class) →
## broker.Execute(playbook) → Record firing(clock()) → read Escalated().

## Status
- [x] Plan (this file)
- [ ] core/heal/heal.go
- [ ] `go test -tags gate ./gates/heal/` GREEN
- [ ] REPORT-heal.md

## HOLES
- **H-heal-record-on-refusal** — the CONTRACT pipeline lists `record Firing` unconditionally after
  `Execute`, but a refused (non-allow-listed) playbook RAN NOTHING. Recording it as a "firing" would
  misrepresent the flight recorder (§5.5: "record of playbook firings") and could escalate on a config
  error rather than genuine oscillation. DECISION: record only when the remediation actually ran
  (`Execute` returned nil) — the honest reading of "firing" and docs/04 #14. No gate disambiguates this
  (G-HEAL-c doesn't check Escalated); flagged for the reviewer.
- **H-heal-b (carried from CONTRACT)** — `core/heal` home is the reviewer's proposal; the gate's import
  path `superconductor/core/heal` fixes it, so building there is building to the frozen gate.
- **H-heal-c (carried)** — LIVE watchdog under launchd + real thermal source out of scope; this is the
  in-process composition only.
