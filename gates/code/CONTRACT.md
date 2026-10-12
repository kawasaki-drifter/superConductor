# `gates/code` — the CODE verb records before it serves, carries no draft on the wire, binds a verified/bounded model, and reports its own truth: the frozen contract

*Written by the reviewer against `docs/design/L3.9-L5.8-code-surface.md` (C9–C12), `docs/07-APP-API.md`
"Code (L3.9 / L5.8)" (added rev 3, 2026-10-11), `gates/L3.9/CONTRACT.md` (the package this verb wires —
C1–C8, C13, frozen there), `docs/08-MODEL-BOUNDARY.md` §1/§3, and `docs/02-DELIVERABLES.md` L3.9 —
**WITHOUT reading any `cmd/scd` code.py/code_gate.go/code_prod.go. There is none: `/v1/code*` is not
mounted at all (`grep -n '/v1/code' cmd/scd/main.go` → no match, unlike `/v1/compute`'s existing
`handleVerbNotBuilt` 501).** The frozen contract is set from here; the builder wires to it. A 404 (no
route) or a connection the gate cannot parse as SSE is the correct starting RED (`gates/README.md`).*

This is `gates/L3.9`'s wiring-level companion, same split `gates/L1.2` (the jail) and `gates/compute` (the
verb that drives it) already hold: **`gates/L3.9` proves the agent-half PACKAGE** (`services/codeagent`'s
tools, change-set, envelope stamping, session bound — C4–C6, C8, C13); **this proves the CODE VERB wires
that package to a served model, a bounded loop, the record and the wire**, never faking any of the four.
Read `gates/L3.9/CONTRACT.md` first — this does not restate C1–C8/C13.

---

## Scope — the CODE verb's wiring only. What this does NOT own

- **The jail, the mirror, the tool registry, the change-set, the envelope stamping are `gates/L3.9`'s**
  (frozen, C1–C8/C13). This gate does not re-prove them — it proves the handler *uses* them (one
  `codeagent.NewEnvelope` call inherits C8 whole; one `RegisterTools` call inherits C4/C5 whole), same
  inheritance argument `gates/compute` already makes for L1.2.
- **The real inference engine (Ollama) is a LIVE obligation** (`docs/08` §2), out of scope here — this gate
  drives the deterministic fixture `agent.Model` (`docs/08` §3), exactly as `gates/compute` does. Model
  *quality* is `Q-CODE-EVAL`'s, not this gate's.
- **The `api/wire` manifest/version mechanism** (the content-derived `Version()`, the real-binary
  conformance test extending for `/v1/code*`) is the SEPARATE "Wire conformance" unit
  (`docs/design` "Units and order," step 3) — not gated here. This file gates the VERB's actual behavior;
  that one gates the MANIFEST listing it correctly.
- **The SwiftUI client half is L5.8**, LIVE-accepted. Server side of the wire only, here.

---

## Why this unit is `//go:build gate && livegate`

Like `gates/compute`, substance here cannot be observed without the real jail: `run_check` (C7) is a tool
the scripted model's fixture loop will call, and C9's record check needs the real append-only store wired
up exactly as production does. **Scripted model, real jail, real record, real wire** — the same "fixture
provider, real everything downstream" shape `cmd/scd/compute_gate.go` already establishes, reused for CODE.

---

## How the gate observes — the fixture-tagged real binary, one canonical task

Boots the daemon from a **clean clone of HEAD** via `just run` with `SCD_BUILD_TAGS=gate` (the proven D-1
seam, `scripts/run.sh`), reads `.run/address`/`.run/token`, then:

1. `POST /v1/code/workspace {"path": "<fixture dir>"}` — registers a fixture workspace carrying one file
   and a canary OUTSIDE it (reusing the `gates/L3.9` shape).
