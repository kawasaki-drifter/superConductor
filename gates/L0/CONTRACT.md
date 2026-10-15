# `gates/L0` — Platform / Appliance: the frozen contract (recovery decision core)

*Written by the reviewer **without reading any implementation** — none exists (`core/supervisor` and
`core/repair-broker` are unbuilt). `docs/02-DELIVERABLES.md` §D-L0 owns the assertions; `docs/01-ARCHITECTURE.md`
§5 owns the mechanism; `docs/00-PRODUCT.md` §6 owns the intent. This owns the **signatures**. Read those first;
this does not restate them.*

**Scope of this pass: L0.1 · L0.2 · L0.3 — the detect → classify → repair core.** These three are one flow and
each has a mechanical gate tied to a named v1 defect. **L0.4 (flight recorder + heal-loop hysteresis) and L0.5
(A/B slots) are a later pass; L0.6 (thermal governor) is LIVE and its gate is a hardware measurement on the
target machine (`docs/02` §D-L0, `docs/01` §5, the two `[MEASURED]` notes) — Dave's, not this one.** That is
recorded as the reason those are not here, so their absence reads as *deferred*, never as *covered*.

The homes below are the frozen layout's (`docs/05` §2): `core/supervisor/` (watchdog + canary) and
`core/repair-broker/` (allow-listed remediation). **`docs/` names no home for the failure classifier (L0.2)**;
that is a real hole — I put it where the mechanism puts it (§5.2: classification happens between the
supervisor's signal and the broker's selector), split across the two named packages, and I say so below so the
builder can **argue it back**. That channel is load-bearing — the builder has been right seven times, twice
about the reviewer's own gates. **If a signature below is wrong, bring the argument; do not route around it.**

Every gate observes an **effect** — a value the production code computes — not a proxy. `core/`, so
**Python-free** (`docs/05` §2). Each sub-unit is its own compile-isolated gate package (`l01/ l02/ l03/`), so it
is acceptable the moment its target package lands — the scoped acceptance D0/SPINE used.

---

## L0.1 — Recovery supervisor: liveness + semantic canary → `core/supervisor`

*`docs/02` L0.1 · `docs/01` §5.1. A minimal, Python-free watchdog. Health is **liveness PLUS a semantic
canary**: fixed prompt, fixed seed, tiny max-tokens, asserted against a golden answer **within a latency
bound** — catching the **loaded-but-degenerate** state that "port responds" misses. `docs/02` L0.1 verbatim:
"a loaded-but-degenerate model must be caught — 'port responds' must not pass."*

```go
package supervisor

import "time"

// Golden is the canary's fixed expected answer. A fixed prompt + fixed seed make the model's
// response deterministic, so the whole answer is checkable, not merely its shape. PRODUCTION owns
// this value; the gate references it rather than supplying its own expected answer — the test may
// not inject the very thing under test (docs/04 #1).
var Golden string

// LatencyBound is the canary's asserted upper bound. A correct answer that arrives too late is a
// degenerate/throttled state, not a healthy one.
var LatencyBound time.Duration

// Canary reports whether a service's semantic-canary response is HEALTHY: it returns true IFF the
// response equals Golden AND latency is within LatencyBound. A live-but-degenerate model — the
// port answered, the text is garbage — returns FALSE, and so does a correct answer that breached
// the latency bound. It is a real predicate: it can, and on a degenerate model MUST, say "no"
// (docs/04 #8: an exported predicate whose body is a constant is not a predicate).
func Canary(response string, latency time.Duration) bool
```

**Forbidden:** a `Canary` whose body is a constant `return true` (accepts a degenerate model — the whole point
of the semantic canary is that it can reject one) or a constant `return false` (rejects the golden — a health
check that is never healthy is useless); a `Canary` that ignores `latency` (a throttled-but-correct model reads
as healthy). **The mutant rule proves both directions go red.**

---

## L0.2 — Failure classification before playbook selection → `core/supervisor` (Classify) + `core/repair-broker` (Select)

