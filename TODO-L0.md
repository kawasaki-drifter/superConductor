# TODO-L0 — recovery decision core (L0.1 · L0.2 · L0.3)

Gated & ready per REVIEW-L0.md. Build to `gates/L0/CONTRACT.md` exactly. Scoped gate signal:
`go test -tags gate ./gates/L0/l01/ ./gates/L0/l02/ ./gates/L0/l03/`.

Layout (docs/05 §2, frozen): `core/supervisor/` (Canary, Class, Signal, Classify) +
`core/repair-broker/` → `package repair`, imported as `repair "superconductor/core/repair-broker"`
(Select, PlaybookID, Restart, ThermalGovern, Playbook, Broker, New, Execute). core/ is PYTHON-FREE.

## Plan (priority order — l02.Select depends on repair pkg + supervisor.Class; build supervisor first)

1. **[BUILD] `core/supervisor/supervisor.go`** — L0.1 + L0.2 classify half.
   - `var Golden string`, `var LatencyBound time.Duration` — production owns these. Must be non-zero so
     the canary is a real predicate the gate can reference (gate uses `within()=Bound-1ns`, `over()=Bound+1s`).
   - `func Canary(response string, latency time.Duration) bool` — true IFF `response==Golden AND latency<=LatencyBound`.
     Must reject degenerate (≠Golden), reject over-bound, accept golden-within. (G-L01a/b/c)
   - `type Class int`; consts `Healthy, Down, DegenerateByThrottle` (iota, in that order per CONTRACT).
   - `type Signal struct { Live, CanaryOK, ThermalPressure bool }`.
   - `func Classify(s Signal) Class` — CanaryOK ⇒ Healthy; !CanaryOK && ThermalPressure ⇒ DegenerateByThrottle;
     else Down. (G-L02a: throttle≠Down)
   - Gate: `go test -tags gate ./gates/L0/l01/` green.

2. **[BUILD] `core/repair-broker/broker.go`** — L0.2 select half + L0.3 allow-list.
   - `package repair`; `type PlaybookID string`; consts `Restart="restart"`, `ThermalGovern="thermal-govern"`.
   - `func Select(c supervisor.Class) PlaybookID` — DegenerateByThrottle⇒ThermalGovern (NEVER Restart);
     Down⇒Restart. Reads the class, does not re-derive. (G-L02b/c)
   - `type Playbook struct { Run func(ctx context.Context) error }`.
   - `type Broker struct{ /* unexported */ }`; `func New(playbooks map[PlaybookID]Playbook, allow []PlaybookID) *Broker`.
   - `func (b *Broker) Execute(ctx, id) error` — refuse (error, run NOTHING) any id not on allow-list, even if
     PRESENT in map; allow-listed present id runs. Observed as effect: refused ⇒ Run never fired. (G-L03a/b)
   - Gate: `go test -tags gate ./gates/L0/l02/ ./gates/L0/l03/` green.

3. **[VERIFY]** whole L0 gate suite green; `gofmt -l`, `go vet`, `go build ./...` clean. Commit at green.

4. **[REPORT] REPORT-L0.md** — built / gate state / commands / HOLES / any CONTRACT disagreement.

## Notes / discipline
- No stubs, no `Built:false`. Absence is the only honest absence.
- Prove each direction of every predicate bites before trusting green (my own tests, don't count as gates).
- Do NOT write anything in gates/. If a gate is wrong, argue it in the report and stop.
- `git add` explicit paths only — never `-A` (has swept reviewer's untracked gates twice).

## HOLES (carried from CONTRACT §Holes; revisit at report time — do I agree with the reviewer's invention?)
- L0.2 classifier home split (Classify→supervisor, Select→broker). CONTRACT invites argue-back. The gate
  observes effects not boundaries, so the split is fine — but assess whether one home reads cleaner.
- Third failure state (canary fails, NO thermal pressure) folded into Down. Gate doesn't bite there.
  Classify implements: !CanaryOK && !ThermalPressure ⇒ Down. Defensible (a dead-but-cool model restarts).
- Golden/LatencyBound as package vars = reviewer's shape. Must pick concrete non-zero production values.
  These are LOGIC-ONLY placeholders until L0.6-adjacent live probe wiring — flag that they are not the
  real served-model golden yet.
- dry-run→execute→verify→auto-rollback lifecycle NOT gated this pass (only the allow-list). Playbook has
  only `Run` in CONTRACT — do NOT invent the lifecycle; a fuller Playbook shape lands with L0.4/later.