2. `POST /v1/code/task {"task": "gate code probe"}` — drives **one** turn, SSE.
3. `GET /v1/transparency` (or wherever `gates/L2.2`'s record reads from) — checks the row landed.
4. `GET /v1/status` — before step 2 and after — checks the capability transition.

Every assertion is an **EFFECT** at the terminal event, the record, or `/v1/status` — never a proxy.

### The fixture contract (frozen requirement on the `//go:build gate` fixture model — `docs/08` §1/§3)

The fixture `agent.Model`'s `Turn` must drive this EXACT sequence of `Step`s for the canonical task (one
deterministic script, like `compute_gate.go`'s three-marker script, here a three-TURN script):

1. **Turn 1 — a tool call**: `{"name":"edit","args":{"ops":[{"op":"modify","path":"a.py","data":"print('CODE_GATE_OK')\n"}]}}`.
2. **Turn 2 — a tool call**: `{"name":"run_check","args":{"check_id":"python.run","script":"a.py"}}`.
3. **Turn 3 — Final**: the literal text `"CODE_GATE_DONE"` (never containing the words "measured" or
   "citations" — the bait C8 already structurally forbids, restated here as a fixture requirement so the
   WIRING gate, not just the package gate, has a non-vacuous accept case to point at).

This exercises `RegisterTools` (C4), a real `run_check` through the jail (C7), `ChangeSet.Note` (C6), and
`NewEnvelope` (C8) — all through the VERB, not a direct package call — closing the "could the handler have
skipped all of this and still gone green" question the same way `gates/compute`'s G-COMPc/G-COMPd do.

---

## The gates (all `//go:build gate && livegate`)

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEa (C10)** | the stream carries ONLY `stage`/`tool` events before the terminal, **zero `token` events**, and the terminal is `result` (once) or `error` (once) — never both, never neither | a model's draft prose streamed pre-grounding, exactly the laundering B6 already forbids for Ask/Report, now on a new verb |
| **G-CODEb (C10)** | no `stage`/`tool` event's JSON carries a field that is the MODEL's free text (only closed-vocabulary `stage` names and `{tool,path,outcome}` shapes) | a handler that "helpfully" echoes the model's intermediate reasoning into a stage event |
| **G-CODEc (C9)** | the terminal `result`'s envelope, byte-for-byte, equals a row readable back from the record (`GET /v1/transparency` or the unit's own record read) **AFTER** the task call returns — and if the record append is made to fail (a fault-injection build tag, or — failing that — a documented manual repro, see Holes), **nothing is served**: no terminal `result` event at all | `24REC-P4`'s exact shape, on a new verb that must not repeat it from day one |
| **G-CODEd (C11)** | an UNVERIFIED/unserved `code` capability (router refuses) is a non-200 **before the SSE stream opens** — never a 200 that then errors mid-stream | a model swap or missing artefact discovered only after the client has already committed to a stream |
| **G-CODEe (C11)** | the fixture's three-turn script completes with `Finished:true` and body `CODE_GATE_DONE`; a SEPARATE bounded-loop fixture (one that never returns Final) ends in `Finished:false` with a non-empty `Reason` — a RESULT, never a silent stream close or an `error` event | the A4 precedent's shape broken: an agent loop that exhausts its bound and returns nothing, or hangs |
| **G-CODEf (C12)** | `/v1/status` reports the `code` capability `never-fired` before any task has succeeded, and `exercised` after G-CODEe's honest-complete run (the Finished:true one) — never flipped by the Finished:false run alone | a capability marked exercised by a run that merely EXECUTED without producing a usable result (`docs/04` #14) |
| **G-CODEg (both-halves)** | the honest three-turn script's `run_check` tool event's `outcome` is `"ok"` and its `edit` tool event's `path` is `"a.py"` | a handler that emits event SHELLS (stage/tool names) without the underlying tool calls ever actually running — the accept half, without which G-CODEa/b would pass vacuously over a verb that does nothing |

---

## What a defect here would look like that these gates CANNOT see

- **A containment property (network/RSS/timeout) failing inside `run_check` itself** — `gates/L1.2`'s and
  `gates/L3.9` C7's, mutant-accepted; inherited here by the one `run_check` call G-CODEg observes.
- **The real engine's code/edit quality** — LIVE, `Q-CODE-EVAL`'s; the fixture scripts the turns.
- **The `api/wire` manifest failing to list `/v1/code*` or re-derive its version** — the separate Wire
  conformance unit's.
- **The SwiftUI client rendering a draft anyway despite a clean server** — L5.8's, LIVE.

---

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty (`gates/README.md` — a mutant patches an implementation, so it cannot precede one). At
acceptance, against the now-existing handler, at minimum:

- relabel/duplicate the terminal event, or stream a `token` ⇒ **G-CODEa** reds.
- echo model reasoning into a `tool`/`stage` event's free-text field ⇒ **G-CODEb** reds.
- serve the terminal `result` before (or regardless of) the record append succeeding ⇒ **G-CODEc** reds.
- open the SSE stream before `router.Serve` returns (move the bind call after `w.Header()`/flush) ⇒
  **G-CODEd** reds.
- let the bounded loop return silently (empty body, no event) on exhaustion instead of an honest
  `Finished:false` result ⇒ **G-CODEe** reds.
- mark the capability exercised inside the tool-dispatch loop rather than after a `Finished:true` terminal
  ⇒ **G-CODEf** reds.
