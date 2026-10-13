# `gates/ask-liveness` — R3-5(a): a liveness marker while a stage is in flight

*Reviewer-authored FIRST against `OPEN-FINDINGS.md` row `R3-5`, part (a), **without reading any change
to `cmd/scd/verbs.go`'s streaming path** — no liveness mechanism exists on `main` at authoring time
(confirmed: `streamAnswer`/`streamReport` emit exactly three `stage` markers — `retrieved`, `drafted`,
`attributed` — and nothing between them; `grep -n 'sw.event' cmd/scd/verbs.go` is the full inventory).
Pinned next after `24WALR-P3` (`ops/conductor/ADDENDUM.md` §4, "R3-5 server half").*

## 0. What R3-5 is, and what this unit owns

Operator, dogfooding (`ops/DEPLOY-WINDOW-RECORD-2026-10-11.md`): two real asks each sat silent on the
wire for 37–97 seconds between `stage:"retrieved"` and `stage:"drafted"` while the generator drafted,
with nothing on the SSE stream to show the appliance was still working. `R3-5` is three defects, one
row; this unit gates **(a) only** — the missing server-side liveness marker. (b), the client's framework-
default timeout, has an interim fix already live (`b7dd019df`, outside the builder lane, operator word)
and is not re-gated here. (c), rendering a deliberate plain-language state for a timed-out/failed ask, is
client-only (SwiftUI, LIVE obligation, same precedent as every other client-rendering hole in
`gates/L5.7`) and is named a hole below, not gated.

**Scope: `/v1/ask`'s drafting stage only.** `/v1/report` shares the identical `stage:"retrieved"` →
`stage:"drafted"` → `stage:"attributed"` emission pattern (`cmd/scd/verbs.go`'s `streamReport`,
line-for-line the same three `sw.event("stage", …)` calls as `streamAnswer`) and a mechanism built at the
right layer (wrapping the drafting call generically, not duplicated per verb) would cover both — but this
CONTRACT gates only the verb R3-5 itself measured (`/v1/ask`). Report inheriting the same floor is named a
hole (§3), not assumed.

This unit does not touch, loosen, or re-decide: the grounding veto, the four-class provenance boundary,
B6's "a stage marker carries no claim/corpus content" rule (this unit's own event extends that rule, it
does not weaken it), or `24PERF-P1`'s separate finding about the *attribution* stage's own latency (claims
× chunks, one NLI call at a time) — a liveness marker covering that stage too is a welcome side effect of
a correctly general implementation, but this unit's gate exercises only the *drafting* stage, which is
where R3-5 was actually measured.

## 1. The property