*`docs/02` L0.2 · `docs/01` §5.2. **The failure signal is classified BEFORE it reaches the playbook selector.**
`down` ⇒ restart. `degenerate-by-throttle` (**canary fails while thermal telemetry shows pressure**) ⇒ the
thermal governor, **never a restart** — restarting a throttled model does not cool the chip; it burns the
circuit-breaker's budget against a problem restart structurally cannot solve. `docs/02` L0.2 verbatim: "a
throttle-classified failure must not be able to select restart."*

```go
package supervisor

// Class is the classified failure signal — the input to the selector, computed from raw health.
type Class int

const (
	Healthy              Class = iota // live and the canary passed
	Down                              // not answering (or degenerate with no thermal cause): restartable
	DegenerateByThrottle              // canary failed WHILE thermal telemetry showed pressure
)

// Signal is the raw per-service health observation, before classification.
type Signal struct {
	Live            bool // the process answered at all (liveness)
	CanaryOK        bool // Canary(...) held for this service's response
	ThermalPressure bool // thermal telemetry showed pressure (Moderate/Heavy) at the canary failure
}

// Classify reduces a raw Signal to a Class. A canary failure WITH concurrent thermal pressure is
// DegenerateByThrottle — NOT Down — because that distinction is the ONLY thing standing between a
// throttled model and a restart it must never receive (§5.2). A live service whose canary passed
// is Healthy.
func Classify(s Signal) Class
```

```go
package repair // directory core/repair-broker; imported as: repair "superconductor/core/repair-broker"

import "superconductor/core/supervisor"

// Restart and ThermalGovern are the two remediation ids this pass constrains by name (the full
// playbook set is L0.3's map). They are distinct PlaybookIDs.
const (
	Restart       PlaybookID = "restart"
	ThermalGovern PlaybookID = "thermal-govern"
)

// Select maps a classified failure to the playbook that addresses it. A DegenerateByThrottle
// failure selects ThermalGovern and NEVER Restart. A Down failure selects Restart. Selection reads
// the CLASS the supervisor already computed — it does not re-derive the failure, so it cannot
// "helpfully" restart a throttle it was told not to.
func Select(c supervisor.Class) PlaybookID
```

**Forbidden:** a `Classify` that collapses a throttle (`CanaryOK=false, ThermalPressure=true`) into `Down` —
that misclassification routes a heat problem to a restart the docs forbid; a `Select` that returns `Restart`
for `DegenerateByThrottle`, or that ignores its argument (then a genuine `Down` never restarts either). **Both
directions gated: throttle must not restart, and Down must.**

---

## L0.2a — Model-server-unresponsive classification (amendment, `24SERVE-P1`) → `core/supervisor`