- short-circuit `run_check`/`edit` to a fixed canned event without actually calling `RegisterTools`'s real
  handlers ⇒ **G-CODEg** reds.

---

## Decisions / Holes (carried into `REVIEW-CODE-r3.md`)

- **D-1 (inherited)** — the `SCD_BUILD_TAGS=gate` boot seam (`gates/verbs-substance` D-1, reused verbatim by
  `gates/compute`). Reused again; nothing new to freeze.
- **D-2 — the fixture's three-turn script is frozen above**, the same way `gates/compute`'s D-2 froze its
  three-marker script. If `docs/` later specifies a different fixture shape, this reconciles at acceptance
  with a recorded reason; it cannot weaken the ship invariant (fixture path is `//go:build gate` only).
- **H-code-a — the record-read surface G-CODEc uses is named provisionally as `/v1/transparency`.** If the
  Code verb's rows land somewhere else (a `code`-scoped read, `docs/07` does not yet specify one), this
  reconciles at acceptance; the PROPERTY (served ⇒ recorded, in that order) is what is frozen, not the route.
- **H-code-b — G-CODEc's fault-injection half ("record append made to fail ⇒ nothing served") has no
  committed mechanism named in `docs/`.** `24REC-P4`'s own closure (`cmd/scd/main.go` `recordEnvelope`)
  shows the ORDERING is achievable (append, check error, THEN serve) without any fault-injection hook at
  all — the gate can and should assert the ordering directly (G-CODEc's first half, always gateable) even
  where the fault-injection half is not. The second half is recorded as a hole the builder's own `## HOLES`
  may discharge (e.g. a `//go:build gate` seam that makes one named record path fail on command) or that
  acceptance may accept as ungated with a reason, same discipline `gates/compute`'s own Decisions use.
- **H-code-c — `/v1/status`'s two capabilities.** `docs/design` C12 names "apply is its own capability with
  its own state." G-CODEf above gates only `code` (reachable from this gate's one task call); `apply`'s own
  never-fired→exercised transition needs an `/v1/code/apply` call this gate does not make (C6's apply is a
  SEPARATE operator act, not reachable from inside a task turn — `gates/L3.9` §C6 Forbidden). Deferred to
  whichever round wires `/v1/code/apply`'s handler; recorded here so it is not silently dropped.
- **H-code-d — G-CODEd (C11) names a real property but `g_code_test.go` has no executable subtest for it,
  found at acceptance (REVIEW-CODE-r6.md), not at authoring.** The row describes "a 200 that then errors
  mid-stream" vs "a non-200 before the stream opens" — exercising the FAILING arm needs `e.bind`'s
  `router.Serve`/`provider.For` to actually fail, and the gate's own fixture composition
  (`cmd/scd/code_gate.go`'s `codeScriptedProvider`/the always-available fixture router) gives no lever to
  make that happen through the wire alone. A reviewer-authored mutant could force it by editing
  `cmd/scd/code_gate.go`'s fixture wiring itself — but that file is the PRODUCT's gate-build composition
  (same category as `code.go`), and writing a controllable-failure lever into it is product code, which this
  role never writes. Left ungated, named here rather than silently dropped; discharges only if a future round
  adds a genuine failure injection seam to the fixture composition (builder work) that this gate can then
  drive.
- **H-code-e — G-CODEf's "marked DURING dispatch, not after Finished:true" half is unobservable by this
  gate's own harness, measured empirically (REVIEW-CODE-r6.md) via a probe mutant (moved the capability
  `Invoke` call from the post-loop `Finished`-gated site into `emit` itself) applied through
  `scripts/mutants.sh --apply`, then DISCARDED rather than kept in `mutants/` — it stayed GREEN
  (`go test` verdict, not assumed), and a mutant that does not certify would corrupt `--apply-all`'s
  pass/fail verdict for the whole unit if left in the certifying set. The subtest only samples
  `/v1/status` before and after the WHOLE task call; for the honest completing script, marking exercised
  early and marking it correctly after `Finished:true` produce the IDENTICAL end state, so a before/after
  snapshot cannot tell them apart. The divergence only becomes visible if the run ALSO fails to finish
  (forcing `Finished:false` in the correctly-coded path) — but forcing that requires the same
  `codeMaxSteps` shrink G-CODEe's mutant uses, and under that shrink the premature-mark mutant produces
  `statusAfter["code"]=="exercised"`, which is exactly what the subtest's fixed assertion already wants, so
  it reads as a pass for the wrong reason. Catching this half for real needs a MID-STREAM `/v1/status` poll
  while the SSE call is still open — a harness change bigger than a mutant, named here rather than faked.
- **H-code-f — `streamTask` never re-checks the session it captured is still `e.session` before recording
  or serving the terminal result, so a superseded task's result can still be RECORDED (C9) and served as an
  ordinary success (24CODE-P4, prover pass 1,
  `AUDIT-FINDINGS-2026-10-12-CODE-L39-C13-session-race.md`).** `gates/L3.9/CONTRACT.md`'s own amendment
  this round (`G-L39-C13d`) gates the mechanism at the package level (a `Mirror` handle must not resurrect
  content after its session's `Close`) — once the builder fixes that, a tool call against a superseded
  session will itself start failing, which changes this verb's *result* (an error/incomplete turn instead
  of a quiet success) but does not, by itself, stop `streamTask` from recording and serving THAT changed
  result for a session `e.session` no longer points to. Exercising this gate's own failing arm needs
  `openWorkspace`/`closeSession` to run WHILE a `/v1/code/task` call is genuinely mid-flight — this gate's
  fixture composition (`cmd/scd/code_gate.go`'s one-call-only harness, same as `H-code-d`/`H-code-e`) gives
  no lever to force that interleaving deterministically without a synchronization seam inside
  `cmd/scd/code.go` itself (a mid-stream pause point `streamTask` would wait on), which is product code this
  role does not write. Two small-sample LIVE attempts this pass (the prover's, not this gate's —
  zero-delay and SSE-first-byte-synchronized, 25 trials each) found 0/25 and 0/25, consistent with the
  window being real but too narrow to hit over a real HTTP round-trip without that seam. Left ungated here,
  same discipline as `H-code-d`/`H-code-e`; discharges once a future round adds a genuine mid-task pause
  seam (builder work) this gate can then drive, or once `G-L39-C13d`'s fix is observed to also close this
  half as a measured corollary rather than an assumed one.

## Change log

*Created 2026-10-11 (empty where nothing has changed yet).*

| Date | Change | Reason |
|---|---|---|
| 2026-10-12 | `g_code_test.go`'s `GCODEg_tools_actually_ran` amended: added a `change_set`/`ChangeSet.Note` check alongside the existing event-shape check. | Acceptance mutant pass (REVIEW-CODE-r6.md) measured the gate as written to be VACUOUS against its own named defect — `mutants/g-codeg-canned-tools.sh` (fabricate matching `tool` events via `emit` without ever driving the real registry) applied clean and the gate STAYED GREEN, because nothing independent of the event's own self-reported fields was checked. `ChangeSet.Note` is internal to the real `edit` handler and unreachable from a canned event, so it is the one witness that survives. Re-verified RED after the amendment. Per `gates/README.md` + this role's §4: "adding a gate at acceptance is legitimate only when the acceptance itself exposed a hole in the protocol" — measured, not assumed. |
| 2026-10-12 | Recorded `H-code-f` (no gate added here — see `gates/L3.9/CONTRACT.md`'s `G-L39-C13d` for the mechanism this unit's own record-corruption consequence inherits). | `24CODE-P4` (prover pass 1) — a HIGH, reviewer-lane, actionable OPEN finding whose mechanism lives in `services/codeagent` (gated) but whose HTTP-wiring consequence lives here and has no executable subtest this unit's fixture harness can drive without a product-code synchronization seam. |
| 2026-10-12 | `H-code-f` reviewed, left OPEN (not discharged). `REPORT-CODE-b6.md` added the fix its own prose names: `streamTask` (`cmd/scd/code.go`) now re-checks `e.session == session` under `e.mu` immediately before record/serve and discards (an `error` SSE event, no record call) on mismatch. This is a deliberate, explicit check, not an emergent side-effect of `G-L39-C13d`'s mirror-level fix — so the CONTRACT's "closed as a measured corollary" branch does not apply; nothing OBSERVED this check firing, only read. The other branch (a mid-task pause seam) is still absent. A white-box test constructing `codeEngine` directly and driving `streamTask` with a scripted `agent.Model` that calls `closeSession()` mid-`Turn` would reproduce the interleaving deterministically without a product seam — but it would have to live in `cmd/scd` (package `main`, where `codeEngine`'s fields are unexported) rather than under `gates/`, and `gates/README.md` is explicit: "Do not create a second place for tests to live." Declined for that reason, not for lack of a mechanism. `H-code-f` stays OPEN, same two discharge conditions, until either the builder adds the pause seam or a future round finds a way to drive this from inside `gates/`. | `REVIEW-CODE-r8.md` — acceptance round for `G-L39-C13d`; checked whether the now-landed fix also closed this hole. It does not, by this role's own evidentiary standard ("never say a thing is done because it looks done"). |