**No SSE event — `stage`, the new `liveness` marker this CONTRACT adds, or the terminal `result`/
`error`/`screened` event — may be followed by a gap of more than `maxSilenceSeconds` (frozen at **5
seconds** for this CONTRACT's gate) before the next event arrives, for as long as the stream is open from
the first `stage:"retrieved"` event onward.** Concretely, for the drafting stage (`stage:"retrieved"` to
`stage:"drafted"`): if drafting takes longer than `maxSilenceSeconds`, at least one `liveness` event must
arrive before that bound is reached, and the pattern repeats for as long as drafting continues.

**The `liveness` event carries no draft content, no claim text, no citation, nothing the model
generated — it is a pure wire-liveness marker, structurally incapable of carrying provenance,** exactly
the discipline `wireStage` already observes for the three existing markers (`cmd/scd/verbs.go`'s own
doc-comment: *"never draft/think content — safe to emit as soon as that stage completes"*). Its payload
is the empty JSON object, `{}` — there is no field to leak into, by construction, not by promise. A
future change that adds a field to carry "progress" text would need its own CONTRACT amendment, recorded
with a reason (`docs/03-METHOD.md` §3's frozen-gates discipline), not a silent widening of this shape.

**Wire shape (additive, backward-compatible — an old client that ignores unknown SSE event names is
unaffected byte-for-byte):** `event: liveness\ndata: {}\n\n`, interleaved among the existing `stage`/
`source`/`adjudication`/`guard`/`result`/`error`/`screened` events, at the SSE encoder's existing
`sseWriter.event` call shape (`cmd/scd/verbs.go`). This additive change is staged as a `docs/07` prepared
diff (`ops/conductor/prepared-diffs/R3-5-docs07-liveness-event.md`, authored alongside this CONTRACT,
same precedent `L3.7`/`R3-4`/`H-L57-1` used: *"a gate may exist before its own wire-spec row is formally
applied, provided the CONTRACT states the field shape itself."*)

**No shape, interval, or mechanism is prescribed for *how* the server tracks "a stage is in flight" or
times the heartbeat — that is the builder's call, same discipline as every other CONTRACT in this
directory** (`gates/worthalook-resolve/CONTRACT.md` §0: *"no function name, no field, no wire shape is
named"* beyond what the gate itself measures). The gate below measures the OBSERVABLE wire behaviour
only: event names, their payload, and their arrival timing on the real stream.

## 2. The fixture this gate needs, named for the builder (same precedent as `gates/L3.8/CONTRACT.md`
§2a's scripted composer canary)

**There is no way to observe a silent-stage gap against the deterministic `//go:build gate` fixture
(`cmd/scd/verbs_gate.go`) as it exists today — `scriptedModel.Turn` returns instantly for every question,
so every ask's `retrieved`→`drafted` gap is sub-millisecond and no interval bound, however tight, would
ever genuinely test the liveness mechanism.** Exactly as `gates/L3.8/CONTRACT.md` §2a froze a scripted
composer reply because *"without a scripted, deterministic composer reply there is no HTTP-observable way"*
to test X10(f)-(j), this CONTRACT freezes one new scripted-fixture behaviour, owed by the builder as part
of greening this gate (not product code — `verbs_gate.go` is the `-tags gate`-only fixture injection
surface `docs/08 §3` already licenses, and the reviewer names required fixture behaviour there by the
same precedent `gates/L3.8`, `gates/verb-cite`, and `gates/grounding-veto-coverage` all set):

> When `gateAskedAbout(msgs, "glacial")` is true, `scriptedModel.Turn` sleeps for a frozen duration —
> **11 seconds** — honoring the passed `context.Context` (returning its `ctx.Err()` early if cancelled,
> never ignoring cancellation the way the unconditional branches below correctly can since they never
> block) — before returning its normal unconditional claim set (the same `out` every other question
> gets; "glacial" does not change WHAT is claimed, only WHEN the claim arrives).

This is the ONLY fixture addition this unit owns the right to name. It does not touch the scripted
model's claims, the fixture corpus, or any other gate's question space (no other gate's fixture question
contains the substring "glacial" — checked against every `gateAskedAbout`/`gateThreadAskedAbout` call in
`cmd/scd/verbs_gate.go` at authoring time).

**Until the builder adds both this fixture behaviour AND the liveness mechanism, the gate below is
RED — correctly, for two compounding reasons recorded honestly rather than disguised as one:** today,
asking about "glacial" produces no measurable delay at all (the fixture half is missing), so the gate's
own precondition check fails first; once the fixture half lands but no liveness mechanism exists, the
precondition passes and the real property fails instead. Both are genuine RED states; the test message
distinguishes them (`INCONCLUSIVE` for the first, `FAILED` for the second), same idiom
`gates/worthalook-resolve` already uses.

## 3. The gate — `//go:build gate` (cheap; no live model, same tier as `gates/worthalook-resolve`)

| id | asserts |
|---|---|
| **G-LIVE-a** | `POST /v1/ask` with a question containing "glacial", against the real daemon built `-tags gate`, booted from a clean clone. The real wall-clock gap between the `stage:"retrieved"` event's arrival and the `stage:"drafted"` event's arrival is measured directly off the SSE stream (per-event arrival timestamps, not a post-hoc whole-body read). **Precondition (INCONCLUSIVE if false):** that gap is at least 8 seconds — confirms the slow-draft fixture (§2) is wired and actually delaying the turn; a gap under 8s means the fixture half of this gate's own precondition is not yet built, not that liveness holds. **The property (FAILED if false, once the precondition holds):** every consecutive pair of SSE event arrivals between `stage:"retrieved"` and `stage:"drafted"` (inclusive of the gap immediately before the FIRST liveness-or-stage event after `retrieved`, and the gap immediately after the LAST one before `drafted`) is at most 5 seconds apart; every event named `liveness` decodes to the empty JSON object (no keys) — a `liveness` event carrying ANY field fails this gate, not a different one, because a marker that can carry a field is a marker that WILL eventually carry one. |

With an 11-second scripted delay and a 5-second max-gap bound, a correct implementation needs at least
two `liveness` events strictly between `retrieved` and `drafted` (⌈11/5⌉ − 1 = 2) — this gate cannot be
satisfied by emitting a single heartbeat partway through and calling the stage "covered"; it tests a
genuinely periodic marker, not a one-shot "still here" ping.

## 4. Holes (recorded)

- **H-LIVE-1 — `/v1/report` inherits the identical silent-stage shape and is not separately gated here.**
  `streamReport`'s own `stage:"retrieved"`/`"drafted"`/`"attributed"` emission is byte-for-byte the same
  pattern `streamAnswer` uses (verified by reading both functions at authoring time — the `liveness`-
  marker fix, if built at the shared layer rather than duplicated per verb, structurally covers both).
  If the builder's fix is instead duplicated per-verb and only wires `/v1/ask`, `/v1/report` silently
  regresses to the unfixed state with no gate to catch it. Recommend: when this unit accepts, the
  reviewer's mutant pass includes one mutant on the REPORT path (strip the liveness wiring from
  `streamReport` only, leave `streamAnswer` untouched) to confirm the fix is not ask-only by construction
  — named now so acceptance does not forget it, not gated now because `/v1/report`'s own drafting-delay
  fixture trigger does not exist yet either and inventing a second one widens this unit past R3-5's own
  measured scope.
- **H-LIVE-2 — `24PERF-P1`'s attribution-stage latency is untouched.** A liveness marker built generically
  (wrapping "a stage is in flight" rather than "the drafting call specifically") would also cover the
  attribution stage's own measured multi-minute latency, but this gate does not exercise that stage and
  does not require the mechanism to be general — only that the DRAFTING stage, measured here, holds the
  bound. `24PERF-P1` stays its own finding, its own unit, unaffected by this one's acceptance either way.
- **H-LIVE-3 — client rendering of the liveness marker is not gated.** Whether/how the shell surfaces a
  received `liveness` event (a spinner tick, "still working…" text, nothing at all) is SwiftUI, client-
  only, and a LIVE obligation exactly like every other client-rendering hole in `gates/L5.7` §1/§3 — R3-5
  part (c) (a deliberate plain-language failure state) is the client-side half of this same finding row
  and stays open, ungated, until the operator's next dogfood LIVE read.

## 5. Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty and that is correct (`gates/README.md`): a mutant patches an implementation, so it
cannot precede one. At acceptance, after the builder greens G-LIVE-a (both the fixture half of §2 and the
real liveness mechanism), the reviewer writes, against the now-frozen gate and the now-existing
implementation, at minimum:

- **drop-the-ticker** — remove the liveness-emission call entirely, leaving only the three original
  `stage` markers → `G-LIVE-a` red (the 11s delay now produces one unbroken >5s gap).
- **single-shot heartbeat** — emit exactly one `liveness` event partway through instead of periodically →
  `G-LIVE-a` red (the two required intermediate events collapse to one, leaving a >5s gap on one side).
- **leak a field** — add any field (e.g. `{"elapsed_ms": N}`) to the `liveness` payload → `G-LIVE-a` red
  (the empty-object assertion).
- **report-only, per H-LIVE-1** — if the fix is duplicated per-verb rather than built at the shared layer,
  a mutant that strips ONLY the report half must still leave `G-LIVE-a` green (it only exercises `/v1/ask`)
  — recorded so acceptance does not mistake that for proof `/v1/report` is covered; a SEPARATE report-side
  gate is the correct fix if H-LIVE-1's risk is realized, not a stronger assertion bolted onto this one.

Until then, `mutants/` stays empty.

## 6. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-10-13 | Created. `gates/ask-liveness` gate-authored against `OPEN-FINDINGS.md` `R3-5` part (a), before any liveness implementation exists on `main`. G-LIVE-a written; the owed scripted-fixture delay (§2) named for the builder, same precedent as `gates/L3.8`'s scripted composer canary; `docs/07` prepared diff staged alongside (`ops/conductor/prepared-diffs/R3-5-docs07-liveness-event.md`). H-LIVE-1/2/3 recorded. Pinned next after `24WALR-P3` (`ops/conductor/ADDENDUM.md` §4, "KEEP THE BUILDER FED"). |