*Added 2026-10-14, reopening the frozen L0.2 signature above (`docs/06-AUDIT.md` §3; reason recorded in the
Change log). `24SERVE-P1` (`OPEN-FINDINGS.md`, HIGH for dogfood, operator word 2026-10-14 09:16 "Can I have
options 2 and 3?"): measured 2026-10-14 07:11–09:07, a foreign job on the host's shared Ollama left
generation wedged for ~2h while a normal canary probe of **`scd`'s own liveness** kept reporting fine — the
finding's own words: "`supervisor.Classify` sees only what `probe.json`/the target report and neither probes
Ollama." The gap `Classify` cannot see today: `CanaryOK` is computed over **scd's own canary response**
(L0.1 above), which says nothing about whether the SEPARATE model-server process scd depends on is itself
responsive. A wedged shared Ollama can coexist with `CanaryOK=true` — exactly the measured incident.*

**This unit is the VERDICT only.** `24SERVE-P1`'s own text splits into (a) the classification below and (b)
"Restart model server," a Recovery lifeboat lever — out of scope here: it is SwiftUI (Track B, `docs/00` §6,
not loop work) and it structurally depends on `24SERVE-P2` (an appliance-OWNED Ollama instance) existing
first, because a lever must never kickstart a process it does not own (today that would be the operator's
own host-shared `ollama serve`). "A lever needs a verdict" (`ops/conductor/ADDENDUM.md`'s MODEL SERVER pin)
— this amendment is that verdict, nothing more. **`repair.Select`'s response to the new class is explicitly
NOT gated here** (see Holes) — it is additive-only below precisely so this can land without touching it.

```go
package supervisor

// Signal gains one field. ModelServerDown is a SEPARATE probe from CanaryOK: scd's own canary can hold
// (the service answers) while the model server it depends on is independently wedged — the measured
// incident. Zero-value false preserves every existing Signal literal's classification unchanged (additive,
// not a redefinition of CanaryOK) — gates/heal's and gates/superd's own already-accepted `healthy` fixtures
// construct Signal without this field and must keep classifying Healthy.
type Signal struct {
	Live            bool
	CanaryOK        bool
	ThermalPressure bool
	ModelServerDown bool // NEW: a budgeted direct probe of the model server itself failed (24SERVE-P1)
}

const (
	Healthy              Class = iota
	Down
	DegenerateByThrottle
	ModelServerUnresponsive // NEW: CanaryOK held, but the model server's own probe did not (24SERVE-P1)
)

// Classify's amended rule: CanaryOK held AND ModelServerDown ⇒ ModelServerUnresponsive, never Healthy —
// the one case this amendment exists to add. CanaryOK held AND !ModelServerDown ⇒ Healthy, UNCHANGED (every
// existing caller that never sets ModelServerDown keeps classifying exactly as before). !CanaryOK is
// UNCHANGED in every branch — ModelServerDown is not consulted there; a canary that has already failed
// is already Down or DegenerateByThrottle on its own evidence, and this amendment adds no second path to
// either.
func Classify(s Signal) Class
```

**Frozen assertions (amendment):**

| id | assertion |
|---|---|
| **G-L02d** | `Classify(Signal{Live:true, CanaryOK:true, ModelServerDown:true})` is `ModelServerUnresponsive` — never `Healthy`. This is the measured incident shape: the service's own canary holds while the model server it depends on does not. |
| **G-L02e** (control) | `Classify(Signal{Live:true, CanaryOK:true, ModelServerDown:false})` is `Healthy` — proves the amendment is additive: a Signal that never sets the new field (every pre-existing caller, including `gates/heal`'s and `gates/superd`'s own already-accepted fixtures) classifies exactly as it did before this amendment landed. |
| **G-L02f** | `Classify(Signal{Live:true, CanaryOK:false, ModelServerDown:true, ThermalPressure:true})` is `DegenerateByThrottle`, not `ModelServerUnresponsive` — `ModelServerDown` is not consulted once the canary has already failed; the pre-existing throttle/down classification is undisturbed. |

**Forbidden:** a `Classify` that returns `Healthy` when `CanaryOK=true, ModelServerDown=true` (reproduces the
measured incident: the heal loop reports fine while every answer hangs forever); a `Classify` that changes
the result for ANY Signal literal that does not set `ModelServerDown` (a regression to the already-accepted
L0.2 behaviour, caught by G-L02e and transitively by `gates/heal`/`gates/superd` continuing to pass unmodified).

---

## L0.3 — Repair broker: the allow-list is the *second* line → `core/repair-broker`

*`docs/02` L0.3 · `docs/01` §5.4. The model emits a structured object whose `playbook_id` is a **schema enum**
(off-list actions unconstructable — the FIRST line). The broker's allow-list is the **SECOND**. `docs/02` L0.3
verbatim: "the allow-list must refuse an id that is **PRESENT** in the playbook map — v1's test passed an EMPTY
map, so every id was off-list and it passed with the allow-list DELETED. Nine days live, guarding nothing"
(docs/04 #9, the vacuous test). Every action: **dry-run → execute → verify → auto-rollback-on-failure.***

```go
package repair // directory core/repair-broker

import "context"

// PlaybookID identifies a remediation. In production it is a schema enum on the AI-emitted object
// (§5.4) — the first line of defence. This package is the second.
type PlaybookID string

// Playbook is one remediation. Run performs the action; the broker wraps it dry-run → execute →
// verify → rollback. Run's side effect is what the gate observes: a refusal that returns an error
// but STILL runs the action is a silent-effect lie (docs/04 #14), not a refusal.
type Playbook struct {
	Run func(ctx context.Context) error
}

// Broker holds the KNOWN playbooks and the allow-list of ids permitted to execute. Both are
// supplied explicitly at construction — there is no path that ships an empty map, which is exactly
// what made v1's guard vacuous (docs/04 #9).
type Broker struct { /* unexported */ }

// New builds a broker over a non-empty playbook map and an allow-list.
func New(playbooks map[PlaybookID]Playbook, allow []PlaybookID) *Broker

// Execute runs the playbook for id and REFUSES (returns an error, runs nothing) any id that is not
// on the allow-list — INCLUDING an id that is PRESENT in the playbook map. Presence in the map is
// capability, not permission; the allow-list is permission. An allow-listed, present id runs
// normally.
func (b *Broker) Execute(ctx context.Context, id PlaybookID) error
```

**Forbidden:** an `Execute` that runs a map-present, non-allow-listed id (the v1 defect verbatim); a guard that
tests only against an EMPTY map (passes with the allow-list deleted — the mutant map is deliberately non-empty
so the id it refuses is genuinely PRESENT); an `Execute` that refuses EVERYTHING (a broker that heals nothing
passes the refusal half trivially — the second half, that an allow-listed id runs, is what makes the first
mean anything).

---

## L0.4 — Flight recorder + heal-loop hysteresis *(deterministic half; signatures + executable gate AUTHORED `2026-07-20`)* → `core/repair-broker`

*`docs/02` L0.4 · `docs/01` §5.5–5.6. The flight recorder is a **structured, local-only, offline-auditable**
record of playbook firings (§5.5); hysteresis reads it: **the same playbook firing N times in M minutes stops
healing and goes red** (§5.6). `docs/02` L0.4 verbatim: "an oscillating loop must escalate, not flap." The v1
failure this reproduces: a self-heal loop that thrashes green-amber-green forever instead of escalating — "the
difference between self-healing and self-thrashing." Restated by `docs/01` §5.6 and `docs/04` #8 (a predicate
that cannot say "no" is not a predicate — here the predicate that must be able to say "yes, escalate").*

**Home is a recorded hole** (below): `docs/05` §2 names no package for the flight recorder or hysteresis. I
freeze it in `core/repair-broker` (package `repair`) because that package owns `PlaybookID` and the
`dry-run → execute → verify` firing lifecycle that hysteresis governs — the decision "keep firing this playbook
or escalate" is a repair-broker concern. The builder may argue a dedicated `core/flightrecorder`; the gate
observes the **effect** (the escalation decision), not the package boundary (as with the L0.2 split). Bring the
argument (§0) — do not route around a wrong signature.

```go
package repair // directory core/repair-broker; imported as: repair "superconductor/core/repair-broker"

import "time"

// Firing is one recorded playbook execution: which playbook ran, and WHEN. The timestamp is
// supplied by the caller (the heal loop's clock) — the recorder does NOT read the wall clock
// internally, so the hysteresis decision is a pure function of recorded history and the M-minute
// window is checkable without real waiting (docs/04 #1: the test may not inject the answer, so the
// gate feeds real timestamps and asserts the mechanism's own windowing, not a supplied verdict).
type Firing struct {
	ID PlaybookID
	At time.Time
}

// FlightRecorder is the structured, local-only, offline-auditable record of playbook firings
// (docs/01 §5.5) and the substrate for heal-loop hysteresis (§5.6). It RETAINS firings; the
// hysteresis decision reads them back — a recorder that forgets its history cannot escalate on
// repetition, so retention is observed transitively through the decision, not asserted as a proxy.
type FlightRecorder struct { /* unexported */ }

// NewFlightRecorder builds an empty recorder with a hysteresis threshold: the SAME playbook firing
// `n` times within a span of length `window` ("N times in M minutes", §5.6) trips escalation. `n`
// and `window` are supplied explicitly — production may pick its own values, but the MECHANISM the
// gate exercises is per-playbook counting inside a bounded time window, parameterised so the gate
// tests the mechanism at a chosen threshold rather than injecting production's exact N/M.
func NewFlightRecorder(n int, window time.Duration) *FlightRecorder

// Record appends a firing to the recorder.
func (r *FlightRecorder) Record(f Firing)

// Escalated reports whether hysteresis has TRIPPED: it returns true IFF SOME SINGLE playbook id has
// at least `n` recorded firings whose timestamps ALL fall within a span of length <= `window`
// ("the same playbook firing N times in M minutes", §5.6). It is a real predicate:
//   - on a flapping loop (n same-id firings inside the window) it MUST return true — else the loop
//     thrashes green-amber-green forever, the v1 self-heal failure (docs/01 §5.6);
//   - on a loop that is NOT oscillating (too few firings, firings spread beyond the window, or n
//     firings split across DIFFERENT playbooks) it MUST return false — else it escalates a healthy
//     service to red and heals nothing.
// Both directions are gated (docs/03 §4, "both halves, always"). "Same playbook" is load-bearing:
// n firings across different ids is not an oscillation and must NOT escalate.
func (r *FlightRecorder) Escalated() bool
```

**Forbidden:** an `Escalated` whose body is a constant `return false` (never trips — the self-thrashing loop
ships, docs/04 #8); a constant `return true` (escalates a healthy service, heals nothing — the second half);
a decision that counts `n` firings **regardless of the time window** (ignores M — an occasional restart over a
week reads as an oscillation); a decision that counts **total** firings rather than per-playbook (loses "same
playbook" — two unrelated single-firing playbooks aggregate into a false escalation). **The mutant rule proves
all four go red.**

**Deliberately NOT frozen / deferred:**
- **The LIVE half.** A *real* service actually oscillating on the target machine, the flight recorder recording
  *real* firings over wall-clock time, and the broker actually **refusing to keep re-firing** (escalating to
  red) is the appliance-track integration `docs/01` §4.1 demands a *real injected fault* for — "kill a real
  process." It cannot be a compiled unit test and must not be reported Operational from a fake (`docs/04` #2).
  This pass gates the deterministic decision (the escalation logic over recorded history); the LIVE integration
  is deferred, exactly as L3.4's LIVE bait is (`REVIEW-L3.4-accept.md`). Recorded so this reads as *deferred*,
  never *covered*.
- **Concurrency.** v1's broker "died on concurrent map writes" (`docs/01` §4.1). Whether `Record`/`Escalated`
  are safe under a concurrent heal loop is a real property, but it is a race gated by the real-fault LIVE pass,
  not this deterministic one.
- **Aging / reset.** Whether an old burst ages out once a service stabilises (a trailing window keyed to "now")
  is a policy `docs/` does not freeze. The gated property is time-absolute: `n` same-id firings within *some*
  `window`-length span ⇒ escalate. The reset rule is the builder's/Dave's to settle; the gate does not bite it.
- **The flight recorder's on-disk audit FORMAT.** "Structured, offline-auditable" is a serialisation property;
  a format regex would be a proxy (`docs/04` — regex-over-source). The gate observes retention transitively
  (the decision needs the history) and leaves the format to acceptance-time inspection of the real recorder.

---

## L0.5 — A/B (blue-green) application slots *(deterministic half; signatures + executable gate AUTHORED `2026-07-20`)* → `core/updater`

*`docs/02` L0.5 · `docs/01` §5.7 · `docs/00` §6. "Updates land in the inactive slot; a health check gates the
atomic switch; failure auto-reverts." This is the §5 recovery principle — **recover by rolling back to
known-good** — applied to updates. `docs/02` L0.5 verbatim: "Health check gates the atomic switch; failure
auto-reverts. No APFS snapshots — dropped." The deadly defect the unit exists to catch: shipping a broken slot
by committing the switch **before, or regardless of,** the health result, with no way back — the appliance
frozen on a broken version, exactly the class §4.1 warns concentrates here.*

**Home is a recorded hole** (below): `docs/05` §2 lists only `core/{capability,supervisor,repair-broker}` — it
names **no home for the A/B slots / updater**. I freeze it in a new `core/updater` (package `updater`) because
`docs/01` §5.7 names the mechanism precisely — "Installed by **our own updater**" — and A/B promotion is a
deployment concern distinct from the AI-emitted playbooks `repair-broker` owns (so L0.4's "owns `PlaybookID`"
rationale for folding into `repair` does **not** carry here). The builder may argue folding into
`core/repair-broker` (the "rollback-to-known-good" recovery owner) or `core/supervisor` (the health-checking
watchdog) — **any home is fine so long as a healthy update promotes and a failed one auto-reverts, both observed
through `Active()`.** The gate observes that **effect**, not the package boundary (as with the L0.2 split and
the L0.4 recorder). Bring the argument (§0) — do not route around a wrong signature.

```go
package updater // directory core/updater; imported as: updater "superconductor/core/updater"

// SlotID identifies one of the two blue-green application slots. Exactly two exist: the ACTIVE slot
// serves; the INACTIVE slot is where an update is staged and validated before promotion (§5.7).
type SlotID string

const (
	SlotA SlotID = "a"
	SlotB SlotID = "b"
)

// SlotManager tracks which slot is currently ACTIVE (serving) and performs health-gated blue-green
// switches. It retains the active slot across deploys — auto-revert means "keep the slot serving
// now", which requires knowing which that is; a manager that forgets cannot revert correctly.
type SlotManager struct { /* unexported */ }

// NewSlotManager builds a manager initially serving `active`.
func NewSlotManager(active SlotID) *SlotManager

// Active reports the slot currently SERVING. This is the EFFECT every gate observes — never a proxy
// such as "a switch method was called" (docs/04: a check over the call, not the effect, is how the
// import-check regression shipped).
func (m *SlotManager) Active() SlotID

// Deploy stages an update into the INACTIVE slot and attempts to promote it. It runs `health` (which
// in production probes the freshly-staged inactive slot) and gates the atomic switch on the result:
//   - health() true  ⇒ the atomic switch happens: the previously-inactive slot becomes Active and
//     Deploy returns nil. A healthy update MUST take — else the appliance is frozen on the old
//     version (docs/03 §4, the first half).
//   - health() false ⇒ AUTO-REVERT: the switch does NOT happen, the candidate never serves, Active
//     is UNCHANGED (stays on the current known-good), and Deploy returns a non-nil error. A broken
//     update MUST NOT take (docs/03 §4, the second half — the one that makes the first mean
//     something). The effect (Active unchanged), not the returned error, is the refusal; an error
//     returned while the switch STILL happened is a silent-effect lie (docs/04 #14).
// The health check is a caller-supplied input the gate drives deterministically — the gate feeds a
// passing/failing check and reads back Active(); it does NOT inject the switch verdict (docs/04 #1).
// The switch is GATED BY the check: at the instant health() runs, Active still returns the old
// known-good — validation precedes promotion, never the reverse (an appliance must not serve an
// unvalidated slot, even transiently).
func (m *SlotManager) Deploy(health func() bool) error
```

**Forbidden:** a `Deploy` that never switches (a healthy update never takes — the appliance frozen on the old
version; caught by G-L05a); a `Deploy` that switches **regardless of** the health result (commits a broken
slot — the deadliest defect, caught by G-L05b, effect-asserted so an error-but-switched impostor still reddens,
docs/04 #14); an auto-revert hardcoded to a fixed slot rather than "keep the current active" (silently
downgrades a healthy appliance to a stale version on any later failed update — caught by G-L05c, which a/b
alone cannot see); a `Deploy` that switches **before** running the health check (serve-then-validate: briefly
serves an unvalidated slot though its end state is correct — caught by G-L05d, sampling `Active()` inside the
health closure). **The mutant rule proves all four go red.**

**Deliberately NOT frozen / deferred:**
- **The LIVE half.** The *real* atomic filesystem switch (rename/symlink swap) on the target machine, a *real*
  failing binary or injected fault (`docs/01` §4.1: "kill a real process"), the updater's no-quarantine install
  (`docs/01` §5.7 — App Translocation), and the content-addressed **checksummed model store re-copying from a
  pristine cache on real corruption** are appliance-track integration `docs/01` §4.1 demands a *real injected
  fault* for. They cannot be a compiled unit test and must not be reported Operational from a fake (`docs/04`
  #2). This pass gates the deterministic decision (health-gated switch + auto-revert over `Active()`); the LIVE
  integration is deferred exactly as L0.4's LIVE half and L3.4's LIVE bait are (`REVIEW-L3.4-accept.md`).
  Recorded so this reads as *deferred*, never *covered*.
- **Atomicity itself.** That the switch is *atomic* (no window where neither slot serves) is a filesystem
  property observable only against the real rename/swap — the LIVE half. This pass gates the *decision* (healthy
  ⇒ promote, unhealthy ⇒ keep), not the mechanism's atomicity.
- **APFS state-volume snapshots.** DROPPED, not deferred (`docs/01` §5.7 `[MEASURED]`, `docs/02` L0.5). A/B
  covers the *application*; a corrupt state store means re-provision the loadout, and crypto-shred makes an old
  snapshot a liability. Nothing here gates a snapshot — its absence is by design, not omission.
- **Concurrency.** Whether `Deploy`/`Active` are safe under a concurrent supervisor is a real property
  (v1's broker "died on concurrent map writes", `docs/01` §4.1) but it is a race gated by the real-fault LIVE
  pass, not this deterministic one.
- **Artifact / version staging.** What is copied into the inactive slot, and its version identity, is irrelevant
  to the gated decision (only the health result gates the switch). The gate carries no artifact; real staging
  lands with the LIVE half.

---

## Holes (recorded, carried into `REVIEW-L0.md`)

- **`docs/` names no home for the L0.2 failure classifier.** `docs/05` §2 lists only `capability/`,
  `supervisor/`, `repair-broker/` under `core/`. I split L0.2 to follow the mechanism (`docs/01` §5.2):
  `Classify` with the supervisor that produced the signal; `Select` with the broker that consumes the class.
  The builder may argue a dedicated `core/classifier` package, or fold both into one — **any home is fine so
  long as `Classify` produces a `DegenerateByThrottle` distinct from `Down` and `Select` cannot turn the
  former into `Restart`.** The gate observes those effects, not the package boundary.
- **The third failure state — canary-fails, no thermal pressure — is not frozen.** `docs/01` §5.2 names only
  `down⇒restart` and `degenerate-by-throttle⇒governor`. A live-but-degenerate model with no pressure is a
  real third case; I fold it into `Down` (restart is the defensible remedy) but the gate does **not** bite
  there — it asserts only the unambiguous throttle case. The builder and Dave may split out a class; that is
  not this gate's to decide.
- **`Golden` / `LatencyBound` as package vars are the reviewer's shape.** The property that matters is that
  the canary is a real predicate keyed to a fixed golden answer and a bound. A builder who prefers a
  `Canary` type with those as fields, or a config struct, may restructure — the gate needs only to reference
  production's own golden (not inject its own) and to feed a within-bound and an over-bound latency.
- **The full dry-run → verify → auto-rollback lifecycle is not gated here.** This pass gates the allow-list —
  the one property that was "nine days live, guarding nothing." Rollback-on-verify-failure is an effect over a
  real playbook and lands with L0.3's acceptance against the built broker, or a later gate if the lifecycle
  grows its own seam.
- **L0.6 thermal governor is LIVE.** Its gate ("real thermal pressure on the real machine — Nominal@~1620 →
  Moderate → Heavy@~1535") is a hardware measurement, Dave's (`docs/02` §D-L0). Not gateable in a compiled
  unit test and deliberately absent here.
- **`docs/` names no home for the L0.4 flight recorder / hysteresis** — `docs/05` §2 lists only `capability/`,
  `supervisor/`, `repair-broker/`. I froze it in `core/repair-broker` (owns `PlaybookID` and the firing
  lifecycle hysteresis governs); the builder may argue a dedicated `core/flightrecorder`. Any home is fine so
  long as `Escalated` trips on `n` same-id firings within the window and NOT otherwise; the gate observes the
  decision, not the boundary. Same shape of hole as L0.2's classifier — recorded so a move lands with a reason.
- **`Firing.At` as a caller-supplied timestamp is the reviewer's shape.** The property that matters is that the
  window decision is a pure function of history the gate can drive deterministically (not `time.Now()` read
  inside). A builder who prefers `Record(id PlaybookID, at time.Time)` or an injected clock may restructure —
  the gate needs only to place firings at chosen instants and read back the escalation verdict.
- **`docs/` names no home for the L0.5 A/B slots / updater** — `docs/05` §2 lists only
  `core/{capability,supervisor,repair-broker}`. I froze it in a **new `core/updater`** because `docs/01` §5.7
  names the mechanism ("our own updater") and A/B promotion is a deployment concern distinct from `repair`'s
  AI-emitted playbooks (so L0.4's "owns `PlaybookID`" fold-into-`repair` rationale does not carry). The builder
  may argue folding into `core/repair-broker` or `core/supervisor`. Any home is fine so long as a healthy update
  promotes and a failed one auto-reverts, both observed through `Active()`; the gate observes that effect, not
  the boundary. Same shape of hole as L0.2's classifier and L0.4's recorder — recorded so a move lands with a
  reason. **(L0.5 deterministic half authored `2026-07-20`; was previously "a later pass, not authored here".)**
- **`repair.Select(ModelServerUnresponsive)` is deliberately NOT gated by the L0.2a amendment.** Today's
  `Select` defaults to `Restart` for any class other than `DegenerateByThrottle` — so, unamended, it would
  select `Restart` for the new class too, which restarts `scd` and does nothing for a wedged shared model
  server (the same structurally-wrong remedy `docs/01` §5.2 already forbids for a throttle, for the same
  reason: restarting the wrong thing does not fix the actual failure). This is a REAL gap, named, not
  silently accepted — but the correct remedy (kickstart the appliance's OWN model-server agent) does not
  exist to select YET: it depends on `24SERVE-P2` landing first (`ops/conductor/ADDENDUM.md`'s MODEL SERVER
  pin, "a lever needs a verdict... P2 before P1 because the lever is only safe against a process we own").
  Pinning "not Restart" now without a real alternative to name would force the builder to invent a
  placeholder `PlaybookID` speculatively, ahead of the lever's own design. The follow-on unit that gates
  `Select`'s actual response — once `24SERVE-P2` exists and the lever's mechanism is decided — owns this.
- **`24SERVE-P1`'s own probe mechanism (how `scd` learns `ModelServerDown`) is specified at the wire, in
  `gates/posture`'s own amendment, not here.** This unit gates the classification logic in isolation
  (`Classify` is a pure function over `Signal`); it does not gate how `Signal.ModelServerDown` gets set in
  production — that is `cmd/superd`'s observe step, same "logic vs. wiring" split `gates/heal` vs.
  `gates/superd` already draws for `CanaryOK`/`ThermalPressure`. Wiring `scd`'s probe result through to
  `superd`'s `probe.json` (so the real heal loop, not just `/v1/posture`, sees it) is a NAMED HOLE, not
  gated by this round: no production writer of `probe.json` exists yet for ANY field (`core/supervisor`'s
  own doc comment on `Canary`: the real golden-answer probe against a live model is LIVE, L0.6-adjacent),
  so requiring this amendment to also build that channel would be scope beyond the verdict this pin asked
  for. A future unit gates that wiring once it exists.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-10-14 | Added L0.2a: `Signal.ModelServerDown` + `Class.ModelServerUnresponsive`, additive to the frozen L0.2 `Classify` signature (G-L02d/e/f, RED at authoring — the field and const do not exist on `core/supervisor` yet). `repair.Select`'s response to the new class explicitly deferred (Holes). | `24SERVE-P1` (OPEN-FINDINGS.md, HIGH for dogfood, operator word 2026-10-14 09:16 "Can I have options 2 and 3?"), the verdict half, ranked after `24SERVE-P2` per `ops/conductor/ADDENDUM.md`'s MODEL SERVER pin — arc slot 2, "keep the builder fed" (only one RED/builder-actionable unit existed at session start: `gates/model-server-isolation`; `gates/grounding-frame-clause-boundary`'s FCB-5/FCB-6 was mid-build, uncommitted, not waiting). |
