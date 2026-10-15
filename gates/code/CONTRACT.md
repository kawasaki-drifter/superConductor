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

---

## Amendment 2026-10-12 — the five routes `24CODE-P3` item 1 names

*Written against `docs/07-APP-API.md` "Code (L3.9 / L5.8)" (rev 3) and `docs/design/L3.9-L5.8-code-surface.md`
C1, C6, C7, C9, C12 — again WITHOUT reading any `cmd/scd/code*.go` beyond what G-CODEa–g already reads
(unchanged by this amendment). Confirmed still unmounted: `grep -n '/v1/code' cmd/scd/main.go` shows exactly
`/v1/code/workspace`, `/v1/code/task`, `/v1/code/close` — `GET /v1/code`, `POST /v1/code/check`,
`GET /v1/code/file`, `POST /v1/code/apply`, `POST /v1/code/revert` have no route, so every gate below starts
RED by a 404 (or an unparseable-as-JSON body), the correct starting state.*

This is `24CODE-P3` item 1 (`OPEN-FINDINGS.md:398`): "an L3.9 that cannot apply a change is not the unit
`docs/02` L3.9 describes." `services/codeagent.Apply`/`Revert`/`RunCheck` are already built and gated at the
PACKAGE level (`gates/L3.9` C6a–f, C7) — this amendment gates the WIRING that reaches them, the same split
G-CODEa–g already draws for `/v1/code/task`.

### D-3 — session identity is a new frozen requirement, not optional plumbing

`docs/07` gives `GET /v1/code`'s `session` as "`null` or the open session id" and requires `session` on the
`/v1/code/check`, `GET /v1/code/file`, `/v1/code/apply` and (`apply_id`, not `session`) `/v1/code/revert`
request bodies — but `services/codeagent.Session` (`gates/L3.9`, frozen) carries no id field at all; nothing
in the accepted package or in `cmd/scd/code.go`'s `codeEngine` mints one today (`wireCodeResult.Session` is
hard-coded `""` in the existing accepted handler). Per this role's "you own the contract, not just the
assertion": **the engine mints an opaque id (the existing `e.newID()` seam, already `genID()`-shaped hex) at
`openWorkspace` time, holds it alongside `e.session`, and every one of the five routes below refuses a
request whose `session` (or, for revert, whose `apply_id`) does not name the CURRENTLY open one** — a `422`
with a plain-words reason, the same idiom `handleCodeWorkspace`/`handleCodeTask` already use for "no
workspace registered." This is additive to the already-accepted wire shape, not a change to it, and it gives
the session-race family (`H-code-f`, `G-L39-C13d`) one more independent backstop at the HTTP layer: a stale
client request naming a superseded session is refused by IDENTITY, not just raced against `e.mu`.
`apply_id` is minted the same way, at a successful apply, and is `Revert`'s only lookup key — the engine
holds completed `codeagent.ApplyRecord`s keyed by it (in-memory, cleared on session close, same lifetime as
the session itself; `docs/07` does not ask it to survive a close, and C13 — "an ended session cannot be
resumed" — says it must not).

### The frozen wire shapes (restated from `docs/07`, not new scope)

```
GET  /v1/code                                           -> 200 {serving, model, workspace, session}
POST /v1/code/check   {session, check_id, target?}      -> 200 {id,time,kind:"computation",class:"computed",
                                                                 producer, check_id, outcome, body}
GET  /v1/code/file     ?session&path&side&from?&count?  -> 200 {path, side, digest, from, lines[]}
POST /v1/code/apply    {session, change_set, files[]}   -> 200 {apply_id, applied[], refused[]}
POST /v1/code/revert   {apply_id}                       -> 200 {apply_id, applied[], refused[]}
```

`refused[]` is `{path, reason}` with `reason` ∈ `stale`·`outside-root`·`not-in-change-set` (`docs/07`),
matching `codeagent.ApplyRefusal` verbatim (`gates/L3.9` C6, frozen) — the HTTP layer's job is to carry that
struct onto the wire unchanged, not to invent a second reason set.

### The gates (all `//go:build gate && livegate`, extending the existing `TestCode` harness)

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEh (C12, S1)** | `GET /v1/code` reports `workspace:null, session:null` before any workspace is registered, and a non-null `workspace` plus a non-empty `session` immediately after `POST /v1/code/workspace` succeeds | S1's rail-entry decision ("drawn only when `GET /v1/code` reports serving") made against a status read that lies about workspace/session state — the shell would draw the wrong affordance from day one |
| **G-CODEi (C7)** | an operator-direct `python.run` check against the mirror returns `outcome:"passed"` through the SAME real jail `run_check` (the tool) already proved contained; an off-enum `check_id` (`"bash.run"`) is refused, never reaching the jail | the allow-list bypass C7 already gates for the tool-driven path, now reachable a SECOND way (direct operator act) that a route gated only on the tool path would miss entirely |
| **G-CODEj (C1, C2)** | the file pane's `side=mirror` read shows the agent's edit; the SAME path's `side=workspace` read does NOT — the operator's folder stays byte-identical until apply, now asserted at THIS wire, not just inferred from C2's package-level digest-tree gate; a traversal path (`../../etc/passwd`) is refused | a file pane that reads through to the real folder (or that cannot tell mirror from workspace) would leak a pre-apply draft exactly the way C10 forbids it on the task stream — same laundering, a second door |
| **G-CODEk (C6, C9)** | a workspace file changed on disk since the mirror was taken is refused `stale` and left byte-identical to the tamperer's own bytes (never half-applied, never clobbered); once the digest matches again, apply writes the EXACT diffed bytes and returns the file in `applied[]` with a non-empty `apply_id` | the exact defect `24CODE-P3` names: an apply with no staleness check, or one that applies anyway over a conflicting edit — "no gate observes it" was the hole, not a licence |
| **G-CODEl (C6)** | revert, given a live `apply_id`, restores the EXACT pre-apply bytes while the session is open; a SECOND concurrent edit after apply (before revert) is refused the same way apply's own staleness is, leaving the tamperer's bytes untouched, and revert then succeeds once the file matches what apply itself wrote | an undo that re-derives "what was there before" from the mirror (which may have moved on) rather than from the apply's own captured pre-apply bytes — `services/codeagent.Revert`'s own doc comment names this as the bug its design avoids; nothing before this gate observed the HTTP door to it |
| **G-CODEn (C12, Amendment 2026-10-12 round 3)** | `apply` is a REGISTERED capability (present in `/v1/status`'s map, not merely a key that happens to read `never-fired`), reporting `never-fired` before any `/v1/code/apply` call, STILL `never-fired` after a call that refused every file (zero `applied[]`), and `exercised` only after a call that actually wrote at least one file | `docs/design` C12's "apply is its own capability with its own state" treated as satisfied by `code`'s existing capability alone — `registerCodeCapability` (`cmd/scd/code.go`) registers only `"code"`; no `"apply"` name exists anywhere, so `/v1/status` cannot report it AT ALL, which is a sharper breach than a wrong state (`docs/04` #3: a capability that was never registered is "a name pointing at nothing" in the other direction — nothing pointing at the name). The all-refused-call half reproduces `docs/04` #14 ("it executed" ≠ "it worked") one level down from where G-CODEf already draws it for `code` |
| **G-CODEm (C1, Amendment round 4, `24CODE-P10`a)** | `POST /v1/code/workspace`'s `422` body is JSON `{error, refusal}`; posting the model store root (`inference.ResolveStoreRoot()`, the same derivation the appliance itself resolves `OLLAMA_MODELS`/`~/.ollama/models` through) is refused `refusal:"appliance-path"`; posting the app root (the directory holding the running `scd` executable — this harness's fixture binary has no `.app` ancestor, so the fallback leg is what fires) is refused the same way; a fresh, ordinary temp directory (the control) registers `200` | `H-code-j`'s named defect, now ruled gateable (`24CODE-P10`, `OPEN-FINDINGS.md`): `applianceForbiddenPaths` took only `runDir`/`loadoutPath`/`~/.superconductor`, so a model-store or app-bundle registration was never refused BY THIS CHECK — it happened to fail anyway, downstream, by the unrelated mirror size cap, which is exactly the proxy shape (`docs/04`, this role's own prompt) a gate must not certify over |
| **G-CODEo (C12, D-3, Amendment round 4, `24CODE-P10`b)** | the terminal `result` event's `session` field equals the session id `GET /v1/code` reported for the open workspace (D-3), and is never empty | `streamTask` (`cmd/scd/code.go`) stamps `Session: ""` into every `result` event regardless of which session produced it — the surface (`CodeClient.swift`) cannot tie a result to the open session without this, and nothing before this gate observed it on the wire (the field exists in `wireCodeResult`, unread by any prior gate) |
| **G-CODEp (C9, C11, C13, Amendment round 5, `24CODE-P11`, `H-code-f` discharge)** | a `/v1/code/task` call PAUSED mid-run (the fixture's scripted model, on the task text `CODE_GATE_PAUSE`, writes a sentinel file under the run dir when its turn begins, then waits up to 10s for a second sentinel before answering `CODE_GATE_RESUMED`) and then superseded — by `POST /v1/code/close` or by a second `POST /v1/code/workspace` naming a different folder, each sent while the pause holds — ends its stream in exactly one `error` event, NEVER a `result`; `/v1/transparency`'s row count is unchanged by the call; a CONTROL run (paused, then resumed with no interference) ends in exactly one `result` and the row count grows by exactly one; a run paused and left unresumed (the second sentinel never written) ends its own 10s bound in exactly one `result` with `Finished:false` (C11's honest incomplete terminal, not an `error`) and the row count STILL grows by one, since nothing superseded it | `H-code-f`: `streamTask` captured `session`/`ws` under `e.mu` at the top of the call, then ran the entire agent loop with NO lock held — if `openWorkspace`/`closeSession` replaces or ends that session while the call is mid-flight, the (now-stale) result could still be recorded (C9) and served as an ordinary success, with nothing signalling the session backing it was gone. `REPORT-CODE-b6.md` added the `e.session == session` re-check `streamTask` already runs before record/serve, but nothing before this gate ever OBSERVED that check firing — a check on the record that nothing has seen run is a claim, not a property (`24CODE-P11`'s own words) |
| **G-CODEq (C9, D-3, Amendment round 6, `24CODE-P12`)** | session 1 applies a real edit; session 2 re-registers the SAME workspace path WHILE apply's own record-insert step is still in flight (no product-code pause lever exists for `apply` the way `G-CODEp` has one for `streamTask` — the race is fired over real HTTP with a swept delay between the two POSTs, 8 settings × 3 reps, because the unlocked window measured this way is narrow, microseconds, not the millisecond-wide window `24CODE-P12`'s own in-process measurement found); across every trial that produces a usable `apply_id`, a subsequent `/v1/code/revert` naming it must never report `applied` non-empty while session 2 is the one currently open | the exact defect `24CODE-P12` names: `codeEngine.apply`'s record-insert step (`cmd/scd/code.go` `e.mu.Lock(); e.applies[applyID] = ...`) never rechecks that the session it ran under is still the one open, so a stale session's apply record lands in whichever `e.applies` map happens to be live, and `revert` — which has no session field on the wire at all — restores that stale session's pre-apply bytes into the workspace the CURRENTLY open session owns, silently, with no error and no refusal |

| **G-CODEr (C2, Amendment round 7, `24CODE-P3` item 3)** | a code-session mirror directory left behind under `codeRoot()` (`<run-dir>/code/mirror-*`) by a predecessor that never called `closeSession` — the exact shape a `SIGKILL` leaves, no HTTP route needed to reproduce it — is GONE (its content unreadable) after a FRESH `scd` boots against the SAME run dir, the same way `computeRoot()`'s orphaned content is gone after boot (`cmd/scd/main.go`'s existing `cryptoshred.Shred(knowledge.ComputeHalf(computeRoot(*runDir)))` boot-sweep call); a control run with NO orphaned mirror boots cleanly (the sweep must not refuse to boot or err visibly just because `codeRoot()` is empty) | `main()`'s boot sweep names only `knowledge.StagingHalf`/`knowledge.ComputeHalf` — nothing calls `cryptoshred.Shred` (or anything else) over `codeRoot()` at boot, so a crashed session's mirror — the model's own edited files, mission-adjacent by the same `core/opaque` argument `ComputeHalf`'s own doc comment makes for the compute root — sits readable on durable storage across every subsequent boot, exactly the `24STAGE-P1`/`CENSUS-TRACKB-SEAL-S1` shape this unit's own C2 text promises closed ("swept at boot") and nothing wires |
| **G-CODEs (C2, Amendment round 7, `24CODE-P3` item 3)** | firing a VALID `/v1/operator/zeroize` grant against a box with an OPEN code mirror containing real content destroys that content — `Survived` empty for it, same as the sealed store's own working plaintext | `main()`'s zeroize composition (`shredHalves`) appends `knowledge.StagingHalf`/`knowledge.ComputeHalf`/`sealed.ShredHalf`/key halves — nothing appends a half for `codeRoot()`, so `/v1/operator/zeroize` answers `200 {"zeroized":true}` while a session's model-generated edits remain fully readable on the same durable device the sealed store's own plaintext was just destroyed on; docs/00 §3's "one zeroize renders the whole workspace unrecoverable" is false for this root, the identical shape `CENSUS-TRACKB-SEAL-S1` closed for `computeRoot()` |

**Both gates are deliberately DETERMINISTIC, no race needed:** `G-CODEr` plants the orphaned mirror directly
on disk before the boot it measures (no session ever needs to open); `G-CODEs` plants real content in a
mirror directory after a sealed boot, then fires zeroize — neither depends on timing a concurrent write
against a sweep or a shred, unlike `G-CODEq`'s own named blind spot above. `G-CODEr` needs no sealed
mission (the boot sweep runs before any mission is provisioned, `cmd/scd/main.go`'s own ordering) and is
`//go:build gate`; `G-CODEs` needs a sealed mission with a RAM-backed scratch to open at all and is
`//go:build gate && livegate`, the same split `G-OPRT-a` (`gates/operator-runtime`) already draws for the
identical reason.

---

## Amendment (round 8) — `24CODE-P14`/`24CODE-P3` item 6, per the operator's ruling `24CODE-P15`

*Written against `24CODE-P15`'s own two rulings (`OPEN-FINDINGS.md`), which answer the two options
`REVIEW-CODE-r23.md` named and left undecided — again without reading any `cmd/scd/code*.go` change this
amendment itself requires; both gates below are verified RED against the CURRENTLY SHIPPED handler.*

### D-4 — the injected workspace-file reader (`24CODE-P14`, `24CODE-P15` ruling 1)

`codeEngine` already takes `now`, `newID`, `provider` and `runner` from its composition
(`cmd/scd/code.go`/`code_prod.go`/`code_gate.go`) rather than calling package functions directly — the one
seam that already lets a `//go:build gate` build substitute behavior without touching `code.go` itself. It
gains one more field of the same kind: **`readWorkspaceFile func(string) ([]byte, error)`**, the function
`apply`'s own capture-after-write read (`cmd/scd/code.go:636`) and `revert`'s staleness read
(`cmd/scd/code.go:703`) call instead of `os.ReadFile` directly. No other call site changes — `readFile`'s
own `GET /v1/code/file` read (line 541) is a DIFFERENT property (the file pane) and is untouched by this
amendment. The LIVE composition (`code_prod.go`) sets the field to `os.ReadFile`, unchanged behavior. The
`//go:build gate` composition (`code_gate.go`) wraps it: **only while a sentinel file
`<run-dir>/code-gate-read-arm` exists**, a call writes `<run-dir>/code-gate-read-paused`, then waits —
bounded, 10s, failing the read with an error on expiry — for `<run-dir>/code-gate-read-resume` before
actually calling `os.ReadFile`; with no arm sentinel present it is plain `os.ReadFile`, indistinguishable
from production. Same discipline `G-CODEp`'s pause lever already established as acceptable for this role
(name the lever and its exact trigger in the CONTRACT; the builder wires it; the gate drives it) — a
DIFFERENT mechanism (a different field, different sentinel names) because `G-CODEp` pauses the MODEL's
turn and this pauses one specific FILE READ inside the HTTP handler itself; no gate in this unit arms both
at once.

### G-CODEt (C9, D-3, `24CODE-P14`/`24CODE-P15` ruling 1)

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEt** | session 1 on folder A applies a real edit; the read-pause lever (D-4) is armed; `POST /v1/code/revert` naming that apply fires in the background and is observed to reach its paused read (the sentinel appears); while it waits, `POST /v1/code/workspace` registers a DIFFERENT folder B, bounded at 3s. **Two branches, both exercised, either is correct:** (a) if the reopen answers within the 3s bound — session A was superseded while the revert sat paused mid-flight — resuming the revert must make it answer with a refusal (never `Applied` non-empty on a `200`), and folder A's real file must still hold the bytes `apply` itself wrote, untouched; (b) if the reopen does NOT answer within the 3s bound — the fix makes a supersession wait for the in-flight revert instead — resuming the revert must let it complete normally (folder A reverted to its pre-apply bytes, `Applied` non-empty), and the reopen call must then itself complete with `200`. **Control, same subtest, run first:** the identical paused revert, resumed with NO second actor at all, completes normally exactly like branch (b)'s revert half — proves the lever itself does not perturb an uncontested revert before either race branch is trusted to mean anything | the exact defect `24CODE-P14` names: `revert`'s own unlocked write (the staleness-check read, then `codeagent.Revert`) never rechecks that the session it is running under is still the one open, so a session ended by a concurrent `openWorkspace` does not stop `revert`'s write from landing — silently, `200`-shaped, with nothing in the response naming what happened. Same shape `24CODE-P12`/`G-CODEq` close for `apply`'s insert step, extended to `revert`'s own write, as `24CODE-P15` ruling 1 itself frames it |

Verified RED against the real, unfixed handler (`go test -tags "gate livegate" -run 'TestCode$' -v`):
`GCODEt_revert_never_writes_after_its_session_is_superseded` FAILS at the control step alone — the
`code-gate-read-paused` sentinel never appears within the 10s bound, because `readWorkspaceFile` does not
exist yet and `revert`'s staleness read is plain, unwrapped `os.ReadFile` — the correct starting state
(`gates/README.md`): this gate cannot even reach its own race branches until D-4's lever is wired, which is
itself evidence the lever is new, not already-present, plumbing. All 29 pre-existing subtests still PASS
(including `G-CODEq`'s own sweep, 20/24 trials usable, 0 corruptions this run — unaffected by this
amendment), no rot.

### D-5 — `refs[]` and `checks[].check_id` ship with real values (`24CODE-P3` item 6, `24CODE-P15` ruling 2)

`services/codeagent`'s `read` tool already returns the exact bytes read (`services/codeagent/tools.go`
`readHandler`); `streamTask`'s `emit` callback (`cmd/scd/code.go`) already sees every completed
`ToolEvent`, and `run_check`'s own dispatch already knows the `check_id` it was asked to run. Per this
role's "you own the contract, not just the assertion": **for each `read` tool call that returns content,
the terminal result's `refs[]` gains one entry `{path, line_start:1, line_end:<the read file's own line
count>, digest:<sha-256 of the exact bytes the read returned, hex>}`**, first-read order, deduplicated on
`(path, line_start, line_end)`, capped at 64 — the dedup/cap half is NOT exercised by this amendment, named
below rather than silently assumed; **`checks[].check_id` carries the allow-listed id the dispatched
`run_check` call actually ran, never the empty string** — `streamTask`'s `emit` hardcodes
`codeagent.NewCheckSummary(codeagent.CheckID(""), ...)` today regardless of what `check_id` the call
requested (`cmd/scd/code.go:795`), which this amendment gates directly. The fixture gains a FOURTH script
variant, the same convention `G-CODEp`'s `codePauseMarker` establishes (an orthogonal marker checked
against `transcript[0]`'s trailing text, not a change to the frozen D-2 script): on task text
`CODE_GATE_REFS`, turn 1 is `{"name":"read","args":{"path":"a.py"}}`, turn 2 is
`{"name":"run_check","args":{"check_id":"python.syntax","script":"a.py"}}`, turn 3 is Final
`"CODE_GATE_REFS_DONE"`.

### G-CODEu (C8, `24CODE-P3` item 6 / `24CODE-P15` ruling 2)

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEu** | a task that reads `a.py` then runs `python.syntax` on it (`CODE_GATE_REFS`, D-5) produces a result whose `refs` is exactly one entry naming `a.py`, `line_start:1`, `line_end` equal to the mirror content's own line count, and `digest` equal to the SHA-256 this gate's harness independently computes over the SAME bytes seeded into the file — not a canned or wrong-file digest; its `checks[0].check_id` is `"python.syntax"`, the id THIS call requested. **Control, from the already-captured main task** (`"gate code probe"`, no `read` call, `run_check` requested `"python.run"`): its `refs` is empty, and its `checks[0].check_id` is `"python.run"` — a DIFFERENT id than the new task's, proving the field reflects the actual request rather than a second hardcoded constant | `24CODE-P3` item 6's named defect: `refs` is never populated by any code path today (`result.Refs` is read at the one wire-serialization site, `cmd/scd/code.go:876`, from a `codeagent.Result{}` zero value nothing ever assigns) and `checks[].check_id` is unconditionally stamped `""` regardless of the check actually run (`cmd/scd/code.go:795`) — names with nothing behind them, `docs/04`'s own antipattern, reproduced on two independent fields by the SAME task's own two tool calls |

Verified RED against the real, unfixed handler (same run as above):
`GCODEu_refs_and_check_id_carry_real_values` FAILS at its first assertion — "a task that read exactly one
file must produce exactly one ref, got 0: []" — because the current fixture does not yet recognize
`CODE_GATE_REFS` (it runs the ordinary default script, which never calls `read`) AND, independently,
`result.Refs` is never populated by any path regardless of what the fixture does. The builder's work is
necessarily both: wire the fixture's fourth script variant AND the product's refs/check_id plumbing — the
same "builder builds both" shape `24CODE-P15`'s own ruling 1 states for G-CODEt's product+fixture pair.

### What G-CODEt/G-CODEu CANNOT see

- **G-CODEt's 3s branch-selection bound is a measured guess, not a derived constant** — a correct fix
  whose supersession-wait happens to take longer than 3s for an unrelated reason (scheduler jitter, a slow
  disk under test load) would misclassify branch (b) as branch (a) and then fail that branch's own
  (correct, for branch (a)) assertion. Named here rather than hidden; the acceptance mutant pass (reverting
  whichever fix lands) is what actually certifies this gate observes the effect, same discipline `G-CODEq`'s
  own named calibration risk already states for this unit.
- **G-CODEt exercises exactly one applied path** (the fixture's single-file change-set) — `revert`'s own
  all-or-nothing design over multiple paths is `G-CODEl`'s scope already, not re-proven here.
- **G-CODEu's dedup-on-`(path,line_start,line_end)` and 64-ref cap are NOT exercised** — the fixture script
  makes exactly one `read` call; proving dedup or the cap needs a script that reads the same (or 64+
  distinct) ranges more than once, which is more harness than this amendment adds. Named as a hole, not
  silently assumed.

---

**Both halves, per `gates/README.md`:** G-CODEi/j/k/l/m each carry an accept arm (the operator-direct check
passes; the mirror-side file pane shows the edit; the matching-digest apply/revert succeeds; the control
temp dir registers) AND a refuse
arm (the off-enum check; the workspace-side file pane withholding the edit; the stale apply/revert; the
store-root/app-root refusals) — a gate with only one arm would pass vacuously over a handler that does
nothing, or over one that applies/reverts
unconditionally.

### What these five gates CANNOT see

- **A partial multi-file apply/revert** (`docs/07`'s `files[]` naming more than one path) — the fixture task's
  change-set has exactly one file (`a.py`); the existing one-canonical-task harness has no second edited
  file to select a subset from. `codeagent.Apply`'s per-file independence is already gated at the package
  level (`gates/L3.9` G-L39-C6b/c); this amendment does not re-prove it at the wire, named as a hole below
  rather than silently assumed.
- **`Revert`'s per-file granularity on a wire shape that implies one** — `docs/07`'s `revert` response reuses
  apply's `{applied[], refused[]}` shape, but `services/codeagent.Revert(ws, rec) (error)` is ALL-OR-NOTHING
  by its own frozen signature (`gates/L3.9` CONTRACT, unmoved): it verifies every `rec.Applied` path before
  touching any of them, and refuses the whole call — never a per-file subset — if one no longer matches. This
  amendment's G-CODEl gates exactly that shape (a whole-record accept, a whole-record refuse), not a
  per-file partial, because the package it wires gives the HTTP layer no partial to report. Named here so a
  future reader does not mistake the wire's plural `refused[]` for a partial-revert promise this package
  does not make.
- **C9's "recorded before served" ordering for apply/revert specifically** — G-CODEc already gates this
  ordering for `/v1/code/task`'s terminal result; this amendment asserts apply/revert's WIRE EFFECT (files
  written/refused on disk) but not yet that the record holds a linked apply/revert entry read back after
  the call returns, because the record's apply/revert row SHAPE is not named anywhere in `docs/` (unlike the
  Code envelope, which `/v1/transparency` already carries). Recorded as `H-code-g` below, same discipline as
  `H-code-b`'s treatment of the task route.
- **`G-CODEm`'s app-root refusal only exercises the FALLBACK leg** ("the directory that holds the
  executable") — the fixture binary this harness boots (`.run.bin.scd`, via `just run`) is a bare Go
  binary with no `.app` wrapper, so the other leg ("the nearest ancestor whose name ends `.app`") has no
  lever inside a `just run` boot to build one. `services/seal`'s own bundle-relative lookups are the
  closest existing precedent for a gate that needs a real `.app` on disk, and none of this unit's gates
  do that today. Named here rather than assumed covered by the one leg this gate can reach.
- **`G-CODEq`'s sweep is calibrated to THIS box's measured window, not a universal constant.** Probed
  directly before authoring the gate (`sh ... -run TestScratchSweep`, scratch, deleted before this
  amendment): at zero added delay reopen's own work (a `MkdirTemp` + map reset, no real file I/O) wins
  the HTTP race outright against apply's `checkSession` every time; the dangerous window — apply's
  `checkSession` has already returned true, but its record-insert has not yet run — measured roughly
  50–250µs wide on this box, an order of magnitude narrower than `24CODE-P12`'s own in-process
  measurement (which called `codeEngine.apply`/`openWorkspace` directly, with no HTTP round-trip on
  either side). The swept range (0–1ms, 8 points) covers that measured window with margin on both
  sides, but a sufficiently slower or faster host could shift the real window outside the swept range
  entirely, reading as a false `applied>0, corruptions=0` PASS that observed nothing. The `applied==0`
  guard catches the degenerate case (reopen always wins outright); it cannot catch "the window exists
  but sits entirely between two swept points," which is this gate's own named blind spot, not a
  mechanism it can self-certify against — the mutant pass at acceptance (reverting whatever fix lands)
  is what actually proves this gate observes the effect it claims to, same as every other gate here.

---

## Amendment (round 9) — `24CODE-P16`'s three rulings, plus `24CODE-P3` item 2 (operator's word, `b414d5093`)

*Written against `24CODE-P16`'s own ruling text (`OPEN-FINDINGS.md`) and `docs/07-APP-API.md`'s record-shape
amendment (the SAME commit) — again without reading any `cmd/scd/code*.go` CHANGE this amendment itself
would require. `cmd/scd/code.go` was read at its CURRENT (unfixed, `6dd5f6fee`-plus-`r25`) state only to the
extent every prior amendment already has — to confirm the starting RED and to name the exact existing call
sites (`apply`'s capture-after-write read, `revert`'s staleness read, both already behind D-4's lever) the new
gates exercise; no NEW code exists for this round to have peeked at. `G-CODEy`, at the end of this amendment,
is a separate item (`24CODE-P3` item 2, change-set id binding) gated the same round because it is fully
specified in `docs/design` C6 and the finding's own text — no `D-item` adjudication was actually needed to
gate it, despite `REPORT-CODE-b23.md`'s own search for one; the property ("an apply naming a mismatched
change-set id is refused") is unambiguous.*

### D-6 — the lock-span requirement (ruling 1), restated as the frozen property

`24CODE-P16`'s own ruling: **apply and revert hold, from their session check to their last effect (folder
write, record append, `e.applies` insert or delete), a lock that `openWorkspace` and `closeSession` also
take.** A workspace or close call therefore does not complete while an apply or revert is in flight. This is
the mechanism the operator ruled, not one this role invented; it is restated here as D-4 restated ruling 1's
lever, so the gate's own pass/fail criterion has a named target. No new lever is needed to OBSERVE it — D-4's
existing read-pause wraps both `apply`'s capture-after-write read and `revert`'s staleness read, the two call
sites ruling 1 names, so arming it and racing a reopen against either paused call is already possible with
zero new product-code seams.

### G-CODEt — TIGHTENED (no longer two correct branches)

**The branch `REVIEW-CODE-r24.md`/`r25` accepted — "supersession answers, revert then refuses" — is RULED
"no longer a pass."** `g_code_test.go`'s `GCODEt_revert_never_writes_after_its_session_is_superseded` is
amended in place (frozen gates do not normally change; this is the one case `gates/README.md` + this role's
§4 permit — ruling 1 itself names the exact defect in the branch the old gate accepted): the race's `select`
now has exactly one correct arm. If the superseding `POST /v1/code/workspace` answers WHILE the paused revert
still sits mid-flight, that is now the FAILURE — the lock-span property (D-6) was supposed to make this
impossible, not supposed to make the revert refuse gracefully once it happens. The only correct arm left is
the former branch (b): the reopen must not answer until the revert completes; only then may it proceed.

Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -run 'TestCode$'
-v ./gates/code/...`): `GCODEt_revert_never_writes_after_its_session_is_superseded` FAILS — the superseding
`POST /v1/code/workspace` answers `200` while the revert is still paused (no lock-span exists today, so
`openWorkspace` never waits for anything) — the correct starting state. All other pre-existing subtests PASS.

### G-CODEv (C9, D-3, D-4, D-6) — the same property, for apply

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEv** | session A applies a real edit to folder A; D-4's read-pause lever is armed (the SAME lever/sentinels G-CODEt uses — a different call site, `apply`'s own capture-after-write read, not a different mechanism); `POST /v1/code/apply` fires in the background and is observed to reach its paused read; while it waits, `POST /v1/code/workspace` registers a DIFFERENT folder B, bounded at 3s. **Exactly one branch is correct** (tightened the same way G-CODEt is): the reopen must NOT answer within the bound — resuming the apply must then let it complete normally (a usable `apply_id`, the diffed bytes on disk), and only then does the reopen itself complete. A reopen that answers while the apply sits paused is the defect, full stop — not a second branch to assert a refusal against, because unlike revert, apply writing real bytes to the operator's folder is not a thing to refuse after the fact; the lock-span must have stopped the race from being observable at all. **Control, same subtest, run first:** the identical paused apply, resumed with NO second actor at all, completes normally — proves the lever itself does not perturb an uncontested apply before the race branch is trusted to mean anything. | the symmetric half of `24CODE-P16`'s own finding: `apply`'s own capture-after-write read (`cmd/scd/code.go`) is, exactly like `revert`'s staleness read, released before the effects it guards (the `e.applies` insert, the served `apply_id`) — a concurrent `openWorkspace` can observe a workspace reopen complete while an apply the OLD session started is still mid-flight, the same window ruling 1 closes for revert, on the sibling function ruling 1 names in the same sentence |

Verified RED against the real, unfixed handler (same run as above): `GCODEv_apply_never_races_a_concurrent_workspace_reopen` FAILS — the superseding `POST /v1/code/workspace` answers `200` while the paused apply still holds the sentinel, identically to `G-CODEt`'s own failure and for the identical reason (no lock-span exists). The control (uncontested paused-then-resumed apply) is not separately asserted to fail — it is reached only after the race branch's own `t.Fatalf` — consistent with `gates/README.md`'s correct-starting-RED convention (the race assertion is the one this gate exists to prove, and it fails first). 29 pre-existing subtests (now including the tightened `G-CODEt`) still run; no rot. `go vet -tags "gate livegate" ./gates/code/...` clean.

**What G-CODEt/G-CODEv cannot see, beyond what round 8 already named:** `streamTask` is explicitly EXCLUDED
from D-6 by ruling 1's own text — a task runs for minutes and supersession must not wait for it (`G-CODEp`
stands, unchanged). Ruling 1 asks that `streamTask`'s own re-check and its record append move under the same
lock instead, so a superseded result cannot be appended between them — but "no gate can pause there" (ruling
1's own words): this harness's fixture composition gives no lever to pause INSIDE that specific window
without a product-code synchronization seam, the identical shape `H-code-f`/`H-code-d` already name for this
unit. **Recorded as a named hole, not silently dropped — see `H-code-k` below.**

### D-7 — the apply/revert record row (ruling 2, `H-code-g` discharge) and the tool-call record (ruling 3)

`docs/07` (amended by the commit carrying `24CODE-P16`) now names the apply/revert record shape: one
appended `kind:"computation"`/`class:"computed"` envelope per act, body `{act, session, apply_id, change_set,
files[], refused[]}`, each file `{path, before_digest, after_digest}` (SHA-256, hex, `null` for a side where
the file does not exist) — an apply links the Code envelope whose change-set it applied (the SAME
`change_set` id); a revert links its apply (the SAME `apply_id`). `H-code-g`'s own discharge condition ("once
a round names that shape... and this unit extends G-CODEk/l") is met by this amendment's G-CODEw below.

C9 also names, beyond the change-set/checks/refs `G-CODEu` already covers: **the operator's task text** and
**each tool call (name, target path, argument digest, outcome)**. Per this role's "own the contract, not just
the assertion": the "argument digest" is the SAME content-digest convention `refs[]`/`checks[]` already use
(the SHA-256 of the bytes a call actually touched, re-read the same way `readRefFromMirror` already does for
`read` calls) — one digest meaning project-wide, not a second one invented per field. The task text and the
per-call list are named here as a `task` string and a `tool_calls[]` array on the RECORDED row's own body
(not necessarily the served SSE `result` event — C9 is a record requirement, not a new wire field G-CODEa/b's
"no model free text pre-terminal" rule would otherwise have to carve an exception for).

**Not routed through `envelope.Envelope.Domain`, though ruling 3's own text names it** ("they ride in the
recorded envelope's `domain`") **and it is a real field** (`api/envelope/envelope.go:108`,
`map[string]json.RawMessage`, "opaque to the core... carried verbatim... inspected only by the pack that
owns its key") — checked directly, not assumed absent. `envelope.New(id, t, kind, class, producer, body)`,
the package's own declared "only door," takes no `domain` parameter, and `codeagent.NewEnvelope` calls
exactly that constructor; populating `Domain` here would mean either widening `envelope.New`'s signature
(a CORE-package change touching every `Kind`, not just `Code`) or constructing `envelope.Envelope{}` as a
literal, bypassing the one validation door the package doc calls out by name — both materially bigger than
this amendment's actual choice: `task`/`tool_calls[]` as two more fields on `codeagent.Result`, which
ALREADY flows wholesale into `env.Body` via `NewEnvelope`'s own `json.Marshal(r)` call, so no constructor
change is needed anywhere. The property is the same either way; the carrier is this role's call, recorded
here so a future reader does not re-derive the same two options.

### G-CODEw (C9, D-3, D-7, `H-code-g` discharge)

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEw** | a FRESH apply (re-applying the main task's own already-noted change-set, since the fixture task's single edit is the only change this harness's one-canonical-task design can produce) appends a `computation` row, `act:"apply"`, BEFORE it answers, naming `session` (the session that ran it), `change_set` (the SAME id the Code envelope's own `change_set.id` carries — the LINK), and `files:[{path:"a.py", before_digest:<sha256 of the pre-apply bytes>, after_digest:<sha256 of the diffed bytes>}]`, both digests computed independently by the harness, never read back from the response under test; reverting that same `apply_id` appends a SECOND row, `act:"revert"`, naming the SAME `apply_id` (the LINK back to its apply) and `files` with before/after swapped (the applied bytes, then the restored pre-apply bytes) | the exact gap `24CODE-P16`'s own finding text names: `apply` ("no record append at all") and `revert` (same) — confirmed by reading `cmd/scd/code.go`: neither function calls `record(...)` anywhere; only `streamTask` does |

Verified RED against the real, unfixed handler (same run as above): `GCODEw_apply_and_revert_are_recorded_before_served` FAILS at its first assertion — no `computation`-kind row with `act:"apply"` exists in `/v1/transparency` after the apply call returns `200`, because no record append exists on that path at all — the correct starting state. No mutant written this round (nothing built yet to mutate, same reasoning `G-CODEr`'s first round used).

**What G-CODEw cannot see:** the fault-injection half ("an act whose append fails is undone before the error is answered," docs/07's own added sentence) has no committed mechanism this harness can trigger, the identical gap `H-code-b` already names for the task route — recorded as `H-code-l` below rather than silently assumed covered. A partial (more-than-one-file) apply/revert's record shape is likewise not exercised, the same `H-code-i` scope limit this unit already carries.

### G-CODEx (C9, Amendment round 9, 24CODE-P16 ruling 3)

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEx** | the already-captured main task's own `code`-kind record row, decoded a second way (`wireRecordedCodeResult`, naming fields `wireCodeResult` does not), carries `task:"gate code probe"` (the operator's own request text, verbatim) and `tool_calls[]` containing both `{name:"edit",path:"a.py",digest:<sha256 of the diffed bytes>,outcome:"ok"}` and `{name:"run_check",path:"a.py",digest:<the same digest — the check ran against the POST-edit file>,outcome:"ok"}` | C9's own full list, read in full rather than piecemeal: the recorded `codeagent.Result` (`services/codeagent/envelope.go`) has fields for `Refs`/`ChangeSet`/`Checks`/`Finished`/`Reason` only — no field anywhere carries the task text the operator submitted, and no field itemizes a tool call by name+path+digest+outcome (edit's own outcome lives only implicitly in whether `ChangeSet.Files` lists the path, not as a named `outcome` value) |

Verified RED against the real, unfixed handler (same run as above): `GCODEx_task_text_and_tool_calls_are_recorded` FAILS at its first assertion — the recorded row's `task` field decodes empty (`""`), because `codeagent.Result` has no such field and nothing populates one — the correct starting state; the `tool_calls` assertions are not independently reached this run (the `task` check fails first), which is itself consistent with "no mechanism populates either", not a gap in gate coverage — both fields are absent from the SAME zero-value decode.

**What G-CODEx cannot see:** this gate checks ONE task's two tool calls (`edit`, `run_check`); it does not exercise a task that calls `read` (covered separately by `G-CODEu`'s own `CODE_GATE_REFS` script) in the SAME record row, so a tool-call list that drops entries when a THIRD kind of call is mixed in is not caught here — named as a hole rather than assumed covered, the same "one script variant, one property" scope every D-2/D-5 fixture addition in this file already accepts.

### G-CODEy (C6, D-3, Amendment round 9, `24CODE-P3` item 2)

*Same round, a separate item from `24CODE-P16`'s three rulings — `24CODE-P3` item 2's own text: "the
change-set id binds the bytes (C6)... Gate it — 'no gate observes it' is the hole, not a licence."
Confirmed directly against `cmd/scd/code.go`: `handleCodeApply` decodes `req.ChangeSet` off the wire and
never passes it anywhere — `codeEngine.apply(reqSession string, files []string)` has no change-set
parameter at all, so ANY string (or none) in that field is silently accepted today.*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEy** | after the honest task's own change-set is live, `POST /v1/code/apply` naming a WELL-FORMED but WRONG change-set id (not `codeagent.ChangeSet.ID(mirror)`'s own current value) for `files:["a.py"]` does not apply `a.py` — the file's bytes stay exactly the pristine pre-apply content, whether the call is refused outright or answers `200` with `a.py` absent from `applied[]` | `24CODE-P3` item 2's own named defect: `change_set.id` is documented (`docs/07`) as binding the bytes shown to the bytes written, but no code path checks the request's `change_set` against the session's actual one — `codeEngine.apply` applies whatever the mirror's CURRENT noted change-set contains regardless of what id the caller named |

Verified RED against the real, unfixed handler (same run as `G-CODEt`/`G-CODEv`/`G-CODEw`/`G-CODEx`
above): `GCODEy_apply_refuses_a_mismatched_change_set_id` FAILS — `POST /v1/code/apply` with
`change_set` set to 64 zero hex characters (confirmed, not assumed, to differ from the real id before
use) returns `200` with `applied:["a.py"]`, the correct starting state. Run AFTER `GCODEl`'s own
revert (not before `GCODEk`'s first apply) specifically so a reproduction here — an unintended real
write — cannot perturb `GCODEn`'s own already-accepted `never-fired`-before-any-real-apply precondition
check; the file is forcibly restored to its pristine bytes on exit regardless of this gate's own
pass/fail, so `G-CODEw`'s own fresh apply/revert cycle immediately after it starts from the same known
state either way. 26/26 pre-existing subtests still PASS, no rot. `go vet -tags "gate livegate"
./gates/code/...` clean.

**What G-CODEy cannot see:** a change-set id that matches SOME prior state of the session (e.g., a
replayed id from an earlier, now-superseded edit on the SAME path) rather than being simply well-formed
nonsense — this gate's one mismatched id is maximally wrong (all zeros), not a plausible-but-stale one;
distinguishing "wrong" from "stale-but-once-valid" is a narrower property than `24CODE-P3` item 2 asks
for and is left as a hole rather than assumed covered by this one reproduction.

---

## Amendment (round 11) — `24CODE-P22`'s ruling on the prover's `24CODE-P21`

*Written against `24CODE-P22`'s own ruling text and `docs/07-APP-API.md`'s "one writer at a time"
amendment (the SAME commit, `8ef26d922`) — without reading any further `cmd/scd/code*.go` CHANGE this
amendment would require. `cmd/scd/code.go` was read at its CURRENT (unfixed) state only to confirm the
starting RED and to name the exact call sites (`apply`'s/`revert`'s `actMu`-held bodies, `streamTask`'s
`e.mu`-only session capture) this amendment's gate exercises — the same discipline every prior amendment
in this file follows.*

`24CODE-P21` (HIGH, prover pass 7): `apply`'s `G-CODEy` change-set id check binds a mirror snapshot, not
the bytes `codeagent.Apply` actually writes a few lines later — a concurrently in-flight
`/v1/code/task`'s `edit` tool call can land in that window, since `streamTask` is explicitly excluded
from D-6's `actMu` (`H-code-k`) and holds no lock of its own. `24CODE-P22` (HIGH, operator's ruling,
`8ef26d922`): rather than make `apply`'s own read-then-write atomic, **close the window by excluding the
only writer that can land in it** — a session runs at most one task; while a task is in flight,
`/v1/code/task`, `/v1/code/apply` and `/v1/code/revert` each answer `409 {error, refusal:"task-running"}`
and change nothing; a task cannot start while an apply or revert is in flight either. `24CODE-P21` closes
on this gate's acceptance, not before.

### D-8 — the in-flight flag, held under `actMu` (`24CODE-P22` ruling (iii), restated as the frozen seam)

`24CODE-P22`'s own ruling: **the in-flight flag is set and cleared under `actMu`, and `apply`/`revert`
read it under `actMu` and hold `actMu` to their last effect, so a task cannot start between an apply's id
check and its write.** Restated here as D-4/D-6 restated prior rulings' own mechanisms: `apply` and
`revert` already hold `actMu` for their whole body (D-6); they gain one more check at the top of that
span, before `checkSession` — if the flag is set, refuse `409` immediately, never reaching the
change-set-id check, the mirror read, or the write. `streamTask` is explicitly excluded from holding
`actMu` for its WHOLE body (ruling 1's own words, restated at D-6: "a task runs for minutes... must not
wait for it") — it instead acquires `actMu` TWICE, briefly: once at the top to check-and-set the flag
(refusing `409` if already set, the same shape apply/revert's own check uses), once more at its very end
(every exit path, via `defer`) to clear it. Because both the check-and-set and the check-and-refuse live
under the SAME mutex, the three actors (a task starting, an apply, a revert) are mutually exclusive by
construction: whichever reaches `actMu` first wins; none of the other two can observe a state the first
has not yet committed. This is the mechanism the operator ruled, not one this role invented — restated
here as the prior D-items were, so the gate's own pass/fail criterion has a named target.

### G-CODEz (C6, C9, C11, D-6, D-8, `24CODE-P21`/`24CODE-P22`)

*Two subtests, the same "one gate id, several subtests" shape `G-CODEp`/`G-CODEm` already use — one per
direction docs/07's sentence names (task-in-flight excludes apply/revert/a-second-task; apply-in-flight
excludes a task from starting), because the first direction has a product-code pause lever ready-made
(`G-CODEp`'s own `codePauseMarker`) and the second reuses a DIFFERENT existing lever (D-4's read-pause,
the same one `G-CODEv` already pauses `apply` at) — one mechanism per direction, zero new product-code
levers for this amendment to invent.*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEz (first half)** | a `/v1/code/task` call paused mid-run (`G-CODEp`'s own `codePauseMarker` lever); while it sits paused, `POST /v1/code/apply` (naming the session's own, currently-live change-set id), `POST /v1/code/revert` (naming a REAL apply from *before* the race started) and a third `POST /v1/code/task` each answer `409` with `{error, refusal:"task-running"}`; across all three, the workspace folder's bytes and `/v1/transparency`'s row count are byte-for-byte and count-for-count unchanged. Resuming the paused task lets it end normally (exactly one `result`); AFTER it ends, reverting that same earlier apply succeeds ordinarily (the in-flight flag must clear, not stick) | `24CODE-P22`'s own named property, direction one: "a session runs at most one task" — today nothing stops any of the three calls from proceeding as if no task were running at all |
| **G-CODEz (second half)** | session A's `/v1/code/apply` is paused mid-flight at D-4's existing read-pause lever (the SAME call site `G-CODEv` already pauses apply at — a different assertion over it, not a new lever); while it sits paused (holding `actMu` for the whole call, D-6), a `POST /v1/code/task` naming `codePauseMarker` is fired — ITS OWN pause sentinel must NOT appear within a 2s bound (REPAIRED round 30, see below — originally a 3s race against the task's full completion). Resuming the apply lets it complete ordinarily (a usable `apply_id`, the diffed bytes on disk); only THEN may the task's own pause sentinel appear, within the ordinary 10s bound, and only then may it be resumed and complete (exactly one `result`) | `24CODE-P21`'s own exact race, closed by exclusion rather than by atomicity: nothing today stops `streamTask` from starting (and running an `edit` tool call) while `apply` is mid-flight between its id check and its write — this is that exact window, reproduced directly, not inferred |

Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -run
'TestCode$' -v ./gates/code/...`, foreground, to completion, 24.15s–24.44s across two runs):
`GCODEz_task_in_flight_refuses_apply_revert_and_a_second_task` FAILS at its first assertion — `POST
/v1/code/apply` while the second task sits paused mid-flight returns `200`
(`{"apply_id":"","applied":[],"refused":[{"path":"a.py","reason":"stale"}]}`), not `409`, because nothing
checks for an in-flight task at all today; `GCODEz_apply_in_flight_blocks_a_new_task_from_starting` FAILS
— a `POST /v1/code/task` call completes in well under the 3s bound while session A's apply still sits
paused mid-flight, reproducing `24CODE-P21`'s exact window directly (`streamTask` holds no lock `apply`
waits on). Both FAIL for the reason the finding names, not for an unrelated harness bug — confirmed by
tracing both subtests' full sequence by hand against the ruling's own three sub-points before this run,
not only by reading the FAIL line (see "a self-caught authoring bug" below). All 34 pre-existing subtests
PASS both runs (`G-CODEq`'s own sweep: 21/24 and 23/24 trials usable, 0 corruptions either run), no rot.
`go vet -tags "gate livegate" ./gates/code/...` clean.

**A self-caught authoring bug, corrected before this round's commit, recorded per this role's "expect to
be wrong, say so":** the first draft of `GCODEz_task_in_flight_refuses_apply_revert_and_a_second_task`'s
own post-race control re-applied the SAME change-set id a second time to prove the flag had cleared. That
is not a race condition at all — it is `services/codeagent`'s own ordinary (non-race) behavior: once an
apply succeeds, the workspace file equals the mirror's edited content, so `changes.ID(mirror)`'s
recomputation (which re-reads the WORKSPACE live as its diff base, `G-CODEy`'s own CONTRACT text already
names this) shifts out from under the id captured before that apply — re-applying the SAME id without an
intervening revert always goes `stale`, race or no race, which is exactly why `G-CODEw`'s own fresh-apply
subtest always reverts first. Measured directly (the control returned `200
{"refused":[{"path":"a.py","reason":"stale"}]}` with NO task in flight at all, confirmed by running the
draft subtest's control step in isolation) before concluding it was a gate-authoring mistake rather than
a second defect. Corrected to a post-race REVERT of the earlier apply instead — a route the race also
refuses, so it exercises the identical "the flag must clear" property without the re-apply landmine.

**REPAIRED round 30 (`REVIEW-CODE-r30.md`) — the second half's original wall-clock race was vacuous.**
At acceptance, the reviewer's own mutant `g-codez-task-wrong-mutex` (`streamTask`'s check-and-set
locking `e.mu` instead of `e.actMu`, so it no longer contends with apply's whole-body hold) measured
**GREEN** against the ORIGINAL subtest, which asserted only "a concurrent `/v1/code/task` call does
not complete within 3 seconds" while apply sat paused. That bound races against the task's FULL,
sandboxed 3-turn `run_check` script — real `sandbox-exec` spawn overhead can exceed 3s on its own,
regardless of locking, so "didn't finish in time" was not proof of exclusion; it was proof the sandbox
is sometimes slow. Repaired to a deterministic presence/absence check instead: the task names
`codePauseMarker` (`G-CODEp`'s own lever), whose paused turn is a pure in-process write with no
subprocess and no model inference — an UNEXCLUDED task reaches it in milliseconds, so its ABSENCE for
2s while apply sits paused is real evidence of exclusion, not a race against unrelated execution speed.
Re-verified after the repair: all five `G-CODEz` mutants
(`gates/code/mutants/g-codez-{apply,revert,task}-skips-inflight-check.sh`,
`g-codez-flag-never-clears.sh`, `g-codez-task-wrong-mutex.sh`) now go RED individually
(`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`, foreground, this round); the real, fixed
handler still passes `TestCode$` in full (36/36, 25.6s). This is the "ask what a defect would look like
that this cannot see, then gate that" case applied to the reviewer's own prior round, not a weakening —
the property asserted did not change, only how it is observed.

**What G-CODEz cannot see:** the second half's pause point is D-4's existing lever, which sits AFTER
`codeagent.Apply` has already written the real bytes (the "capture-after-write" read), not at the
earlier id-check-to-write window `24CODE-P21` itself measured directly (a disposable, since-deleted
`services/codeagent` test, not a lever this harness retained). This is the SAME scope limit `G-CODEt`/
`G-CODEv` already carry for their own lock-span property — accepted there (round 9) on the reasoning that
`actMu` is one mutex held for apply's WHOLE body, so proving exclusion at ANY point within that held span
is sufficient evidence the task could not have started at an EARLIER point in the same span either
(mutual exclusion is all-or-nothing across the duration a lock is held, not merely from the probe's own
observation point onward) — restated here, not re-derived, because this amendment's second half leans on
exactly that same argument rather than a new one. A build that let `streamTask` START before its own
flag-check-and-set (e.g. binding the model or opening the SSE stream first, setting the flag only once a
tool call is about to fire) would not be caught by a gate that only probes from OUTSIDE apply's pause
point — named here rather than assumed covered, the same `H-code-k`-shape limit this unit's prior rounds
already accept for an unobservable INTERNAL ordering.

---

## Amendment (round 12) — `24CODE-P17`'s ruling: the gate composition gets a record lever

*Written against `24CODE-P17`'s own ruling text (`OPEN-FINDINGS.md`) — without reading any further
`cmd/scd/code*.go` CHANGE this amendment would require. `cmd/scd/code.go` was read at its CURRENT
(unfixed, `8314d3581`-plus-`r30`) state only to confirm the starting RED and to name the exact call
sites (`apply`'s/`revert`'s `actMu`-held bodies and their `recordCodeAct` calls, `streamTask`'s
`e.mu`-only re-check followed by its unguarded `record(ctx, env)` call) this amendment's gates exercise
— the same discipline every prior amendment in this file follows. No code was read that this amendment
itself would require writing.*

`24CODE-P17` (HIGH, the operator's ruling, filed under the 07:40 standing word): `24CODE-P16`'s own
record-shape work (`G-CODEw`, round 9/10) built the append but never gave this harness a way to PAUSE
or FAIL it on command, so three holes stayed open — `H-code-k` (`streamTask`'s re-check-to-record
window is not one lock span with `openWorkspace`/`closeSession`), `H-code-l` (apply/revert's fault-
injection half: an act whose record append fails must be undone before the error is answered), and
`H-code-b` (the identical fault-injection gap on the task route). Ruled: **the gate composition gets a
record lever, the same kind as D-4's existing read lever** — `cmd/scd/code_gate.go` (build tag `gate`
only; a real build arms neither mode) wraps the function `apply`/`revert`/`streamTask` append to the
record with, pausing it in place on command (PAUSE) or making it return an error without appending
(FAIL). No branch in `code.go` knows which mode, if any, is armed.

### D-9 — the record lever (`24CODE-P17`'s own ruling, restated as the frozen seam)

The gate build wraps the `recordFunc` the three call sites already use. Two independent sentinel pairs
under the run dir, the SAME two-sentinel/three-sentinel shapes `G-CODEp`/D-4 already establish for the
model-turn pause and the read pause respectively — a third lever in the same family, not a new idiom:
**PAUSE** — while `code-gate-record-arm-pause` is present, a call writes `code-gate-record-paused` then
waits (bounded, ten seconds, failing the append on expiry) for `code-gate-record-resume` before actually
appending. **FAIL** — while `code-gate-record-arm-fail` is present, a call returns an error immediately,
appending nothing; no PAUSED sentinel is written for this mode (it fails in place, with nothing to wait
out). With neither sentinel present, the wrapper is the real append, indistinguishable from the LIVE
composition's own value. This is the mechanism the operator's ruling describes ("the function... is
already handed in by the composition... the gate composition wraps it"), not one this role invented;
restated here as D-4/D-6/D-8 restated their own prior rulings' mechanisms, so the gates' own pass/fail
criterion has a named target for the builder to green.

### G-CODEaa (C9, D-6, D-9, `24CODE-P17` ruling 1, `H-code-k` discharge)

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEaa** | a `/v1/code/task` call's own record append PAUSED via D-9 (the ordinary 3-turn fixture script — no model-turn pause needed, since this lever sits at the record call itself, after the loop has already finished); while it waits, `POST /v1/code/workspace` (first subtest) and, separately, `POST /v1/code/close` (second subtest) must NOT answer within a 3s bound — resuming the record lets it append and serve exactly one `result` (the row count grows by exactly one), and ONLY THEN does the superseding call itself complete | `H-code-k`'s own named gap: `streamTask`'s re-check (`e.mu`) and its `record(ctx, env)` call are two separate steps with no lock spanning them, so a workspace reopen or a close could complete in the gap between "not superseded" being observed and the append actually landing — ruling 1's own fix (the same lock `openWorkspace`/`closeSession` take, held from the re-check to the append) closes exactly that gap |

Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -count=1
-run 'TestCode$' -v ./gates/code/...`, two runs, 46.46s/48.56s): both `GCODEaa_*` subtests FAIL
identically, each at `waitForRecordPauseSentinel`'s own 10s bound — `code-gate-record-paused` never
appears, because D-9's wrapper does not exist yet, so arming `code-gate-record-arm-pause` has no
effect and the record call that actually runs is the real, immediate one. This is the correct starting
RED (`gates/README.md`): the race assertion itself is never reached, exactly as `G-CODEp`'s and
`G-CODEt`'s own first authoring rounds recorded for their own, then-nonexistent levers. All 34
pre-existing subtests PASS both runs, no rot. `go vet -tags "gate livegate" ./gates/code/...` clean.

### G-CODEab (C9, D-9, `24CODE-P17` ruling 2, `H-code-l` discharge)

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEab** | an apply whose record append is FAILED via D-9 answers an error (never `200`), the folder's bytes read back EXACTLY what they were before the call (undone), and `/v1/status`'s `apply` capability is unchanged; a revert whose record append is FAILED the same way answers an error, the folder's bytes read back the APPLIED bytes it started from (undone back to them, never the pre-apply bytes a successful revert would have restored); in both subtests, clearing the fail lever and retrying the SAME call (the same change-set id; the same `apply_id`) must then succeed ordinarily — the failed attempt must not have corrupted or discarded anything | `H-code-l`'s own named gap, restated from `H-code-b`'s identical shape for the task route: `apply`/`revert` each write their real effect (the folder, the `e.applies` insert/delete) BEFORE attempting the record append, with no undo if that append fails — confirmed by reading `cmd/scd/code.go`: neither function's error path on a failed `recordCodeAct` call reverses what it already did to the folder or to `e.applies` |

Verified RED against the real, unfixed handler (same run as above): `GCODEab_apply_undoes_on_failed_record`
FAILS at its own first assertion — with `code-gate-record-arm-fail` armed, `POST /v1/code/apply` still
answers `200` with a real `applied:["a.py"]` (body: `{"apply_id":"d5448a59f36f21067f9c3265fc93693f",
"applied":["a.py"],"refused":[]}`), because D-9's wrapper does not exist yet, so the arm sentinel has no
effect and the real record append still runs and succeeds; `GCODEab_revert_undoes_on_failed_record`
FAILS the identical way (`200` with `applied` non-empty). Both are the correct starting RED — an explicit
behavioral mismatch (expected a failure, observed an ordinary success), not a timeout, because this
lever's FAIL mode has no sentinel to wait for in the first place. All 34 pre-existing subtests PASS, no
rot.

### G-CODEac (C9, C11, D-9, `24CODE-P17` ruling 3, `H-code-b` discharge)

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEac** | a `/v1/code/task` call whose record append is FAILED via D-9 ends its stream in exactly one `error` event, NEVER a `result`; `/v1/status`'s `code` capability is unchanged; `/v1/transparency`'s row count is unchanged; clearing the fail lever and retrying the SAME task must then serve exactly one `result` ordinarily | `H-code-b`'s own named gap, the task route's instance of the identical fault-injection hole `H-code-l` names for apply/revert: nothing before this gate could make the task's own record append fail on command, so the claim "a record append that fails serves nothing" (`G-CODEc`'s own first-round text) was read off the source's call ORDER, never observed actually firing for a failure |

Verified RED against the real, unfixed handler (same run as above): `GCODEac_task_record_fail_ends_in_error_never_result`
FAILS at its own first assertion — with `code-gate-record-arm-fail` armed, the stream still serves
exactly one `result` (0 `error` events), because D-9's wrapper does not exist yet so the real record
append still runs and succeeds. All 34 pre-existing subtests PASS, no rot.

**Naming note:** `G-CODEz` was this file's last single-letter gate id; the three gates above continue
the SAME sequence past `z` (`aa`, `ab`, `ac` — spreadsheet-column style), rather than reusing or
compounding an existing letter, so a future reader can still locate a gate by its id alone. Recorded
here once rather than left for a reader to wonder why the pattern changed.

**What G-CODEaa/ab/ac cannot see:** all three exercise the lever at the record call's OWN boundary —
the point where `apply`/`revert`/`streamTask` hand a completed envelope to `record(...)`. None of them
probe an EARLIER point in the same function (e.g., a pause between the folder write and the record
call, which `G-CODEv`'s/`G-CODEt`'s own D-4 lever already covers for apply/revert's write step). This is
the same "one lever, one named boundary" scope every prior lever in this file accepts (D-4's own two
call sites, `G-CODEp`'s one model-turn boundary) — recorded rather than assumed to need nothing further.
No mutants written this round — nothing is built yet to mutate against D-9 or the three gates above
(the same reasoning every first-round amendment in this file uses, `G-CODEr`'s first round, r20);
acceptance-round work once the builder's lever and lock/undo fixes land.

---

## Amendment (round 13) — `24CODE-P24`'s ruling on the prover's `24CODE-P23`

*Written against `24CODE-P24`'s own ruling text (`OPEN-FINDINGS.md`, filed by the operator's session
hand, `44f5dcee8`) and `docs/07-APP-API.md`'s matching amendment (same commit) — without reading any
further `cmd/scd/code*.go` CHANGE this amendment would require. `cmd/scd/code.go` was read at its
CURRENT (unfixed) state only to confirm the starting RED and to name the exact call sites (`runCheck`,
`handleCodeCheck`) this amendment's gate exercises, the same discipline every prior amendment in this
file follows.*

`24CODE-P23` (HIGH, prover pass 8): `24CODE-P22`'s own "one writer at a time" exclusion names only the
task as a second mirror writer beside `apply`/`revert` themselves — but an operator-started
`POST /v1/code/check` is a writer too (`gates/L3.9`'s own accepted, frozen `G-L39-C7d` already proves a
jailed check may write anywhere inside the mirror, by design), and `runCheck`/`handleCodeCheck` take
neither `actMu` nor `e.taskRunning` anywhere in their bodies. A check run to full completion between
apply's change-set-id check and its write reproduces `24CODE-P21`'s own bytes-vs-id mismatch through
this second, previously un-named writer. `24CODE-P24` (HIGH, operator's ruling, `44f5dcee8`/`ea8e7d551`,
also closing the reviewer's own `D-C1`, filed the same round and crossed with this ruling): **the
exclusion gains one member — a session does one of task/check/apply/revert at a time.** An
operator-started check sets the SAME in-flight state a task does, under `actMu`, for as long as the
jailed process runs. While a check is in flight, task/apply/revert and a second check each answer `409`
with `{error, refusal:"check-running"}` and change nothing; while a task is in flight,
`POST /v1/code/check` answers `409 {error, refusal:"task-running"}`. A check the agent runs through its
own `run_check` tool call is part of its task and is not separately refused — only the operator-direct
route gains this exclusion. `24CODE-P23` closes on this gate's acceptance, not before.

### D-10 — the check-running flag, held under `actMu` (`24CODE-P24`'s own ruling, restated as the frozen seam)

`24CODE-P24`'s own ruling: **the check-running flag is set and cleared under `actMu`, for the duration
of the real sandboxed run, and `task`/`apply`/`revert`/a second `check` each read it under `actMu` the
same way D-8's `taskRunning` flag already works — the exclusion gains a fourth member, not a fourth
mechanism.** `runCheck` gains a check-and-set at its own top (refusing `409` immediately if EITHER flag
is set, before `checkSession` or the real sandboxed run) and a deferred clear at its end; `apply`,
`revert` and `streamTask`'s own existing `e.taskRunning` checks (D-8) gain a sibling check against the
new flag, in both directions. This is the mechanism the operator ruled, restated here as D-8/D-9
restated their own prior rulings — not a new idiom, one more member of the same family.

### G-CODEad (C6, C7, D-6, D-8, D-10, `24CODE-P24`)

*No new product-code lever for the HARNESS itself — unlike D-4/D-9's gate-build-only wrappers, this
gate drives the REAL, unmodified `codeagent.RunCheck` through the real Seatbelt jail, the same idiom
`gates/L3.9`'s own `G-L39-C7d` already uses for an "honest check still runs" control. The fixture
workspace carries a script (`ad_pause_check.py`) that writes `ad-check-paused` beside itself (the
mirror root, `RunCheck`'s own `cmd.Dir`) then polls for `ad-check-resume`, bounded well inside
`codeLimits.Wall` (10s) so a slow harness round-trip still lands comfortably inside the sandbox's own
kill deadline. The harness locates the mirror directory by globbing the run dir's own `code/mirror-*`
temp dirs (`openWorkspace`'s own `os.MkdirTemp` prefix) for the one containing the fixture script —
no wire field names the mirror's own absolute path (`GET /v1/code`'s `workspace.root` is the ORIGINAL
workspace path, C2's "byte-identical until apply"), so this is the harness's own lookup, not a new
product seam.*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEad (check-in-flight half)** | an operator-direct `POST /v1/code/check` paused mid-run via the real sandbox (above); while it sits paused, `POST /v1/code/apply` (naming the session's own, currently-live change-set id), `POST /v1/code/revert` (naming a REAL apply from *before* the check started), a `POST /v1/code/task` and a second `POST /v1/code/check` each answer `409` with `{error, refusal:"check-running"}`, changing nothing — the workspace folder's bytes and `/v1/transparency`'s row count are byte-for-byte and count-for-count unchanged across all four. Resuming the check lets it end normally (`outcome:"passed"`); AFTER it ends, reverting the earlier apply succeeds ordinarily (the flag must clear, not stick) | `24CODE-P24`'s own named property: a check is a mirror writer `24CODE-P22`'s exclusion never named — today nothing stops any of the four calls from proceeding as if no check were running at all |
| **G-CODEad (task-in-flight half)** | a `/v1/code/task` call paused mid-run (`G-CODEp`'s own `codePauseMarker` lever, reused verbatim — the SAME mechanism `G-CODEz`'s own first half already uses for the identical shape); while it sits paused, `POST /v1/code/check` answers `409` with `{error, refusal:"task-running"}`; resuming the task and then issuing the SAME check afterward succeeds ordinarily (`200`) | `24CODE-P24`'s other direction, named in the same ruling sentence: a task in flight must also refuse a check, not only the reverse |
| **G-CODEad (apply-in-flight half — added at acceptance, `REVIEW-CODE-r33.md`)** | `D-4`'s read-pause lever pauses a REAL `POST /v1/code/apply` mid-write (holding `actMu` for its whole body, D-6); while it sits paused, a concurrent `POST /v1/code/check` must not even reach its own pause sentinel within 2s (a pure in-process file write with no subprocess — an unexcluded check reaches it in milliseconds). Resuming the apply lets it finish ordinarily; the check then proceeds and completes `outcome:"passed"` | neither named half above exercises `runCheck`'s own check-and-set under an in-flight apply/revert's whole-body `actMu` hold — the same seam `G-CODEz`'s own `apply_in_flight_blocks_a_new_task_from_starting` subtest already proved real against a wrong-mutex defect (`REVIEW-CODE-r30.md`), one flag over. Tests the apply direction only; revert holds the identical mutex for its identical whole body (D-6), so exclusion proven at any point within apply's held span is the same all-or-nothing argument the `G-CODEz` amendment already uses to justify not duplicating it for revert |

Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -count=1
-run 'TestCode$' -v ./gates/code/...`, foreground, to completion, 33.8s): `GCODEad_check_in_flight_refuses_task_apply_revert_and_a_second_check`
FAILS at its own first assertion — `POST /v1/code/apply`, naming the session's own live change-set id
while the check sits paused mid-flight inside the real sandbox, answers `200` with a real write
(`runCheck`/`handleCodeCheck` touch neither `actMu` nor any flag today, so the paused check has no
effect on anything else); `GCODEad_task_in_flight_refuses_check` FAILS the same way — `POST
/v1/code/check` answers `200` (a real, unrefused check) while the paused task sits mid-turn. Both FAIL
for the reason the finding names, not for an unrelated harness bug — the check's own `ad-check-paused`
sentinel is confirmed present (the harness's own precondition for reaching the apply/revert/task/
second-check assertions) before either failure, ruling out "the check never actually ran." All 38
pre-existing subtests PASS, no rot. `go vet -tags "gate livegate" ./gates/code/...` clean.

`sh scripts/citations.sh --check`/`sh scripts/lineage.sh --check` both violations=0; `CGO_ENABLED=1 go
test -tags gate -count=1 -run TestG09 ./gates/D0/` ok; `just tripwire` (foreground, to completion)
deterministic subset GREEN.

**Acceptance (round r33, `REVIEW-CODE-r33.md`):** the builder's check-running flag landed
(`REPORT-CODE-b31.md`) on all five call sites. Before writing the mutant pass, the acceptance read
surfaced a gap: the two halves above never exercise `runCheck`'s own check-and-set under an in-flight
apply/revert's whole-body `actMu` hold (D-6) — the THIRD direction the gate table now carries above as
"G-CODEad (apply-in-flight half)," added at acceptance per "ask what a defect would look like that
this cannot see, then gate that." Its new subtest,
`GCODEad_apply_in_flight_blocks_a_new_check_from_starting`, was verified GREEN against the real,
fixed handler (41/41 subtests, 35.2s) before any mutant was written.

Seven mutants, each individually verified RED (GREEN before) in the foreground (`sh scripts/mutants.sh
--apply gates/code/mutants/<name>.sh`):

- `g-codead-apply-skips-checkrunning.sh` / `g-codead-revert-skips-checkrunning.sh` /
  `g-codead-task-skips-checkrunning.sh` — each call site's own `if e.checkRunning` guard defeated
  (`if false`), the check-in-flight half's three reader sites, independently.
- `g-codead-runcheck-skips-taskrunning.sh` — `runCheck`'s own `if e.taskRunning` guard defeated, the
  task-in-flight half's one new reader (this check never existed in `runCheck` before D-10, so no
  prior mutant in this file exercises it).
- `g-codead-runcheck-never-sets-flag.sh` — the check-and-set's `e.checkRunning = true` assignment
  dropped, so the check-in-flight half is undetectable from ANY reader no matter how correct their own
  guards are — the write side of the lifecycle, not a read.
- `g-codead-flag-never-clears.sh` — the deferred clear's `e.checkRunning = false` assignment dropped,
  so the flag sticks forever once any check has run — the AFTER half of the first gate row's own text
  ("the flag must clear, not stick"), the same shape `g-codez-flag-never-clears` already proved for
  D-8's sibling flag.
- `g-codead-runcheck-wrong-mutex.sh` — the check-and-set's `e.actMu.Lock()`/`Unlock()` calls replaced
  with `e.mu`, so it no longer contends with apply's/revert's whole-body `actMu` hold — caught ONLY by
  the new third-direction subtest above; neither of the two originally-named halves can see this
  mutation, because neither pauses an apply or revert and tries to start a check during it. The same
  concurrency defect class `g-codez-task-wrong-mutex` already proved real for D-8's sibling flag, one
  call site over.

All seven RED, GREEN before. `24CODE-P24` is ACCEPTED; `24CODE-P23` CLOSES with it
(`OPEN-FINDINGS.md`). The full `gates/code` sweep over a commit containing these mutants is still owed
to the operator's hand (`ops/conductor/ADDENDUM.md` §0) — `SWEEP-CODE-20261013-0113.md` (commit
`e8f42b464`) predates this round and does not cover it.

**What G-CODEad cannot see:** the apply-in-flight half's pause point is D-4's existing read-pause
lever, which sits AFTER `codeagent.Apply` has already written the real bytes (the "capture-after-write"
read) — the SAME scope limit `G-CODEz`'s own second half already carries (restated above in that
amendment's own text), not re-derived here. Tested the apply direction only, not revert — both hold the
identical `actMu` for their identical whole body (D-6), so exclusion proven at any point within
apply's held span is the same all-or-nothing argument the `G-CODEz` amendment uses to justify not
duplicating its own subtest for revert.

---

## Amendment (round 14) — `24CODE-P19`'s ruling (zeroize ends the Code session first)

*Written against `24CODE-P19`'s own ruling text (`OPEN-FINDINGS.md`, filed by the operator's session
hand 2026-10-12 23:25 under the operator's word of 07:40) and the CURRENT, unfixed
`cmd/scd/operator_zeroize.go`/`cmd/scd/main.go` — read only to confirm the starting RED and the exact
call sites this amendment's gate exercises (`handleOperatorZeroize`'s `shredEffect` closure calls only
`cryptoshred.Shred(shredHalves...)`; no call anywhere in the zeroize path ends the Code session first),
the same discipline every prior amendment in this file follows.*

`24CODE-P19` (HIGH, inherits `24CODE-P18`'s grade): `handleOperatorZeroize` shreds the sixth half
(`knowledge.CodeMirrorHalf(codeRoot(*runDir))`, `24CODE-P3` item 3) without first ending the open Code
session. A task still mid-turn when zeroize fires holds no lock during its own wait (the fixture's
model-turn pause is a bare sleep-poll, the same shape `G-CODEp`'s own `pausedTurn` already uses) and its
`Mirror` handle is not yet `closed` — so a write that lands AFTER the shred's own walk has already run
still succeeds: `Mirror.WriteFile` (`services/codeagent/mirror.go`) calls
`os.MkdirAll(filepath.Dir(p), 0o755)` unconditionally whenever `m.closed` is false, which happily
recreates whatever directory structure the shred just removed. The operator is told
`200 {"zeroized":true}` over a workspace that is not, in fact, gone — `docs/00` §3's own invariant ("one
zeroize renders the whole workspace unrecoverable") made false for anyone with an open Code session.

### D-11 — the zeroize-pause lever (`24CODE-P19`'s own ruling, restated as the frozen seam)

The SAME family as `G-CODEp`'s model-turn pause: a fourth, independent task-text marker,
`codeZeroizeMarker` ("`CODE_GATE_ZEROIZE_PAUSE`"). On its first turn it behaves exactly like
`codePauseMarker` — writes `code-gate-zeroize-paused` then waits (bounded, ten seconds, the same honest
incomplete-turn failure on expiry) for `code-gate-zeroize-resume`. Where `codePauseMarker`'s own
`pausedTurn` returns `Final` the instant it is resumed, THIS marker's resumed turn instead issues ONE
`edit` tool call (the ordinary fixture edit: `a.py` ← `print('CODE_GATE_OK')`), finalizing
(`Final: "CODE_GATE_ZEROIZE_EDIT_DONE"`) only on the turn after that. This is the one piece of
fixture-only behavior `24CODE-P19`'s own ruling names directly ("extend that scripted task so that after
resume it performs one more edit") — a real build never ships a task text that pauses the model, the
same restriction D-2/`G-CODEp` already carry.

### G-CODEae (C2, D-6, D-11, 24CODE-P19)

*No lever for the OPERATOR trigger itself — it drives the REAL `POST /v1/operator/zeroize` through a
genuinely sealed store and a genuinely signed `ed25519` grant, the same idiom `gates/operator-runtime`'s
own `G-OPRT-a` already uses to prove the runtime trigger against a live `scd`. Because
`scripts/run.sh`/`just run` has no `-mission-key-file`/`-op-pubkey-file` passthrough, this gate boots its
OWN `scd` process directly (`go build -tags gate -o <bin> ./cmd/scd`, then launched with
`-run-dir`/`-mission-key-file`/`-mission-id`/`-op-pubkey-file`) — the same direct-boot shape `G-OPRT-a`
already establishes, with `-tags gate` added so `wireCode`'s fixture Code engine is present too
(`wireCode()` runs unconditionally at boot, independent of any loadout, `cmd/scd/main.go:1049`). A
SEPARATE `Test` function (`TestCodeZeroize`), not a `TestCode` subtest — the two need incompatible
boots, so `TestCode$`'s own existing verification command does not change.*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEae** | a fresh workspace registered, then a `/v1/code/task` call naming D-11's `codeZeroizeMarker`, paused mid-turn; while it sits paused, a VALIDLY SIGNED `POST /v1/operator/zeroize` grant answers `200 {"zeroized":true}`; resuming the task and reading its stream to the end must then show exactly one `error` event and ZERO `result` events; and the code root under the run dir (`<rundir>/code`) must hold NO files afterward — a walk that finds even one is the race itself, a late write landing in a root the operator was just told was destroyed | `24CODE-P19`'s own named gap: nothing in `handleOperatorZeroize` ends the Code session before shredding the mirror root, so the resumed turn's `edit` tool call — issued AFTER the shred's walk has already run, with the `Mirror` still open (`closed==false`) — recreates the exact file structure the shred just removed, via `Mirror.WriteFile`'s own unconditional `os.MkdirAll` |

Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -count=1
-run 'TestCodeZeroize$' -v ./gates/code/...`, 14.37s): `TestCodeZeroize` FAILS at
`waitForZeroizePauseSentinel`'s own 10s bound — `code-gate-zeroize-paused` never appears, because D-11's
lever does not exist yet, so sending `codeZeroizeMarker` as the task text runs the ORDINARY 3-turn
fixture script instead of pausing (the correct starting RED, the same shape `G-CODEp`'s and `G-CODEt`'s
own first authoring rounds recorded for their own, then-nonexistent levers — the race assertion itself
is never reached). Separately verified no rot in the existing unit (`CGO_ENABLED=1 go test -tags "gate
livegate" -count=1 -run 'TestCode$' -v ./gates/code/...`, 35.35s): all 41 pre-existing subtests PASS.
`CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...` clean.

**What G-CODEae cannot see:** it exercises exactly one call site (the task route) racing exactly one
shred half (the Code mirror) — not the symmetric question for `apply`/`revert` mid-flight when zeroize
fires (both hold `actMu` for their whole body, D-6, so a correct fix that waits on `actMu` before
shredding closes that case by the same all-or-nothing argument `G-CODEz`'s own amendment already uses,
but this gate does not drive it directly). It also makes no direct assertion about the record
(`/v1/transparency`): after a genuine crypto-shred a store-backed read errors regardless of whether this
specific task's result was ever appended (`gates/operator-runtime`'s own `G-OPRT-a` already establishes
that post-zeroize effect on `/v1/library`), so a row-count comparison across the shred is not a
meaningful discriminator here — the "nothing appended" half of `24CODE-P19`'s own ruling text is covered
structurally by the `error`-never-`result` assertion this gate already makes: `streamTask` only calls
`record` on the path that also serves a `result`, the invariant `G-CODEp`'s own discard subtests already
certify elsewhere in this file. No mutants written this round — nothing built yet to mutate against
D-11 or G-CODEae (the same reasoning every first-round amendment in this file uses); acceptance-round
work once the builder's fixture lever (`code_gate.go`) and the session-close-before-shred fix
(`cmd/scd/operator_zeroize.go`/`cmd/scd/main.go`) land.

**Acceptance (round 15/r35), after `9eb837147` (BUILDER b33) landed `code_gate.go`'s D-11 lever and
`main.go`'s `shredEffect` session-close call.** `CGO_ENABLED=1 go test -tags "gate livegate" -count=1
-run 'TestCodeZeroize$' -v ./gates/code/...` PASSES (4.51s) against the real, landed fix — the first
GREEN this gate has shown. One mutant, `g-codeae-zeroize-skips-close.sh`: neutralizes `shredEffect`'s
`if s.codeAgent != nil { s.codeAgent.closeSession() }` guard to `if false`, reproducing `24CODE-P19`'s
own exact named defect (nothing ends the session before the shred). Verified individually in the
foreground (`sh scripts/mutants.sh --apply gates/code/mutants/g-codeae-zeroize-skips-close.sh`): RED,
GREEN before the mutation; tree confirmed clean after (`git status --porcelain cmd/scd/main.go`). No rot:
`TestCode$` all 42 subtests PASS (36.4s), `go vet -tags "gate livegate" ./gates/code/...` clean.
`G-CODEae` is DONE; `24CODE-P19`/`24CODE-P18` close, pending the operator's hand's full-unit sweep
citation (same standing caveat `24CODE-P17`'s and `24CODE-P24`'s own rows carry).

**A residual the acceptance itself surfaced, NOT covered by this gate or this mutant, recorded rather
than silently left (this role's §4: "adding a gate at acceptance is legitimate only when the acceptance
itself exposed a hole"):** the landed fix calls `closeSession()` to completion (which itself takes and
releases `actMu` internally) and only THEN calls `cryptoshred.Shred(shredHalves...)`, OUTSIDE any lock —
flagged by the commit that landed it (`9eb837147`'s own message: "the fix releases `actMu` after
`closeSession` and before the shred; `24CODE-P19` asked for the lock to be held until the shred is
verified"). `24CODE-P19`'s own ruling text says the engine "keeps `actMu` until the shred and its `Gone`
walk are done, so no workspace can be registered into the root while it is being destroyed" — the landed
fix does not do that: once `closeSession()` returns, `actMu` is free, and a **brand-new**
`POST /v1/code/workspace` call (an unrelated session, not the one just closed) could acquire it and
register a fresh mirror into `codeRoot()` while `Shred`'s own destroy-then-`Gone` walk is still running
on that same directory. This is NOT the same defect `G-CODEae` already certifies (that one is the
CLOSED session's own paused task resuming into a still-open `Mirror`); it is a second, independent actor
— a NEW `openWorkspace` call with no relationship to the session that was just ended. Not gated this
round: the fixture mirrors in this harness are small enough that `ShredOwnedRoot`'s destroy-then-observe
walk completes in well under a millisecond, so there is no deterministic window to race against without
a NEW lever (a pause point inside the shred itself, the same family as D-11's own pause-the-task lever,
but pausing the DESTROYER instead of the model) — inventing that lever is reviewer-authored product-test
seam design, appropriately the next round's own authoring work, not squeezed into this acceptance.
Recorded here so `24CODE-P19` does not read as fully closed on a property its own ruling text names and
its gate does not yet drive.

---

## Amendment (round 16) — `24CODE-P27`'s own finding (the two actors that END a session)

*Written against `24CODE-P27`'s own `OPEN-FINDINGS.md` text (filed by the prover, pass nine, measured two
ways — package level and through the real wiring, scratch tests deleted before filing) and the CURRENT,
unfixed `cmd/scd/code.go` only, read to confirm the exact gap: `openWorkspace` (line 550) and
`closeSession` (line 592) each take `actMu`/`e.mu` and proceed unconditionally — neither reads
`e.checkRunning` or `e.taskRunning` anywhere in its body, unlike `apply`/`revert`/`streamTask`/`runCheck`,
each of which checks one or both flags before proceeding (D-8, D-10).*

`24CODE-P27` (HIGH, inherits `24CODE-P23`'s/`24CODE-P24`'s grade): `24CODE-P24`'s own "one thing at a
time" ruling names task, check, apply and revert as the exclusion's four members — never `openWorkspace`
or `closeSession`, the two actors that actually END or SUPERSEDE the session. A check's real sandboxed
subprocess (`services/codeagent/check.go`'s `RunCheck`) writes directly to the mirror's directory with
ordinary OS syscalls — by design, `G-CODEad`'s own `G-L39-C7d` precedent — never through
`Mirror.WriteFile`, so `Mirror.Close`'s one `ReadDir`-then-delete-by-name snapshot (`mirror.go:126-143`)
has no visibility into, and no power over, that live process: a write issued after `Close`'s snapshot
runs lands on disk regardless, in a session the registry already reports ended.

**Scoped to `checkRunning` only, NOT `taskRunning` — recorded why, not silently narrowed.** `24CODE-P27`'s
own text names "`checkRunning` (or `taskRunning`)" together, but the `taskRunning` half of that
prescription is already, deliberately, the OPPOSITE of what two FROZEN, ACCEPTED subtests require:
`GCODEp_close_while_paused_discards_the_result` and `GCODEp_new_workspace_while_paused_discards_the_result`
(`G-CODEp`, round 5, accepted `r19`) each fire `POST /v1/code/close` / a second `POST /v1/code/workspace`
WHILE a task sits paused mid-turn and assert `204`/`200` — SUCCESS, not a refusal — on the understanding
that the superseded task's own result is discarded safely afterward (`Mirror.WriteFile`'s `closed` check,
the same mechanism `G-CODEae` just certified). A task's writes are always Mirror-mediated, so ending its
session is safe by construction; a check's writes are not. Making `openWorkspace`/`closeSession` refuse
409 while `taskRunning` would directly conflict with `G-CODEp`'s own frozen, accepted assertions — a
change to an already-accepted gate, which this role's §6 forbids absent a recorded reason stronger than
"the finding's own prose named it." Filed as `D-C2` in `ops/conductor/DECISIONS-PENDING.md` (below) rather
than decided unilaterally here.

### G-CODEaf (C13, D-10, 24CODE-P27)

*No new lever — reuses `G-CODEad`'s own check-pause fixture (`ad_pause_check.py`,
`codeADPausedMarker`/`codeADResumeMarker`) verbatim.*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEaf** | while an operator-started check sits paused mid-flight (`G-CODEad`'s own lever), `POST /v1/code/workspace` (a different folder) and `POST /v1/code/close` must each answer `409 {error, refusal:"check-running"}` and change nothing; once the check is resumed and ends `outcome:"passed"`, the SAME workspace switch must then succeed `200` — the flag must clear, not stick | `24CODE-P27`: neither `openWorkspace` nor `closeSession` reads `e.checkRunning`, so each proceeds immediately while the check's real subprocess is still writing into the mirror the call is about to orphan or remove |

Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -count=1
-run 'TestCode$' -v ./gates/code/...`, 40.06s): `GCODEaf_check_in_flight_refuses_workspace_switch_and_close`
FAILS at its first assertion — the workspace switch while the check sits paused mid-flight returns `200`,
not `409` (body carries the NEW folder's own fresh, empty mirror listing), confirming `24CODE-P27`'s own
measured reproduction over this harness's own real wiring. All 43 pre-existing subtests PASS, no rot
(the failing subtest's own `t.Fatalf` branches write the resume sentinel and drain the check channel
before failing, so the harness's final `t.Cleanup` still runs against a quiesced check). `go vet -tags
"gate livegate" ./gates/code/...` clean.

**What G-CODEaf cannot see:** it drives only the `checkRunning` half (the `taskRunning` half is an
explicit non-goal, see above and `D-C2`). It does not reproduce the prover's own package-level
measurement (7/8 of a check's post-`Close` writes landing on disk) directly — `RunCheck`'s subprocess in
this fixture finishes well inside the refusal window once resumed, so no gate in this file has yet
driven "the check's writes actually survive a close that was wrongly allowed to proceed"; a 409 refusal
removes the race's precondition entirely (the close/switch never completes while the check runs), so
there is no remaining window for that direct reproduction to exercise once this gate is accepted. No
mutants written this round — nothing built yet to mutate (the same reasoning every first-round amendment
in this file uses); acceptance-round work once the builder adds the check-and-set to `openWorkspace`/
`closeSession` (the fifth and sixth members of the D-10 family) and the 409 wiring on the close route
(`handleCodeClose` currently has no error path at all — `cmd/scd/code.go:537-544`).

### G-CODEag (C13, D-10, 24CODE-P28)

*Completes 24CODE-P27's own exclusion table. The operator's ruling on `D-C2` (`DECISIONS-LOG.md`)
reconciles the two constraints `G-CODEaf`'s own scoping decision left standing side by side: `G-CODEp`
(frozen) requires close/a new workspace to SUCCEED, not refuse, while a task sits paused — but a task's
own `run_check` tool call is a jailed, mirror-writing subprocess exactly like an operator-started check
(`G-L39-C7d`), so letting it proceed unconditionally while the session underneath it is torn down
reproduces `24CODE-P27`'s own hazard one level down. The answer is neither "refuse" nor "proceed
regardless": ending a session (close, a superseding workspace switch, or zeroize) marks it ENDING, WAITS
for any jailed subprocess already running to exit — bounded by the jail's own wall limit, so this cannot
hang — and only then touches the mirror; no NEW jailed run may start once ending has begun. One hazard
named so it is not found the hard way: the waiting closer must not hold a lock the finishing jail needs
to clear its own in-flight state, or close deadlocks until the wall limit.*

*Lever: `ad_pause_check.py` (`G-CODEad`'s shared fixture) gains a heartbeat, rewritten roughly every
200ms while it waits — proof the real subprocess is STILL ALIVE (and the mirror it writes into still
intact) at any instant during a multi-second wait, not merely that an HTTP call took a while. Two NEW
fixture-only task markers are named for the builder to add to `code_gate.go` (neither exists yet, so
every subtest below is correctly RED until it does, the same documented shape
`codeZeroizePausedPath`'s own helper already uses): `codeADTaskCheckMarker` (a task whose one tool call
is `run_check` against `ad_pause_check.py` itself, not "a.py") and `codeADTaskDoubleCheckMarker` (the
same first call, but resumes into a SECOND, ordinary `run_check` before finalizing — the one shape that
can observe "no NEW jailed run after ending" as distinct from "wait out the one already running").*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEag** (task half, `TestCode`) | while a TASK's own `run_check` sits mid-flight against `ad_pause_check.py`, `POST /v1/code/close` (and, separately, a superseding `POST /v1/code/workspace`) must NOT answer for as long as the heartbeat keeps advancing; once resumed, the call then answers `204`/`200`, the task's stream ends in exactly one `error` (never a `result`), and the superseded session's own mirror holds no file two seconds later | `24CODE-P28`: neither `closeSession` nor `openWorkspace` waits for a task's own in-flight jailed subprocess before touching the mirror — proceeding immediately (today's behaviour) or refusing outright (which `G-CODEp` forbids) are the two failure modes this gate rules out |
| **G-CODEag** (ending refuses a new run, `TestCode`) | a task using `codeADTaskDoubleCheckMarker`: once its first `run_check` exits and an in-flight close has already marked the session ending, the task's SECOND `run_check` attempt must never reach the real sandbox at all — exactly one `tool` event named `run_check` with `outcome:"ok"` total, not two | `24CODE-P28`'s own second clause: "no further jailed run may start" once ending has begun is a SEPARATE claim from "wait for the one already running," and a defect that only implements the wait would pass the subtest above without failing this one |
| **G-CODEag** (zeroize half, `TestGCodeagZeroize`) | the SAME wait property against the real sealed zeroize path: an operator-started check, and separately a task's own `run_check`, sitting mid-flight against `ad_pause_check.py` must make `/v1/operator/zeroize` NOT answer until resumed; it then answers `200 {"zeroized":true}`, and the code root under the run dir holds no file two seconds later | `24CODE-P28`: `shredEffect` (`cmd/scd/main.go`) calls `codeAgent.closeSession()` then shreds unconditionally today (D-11's own fix, `24CODE-P19`) — it does not wait for a jailed subprocess, so zeroize can answer `{"zeroized":true}` while one is still writing the root about to be shredded |

Verified RED against the real, unfixed handler. `CGO_ENABLED=1 go test -tags "gate livegate" -count=1
-run 'TestCode$' -v ./gates/code/...` (65.4s): all three new subtests FAIL — the two wait subtests at
`waitForPauseSentinel`'s own 10s bound (`codeADTaskCheckMarker`/`codeADTaskDoubleCheckMarker` do not
exist in `code_gate.go` yet, so the task runs the ordinary default script instead of pausing on
`ad_pause_check.py` — the correct starting RED, not a hang); all 43 pre-existing subtests PASS, no rot.
`CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v
./gates/code/...` (18.3s): `TestCodeZeroize` (G-CODEae) still PASSES, no rot; the new
`TestGCodeagZeroize`'s operator-check subtest FAILS at its first assertion (zeroize answers
`200 {"zeroized":true}` immediately, while the check's real subprocess is still mid-flight — `24CODE-P28`'s
own measured reproduction over this harness's real wiring, needing no new fixture lever at all); its
task-check subtest FAILS at the same `waitForPauseSentinel` bound as the `TestCode` pair, for the same
reason (the marker does not exist yet). `go vet -tags "gate livegate" ./gates/code/...` clean, `gofmt -l`
clean.

**What G-CODEag cannot see, named rather than hidden:** the "ending refuses a new run" subtest only
exercises a TASK's second `run_check` attempt; it does not separately exercise an operator-direct SECOND
check call arriving in the narrow window between the first check's own process exit and `closeSession`'s
own return (that window is both vanishingly small against a correctly-waiting implementation and
`checkRunning` itself already covers most of its span — see `G-CODEaf`'s own "what it cannot see" for
the same reasoning applied one call earlier). No mutants written this round — nothing built yet to
mutate (the same reasoning every first-round amendment in this file uses); acceptance-round work once
the builder adds the `ending` state, the wait (without holding a lock the finishing jail needs), the
code_gate.go markers, and wires the zeroize path through the same mechanism.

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
  **GATE AUTHORED (Amendment round 12, `24CODE-P17` ruling 3, D-9): `G-CODEac` drives the exact fault-
  injection lever this hole named as missing, against `/v1/code/task`.** Not yet DISCHARGED — `G-CODEac`
  is verified RED against the current (unfixed) handler, same standard every other hole in this file
  uses: discharge is on the builder's lever+ordering landing and the acceptance mutant pass, not on
  gate authorship alone.
  **MUTANT-VERIFIED (round 32, `g-codeac-task-serves-despite-record-fail.sh`): `b30` landed the fix
  (`cmd/scd/code.go`'s `record: s.recordEnvelope` field + `code_gate.go`'s D-9 wrapper) and the mutant
  (swallow the record error, serve the result anyway) goes RED individually, GREEN before the
  mutation.** DISCHARGED pending the operator's hand's full-unit `--apply-live` sweep over a commit
  containing it (`ops/conductor/ADDENDUM.md` §0 — this tree's reviewer no longer runs it); citing the
  sweep that covers it is the acceptance's own last step, same precedent `G-CODEz`'s own discharge used.
- **H-code-c — `/v1/status`'s two capabilities. DISCHARGED (Amendment 2026-10-12 round 3, G-CODEn).**
  `docs/design` C12 names "apply is its own capability with its own state." G-CODEf above gates only `code`
  (reachable from this gate's one task call); `apply`'s own never-fired→exercised transition needed an
  `/v1/code/apply` call this gate did not make (C6's apply is a SEPARATE operator act, not reachable from
  inside a task turn — `gates/L3.9` §C6 Forbidden). Deferred to whichever round wires `/v1/code/apply`'s
  handler — that round has now landed (`24CODE-P3` item 1, Amendment 2026-10-12 round 2) — so G-CODEn
  drives a real apply call and asserts the transition directly: `apply` present+`never-fired` before any
  call, read with no state change by `GCODEk_stale_apply_refused_and_untouched`'s all-refused call, and
  `exercised` after `GCODEk_apply_writes_exactly_the_diffed_bytes`'s real write. Verified RED against the
  current handler (below) — `registerCodeCapability` registers only `"code"`, so `apply` is absent from
  `/v1/status` entirely today, not merely mis-stated.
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
  fixture composition (`cmd/scd/code_gate.go`'s one-call-only harness, same as `H-code-d`/`H-code-e`) gave
  no lever to force that interleaving deterministically without a synchronization seam inside
  `cmd/scd/code.go` itself (a mid-stream pause point `streamTask` would wait on), which is product code this
  role does not write. Two small-sample LIVE attempts this pass (the prover's, not this gate's —
  zero-delay and SSE-first-byte-synchronized, 25 trials each) found 0/25 and 0/25, consistent with the
  window being real but too narrow to hit over a real HTTP round-trip without that seam.

  **Carried forward as the `24CODE-P7` fork, ruled `24CODE-P11` (operator's word, 2026-10-12 12:55): the
  lever belongs in the FIXTURE, not the product.** `G-CODEp` (Amendment round 5, this amendment) is that
  lever — `cmd/scd/code_gate.go`'s `codeScriptedProvider`, gate-build-only, gains a pause the real build
  never ships, so `streamTask` itself stays untouched. **Still OPEN, not discharged by authoring the gate
  alone**: `G-CODEp` is verified RED below (the pre-fix fixture never pauses, so the subtests' own
  `waitForSentinel` times out — the correct starting state), and per the ruling's own order, `H-code-f`
  discharges and `24CODE-P4` closes only ON `G-CODEp`'s ACCEPTANCE (mutant pass), not before.
- **H-code-g — apply/revert's C9 ordering ("recorded before served") is not yet gated.** GATE AUTHORED
  (Amendment round 9, `24CODE-P16` ruling 2): the record's apply/revert row shape is now named (`docs/07`,
  amended by the commit carrying `24CODE-P16`) and `G-CODEw` extends `G-CODEk`/`G-CODEl` exactly as this
  hole's own discharge condition asked. **Not yet DISCHARGED** — `G-CODEw` is verified RED against the
  current (unfixed) handler, same as every other new gate this round; discharge is on the builder's fix
  landing and the acceptance mutant pass, same standard every other hole in this file uses, not on gate
  authorship alone.
- **H-code-i — a partial (more-than-one-file) apply/revert selection is not exercised at this wire**
  (Amendment 2026-10-12). The fixture task's change-set has exactly one file; `codeagent.Apply`'s per-file
  independence is already package-gated (`gates/L3.9` G-L39-C6b/c). Discharges only if a future fixture
  script edits a second file, which is more harness than this amendment's scope.
- **H-code-j — `24CODE-P3` item 4's remaining half (registration refuses the appliance's model store and
  the app bundle path) attempted this round (Amendment 2026-10-12 round 3) and WITHDRAWN, not gated, for a
  measured reason rather than a guessed one. DISCHARGED (Amendment round 4, `G-CODEm`, `24CODE-P10`a).**
  The operator's ruling (`24CODE-P10`, `OPEN-FINDINGS.md`) removes the exact obstacle this hole named: the
  gate does not need a throwaway store (attempt 1's dead end) or a size-walk of the real 118 GB store
  (attempt 2's dead end) — it only needs the appliance-path check to run BEFORE any tree/size walk, which
  `NewWorkspace`'s existing call order already does today (confirmed by reading `openWorkspace`: forbidden
  check, then `e.sessions.Open`'s mirror/size walk, never the reverse). Once `applianceForbiddenPaths`
  takes the store root (`inference.ResolveStoreRoot()`) and the app root as explicit arguments, posting
  either PATH alone refuses immediately, by identity, with no walk ever attempted — the gate asserts the
  refusal's CODE (`refusal:"appliance-path"`, the new closed vocabulary `docs/07` rev 4 names), not a
  parsed error string, so it distinguishes the fixed case from the unfixed one mechanically. The app-bundle
  half of the original hole is also resolved by the same ruling's fallback rule ("the directory that holds
  the executable" when there is no `.app` ancestor) — this harness's fixture binary (`.run.bin.scd`, no
  `.app` wrapper) exercises exactly that fallback leg, not the `.app`-ancestor leg, which stays untested by
  this gate (no lever to build a `.app` ancestor inside a `just run` boot) and is recorded below under
  "What G-CODEm/G-CODEo cannot see." `cmd/scd/code.go:852`'s own comment ("the store path and app
  bundle path are not reachable from this wiring seam today") names a real gap: `applianceForbiddenPaths`
  takes only `runDir`/`loadoutPath`; it never calls `applianceStoreRoot()` (the Ollama model-weight
  directory, `cmd/scd/store.go` — a SEPARATE location from the knowledge store, which sits inside `runDir`
  and so is already covered by construction) or derives any app-bundle ancestor. Two independent attempts
  to gate the model-store half through this harness were tried and abandoned, not merely assumed difficult:
  (1) pointing `OLLAMA_MODELS` at a throwaway temp dir before boot — `scripts/run.sh`'s own loadout
  provisioning step reads `OLLAMA_MODELS` BEFORE `scd` ever starts (`provision-loadout.sh`'s manifest
  lookup) and fails the whole boot with no manifest there (measured: `just run` exits 1, "no Ollama
  manifest for gpt-oss:20b") — this harness cannot stand up ANY fixture boot without a real, populated
  store, so the forbidden path cannot be the harness's own throwaway fixture. (2) targeting the box's REAL,
  resident store root directly (measured 118 GB) — `NewWorkspace`'s forbidden check does run first, but
  the CURRENT (unfixed) code falls through to `Mirror`'s own independent 256 MiB size cap
  (`cmd/scd/code.go` `codeMaxMirrorBytes`), which refuses a 118 GB registration for an UNRELATED reason;
  a gate asserting only the HTTP status would pass VACUOUSLY today (refused, but for the wrong mechanism)
  and could not tell the fixed case from the unfixed one without parsing the refusal's error TEXT against
  the exact wording of two different internal error strings — fragile, and still requires a full
  tree-size walk of a store this session's own sandbox restricts probing (`du`/`find` against
  `~/.ollama/models` required manual approval this round). The app-bundle half has no real `.app` to
  target at all in a `just run`/gate-tag boot (there is no bundle, only a built Go binary) — the same
  "no lever exists without a product-code seam" shape as `H-code-d`. Left ungated. Discharges only if a
  future round adds a genuine seam (builder work, e.g. `applianceForbiddenPaths` accepting the store root
  as an explicit parameter this harness can override independently of `scripts/run.sh`'s own provisioning,
  or a `//go:build gate`-only knob that skips loadout provisioning for tests that do not need a live
  model) — not invented here, because inventing the seam is product-shaped work this role does not write.
- **H-code-k — `streamTask`'s re-check-then-append moving under D-6's lock is named by `24CODE-P16` ruling 1
  itself as ungateable by this harness** (Amendment round 9): ruling 1's own text says so directly — "no gate
  can pause there" — because exercising it needs a pause INSIDE `streamTask`'s own re-check-to-record window,
  which has no lever without a product-code synchronization seam, the same shape `H-code-d`/`H-code-f` already
  name for this unit. Not attempted and discarded; recorded as unattemptable for the reason the ruling itself
  gives, consistent with this role's "say so when you are [unable], never fake it." Discharges only if a
  future round adds a genuine pause seam inside `streamTask` (builder work; `G-CODEp`'s own model-turn pause
  does not reach this window, it pauses a different, earlier point in the same function).
  **NO LONGER unattemptable (Amendment round 12): `24CODE-P17` ruling 1 names the exact seam this hole
  said did not exist — D-9's record lever, which pauses INSIDE the re-check-to-record window itself (the
  append call, not the re-check). `G-CODEaa` drives it.** Not yet DISCHARGED — verified RED against the
  current (unfixed) handler; discharge is on the builder's lock-span fix landing and the acceptance
  mutant pass, same standard every other hole in this file uses.
  **MUTANT-VERIFIED (round 32, `g-codeaa-record-outside-lock.sh`): `b30` landed the lock-span fix
  (`streamTask`'s re-check and its `e.record(ctx, env)` call now share one `actMu` span) and the mutant
  (cut the span short, release `actMu` before the append) goes RED individually, GREEN before the
  mutation.** DISCHARGED pending the operator's hand's full-unit sweep, same discipline `H-code-b`
  above now carries.
- **H-code-l — `G-CODEw`'s fault-injection half ("an act whose append fails is undone before the error is
  answered") has no committed mechanism named in `docs/`** (Amendment round 9), the identical gap `H-code-b`
  already names for `/v1/code/task`'s own record append. `G-CODEw` asserts the ALWAYS-achievable half (the
  row exists, linked, after a successful call returns) but not the fault-injection half. Discharges the same
  way `H-code-b` may: a `//go:build gate` seam that makes one named record path fail on command (builder
  work), or acceptance recording it as ungated with a reason.
  **GATE AUTHORED (Amendment round 12, `24CODE-P17` ruling 2, D-9): `G-CODEab` drives the exact lever
  this hole named as missing, against both `apply` and `revert`.** Not yet DISCHARGED — verified RED
  against the current (unfixed) handler; discharge is on the builder's undo-on-fail landing and the
  acceptance mutant pass.
  **MUTANT-VERIFIED (round 32, `g-codeab-apply-skips-undo.sh` / `g-codeab-revert-skips-undo.sh`):
  `b30` landed apply's and revert's undo-on-fail bodies, and each mutant (drop the undo, keep only the
  error return) goes RED individually, GREEN before the mutation — two independent regressions, per
  this hole's own "apply and revert are separate call sites" reasoning.** DISCHARGED pending the
  operator's hand's full-unit sweep, same discipline `H-code-b`/`H-code-k` above now carry.
- **H-code-m — DISCHARGED (round 10, this amendment).** `G-CODEq`'s own "insert recheck" mutant
  (`current := e.session == session`, forced `true`) cannot be observed by ANY lever this harness has,
  not merely by the one it tried: D-6's `actMu` now spans `apply`'s entire body (session check through
  the insert), so `openWorkspace`/`closeSession` structurally cannot run between `checkSession` and the
  insert step within the SAME `apply` call — `current` is therefore always `true` by construction, not
  by assumption (the code's own comment at the call site already says so: "D-6 makes this always true
  now"). Retired `g-codeq-no-insert-recheck.sh`/`.gate` rather than leave a mutant in the certifying set
  that cannot certify against ANY correct implementation of D-6 — measured (`--apply-live`, round 28),
  not assumed: the mutant applied clean and `TestCode$` stayed GREEN. `G-CODEq`'s own race-sweep subtest
  (`GCODEq_revert_never_executes_a_superseded_sessions_apply`) stays — it still observes the race NEVER
  landing (0 corruptions), which is the live, positive evidence D-6 closed the window `G-CODEt`/`G-CODEv`
  now also cover deterministically with D-4's pause lever.
- **H-code-n — `G-CODEz`'s second half pauses `apply` at D-4's existing lever (AFTER the real write, the
  "capture-after-write" read), not at the earlier id-check-to-write window `24CODE-P21` itself measured
  with a disposable, since-deleted `services/codeagent` test.** This harness retains no lever at that
  earlier point — none of D-4/D-6's committed seams reach it. The gate's own evidentiary argument (one
  mutex held for the whole span, so exclusion proven anywhere inside it proves exclusion everywhere
  inside it) is the SAME one `G-CODEt`/`G-CODEv` already rely on for their own lock-span property
  (Amendment round 9) — restated, not re-derived, and accepted there before this round existed. Recorded
  here rather than silently assumed to need nothing further, per this role's "say so when accepting a
  scope limit, never fake full coverage." Discharges only if a future round adds a pause seam at the
  id-check-to-write point itself (builder work) that this gate could then drive directly instead of by
  this argument.

## Amendment (round 18) — `24CODE-P33`'s ruling on the prover's `24CODE-P32`

*Written against `24CODE-P32`'s own `OPEN-FINDINGS.md` text (filed by the prover, pass eleven, measured
two ways — a natural concurrent sweep, 0/3,300 hits, and a forced-sequence execution of the real,
unmodified production segments, 100% reproduction — scratch tests deleted before filing) and `24CODE-P33`
(the operator's session hand's own ruling on it, same date), against the CURRENT, unfixed
`cmd/scd/code.go:1010-1022` only: `runTaskCheck` checks session supersession under `e.mu`, releases it,
THEN acquires `e.actMu` to announce `taskCheckRunning` — two different mutexes across one logical
check-and-set, unlike `runCheck` (D-10), the one sibling actor in this exclusion table that already does
its own check-and-set inside a single `actMu`-held span.*

`24CODE-P32`/`24CODE-P33` (HIGH-by-property-class, same C13 family as `24CODE-P27`/`P28`, reach narrower
than either and the ruling says so without lowering the grade): in the gap between the supersede check
and the announcement, no lock is held and no real subprocess is alive yet — a closer (`closeSession`,
`openWorkspace`, `endSessionForZeroize`) arriving in exactly that instant reads `taskCheckRunning ==
false`, concludes nothing is running, and tears the session/mirror down as if the about-to-start jailed
run_check did not exist. The ruling's fix shape (for the builder, not this round): make the check and the
announcement ONE span under `e.actMu`, nesting the `e.mu` session read inside it — exactly the shape
`runCheck` already uses. This amendment's own job is the gate, authored BEFORE that fix lands, against
the lever the ruling names.

### D-12 — the check-announce pause lever (`24CODE-P33`'s own ruling, restated as the frozen seam)

A FOURTH lever in this file's own family (G-CODEp's model-turn pause, D-4's read-pause, D-9's record
pause): a gate-composition pause point inside `runTaskCheck`, called at the exact textual point between
its supersede check and its `taskCheckRunning` announcement — regardless of which locks are held there,
because that is precisely what differs before/after the fix (today: no lock; after: inside the single
`actMu` span). Three sentinels under the run dir, the same ARM/PAUSED/RESUME shape D-4 uses — a real
build, and every other subtest in this file that calls `run_check` without arming it, never pauses here.
**No lever exists yet** (`code_gate.go` has no hook at this call site, and `codeEngine` has no field for
one) — per this role's own naming convention: `checkAnnouncePause func()`, called unconditionally from
`runTaskCheck` at that point, defaulting to a no-op in the LIVE composition (`code_prod.go`), wrapped by a
`//go:build gate` sentinel-driven version in `code_gate.go` (builder work, named here, not written here —
"name the lever and its exact trigger in the CONTRACT; the builder wires it; the gate drives it",
Amendment round 8's own words).

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEah** (close half, `TestCode`) | a task's own `run_check` (`G-CODEad`'s heartbeat script, `codeADTaskCheckMarker`) is paused by D-12's lever at the instant between `runTaskCheck`'s supersede check and its announcement — BEFORE the real jailed subprocess has even started; `POST /v1/code/close` must NOT answer while that pause holds. Once released, the real subprocess starts and is proven alive (the heartbeat); close must still not answer while it runs; only once resumed and exited does close answer `204`, the task stream end in exactly one `error`, and the mirror hold no file two seconds later | `24CODE-P32`: the two-mutex check-and-set lets a closer observe `taskCheckRunning == false` and proceed as if nothing were running, in the exact instant a task's own jailed run is about to start |
| **G-CODEah** (workspace-switch half, `TestCode`) | the SAME property, a superseding `POST /v1/code/workspace` (a different folder) in place of close — `24CODE-P28`'s own precedent (close and a superseding workspace switch are one actor for this purpose) carried to the one instant `G-CODEag` cannot reach | `24CODE-P32`, same mechanism, the sibling ending actor |
| **G-CODEah** (zeroize half, `TestGCodeagZeroize`) | the SAME property against `endSessionForZeroize` — `POST /v1/operator/zeroize` must not shred the code root while paused at D-12's lever, nor while the real subprocess it gated runs, only after it exits, and the code root then holds no file two seconds later | `24CODE-P32`, same mechanism, the third ending actor (`24CODE-P28`'s own zeroize extension) |

Verified RED against the real, unfixed handler (lever does not exist — the documented "sentinel never
appears" shape every first-round lever amendment in this file uses, not a hang):
`CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...` (67.99s) —
both new `GCODEah` subtests FAIL at `waitForAhAnnouncePauseSentinel`'s own 10s bound ("the check-announce
pause lever D-12 names never paused (or does not exist yet)"); all 46 pre-existing subtests PASS, no rot.
`CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v
./gates/code/...` (28.33s) — `TestCodeZeroize` still PASSES; both pre-existing `TestGCodeagZeroize`
subtests (`G-CODEag`'s own operator-check and task-check halves) still PASS, no rot; the new
`GCODEah_zeroize_cannot_slip_in_between_supersede_check_and_announcement` subtest FAILS at the same
sentinel-timeout shape. `gofmt -l gates/code/g_code_test.go` clean, `go vet -tags "gate livegate"
./gates/code/...` clean.

**Named, not hidden, what G-CODEah cannot yet see:** this round's RED is "the lever is absent," not yet
"the race reproduces" — that second, sharper RED (the one `24CODE-P33`'s own ruling text predicts: "close
answers during the pause because the flag is still `false`") only becomes observable once the builder
wires D-12's hook, and it is observable ONLY against the CURRENT two-mutex code; once the atomicity fix
also lands in the same round, the hook sits inside the held `actMu` span and the first assertion passes by
ordinary mutex contention, not by this gate's own extra logic. No mutants written this round — nothing
built yet to mutate, the same reasoning every first-round amendment in this file uses. Acceptance-round
work, per the ruling's own order: the builder wires D-12's hook AND makes the span atomic in the same
change (the hook's call site is textually identical before/after — only what it holds changes), then this
role verifies the three mutants the ruling itself already names (split the span back into two locks;
announce after the pause instead of before it; make a closer read `taskCheckRunning` outside `actMu`) —
individually, in the foreground, per the ADDENDUM's own standing order for this tree.

### D-3 (extended) — G-CODEai: close and workspace join the identity discipline

Per the operator's ruling `24CODE-P35` on the prover's `24CODE-P34`: `handleCodeClose` decoded no body
at all, and `openWorkspace`'s supersede step never asked whether the caller meant to supersede what is
actually open — the one gap left in D-3's own family (check/file/apply/revert already refuse a stale
identity; close/workspace never joined that discipline). `POST /v1/code/close` now requires `{session}`
and refuses (`422`, nothing torn down) a name that does not match the currently open session.
`POST /v1/code/workspace` gains `supersedes` (optional in shape, not in meaning, per `docs/07`): while a
session is open, a request must name it in `supersedes` or is refused `422` untouched; with no session
open, `supersedes` must be absent or empty or the request is refused `422`. `POST /v1/operator/zeroize`
is unchanged — it names nothing and ends everything by design. Both new identity comparisons must be
made INSIDE the `actMu` span that performs the teardown/supersede, after the lock is granted, never
before it — otherwise the window `24CODE-P34` measured simply moves rather than closes (a caller that
waited behind another closer must re-read identity once granted the lock, not trust a check it made
before waiting).

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEai (a)** | `TestCode`, control: close naming the CURRENTLY open session answers `204`, and `GET /v1/code` then reports no session | the ordinary, correctly-identified case must keep working — not a regression surface for the fix below |
| **G-CODEai (b)** | close naming a session that is NOT the one open is refused `422`, and the real open session's mirror is left intact (confirmed via `GET /v1/code/file`, not just `GET /v1/code`) | `24CODE-P34`: `handleCodeClose` decodes no body at all, so any name (or none) tears the real session down regardless |
| **G-CODEai, missing-`supersedes`** | a workspace switch sent while a session is open, WITHOUT naming it in `supersedes`, is refused `422` and the open session is left untouched | the "workspace ignores `supersedes`" mutant class — `24CODE-P35`'s own named mutant shape; distinguishes a handler that merely happens to succeed when `supersedes` is correctly named from one that never reads the field at all |
| **G-CODEai (c)** | a workspace switch correctly naming the open session in `supersedes` succeeds and opens a fresh session; a SUBSEQUENT close naming the now-superseded session is refused `422`, and the NEW session (and its mirror) is left open and intact | `24CODE-P34`'s own measured probe (1): `openWorkspace` reports success, then `closeSession`'s later-landing teardown silently nils the new session instead of refusing by identity — 300/300 reproduction in the minimal, no-task-check case |
| **G-CODEai (d)** | a workspace registration naming `supersedes` while NO session is open is refused `422`, opening nothing | the wire contract's other half (`docs/07`): `supersedes` must be absent/empty when there is nothing to supersede, not merely harmless to include |
| **G-CODEai (e)** | with a task's own `run_check` alive and heartbeating (the real jailed subprocess proven alive, `G-CODEag`'s own lever), `close {session: A}` and `workspace {path: B, supersedes: A}` fired CONCURRENTLY both wait for the jail (neither answers while it is alive, as `G-CODEag` already requires); once resumed, EXACTLY ONE of the two answers success and the other is refused `422`, and the surviving state (no session, or the fresh session with its mirror intact) is the winner's | `24CODE-P34`'s own measured probe (2): through the exact `endingDone`/`taskCheckDone` wait `G-CODEah` just hardened, 37/200 natural and 114/200 under `-race` trials showed the fresh session silently nilled by the stale close's later-landing teardown instead of both re-checking identity once granted the lock |

Verified RED against the real, unfixed handler: `CGO_ENABLED=1 go test -tags "gate livegate" -count=1
-run 'TestCode$' -v ./gates/code/...` (66.41s) — `GCODEai_a_close_by_identity_succeeds` PASSES (the
correctly-identified control keeps working even today, since today's handler happens to tear down
whatever is open regardless of the name given, and naming the right one is indistinguishable from naming
nothing); all five other new subtests FAIL exactly as predicted: (b) close answers `204` instead of `422`
when naming a stale session; the missing-`supersedes` subtest answers `200` instead of `422`; (c) the
stale close after a switch answers `204` instead of `422`, silently tearing down the new session; (d)
answers `200` instead of `422` with no session open; (e) BOTH the stale close (`204`) and the workspace
switch (`200`) answer success concurrently, the exact silent loss `24CODE-P34` measured. All 46
pre-existing subtests PASS, no rot. Re-ran `TestCodeZeroize$|TestGCodeagZeroize$` separately (25.52s) —
unaffected, no rot. `gofmt -l gates/code/g_code_test.go` clean, `go vet -tags "gate livegate"
./gates/code/...` clean. No mutants written this round — nothing built yet to mutate (the same reasoning
every first-round amendment in this file uses); acceptance-round work once the builder's fix lands, then
this role verifies the three mutants the ruling itself already names: close ignores its body; workspace
ignores `supersedes`; the identity comparison made before `actMu` is taken rather than inside the span.

## Amendment (round 23) — `24CODE-P37`'s ruling (`D-C5`) on the prover's `24CODE-P36`

*Written against `24CODE-P36`'s own `OPEN-FINDINGS.md` text (filed by the prover, pass thirteen, measured
with 1800 real concurrent trials across two independent runs, no scripted fixture: 91-93% of trials had a
brand-new `openWorkspace` call register into `codeRoot()` while the zeroize shred's own `Destroy`/`Gone`
walk on that SAME root was still in flight) and `24CODE-P37` (`D-C5`, the adjudicator's ruling on it,
`ops/conductor/DECISIONS-LOG.md`/`OPEN-FINDINGS.md:432`), against the CURRENT, unfixed
`cmd/scd/main.go:1020-1025`/`cmd/scd/code.go:764-805` only: `shredEffect`'s closure calls
`s.codeAgent.endSessionForZeroize()` (which takes and releases `e.actMu` entirely within its own body)
and ONLY THEN calls `cryptoshred.Shred(shredHalves...)` — including the sixth half,
`knowledge.CodeMirrorHalf(codeRoot(*runDir))` — with `e.actMu` already released. Round 14's own
acceptance text named this residual directly ("the fixture mirrors in this harness are small enough that
`ShredOwnedRoot`'s destroy-then-observe walk completes in well under a millisecond, so there is no
deterministic window to race against without a NEW lever... inventing that lever is reviewer-authored
product-test seam design, appropriately the next round's own authoring work") — this is that round.*

`24CODE-P37` (MED, inherits `24CODE-P36`'s grade): **ruled, option one — `handleOperatorZeroize`'s shred
step holds `codeEngine.actMu` for its FULL span, through the code-mirror half's `Destroy` AND `Gone`, not
only through `endSessionForZeroize`'s own return.** This closes the confusing-survivor-response shape
`24CODE-P36` measured at the lock: no `/v1/code/workspace` call may register a new session into
`codeRoot()` until the shred has actually finished. Binds, in order (`OPEN-FINDINGS.md:432`): (1)
reviewer lane gates the widened span (this amendment); (2) builder lands it; (3) the operator's hand's
next `gates/code` sweep re-verifies.

### D-13 — the zeroize-shred pause lever (`24CODE-P37`'s own ruling, restated as the frozen seam)

A FIFTH lever in this file's own family (`G-CODEp`'s model-turn pause, D-4's read-pause, D-9's
record-pause, D-12's check-announce pause): a gate-composition pause point, `zeroizeShredPause func()`,
called from INSIDE the widened `actMu` span the ruling requires — at the exact textual point AFTER the
code-mirror half's real `Destroy()` has been invoked and returned, but BEFORE its `Gone()` walk runs,
with `actMu` held continuously from before this point back through `endSessionForZeroize`'s own teardown.
Placed between `Destroy` and `Gone`, not before `Destroy` or after `Gone`, because that is the one
placement that can tell a widened-but-truncated span (released right after `Destroy`, the
cheapest-looking almost-fix) apart from the ruling's own full span ("through `Destroy` AND `Gone`"). **No
lever exists yet** (`codeEngine` has no field for one, and nothing in `cmd/scd/main.go`'s `shredEffect`
calls back into the engine around the code-mirror half specifically) — per this role's own naming
convention: defaulting to a no-op in the LIVE composition (`code_prod.go`), wrapped by a `//go:build gate`
sentinel-driven version in `code_gate.go` (builder work, named here, not written here — "name the lever
and its exact trigger point in the CONTRACT; the builder wires it; the gate drives it", Amendment round 8's
own words). Three sentinels, the same ARM/PAUSED/RESUME shape D-12 uses — this fires on EVERY zeroize, so
an unarmed real build (and every other zeroize subtest in this file that does not arm it) must never
pause: `codeZeroizeShredArmSentinel` ("`code-gate-zeroize-shred-arm`"), `codeZeroizeShredPausedSentinel`
("`code-gate-zeroize-shred-paused`"), `codeZeroizeShredResumeSentinel`
("`code-gate-zeroize-shred-resume`"), bounded at ten seconds like every sibling lever in this file.

### G-CODEaj (C2, D-6, D-11, D-13, `24CODE-P36`/`24CODE-P37`)

*A SEPARATE `Test` function (`TestGCodeajZeroize`), the same `bootSealedCodeFixture` direct-boot shape
`G-CODEae`/`G-CODEag`/`G-CODEah`'s own zeroize halves already use — no task pause needed here at all
(unlike D-11/D-12's levers, D-13 pauses the SHRED itself, not the model or a check), so this gate opens
an ordinary workspace with real content and fires the real signed grant directly.*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEaj** | a session is open with real content planted in its mirror; a VALIDLY SIGNED zeroize grant pauses at D-13's lever (`actMu` held, the code-mirror's real `Destroy` already run, `Gone` not yet called) — AT THIS INSTANT the code root must already hold no file (`Destroy` ran), yet a CONCURRENT `POST /v1/code/workspace` naming a fresh folder must NOT answer for as long as the pause holds; resuming lets `Gone` run and zeroize complete (`200 {"zeroized":true}`), and ONLY THEN does the pending workspace call answer — `200`, its own file listing naming the NEW folder's content and never the OLD session's, and the code root holding exactly one top-level entry (the new mirror, nothing left over) | `24CODE-P36`: `actMu` is released the instant `endSessionForZeroize` returns, before the code-mirror half's `Destroy`/`Gone` ever run, so a brand-new `openWorkspace` call can acquire it and register into `codeRoot()` while the shred's own walk on that same root is still in flight — measured 91-93%/1800 trials by the prover with no fixture lever at all |

Verified RED against the real, unfixed handler (lever does not exist — the documented "sentinel never
appears" shape every first-round lever amendment in this file uses, not a hang): `CGO_ENABLED=1 go test
-tags "gate livegate" -count=1 -run 'TestGCodeajZeroize$' -v ./gates/code/...` (14.86s):
`GCODEaj_openworkspace_cannot_register_mid_shred` FAILS at `waitForZeroizeShredPauseSentinel`'s own 10s
bound ("D-13's zeroize-shred-pause lever never paused (or does not exist yet)") — the correct starting
RED, the race assertion itself never reached. Separately re-ran `TestCodeZeroize$|TestGCodeagZeroize$`
(26.1s): both PASS, no rot. `go vet -tags "gate livegate" ./gates/code/...` clean, `gofmt -l
gates/code/g_code_test.go` clean.

**What G-CODEaj cannot see:** it drives only the code-mirror half specifically (not a symmetric check for
whether the SAME widened span is needed around the sealed-store/staging/compute halves too — `D-C5`'s own
ruling text and `24CODE-P36`'s own reach statement are both scoped to `codeRoot()`, the one root
`openWorkspace` can register into; the other halves have no analogous registering actor). It also does not
drive the `closeSession`/task-paused shapes `G-CODEae`/`G-CODEag`/`G-CODEah` already cover — D-13's lever
is independent of and composes with each of theirs (a correct fix must satisfy all of them simultaneously,
which this gate does not itself verify in combination; a regression there would show as one of THEIR gates
going red, not this one's). No mutants written this round — nothing built yet to mutate against D-13 or
G-CODEaj (the same reasoning every first-round amendment in this file uses); acceptance-round work once
the builder's widened-span fix (`cmd/scd/main.go`'s `shredEffect`, `cmd/scd/code.go`) and D-13's lever
(`code_gate.go`) land. The ruling's own consideration-against (holding `actMu` across `Destroy`+`Gone`'s
wall time could itself become a fresh finding if that walk is large against a realistic corpus) is the
reviewer lane's own obligation to measure as part of that acceptance, not squeezed into this round's
RED-only authoring.

### D-14 — the Turn output budget, and the request-cancellation control (`24CODE-P40`'s own ruling, restated as the frozen seam)

`OPEN-FINDINGS.md` `24CODE-P40` (HIGH), ruled by the operator's session hand 2026-10-14 09:23 from the
aborted `Q-CODE-EVAL` run-1: `gemma4:26b`'s second entrant ran ONE `/chat/completions` turn for ~100
minutes and 250,392 tokens after the driver's own ten-minute watchdog had closed the client, because
`services/inference/ollama.go`'s `chatRequest` carries no `max_tokens` at all and `Turn` never inspects
`finish_reason`. Three obligations, read directly from the unfixed file before writing anything below:

1. **A fixed output bound on every Turn request.** `chatRequest` (ollama.go) gains a `max_tokens` field,
   set from one named constant `maxTurnTokens` — a number the builder derives from the largest legitimate
   Turn output the gates' own scripted corpus produces, ×4, rounded up, and records the arithmetic in
   `docs/07-APP-API.md`. Frozen like `deterministicSeed` two lines above it in the same file, not a knob.
2. **`finish_reason:"length"` is a Turn ERROR, never a Step.** `chatResponse` must be extended to read
   each choice's `finish_reason`; a value of `"length"` (or any other signal the engine gives for a
   budget-truncated reply) must return an error from `Turn`, never `agent.Step{Final: ...}` — so a
   truncated claim is parsed and applied exactly as never, and the task ends on the bounded, honest
   incomplete terminal (C11, `cmd/scd/code.go:1615`) the same way a step-cap exhaustion already does.
3. **The request Turn already builds is the one the caller's context controls.** Read directly:
   `Turn` already calls `http.NewRequestWithContext(ctx, ...)` — this is NOT a hole to fix, it is the one
   layer scd actually controls, and G-CODEam below exists to prove it stays that way. **Measured, not
   assumed, while writing G-CODEam: a fake engine handler that blocks on `<-r.Context().Done()` WITHOUT
   first reading the request body does not reliably observe that firing on this Go toolchain, even when
   the CLIENT's own `Do()` call returns immediately on cancellation** — `net/http`'s server-side
   close-detection is keyed to the connection's read loop, not to the client's cancellation delivery.
   That is a property of the Go standard library's two ends of an HTTP exchange, not of this package, and
   it is exactly the shape of "Ollama's non-propagation on its own side" the ruling already named as
   out-of-box — which is why item 1 (the budget) is the bound that actually holds, not item 3. G-CODEam
   therefore gates the property that IS reliably scd's own and IS reliably observable: whether `Turn`'s
   client-side call returns promptly once the caller cancels, not whether a stand-in engine notices.

### G-CODEak / G-CODEal / G-CODEam (D-14, `24CODE-P40`)

*Three standalone `Test` functions (`g_code_ak_al_am_test.go`), plain `//go:build gate` (no `livegate`):
they drive `services/inference.ollamaModel.Turn` directly against a fake `/chat/completions` responder —
the same roster-entry shape `gates/remote-host/g_rh_client_test.go` already uses for this exact package
(`inference.NewOllamaProvider` → `.For` → `.Turn`) — never the `//go:build gate` scripted fixture model
(`cmd/scd/code_gate.go`), which never calls this package at all. This is a deliberate, named exception to
this file's own Scope section ("The real inference engine (Ollama) is a LIVE obligation... out of scope
here") — that line is about NOT re-proving model QUALITY through the full verb; D-14's obligation is
about the REQUEST SHAPE `services/inference` itself builds, which only a fake standing in for the engine
can observe, and it needs no live model, no real jail, and no `livegate` tag to see.*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEak** | across repeated `Turn` calls, the chat request body carries a `max_tokens` field that is present, numeric, positive, and IDENTICAL every time (a fixed constant, not a per-request computation) | `24CODE-P40`: `chatRequest` carries no `max_tokens` at all today — an engine whose decode never emits EOS (a grammar-constrained temperature-0 decode can simply never stop) then holds the appliance's single inference slot indefinitely, measured at ~100 minutes / 250,392 tokens on one request |
| **G-CODEal** | a reply whose `finish_reason` is `"length"`, carrying a SYNTACTICALLY COMPLETE claims JSON, makes `Turn` return a non-nil error — never `Step{Final: ...}` (control, same subtest file: `finish_reason:"stop"` on an otherwise identical body is NOT an error and DOES produce a Final, so the gate bites only on the budget signal, not on every reply) | a model cut off mid-thought by the output cap would otherwise be parsed and (through `loop.Run`/`streamTask`) applied as the model's honest, finished answer |
| **G-CODEam** (CONTROL — expected GREEN at authoring) | `Turn`, given a context that is cancelled after the fake engine has received the request but before it replies, returns within 2 seconds | the "almost-fix" shape D-14 itself names: swapping `NewRequestWithContext(ctx, ...)` for a plain `NewRequest(...)` would silently stop a client disconnect from ever ending a dead HTTP exchange |

Verified directly against the real, current `services/inference/ollama.go` (before writing the CONTRACT
text above, not after):

```
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeak_TurnCarriesAnOutputBudget$' -v ./gates/code/...
  FAIL — "request 0 of the chat request carries no max_tokens field at all." Correct starting RED.

CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeal_FinishReasonLengthIsATurnError$' -v ./gates/code/...
  FAIL — control subtest (finish_reason:"stop") PASSES; length subtest FAILS: "Turn returned it as an
  ordinary Final... instead of a Turn error." Correct starting RED, and the control proves the gate does
  not merely flag every reply.

CGO_ENABLED=1 go test -tags gate -count=1 -timeout=30s -run 'TestGCodeam_TurnReturnsPromptlyWhenTheCallersContextIsCancelled$' -v ./gates/code/...
  PASS (3.0s). Expected GREEN — see D-14 item 3 above.
```

### D-15 — the context window and reasoning level, and the reasoning-adjusted output budget (`24CODE-P44`'s own ruling, `D-C6`)

`OPEN-FINDINGS.md` `24CODE-P44` (HIGH), filed by the sixth conformance auditor pass while tracing D-14's
own fix against the whole of C11 rather than only the clause it touched: C11's own sentence — "an
explicit context window (the runtime default is never relied on) and a pinned reasoning level; window
and level are part of the frozen candidate definition" — names a requirement no code on this branch
implements and no gate in either CONTRACT file exercises. Ruled `D-C6` (`ops/conductor/DECISIONS-PENDING.md`,
operator's hand, option 1, the proposer's recommendation): the reviewer gates the SHAPE first; the
builder derives and records the frozen values in `docs/07-APP-API.md` as D-15 (`reasoning_effort` `"high"`
per the model review's own line 137; `num_ctx` measured, a power of two, default 32768; `maxTurnTokens`
RE-DERIVED to cover high-reasoning output, default 16384); the operator's hand verifies `n_ctx_slot` on
the box in `Q-CODE-EVAL` run-2. Two obligations, read directly from the unfixed file before writing
anything below (same discipline D-14 used):

1. **An explicit, non-default, consistent context window and reasoning level on every Turn request.**
   `chatRequest` carries no `num_ctx` field and no reasoning-level field at all today. The exact wire
   placement (top-level, matching `max_tokens`'s own shape, or nested — Ollama's native `/api/chat`
   endpoint takes `num_ctx` inside an `options` object) is the builder's choice; the field NAMES
   (`num_ctx`, `reasoning_effort`) are what the ruling pins, and this CONTRACT does not pin a path beyond
   that the gate can observe either.
2. **D-14's `maxTurnTokens` (2048) is re-derived.** It was sized off the largest legitimate output the
   gates' own NON-REASONING scripted corpus produces — before a pinned HIGH reasoning level was a
   requirement. A model reasoning at HIGH effort spends output tokens on a chain-of-thought before its
   answer, a cost D-14's own arithmetic never priced in. D-15 raises the floor; this CONTRACT asserts the
   floor (8192) without pinning the exact frozen default (16384), which is D-15's own recording
   obligation.

### G-CODEan / G-CODEao (D-15, `24CODE-P44`)

*Two more standalone `Test` functions (`g_code_an_ao_test.go`), plain `//go:build gate` (no `livegate`),
in the same package as D-14's `g_code_ak_al_am_test.go` and reusing its `akalamTurn` helper — the same
deliberate, named exception to this file's Scope section D-14 already established: no live model, no
real jail, no `livegate` tag needed to observe the REQUEST SHAPE `services/inference` itself builds.*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEan** | across repeated `Turn` calls, the chat request body carries `num_ctx` (checked at the top level and inside a nested `options` object) that is present, numeric, positive, at or above an 8192 non-default floor, and IDENTICAL every time; and `reasoning_effort` (same two locations) that is present, a non-empty string, and IDENTICAL every time | `24CODE-P44`: C11 names an explicit context window and a pinned reasoning level "requirements, not tuning" — gpt-oss's published coding scores were reproduced only with native tool-calling, an explicit window AND a pinned reasoning level together; today neither field exists anywhere on the wire, so every real Turn call runs at whatever the engine's own unset default is |
| **G-CODEao** | a single `Turn` request's `max_tokens` is present, numeric, positive, and at or above an 8192 floor | D-14's `maxTurnTokens` (2048) was sized off a non-reasoning scripted corpus's own output ceiling, ×4 headroom — never against a pinned HIGH reasoning level's own chain-of-thought token cost, which G-CODEan's own fix now makes a live cost on every real Turn call |

Verified directly against the real, current `services/inference/ollama.go` (before writing the CONTRACT
text above, not after):

```
CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodean_TurnCarriesExplicitContextWindowAndReasoningLevel$' -v ./gates/code/...
  FAIL — "request 0 carries no num_ctx anywhere in the request body". Correct starting RED.

CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeao_OutputBudgetCoversHighReasoningTurns$' -v ./gates/code/...
  FAIL — "max_tokens is 2048, below the 8192 floor". Correct starting RED.
```

No rot: `TestGCodeak_TurnCarriesAnOutputBudget$|TestGCodeal_FinishReasonLengthIsATurnError$|TestGCodeam_TurnReturnsPromptlyWhenTheCallersContextIsCancelled$`
all still PASS after adding this file. `gofmt -l gates/code/g_code_an_ao_test.go` clean; `go vet -tags gate
./gates/code/...` clean. No mutants written this round — nothing built yet to mutate (the same reasoning
every first-round amendment in this file uses); acceptance-round work once the builder's `num_ctx`/
`reasoning_effort` fields and the re-derived `maxTurnTokens` land.

**Acceptance (round 60), after `b852db188` (BUILDER b58) landed `num_ctx`/`reasoning_effort` on
`chatRequest` and re-derived `maxTurnTokens` to 16384.** Verified GREEN first, against the real fix:
`CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodean_TurnCarriesExplicitContextWindowAndReasoningLevel$\|TestGCodeao_OutputBudgetCoversHighReasoningTurns$' -v ./gates/code/...`
PASS (both). Three mutants added, one per named defect — G-CODEan bundles two independent sub-properties
(the context window and the reasoning level), so each gets its own mutant rather than one combined
mutant that could pass vacuously if only one field were actually exercised:

- `g-codean-drop-reasoning-effort.sh` — removes `ReasoningEffort` from both `chatRequest`'s type and
  `Turn`'s literal, reproducing the exact pre-fix shape (no `reasoning_effort` anywhere on the wire).
- `g-codean-drop-num-ctx.sh` — same for `Options`/`NumCtx` (no `num_ctx` anywhere on the wire).
- `g-codeao-undersized-budget.sh` — reverts `maxTurnTokens` to D-14's original 2048, below the ruling's
  8192 floor, reproducing the exact pre-D-15 defect.

All three verified individually, in the foreground: `sh scripts/mutants.sh --apply
gates/code/mutants/<name>.sh` → GREEN before, RED after (caught by the gate named in each `.gate` file),
tree confirmed clean after each restore. No rot: all five of `G-CODEak`/`G-CODEal`/`G-CODEam`/`G-CODEan`/
`G-CODEao` still PASS after all three mutants were applied and reverted in sequence. Per
`ops/conductor/ADDENDUM.md` §0, no `--verify-applies`/`--apply-all`/`--apply-live` sweep over
`gates/code` is run by this role — the operator's hand's next sweep covers it; each mutant here was
verified individually via its own foreground `--apply`, the same discipline round 26/r57 used for
`G-CODEak`/`G-CODEal`. **`G-CODEan`/`G-CODEao` are DONE.**

**G-CODEam's mutant was written and verified this round** (unlike G-CODEak/al, nothing new needs to be
built for this property to exist — `NewRequestWithContext` is already-shipped code, and gating
already-shipped code as a regression control is ordinary practice in this file, e.g. D-13's own
G-CODEaj gates pre-existing `cryptoshred.Shred`): `gates/code/mutants/g-codeam-context-background.{sh,gate}`
swaps `NewRequestWithContext(ctx, ...)` for a plain `NewRequest(...)`, reverted after measurement.

```
sh scripts/mutants.sh --apply gates/code/mutants/g-codeam-context-background.sh
  GREEN before the mutation (3.0s); RED after (gate TestGCodeam_TurnReturnsPromptlyWhenTheCallersContextIsCancelled$
  caught it: "Turn did not return within 2s of the caller cancelling its context"); tree clean after restore.
```

**No mutants written for G-CODEak or G-CODEal this round — nothing built yet to mutate** (same reasoning
every first-round amendment in this file uses). Acceptance-round work once `maxTurnTokens`, the
`finish_reason:"length"` handling, and `docs/07`'s arithmetic record land.

**What these three gates cannot see:** whether `cmd/scd/code.go`'s `streamTask` actually uses the
cancellable request context it already has (`r.Context()`, via the verb handler) rather than some
detached context when it calls `loop.Run` — these three gates construct and cancel their OWN context
directly against `services/inference`, one layer below the verb; they do not drive a real HTTP SSE
connection through the verb and close it client-side. That seam is already covered structurally (the
verb handler's own request context is what Go's `net/http` hands every handler, and nothing in
`cmd/scd/code.go` is observed to replace it with `context.Background()` — read directly, not assumed),
but no gate in this file or `gates/L3.9` exercises it as a live SSE disconnect end to end. Worth a fresh
unit if a future round finds that seam broken; not filed here since nothing measured suggests it is.

### D-16 — the Code-bound Turn: native `tools`, no `response_format`, and a round-tripped tool call (`D-C7`'s own ruling, `24CODE-P46`)

`OPEN-FINDINGS.md`/`DECISIONS-LOG.md` `D-C7` (`24CODE-P46`, HIGH, ruled 2026-10-14 12:53, operator's
session hand): the prover measured, via an `httptest` probe on the real provider (not the gate fixture),
that `ollamaModel.Turn` sends no `tools`/`tool_choice` on ANY call, forces `claimsSchema`/`response_format`
and `systemGuide` unconditionally, and has no field to receive `message.tool_calls` — so
`agent.Step{ToolCall: ...}` is constructed nowhere outside `cmd/scd/code_gate.go`'s `//go:build gate`
fixture, and a real `code` session's `agent.Loop.Run` terminates after exactly one model turn with the
whole registered tool set unreachable. C11 (`docs/design/L3.9-L5.8-code-surface.md`) names this
requirement directly: "the loop drives the model through the provider's NATIVE tool-calling, not tools
described in prompt text" — today's `ollamaModel.Turn` is the ask/report shape (`claimsSchema`/
`systemGuide`) wearing the Code verb's clothes, read directly from `services/inference/ollama.go` before
writing anything below, same discipline D-14/D-15 used.

`D-C7`'s ruling names the fix shape and leaves the Go-level mechanism to the builder ("a distinct mode or
type on the same provider, builder's design"). This CONTRACT freezes the one new, additive entry point the
two gates below call — `services/inference` gains a SECOND constructor; `NewOllamaProvider`/`ollamaModel`
(the ask/report path, `claimsSchema`/`systemGuide`/`response_format`) are untouched, unedited, and still
drive `/v1/ask`/`/v1/report`/`/v1/compute` exactly as today:

```go
package inference

// NewOllamaCodeProvider builds a Code-bound model provider: the registered tool set is bound at
// CONSTRUCTION (never computed per call, never mutated after), so every Turn the resulting Model drives
// sends that set as the engine's native tool-calling input and never sends response_format/claimsSchema/
// systemGuide — the ask/report path's shape and this path's shape are mutually exclusive on every single
// request, never a flag that happens to be off. A nil or empty registry is refused: a Code-bound Turn
// with no tools to call is not the Code capability (C11), the same "narrow, not absent" door every
// constructor in this tree already uses (agent.NewLoop's nil-registry refusal, agent.NewTool's nil-handler
// refusal).
func NewOllamaCodeProvider(endpoint string, tools *agent.ToolRegistry) (agent.ModelProvider, error)
```

The resulting `agent.Model`'s `Turn` (builder's own type, unexported — the gates below drive it only
through the `agent.ModelProvider`/`agent.Model` interfaces `NewOllamaCodeProvider`/`.For` already return,
never a concrete type) carries three more obligations D-C7's ruling names and this CONTRACT does not
re-derive, only cites, since they are a different gate's property or already-shipped:

1. **The wire shape of a tool entry is Ollama's OpenAI-compatible endpoint's own documented native
   tool-calling format** (`docs/08-MODEL-BOUNDARY.md` §2's "OpenAI-compatible internal endpoint") — this is
   not the builder's choice to vary, the same way `claimsSchema`'s `response_format.json_schema` shape
   above is not: `tools: [{"type":"function","function":{"name":..., "description":..., "parameters":...}}]`,
   `tool_choice:"auto"`. G-CODEap checks the `type`/`function.name` path precisely for this reason; it does
   not check `parameters`, since a tool with no declared argument schema (`agent.Tool` carries only
   `Name()`/`Description()` today, no parameters schema) is a SEPARATE, already-named hole — `H-code-m`,
   recorded below, not gated here.
2. **D-14/D-15's fields (`max_tokens`, `num_ctx`, `reasoning_effort`, `temperature`, `seed`) stay on the
   Code-bound request unchanged** — already covered by `G-CODEak`/`G-CODEan`'s own shape-only assertions,
   which do not distinguish ask/report from Code-bound calls; not re-gated here a second time.
3. **A `tool_calls` reply becomes `agent.Step{ToolCall: &agent.ToolCall{Name, Args}}`; a `"stop"` reply
   with content becomes `Final`; `"length"` is D-14's existing Turn error; anything else is a Turn error,
   never a silent `Final`.** G-CODEaq below drives the `tool_calls`/`Final` pair end to end through a real
   `agent.Loop`; it does not separately gate every one of the four `finish_reason` branches, since
   `"length"`/`"stop"` are already `G-CODEal`'s property and apply unchanged (item 2 above).

**`H-code-m` (not gated here, recorded rather than silently skipped):** `agent.Tool` has no `parameters`
JSON-schema field, so a Code-bound `tools` entry's `function.parameters` cannot be derived from the
registry today — the builder's two honest options are an empty/permissive schema (`{"type":"object"}`,
accepting any arguments and letting each tool's own handler validate them, which `codeagent.RegisterTools`'
handlers already do) or extending `agent.Tool`/`NewTool` with a parameters field (touching `gates/L3`'s
frozen signature, a main-tree unit this tree's own addendum forbids reworking). Left to the builder's
report to name which it took and why; G-CODEap does not check `parameters` either way, per item 1 above.

### G-CODEap / G-CODEaq (D-16, `D-C7`, `24CODE-P46`)

*One new file, `g_code_ap_aq_test.go`, same package (`code`) and same deliberate, named exception to this
file's Scope section D-14/D-15 already established: a scripted `/chat/completions` fake, no live model, no
real jail, no `livegate` tag — these gate the PROVIDER's wire behaviour, not the loop's scripted-fixture
behaviour `g_code_test.go` already covers ("the existing `code_gate.go` scripted-fixture gates stay as
they are — they gate the loop, this gates the provider," `D-C7`'s own words).*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEap** | a Code-bound `Turn` request body carries a `tools` array whose entries (`type:"function"`, `function.name`) name EXACTLY the registered tool set (no fewer, no more, no renamed/misspelled entry) and carries NO `response_format` key at all | `24CODE-P46`: today's single `Turn` sends no `tools` field on any call and unconditionally forces `response_format`/`claimsSchema` — the engine is never told it may call a tool, by the one channel (native tool-calling) C11 names as a requirement, not an option, for gpt-oss's own published coding scores to reproduce |
| **G-CODEaq** | given a first reply whose `finish_reason` is `"tool_calls"` naming a registered tool, driving the REAL `agent.Loop` (not a scripted fixture) over the Code-bound model: the registered tool is actually invoked (through the registry, never bypassed) with the engine-supplied arguments intact, and the SECOND request's messages carry an entry with OpenAI role `"tool"` whose content is the tool's own result | `24CODE-P46`: today's `Turn` has no field to receive `message.tool_calls` at all, so a real engine's tool-call reply is either dropped (if `content` happens to be empty, no `Final` and no `ToolCall` — `agent.Loop.Run`'s own "neither a final nor a tool call" error) or — worse — misread as the model's finished answer if `content` is non-empty prose alongside the tool-call fields, ending the session after exactly one turn with the entire registered tool set never reached, which is C11/C4's whole agent capability not existing live |

Verified directly against the real, current `services/inference/ollama.go` and `services/agent/loop.go`
(before writing the CONTRACT text above, not after): `grep -n "NewOllamaCodeProvider" services/inference/*.go`
→ no match. `go build ./...` with the new gate file added fails to compile
(`services/inference.NewOllamaCodeProvider undefined`) — the correct starting RED this CONTRACT's own
discipline requires for a unit whose implementation does not exist yet (same shape `gates/L3.9`'s r1/r3
CONTRACTs used for `services/codeagent` before that package existed at all): a signature drift or an
absent implementation is a compile failure, not a passing assertion, and `gates/README.md`'s "a 404 is the
correct starting RED" is this file's own precedent for exactly this state.

```
CGO_ENABLED=1 go vet -tags gate ./gates/code/...
  gates/code/g_code_ap_aq_test.go:NN:NN: undefined: inference.NewOllamaCodeProvider
  Correct starting RED — D-16 names a function that does not exist yet.
```

No mutants written this round — nothing built yet to mutate (the same reasoning every first-round
amendment in this file uses). Acceptance-round work once the builder lands `NewOllamaCodeProvider`,
wires it into `cmd/scd/code_prod.go`/`code.go` in place of (or alongside) `NewOllamaProvider` for the
Code verb's own session construction, and the prover falsifies.

**What these two gates cannot see:** whether `cmd/scd/code.go`'s real wiring actually CALLS
`NewOllamaCodeProvider` for the live Code verb rather than leaving it a dead, gate-only entry point — that
is a wiring check (does `code_prod.go` construct the Code-bound provider, not the ask/report one, for
`codeEngine.provider`), not a request-shape check, and belongs to the acceptance round's own verification
once the builder reports the wiring, the same way G-CODEt/G-CODEu's own "What these five gates CANNOT
see" section already separates shape-gates from wiring-verification. Also not seen: parallel tool calls
(C11/the loop's own `Step` carries exactly one `ToolCall`, never a slice, so this is out of scope by the
existing `agent.Step` shape, not a gap in these two gates) and the LIVE acceptance `D-C7`'s own ruling
names ("the hand's one LIVE session... must show at least one real tool call from gpt-oss:20b landing a
real edit") — no gate can give that; it stays the hand's, per the ruling's own clause (6).

---

### D-17 — real per-tool schemas, tool errors become turns not deaths, and `confine`'s empty-path refusal (`D-C9`'s own ruling, `24CODE-P47`)

**Numbering note, named per this file's own "collision blocks nothing" precedent (docs/07-APP-API.md's
own `D-C6`/`D-15` collision note):** `D-C8`'s ruling text (`ops/conductor/DECISIONS-LOG.md`) already
names its own restated docs/07 row "D-17," written before this round. `D-C9` precedes `D-C8` in this
tree's binding order ("`D-C8` ... comes AFTER it"), so this section claims `D-17` as the next number
actually added to THIS file; when `D-C8` is gated next, its own CONTRACT section becomes `D-18`,
correcting the ruling text's forward reference, same as the `D-C6`/`D-15` precedent — the gates
themselves assert only field shape, never the label, so the collision blocks nothing.

`OPEN-FINDINGS.md`/`DECISIONS-LOG.md` `D-C9` (`24CODE-P47`, HIGH, ruled 2026-10-14 15:20, operator's
session hand): the prover measured, against the resident `gpt-oss:20b` driving D-14/D-15's exact wire,
that `H-code-m`'s universal `{"type":"object"}` tool schema (`services/inference/ollama_code.go`,
`codeToolFunction.Parameters`, D-16) either burns the whole 16384-token output budget with no call
emitted at all, or yields `read` called with `arguments:"{}"` — which `confine(m.root, "")`
(`services/codeagent/codeagent.go`) resolves to the mirror ROOT itself, `os.ReadFile` then fails, and
`agent.Loop.Run` (`services/agent/loop.go`) treats that handler error as FATAL, ending the whole Code
Turn before, or without, a single usable tool call ever landing. `H-code-m`, named but deliberately left
ungated at D-16's own authoring ("G-CODEap does not check `parameters` either way"), is thereby closed
as a hole that reproduces live, not hypothetically.

D-C9's ruling, three parts, restated here as the frozen properties — read directly against the CURRENT,
unfixed state of all three files before writing anything below (same discipline D-14/D-15/D-16 used):
`ollama_code.go`'s `Parameters` field is the hardcoded literal `map[string]any{"type":"object"}}`
(confirmed, `grep -n "Parameters:" services/inference/ollama_code.go`); `loop.go:102-105` returns
`fmt.Errorf("agent: tool %q: %w", tc.Name, err)` directly on a registry `Invoke` error, with no
intervening check; `confine` (`services/codeagent/codeagent.go`) has no guard on an empty or
whitespace `ref` at all — `filepath.Join(rootReal, "")` is `rootReal` itself, `filepath.Rel` reports
`"."`, which fails neither the `".."`-prefix check nor the not-yet-existing-leaf loop (the root already
exists), so the function returns `rootReal, nil`:

1. **Real per-tool schemas.** `agent.ToolRegistry` gains the schema AS DATA (`D-C9`'s own words),
   additively — `agent.Tool`/`NewTool`/`Register`/`Names`/`Lookup`/`Invoke` (`gates/L3/CONTRACT.md`'s
   frozen signatures) are UNTOUCHED:
   ```go
   package agent

   // ToolSchema is a tool's JSON-schema `parameters` object -- raw JSON, never re-marshalled through a
   // typed struct this package would have to keep in lock-step with every tool's own, differently-
   // shaped args.
   type ToolSchema = json.RawMessage

   // RegisterWithSchema registers t exactly as Register does (the same duplicate-name and nil-handler
   // refusals), and additionally records schema, keyed by t.Name(). schema must be non-empty,
   // well-formed JSON -- narrow, not absent, the same door NewTool's own nil-handler refusal already
   // uses: a tool registered through THIS door always has a real schema to export, never H-code-m's
   // universal placeholder. Register (unchanged) stays the door for a caller that has no schema to give.
   func (r *ToolRegistry) RegisterWithSchema(t Tool, schema ToolSchema) error

   // Schema returns the JSON-schema `parameters` object recorded for name via RegisterWithSchema, and
   // whether one was recorded -- false for a name registered through plain Register, or never
   // registered at all. The caller decides what a missing schema means; this registry only reports
   // presence.
   func (r *ToolRegistry) Schema(name string) (schema ToolSchema, ok bool)
   ```
   `services/codeagent.RegisterTools` (builder's edit) calls `RegisterWithSchema` for each of the five
   tools, with the schema derived from that tool's own args struct (`services/codeagent/tools.go`):
   `list` — `{"type":"object","properties":{},"required":[]}` (no args); `read` —
   `{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`; `search` —
   `{"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}`; `edit` —
   `{"type":"object","properties":{"ops":{"type":"array","items":{"type":"object"}}},"required":["ops"]}`
   (the array's own item shape is `EditOp`'s three fields — NOT pinned by this CONTRACT's gate, see
   "What these gates cannot see" below); `run_check` —
   `{"type":"object","properties":{"check_id":{"type":"string"},"script":{"type":"string"}},"required":["check_id"]}`
   (`script` names the target; `RunCheck`'s own signature makes only `id` mandatory — **RECONCILED
   2026-10-15, round 79's own D-24/G-CODEbe: `script` joins `required` too, since every one of the
   three checks needs it and there is no case where it is optional; see the reconciliation note under
   "What G-CODEat/au/av cannot see" below for the full reasoning and the mechanical fix**). `inference.
   NewOllamaCodeProvider` (builder's edit, additive to its own existing body) reads `tools.Schema(name)`
   for every registered name and sets `codeToolFunction.Parameters` to that raw schema, and REFUSES
   CONSTRUCTION if any registered tool reports `ok==false` — a Code-bound Turn with an unschemed tool
   would silently re-ship H-code-m's placeholder, which is the exact hole this ruling closes; refusing
   at construction is the same "narrow, not absent" door the nil/empty-registry refusals already use in
   this same function.

2. **Tool errors are turns, not deaths.** `agent.Loop.Run`'s tool-dispatch branch
   (`services/agent/loop.go`, currently `result, err := l.registry.Invoke(...); if err != nil { return
   "", fmt.Errorf(...) }`) changes to: on an `Invoke` error, append `Message{Role: ToolReply, Content:
   <JSON {"error": err.Error()}>}` to the transcript and CONTINUE the step loop — never return early.
   `maxSteps` already bounds the loop (`NewLoop`'s own refusal of a non-positive bound), so a tool that
   errors every single time still terminates honestly, the same bounded-incomplete shape C11 already
   names for an exhausted loop. This is a SHARED file (`cmd/scd/compute.go` also drives `agent.Loop`) —
   the change is a strict widening (a path that used to be fatal is now recoverable; nothing that was
   recoverable becomes fatal), and no gate in `gates/L3/l31` or `gates/compute` asserts a tool error
   must end the loop — confirmed directly, not assumed: `grep -n "NewTool(" gates/L3/l31/*.go` finds
   exactly two scripted handlers (`"transform"`, `"noop"`), both unconditionally returning a `nil` error
   on every call; `grep -rn "NewTool(" gates/compute/*.go` finds none at all — that unit's gate tests
   construct no tool through this door, so there is no existing assertion about a tool handler's error
   path to rot either way. This is new ground, not a rot risk against an existing frozen property.

3. **Empty is a refusal.** `confine` (`services/codeagent/codeagent.go`) gains, as its first check
   (before the existing `filepath.Join`/`filepath.Rel` logic): a `ref` that is empty or, after
   `strings.TrimSpace`, empty, is refused with an error containing the literal substring `"path
   required"` — never joined against `rootReal`, never resolved to the root. This is NOT a frozen
   `gates/L3.9` signature change (`confine` is an unexported package helper; `gates/L3.9/CONTRACT.md`
   freezes `Workspace`/`NewWorkspace`/`Root`/`Resolve` only, none of which this touches) — additive
   behavior inside an existing unexported function, the same scope D-4's own read-pause lever already
   modified without touching a frozen signature.

### G-CODEat / G-CODEau / G-CODEav (D-17, `D-C9`, `24CODE-P47`)

*One new file, `g_code_at_au_av_test.go`, same package (`code`), `//go:build gate` (no `livegate` —
logic-only, the same deliberate exception D-14/D-15/D-16 already established): a real
`codeagent.RegisterTools`-built registry against a REAL Workspace/Mirror/ChangeSet (needed so the
schema and the handler error under test are the real tools' own, not a stand-in), a fake
`/chat/completions` responder (G-CODEat, reusing `apCapture`/`codeApAqProvider` from
`g_code_ap_aq_test.go`) or a scripted `agent.Model` fixture (G-CODEau), never a live model, never the
real jail — none of these three tests invokes `run_check`.*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEat** | a Code-bound `Turn` request's `tools[].function.parameters`, for every one of the five REAL registered tools, carries `properties` keys and a `required` list matching the frozen table above EXACTLY (no placeholder `{"type":"object"}`, no dropped `required`) | `H-code-m`: today every tool entry carries the SAME empty/permissive schema regardless of its own arguments, so the engine has no argument names to fill in and no signal that any argument is mandatory |
| **G-CODEau** | a scripted `agent.Model` calls the REAL `read` tool with `{}` (empty args); the loop feeds the resulting handler error back as a `role:"tool"` message carrying a non-empty `"error"` field and CONTINUES to a second scripted call (`read` with a real path), reaching a `Final` | `agent.Loop.Run` today returns the registry's error directly and never continues — the exact shape measured live: an ambiguous-schema `read` call with empty/missing arguments ends the whole Code Turn, with the entire rest of the registered tool set unreached |
| **G-CODEav** | `reg.Invoke(ctx, "read", {})` and `reg.Invoke(ctx, "read", {"path":"   "})` (whitespace-only) both fail with an error containing `"path required"` — never the OS-level directory-read failure `os.ReadFile` on the resolved ROOT would produce today | `confine(m.root, "")` resolves to the mirror root today, so an empty/whitespace path's failure comes from a confusing downstream `os.ReadFile` error on a directory (or a "no such file" error for whitespace), not from an explicit refusal naming the actual problem (the reference itself) |

Verified directly against the real, current state of all three files (before writing the table above,
not after — the greps cited in this section's own opening paragraph). Ran the new file against this
unfixed state:

```
CGO_ENABLED=1 go test -tags gate -count=1 -run \
  'TestGCodeat_ToolsCarryRealSchemasMatchingTheFrozenTable$|TestGCodeau_ToolHandlerErrorBecomesATurnNotADeath$|TestGCodeav_EmptyOrWhitespacePathIsRefusedNeverResolvesToRoot$' \
  -v ./gates/code/...

--- FAIL: TestGCodeat_ToolsCarryRealSchemasMatchingTheFrozenTable
    tool "edit" parameters.properties keys are [], want exactly [ops] -- a placeholder
    {"type":"object"} schema (H-code-m) gives the engine no argument names to fill in
--- FAIL: TestGCodeau_ToolHandlerErrorBecomesATurnNotADeath
    loop.Run returned an error instead of completing: agent: tool "read": codeagent: read: read
    .../002: is a directory
--- FAIL: TestGCodeav_EmptyOrWhitespacePathIsRefusedNeverResolvesToRoot/empty
    read({}) failed with ".../002: is a directory", which does not contain "path required"
--- FAIL: TestGCodeav_EmptyOrWhitespacePathIsRefusedNeverResolvesToRoot/whitespace
    read({"path":"   "}) failed with "open .../002/   : no such file or directory", which does not
    contain "path required"
FAIL
```

— the correct starting RED (`gates/README.md`), reached WITHOUT any compile failure (unlike D-16's own
starting RED, which named a function that did not exist yet): every call these three tests make already
compiles cleanly today — only the FIELDS/BEHAVIOR produced are wrong, the same non-compile-failure
starting-RED shape G-CODEan/ao's own precedent already established for a shape-only amendment. No
mutants written this round — nothing built yet to mutate (the same reasoning every first-round amendment
in this file uses).

Confirmed no rot: `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/code/...` (the FULL non-`livegate`
suite, this new file plus `g_code_ak_al_am_test.go`/`g_code_an_ao_test.go`/`g_code_ap_aq_test.go`/
`g_code_sweep_test.go`) — 8 pre-existing subtests PASS (unchanged), exactly these 3 new ones FAIL as
shown above. `gofmt -l gates/code/g_code_at_au_av_test.go` clean. `CGO_ENABLED=1 go vet -tags gate
./gates/code/...` clean.

### What G-CODEat/au/av cannot see

- **The `edit` tool's nested `ops[]` item schema** (each `EditOp`'s own `op`/`path`/`data` fields and
  `op`'s closed enum) — the frozen table only pins `edit`'s TOP-LEVEL `properties`/`required`
  (`{"ops": {...}}`/`["ops"]`); a correct top-level shape wrapping an item schema that is itself still
  the placeholder, or that omits `op`'s enum, passes this gate. Named as a hole, not silently assumed —
  `codeagent.EditOp`'s own fields are frozen elsewhere (`gates/L3.9` C6), so a future amendment gating
  the nested shape would be restating that unit's own frozen type, not a new property.
- **`run_check`'s `script` argument's own requiredness** — the frozen table marks only `check_id`
  required, matching `RunCheck`'s own signature; whether the real handler behaves sanely when `script`
  is empty/omitted is not probed by any gate in this amendment.
  **RECONCILED 2026-10-15 (round 79, builder b76's own report): D-24's Property 1 (`G-CODEbe`,
  `gates/code/g_code_be_bf_test.go`) requires `"script"` to be in `run_check`'s wire-rendered `required`
  array — the exact gap this bullet named as unprobed, now probed and frozen the other way, by a LATER
  amendment that reads the finding's own measured trace (the model sending inline source because
  nothing told it `script` was mandatory AND a path). This created a direct, mutually-exclusive conflict
  with `G-CODEat`'s frozen table above, which pinned `required: ["check_id"]` exactly — not "at least."
  `G-CODEat`'s row is corrected here, in place, to `required: ["check_id", "script"]` (the `g_code_at_
  au_av_test.go` map updated to match) rather than weakening `G-CODEbe`: the precedent is the SAME one
  this amendment's own D-24 CONTRACT text already cites for `edit` — "`G-CODEba`'s own second-measurement
  widening" — a frozen table amended forward when a later, more specific measurement supersedes an
  earlier "only the minimum" reading, never the newer, named defect's own gate weakened to fit the older
  table. Verified: widening the map to add `"script"` to `run_check`'s `required` is the ONLY line
  changed; `properties` and all four other tools' entries are untouched, and `G-CODEat` goes green again
  alongside `G-CODEbe` (same run, `gates/code` full suite, see `REVIEW-CODE-r80.md`).**
- **Whether the fix to `agent.Loop.Run` (item 2) changes `cmd/scd/compute.go`'s own live behavior in a
  way `gates/compute` would care about** — confirmed no EXISTING gate asserts the old fatal behavior (so
  nothing rots), but no gate in THIS amendment exercises Compute's own tool set through the widened loop
  either; that is `gates/compute`'s unit, not this one's, to gate if it ever wants to assert something
  about its own tool-error handling.
- **A live model's actual compliance with the schema** (whether `gpt-oss:20b` fills `path`/`query`/etc.
  correctly given the real schema) — LIVE, the hand's own pre-flight/`Q-CODE-EVAL`'s, per `D-C9`'s
  ruling clause (5): "the hand's LIVE session... must show a real multi-turn exchange... against
  gpt-oss:20b."
- **A second, independently-wrong handler error** (e.g. `edit` or `search` failing) is not scripted here
  — G-CODEau exercises exactly one tool, `read`, the same single-tool-suffices argument
  `G-L39-C4b`'s own precedent already uses for "an error reaches the loop," because the property under
  test is the LOOP's generic dispatch branch, not per-tool error behavior (already `gates/L3.9`'s own
  scope).

---

## Amendment (round 32/r66) — `D-C8`'s ruling (`24CODE-P41`) on the prover's pass fifteen

*Written against the CURRENT, unfixed `cmd/scd/main.go`/`cmd/scd/code.go` — `endSessionForZeroize` hands
`actMu` back HELD (round 23/D-13's own accepted span, line `cmd/scd/code.go:784`), and `shredEffect`
(`cmd/scd/main.go:1043`) defers its release past the ENTIRE `cryptoshred.Shred(shredHalves...)` call —
every half, not only the code-mirror one. `openWorkspace` has no concept of a zeroize in progress at all
beyond whatever `actMu` happens to be doing.*

### D-18 — the zeroize-in-progress flag, and `actMu`'s narrowed span (`D-C8`'s own ruling, `24CODE-P41`)

**Numbering note:** `D-17` (this file, Amendment round 30) already claimed the number `D-C8`'s own ruling
text used for itself — the same "collision blocks nothing" precedent `D-17`'s own numbering note
recorded (`docs/07-APP-API.md`'s `D-C6`/`D-15` collision, repeated here one ruling later). This section is
`D-18`, the next number actually added to this file.

`OPEN-FINDINGS.md`/`DECISIONS-LOG.md` `D-C8` (`24CODE-P41`, MED, ruled 2026-10-14 15:20, operator's
session hand, on the prover's pass fifteen): round 23's own acceptance measured `Destroy`+`Gone`'s wall
time against `bootSealedCodeFixture`'s EMPTY sealed store, staging dir and compute root, and found it
sub-second — but the widened span `D-13` actually ships holds `actMu` across the SEALED, STAGING and
COMPUTE halves too (`shredEffect`'s `defer unlockActMu()` wraps the whole `cryptoshred.Shred` call, and
those three halves run BEFORE the code-mirror one in `shredHalves`' own order), and the prover measured
those halves, over REAL durable-disk corpora, at ~0.6s/GiB — so every `/v1/code/apply`/`revert`/
`workspace`/`close` call (and any task mid-turn waiting per `G-CODEag`) now blocks for the FULL zeroize
duration on any appliance that has actually ingested a corpus or run COMPUTE, where before `24CODE-P37`
it blocked only for `endSessionForZeroize`'s own small bounded body.

`D-C8`'s ruling, restated here as the frozen properties — read directly against the files above before
writing anything below, same discipline every amendment in this file uses:

1. **`actMu` is held ONLY around the code-mirror half's own `Destroy` AND `Gone`** — the same per-half
   wrapping `D-13` already applies to `Gone` (the pause lever's own placement), now applied to `Destroy`
   too (acquire `actMu` immediately before the code-mirror half's `Destroy` runs; release it immediately
   after its `Gone` returns). `actMu` is NOT held before this point (across `keyHalves`, `sealed`,
   `staging`, `compute`) and NOT held after this point returns. Builder's exact internal decomposition
   (what replaces `endSessionForZeroize`'s "hand back held" return, what wraps the code-mirror half's
   `Destroy`) is the builder's own choice; this CONTRACT pins the OBSERVABLE span, not the method names.

2. **The gap the narrowing opens is real, and the ruling's own fix for it is a FLAG, not a second lock.**
   During the sealed/staging/compute halves, with `actMu` released, a concurrent `POST /v1/code/workspace`
   would otherwise succeed and register a fresh session under `codeRoot()` — a root the code-mirror half
   (still to come) then shreds seconds later, the same "confusing survivor" shape `24CODE-P36` named,
   reached by a different route. So: `codeEngine` gains a new field, `zeroizing bool`, guarded by `actMu`
   the same way every other flag in this file's own family (`checkRunning`, `taskCheckRunning`) is. It is
   set `true` (under a brief `actMu` hold) BEFORE `endSessionForZeroize`'s own teardown runs, and cleared
   (under another brief `actMu` hold) AFTER `cryptoshred.Shred(shredHalves...)` has fully returned —
   success or failure, via a `defer`, so a half that fails never leaves the flag stuck `true`. This spans
   the WHOLE shred (all six halves), independent of where `actMu` itself is or is not held — the flag, not
   the lock, is what makes the earlier halves safe to leave unlocked.

3. **`openWorkspace` refuses on the flag, immediately, before anything else.** The check is the FIRST
   thing `openWorkspace` does once it is granted `actMu` (before the `checkRunning`/`taskCheckRunning`
   logic that follows it today, `cmd/scd/code.go:622-653`): `if e.zeroizing { e.actMu.Unlock(); return
   wireCodeWorkspace{}, errCodeZeroizing }`. New sentinel error, same family as `errCodeCheckRunning`/
   `errCodeSessionMismatch` (`cmd/scd/code.go:1181-1193`): `errCodeZeroizing = errors.New("code: an
   operator zeroize is in progress — the code root is being destroyed")`. New HTTP refusal, same
   `{error, refusal}` shape every other one in this file uses (`writeCodeCheckRunningRefusal`'s own
   pattern): `writeCodeZeroizingRefusal` answers `503` (not `409` — this is not a "retry once the other
   actor finishes," it is "this session is already gone and will not come back") with
   `{error: errCodeZeroizing.Error(), refusal: "zeroize-in-progress"}`. Wired into
   `handleCodeWorkspace`'s existing `errors.Is` switch, alongside `errCodeCheckRunning`. `docs/07`'s
   `POST /v1/code/workspace` row gains this refusal (this amendment, done inline above).

4. **`apply`/`revert`/`close` need nothing new.** `endSessionForZeroize` has already ended the session by
   the time any other half runs, so all three already refuse on no-open-session exactly as today — the
   ruling's own point: "the lock is replaced by a flag" costs one bool and one check, not a second flag
   threaded through every actor.

5. **`G-CODEaj` (`D-13`) is UNCHANGED and UNTOUCHED.** Its own pause lever still fires at the same place
   (after the code-mirror half's `Destroy`, before its `Gone`), `actMu` is still held there exactly as it
   is today — narrowing the span to "only the code-mirror half" does not move or weaken anything
   `G-CODEaj` already asserts; it only removes the span's coverage of the THREE halves before it. Nothing
   in this amendment reopens or re-verifies `G-CODEaj`.

### A sixth lever, for `G-CODEar` only — `zeroizeStagingPause func()`

The same gate-composition-pause family D-9/D-11/D-12/D-13 already use (a fifth member was D-13 itself),
needed because `G-CODEar` must prove the refusal comes from the FLAG rather than incidentally from
`actMu` still being held somewhere during the STAGING half — a deterministic window, not a timing
guess, is the only way to make that claim mechanically reliable. Wired the same way D-13's own lever is:
called from inside `main.go`'s zeroize composition, wrapping `knowledge.StagingHalf(*provisionStagingDir)`
`.Gone` (ONLY when `s.codeAgent != nil`, the same nil-check D-13's own wrap uses, and ONLY when
`*provisionStagingDir != ""` — i.e. exactly where that half is already conditionally appended), at the
identical relative placement D-13 uses for the code-mirror half: after that half's own `Destroy()` has
returned, before its `Gone()` walk runs. Production composition: no-op (`code_prod.go`). Gate composition
(`code_gate.go`): a real lever, the identical ARM/PAUSED/RESUME shape, with its OWN sentinel names so it
can never collide with or perturb D-13's own (every other zeroize subtest in this file, including
`G-CODEar` itself when unarmed, must never pause on this): `codeZeroizeStagingArmSentinel`
(`"code-gate-zeroize-staging-arm"`), `codeZeroizeStagingPausedSentinel`
(`"code-gate-zeroize-staging-paused"`), `codeZeroizeStagingResumeSentinel`
(`"code-gate-zeroize-staging-resume"`), bounded at ten seconds like every sibling lever in this file. **No
lever exists yet** (same "name it here, the builder wires it, the gate drives it" precedent every prior
first-round lever amendment in this file records).

`G-CODEas` needs NO new lever — the ruling's own deliberate second proof technique, a REAL measurement
rather than a synthetic pause, matching the prover's own methodology directly: `ComputeHalf` is
UNCONDITIONAL (always present, no flag to configure), so a fixture that pads the real compute root with a
large file and fires a real zeroize, then fires a concurrent `openWorkspace` and TIMES it, needs nothing
invented — only real bytes and a clock.

### G-CODEar (D-18, 24CODE-P41)

*A SEPARATE `Test` function (`TestGCodeArZeroize`), the same real-binary `bootSealedCodeFixture`-family
boot every zeroize test in this file uses, extended with `--provision-staging-dir` (a new boot helper,
`bootSealedCodeFixtureWithStaging`, a deliberately separate function body rather than a shared refactor of
`bootSealedCodeFixture` — zero risk to the five already-accepted, frozen gates that call it).*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEar** | a valid zeroize grant pauses at the new staging-half lever (`actMu` NOT held at this instant, by design); a CONCURRENT `POST /v1/code/workspace` naming a fresh folder, fired while paused, answers `503 {error, refusal:"zeroize-in-progress"}` — not a hang, not a `200` — within the same few-hundred-millisecond order `G-CODEaf`'s own immediate refusals answer in; resuming lets the shred finish and zeroize answer `200 {"zeroized":true}` | `24CODE-P41`: with `actMu` narrowed off the staging half but NO flag check, nothing stops a concurrent registration from succeeding while the staging corpus is mid-shred — the exact "confusing survivor" shape `24CODE-P36` named, reached through the staging half instead of the code-mirror one |

Verified RED against the real, unfixed `cmd/scd/main.go` (no staging-half pause hook exists at all — the
documented "sentinel never appears" shape every first-round lever amendment in this file uses, not a
hang): `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeArZeroize$' -v
./gates/code/...` — `GCODEar_openworkspace_refused_mid_staging_shred_by_flag_not_lock` FAILS at
`waitForZeroizeStagingPauseSentinel`'s own 10s bound ("D-18's zeroize-staging-pause lever never paused (or
does not exist yet)") — the refusal assertion itself never reached, the correct starting RED. Re-ran
`TestCodeZeroize$|TestGCodeagZeroize$|TestGCodeajZeroize$` separately (confirmed unaffected, no rot — a
new, additive boot helper and a new, additive sentinel family, neither touches any existing one).
`gofmt -l gates/code/g_code_test.go` clean, `CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...`
clean. No mutants written this round — nothing built yet to mutate (the same reasoning every first-round
amendment in this file uses).

### G-CODEas (D-18, 24CODE-P41)

*A SEPARATE `Test` function (`TestGCodeAsZeroize`), the plain `bootSealedCodeFixture` boot (no staging
flag needed — `ComputeHalf` is unconditional). A SPARSE file (`os.Truncate`, no real bytes written at
creation — the shred's own `overwriteInWindows`, `services/knowledge/seal_db.go`, reads the file's
logical size via `Stat` and overwrites the FULL length regardless of what was actually allocated, so the
fixture costs nothing to create but the shred still pays the full cost) padded under the compute root
before firing zeroize. The ruling names 256 MiB as a floor ("≥ 256 MiB, so the old span would be
measurably slow"); a DIRECT measurement on the authoring box at that size answered in 214.7ms — only
14ms over the 200ms bound, too thin a margin to trust against ordinary disk-speed variance (the opposite
failure this gate must avoid: a false GREEN on a faster run, at the very state it must start RED against).
1 GiB is used instead — measured 1.247s on the same box, comfortable margin on BOTH sides: solidly over
200ms today (unfixed), and once the fix lands the flag check is O(1) regardless of half size, so the
fixed state still answers in single-digit milliseconds. A fixed 50ms stagger between firing the zeroize
request (async) and firing the workspace request (synchronous, timed) is NOT a lever — it is the same
bounded-nondeterminism this file already accepts elsewhere (`docs/03`'s own posture on real-clock races)
for "request A's handler has certainly begun running before request B is sent," chosen because the two
requests have no synchronization point of their own and could otherwise race at the TCP accept layer;
50ms is negligible next to the ~1.2s the padded half itself costs, so it does not narrow the window being
measured.*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEas** | a zeroize is fired over a REAL ~1 GiB compute-root artefact; ~50ms later, `POST /v1/code/workspace` is fired and its OWN wall-clock answer time is measured: it must answer `503 {error, refusal:"zeroize-in-progress"}` in UNDER 200ms — far less than the real shred's own measured cost for this corpus size — proving the call never waited on `actMu` for the compute half at all; the zeroize itself must still separately complete `200 {"zeroized":true}` once its own (unpaused, real) shred finishes | `24CODE-P41`: round 23's own acceptance measured this half's cost against an EMPTY fixture and found it free; against a REAL corpus it is not, and a caller still serialized behind the old (unfixed) whole-span lock would wait for the padded half's actual completion, not answer in well under 200ms |

Verified RED against the real, unfixed `cmd/scd/main.go` (today's `shredEffect` holds `actMu` across the
WHOLE `cryptoshred.Shred` call, round 23/D-13's own accepted span — there is no `zeroizing` flag and no
narrowing at all yet): `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeAsZeroize$' -v
./gates/code/...` (4.90s) — `TestGCodeAsZeroize` FAILS on the 200ms bound: "POST /v1/code/workspace,
fired ~50ms after a zeroize over a 1073741824-byte padded compute half, took 1.247373167s to answer
(status 200), want under 200ms" — the concurrent call blocks on `actMu` for as long as the padded compute
half's own real shred takes, a measured wait, not a hang (`actMu` is eventually released once the whole
`Shred` call returns and the call then answers, late and `200`, never `503`, since no refusal exists yet
either). Re-ran `TestCodeZeroize$|TestGCodeagZeroize$|TestGCodeajZeroize$|TestGCodeArZeroize$`
separately (confirmed unaffected, no rot). `gofmt -l gates/code/g_code_test.go` clean,
`CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...` clean. No mutants written this round —
nothing built yet to mutate.

### What G-CODEar/G-CODEas cannot see

- **A symmetric lever for the SEALED-store half specifically** — `G-CODEar` proves the flag governs the
  STAGING half; `G-CODEas` proves it (by timing) for the COMPUTE half; neither drives a deterministic
  pause inside the SEALED half (`sealed.ShredHalf()`, first in `shredHalves`' own order). The ruling's own
  reach statement does not single out the sealed half separately, and `bootSealedCodeFixture`'s sealed
  store is never populated with content large enough to make its own shred slow — a fresh finding, not
  assumed covered by inference from the other two.
- **Whether the code-mirror half's OWN `Destroy` (not just its `Gone`) is correctly brought under the
  widened-to-Destroy-too lock** — `G-CODEaj` (D-13, unchanged) only ever asserted the state AFTER
  `Destroy` had already run (its own pause fires between `Destroy` and `Gone`); neither it nor this
  amendment's two new gates observes whether `actMu` is ALSO held during `Destroy` itself (the builder's
  own obligation 1 above), since no lever in this file pauses BEFORE the code-mirror half's `Destroy`
  runs. A regression here (e.g. `Destroy` running unlocked, `Gone` locked) would not go red on any gate in
  this file today.
- **A second concurrent caller during the SAME paused window** (two simultaneous `openWorkspace` calls, or
  one `openWorkspace` racing one `closeSession`, while `zeroizing` is true) — both gates here drive exactly
  one concurrent call each; `G-CODEz`'s own in-flight-flag precedent (Amendment round 11) is the nearest
  analogue for a "two concurrent callers, one flag" shape, not reused here because the ruling's own named
  gap is singular ("a concurrent `POST /v1/code/workspace`").
- **The 200ms bound's own margin under load** — `G-CODEas`'s bound is sized against this box's own
  measured disk throughput (the prover's table); a box whose disk is dramatically slower (or faster) could
  shift the 1.247s measurement without invalidating the PROPERTY (never wait on the lock), making the bound
  occasionally too tight rather than the fix wrong — named here as a known flakiness vector, not silently
  hidden. (256 MiB was tried first and rejected for the OPPOSITE reason: 214.7ms, too close to 200ms to
  trust — recorded in `G-CODEas`'s own doc comment.)

---

## Amendment (round 33/r67) — `D-C10`'s ruling (`24CODE-P48`) on the prover's pass eighteen

*Written against the CURRENT, unfixed `services/codeagent/tools.go` — `toolSchema["edit"]`'s `items` is
still the bare `{"type":"object"}` placeholder D-17's own section named as a hole ("What G-CODEat/au/av
cannot see"), and `editHandler`'s `EditOp.Data` is a plain `string`, so `encoding/json` makes an absent
`data` key and an explicitly empty one the same zero value — confirmed directly,
`grep -n "toolSchema\|Data string\|func editHandler" services/codeagent/tools.go`, before writing
anything below.*

### D-19 — the frozen nested `ops[]` item schema, and the `data`-presence check (`D-C10`'s own ruling, `24CODE-P48`)

`OPEN-FINDINGS.md`/`DECISIONS-LOG.md` `D-C10` (`24CODE-P48`, HIGH, ruled 2026-10-14 17:52, operator's
session hand): the prover measured, against the real, unmodified `services/codeagent` package, that
`edit` with `{"ops":[{"op":"modify","path":"existing.txt"}]}` (no `data` key at all) writes the real,
pre-seeded file to ZERO bytes, `err == nil`, `ToolEvent{Outcome:"ok"}` — no refusal anywhere. D-17's own
section (above) named the nested item schema as a disclosed-but-unmeasured gap; this ruling measures
what that gap actually does and closes it, two parts:

1. **Frozen nested item schema.** `toolSchema["edit"]`'s `items` becomes:
   ```json
   {"type":"object","properties":{"op":{"type":"string","enum":["create","modify","delete"]},"path":{"type":"string"},"data":{"type":"string"}},"required":["op","path"]}
   ```
   joining the frozen table in D-17's own section — `data` is deliberately ABSENT from this `required`
   list: JSON Schema cannot express "required only for `create`/`modify`, ignored for `delete`," so the
   schema states the unconditional half (`op`, `path`) and an added, non-empty `description` on the
   `items` object states the conditional half in prose (what no schema keyword can carry), per the
   ruling's own words — "the description stating that `create`/`modify` REQUIRE `data`."
2. **Presence check in the handler.** `EditOp.Data` becomes a type that can distinguish absent from
   empty (a `*string`, or the handler probes the raw per-op JSON) — builder's own decomposition, not
   pinned by this CONTRACT beyond the OBSERVABLE effect: a `create`/`modify` op whose raw `data` key is
   ABSENT is refused as a tool error naming the field, and the WHOLE call applies nothing (all-or-nothing
   per call — a well-formed op earlier or later in the SAME `ops[]` array must not land either, the exact
   mutant the ruling itself names: "apply the other ops in the same call"). An explicitly present empty
   string (`"data":""`) is honoured as an intentional truncation, unchanged from today. `delete` ignores
   `data` either way, unchanged. An unknown `op` value stays refused exactly as it is today — this ruling
   does not touch that path.

### G-CODEaw / G-CODEax (D-19, `D-C10`, `24CODE-P48`)

*One new file, `g_code_aw_ax_test.go`, same package (`code`), `//go:build gate` (no `livegate` —
logic-only, the same deliberate exception this package's every prior shape/behavior amendment already
established): G-CODEaw reuses `apCapture`/`codeApAqProvider` (`g_code_ap_aq_test.go`) to read the real
wire schema, the same technique `G-CODEat` already established, narrowed to `edit`'s nested item shape
`G-CODEat` explicitly left unpinned. G-CODEax reuses `atauavNoRunRunner`/`atauavNoRunLimits`
(`g_code_at_au_av_test.go`) against a fresh real `Workspace`+`Mirror`+`ChangeSet` seeded with one known
file, and observes the EFFECT via `os.ReadFile` on the Mirror's own root (`Mirror.Root()`, exported) —
never a string match on the handler's error text alone, and never through the `read` TOOL, whose result
is wrapped in `guard.Spotlight`'s `UNTRUSTED` fence, a presentation concern this gate has no business
asserting against.*

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEaw** | the Code-bound `Turn` request's `edit` tool parameters, specifically `properties.ops.items`, carries `properties` keys `{op,path,data}`, `required:[op,path]` (item level), and `op`'s `enum` is exactly `{create,modify,delete}` — never the bare `{"type":"object"}` placeholder with no properties at all | D-17's own named hole: "a correct top-level shape wrapping an item schema that is itself still the placeholder... passes this gate" — now measured, not merely disclosed |
| **G-CODEax** | a `modify` (or `create`) op whose raw `data` key is ABSENT fails `reg.Invoke` with an error naming `"data"`; the target file's bytes (read directly off the Mirror's own root, never through the `read` tool's `guard.Spotlight`-wrapped result) are UNCHANGED; the `ChangeSet` notes nothing for that path; a call mixing one well-formed op with one missing-data op fails IN FULL, with NEITHER op's effect landing; an explicitly present empty-string `data` still truncates and is still noted; an unknown `op` value stays refused exactly as today | `24CODE-P48`: `editHandler` calls `m.WriteFile(op.Path, []byte(op.Data))` unconditionally for `create`/`modify`, so an absent `data` key silently becomes an empty-file write, no error, no refusal, the `ChangeSet` records it as an ordinary `modify` |

Verified directly against the real, current state of `services/codeagent/tools.go` (before writing the
table above, not after):

```
CGO_ENABLED=1 go test -tags gate -count=1 -run \
  'TestGCodeaw_EditNestedOpsItemSchemaIsFrozen$|TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied$' \
  -v ./gates/code/...

--- FAIL: TestGCodeaw_EditNestedOpsItemSchemaIsFrozen
    ops.items.properties keys are [], want exactly [data op path]
--- FAIL: TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied
    --- FAIL: .../modify_without_data_key
        a modify op with no "data" key SUCCEEDED
    --- FAIL: .../create_without_data_key
        a create op with no "data" key SUCCEEDED
    --- PASS: .../explicit_empty_string_still_truncates
    --- FAIL: .../all_or_nothing_across_ops_in_one_call
        a call mixing one well-formed op with one missing-data op SUCCEEDED
    --- PASS: .../unknown_op_still_refused_data_irrelevant
FAIL
```

— the correct starting RED: every call in this file already compiles today (no signature drift); the
TWO subtests that assert already-correct, UNCHANGED behavior (`explicit_empty_string_still_truncates`,
`unknown_op_still_refused_data_irrelevant`) already PASS, confirming they are not accidentally green for
the wrong reason — only the genuinely new presence-check behavior is red, same discipline D-17's own
non-compile-failure starting RED established.

Confirmed no rot: `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/code/...` (the full non-`livegate`
suite, this new file plus every prior one) — the 11 pre-existing subtests (`G-CODEak`/`al`/`am`/`an`/
`ao`/`ap`/`aq`/`at`/`au`/`av` and the boot-sweep gate) all PASS unchanged; exactly the two new tests fail
as shown above. `gofmt -l gates/code/g_code_aw_ax_test.go` clean. `CGO_ENABLED=1 go vet -tags gate
./gates/code/...` clean. `CGO_ENABLED=1 go build ./...` clean.

No mutants written this round — nothing built yet to mutate (the same reasoning every first-round
amendment in this file uses). Acceptance-round work once the builder's frozen schema and presence check
land.

### What G-CODEaw/ax cannot see

- **A live model's actual compliance with the new description text** — whether `gpt-oss:20b`, given the
  new item-level description, actually supplies `data` for `create`/`modify` more often than it does
  today is a LIVE question, not this deterministic gate's; named the same way D-17's own section named
  the analogous gap for its top-level schema.
- **`run_check`'s own `script`/`check_id` requiredness** — untouched by this amendment, still the same
  named-but-unprobed gap D-17's section already disclosed.
- **A THIRD op in the same call, past the first two** — G-CODEax's all-or-nothing subtest uses exactly
  two ops (one well-formed, one missing-data); it does not prove a well-formed op AFTER the bad one in a
  three-or-more-op call is equally unapplied, though the handler has no principled reason to treat
  position differently if it validates presence before applying anything.
- **Whether the presence check also closes `24CODE-P48`'s OWN `AUDIT-FINDINGS` reach statement about
  `run_check`'s similar shape** — the finding scoped `run_check`'s own requiredness out explicitly
  ("`run_check`'s own `script` requiredness still unprobed"); this amendment does not touch `run_check`
  either.

---

## Amendment (round 34/r69) — `D-C11`'s ruling (`24CODE-P50`) on the operator's hand's own `Q-CODE-EVAL` run-2 reproduction

*Written against the CURRENT, unfixed `cmd/scd/code.go` — `wrapCodeToolsForCheckID` (line 1145) copies
every tool from `inner` into `outer` with plain `outer.Register(wrapped)`, never `RegisterWithSchema`,
so every schema `codeagent.RegisterTools` attached to `inner` (D-17) is silently dropped on the way into
the registry `bindCode` actually hands to `e.codeProvider`.*

`OPEN-FINDINGS.md`/`DECISIONS-LOG.md` `D-C11` (`24CODE-P50`, HIGH, ruled 2026-10-14 19:51, operator's
session hand): booting a fresh clone exactly as `eval/code_bakeoff.py` boots it, `POST /v1/code/task`
answers **503** — `"code: cannot serve a verified code model: building the code-bound provider: inference:
tool \"edit\" is registered with no schema (via plain agent.Register, not RegisterWithSchema)"` —
on every live task, for every entrant. `inference.NewOllamaCodeProvider` (D-17) is doing exactly what it
was built to do (refuse an unschemed tool rather than re-ship `H-code-m`'s placeholder); the defect is one
layer up, in the wrapper `wrapCodeToolsForCheckID` builds to intercept `run_check` calls for `lastCheckID`
(D-5) and route them through `e.runTaskCheck` (D-10/G-CODEag) — a wrapper written and accepted (round 8,
`H-code-k`) BEFORE D-17 gave tools schemas to carry, so it never gained a schema-forwarding step and has
silently regressed every tool behind it ever since.

**Why neither existing gate saw it, named precisely (the ruling's own words): "G-CODEap/at never saw it
because they construct the provider from a `RegisterTools` registry directly, not through the handler's
wrapped one."** `G-CODEat` (D-17, above) calls `codeagent.RegisterTools` into a registry and hands THAT
registry straight to `codeApAqProvider`/`NewOllamaCodeProvider` — it never touches
`wrapCodeToolsForCheckID` at all. `G-CODEap`/`G-CODEaq` (D-16, above) use a hand-built fixture registry
for the same reason. Every gate this unit has that exercises `NewOllamaCodeProvider`'s schema handling
bypasses the one function that, in the real `/v1/code/task` handler (`cmd/scd/code.go:1629`), sits between
the schema-carrying registry and that construction call. **This amendment closes the class, not the
instance: `G-CODEay` must ride the handler path — it is RIGHT, this unit's `TestCode`/`TestCodeZeroize`
families already POST to the real `/v1/code/task` HTTP endpoint of a real, `-tags gate`-built `scd`
binary — but WRONG in one respect this amendment corrects: every existing such test leaves
`codeEngine.codeProvider` nil (`cmd/scd/code_gate.go`'s `wireCode`, line 485, sets only `provider:
codeScriptedProvider{...}`, never `codeProvider`), so `bindCode` (`cmd/scd/code.go:1517`) always falls
back to the scripted, schema-blind fixture model and `inference.NewOllamaCodeProvider` is NEVER
CONSTRUCTED by any existing `/v1/code/task` gate — the exact construction call that refuses on a dropped
schema is unreachable from the whole existing suite.**

### D-20 — the gate-build real-provider lever (`D-C11`'s own ruling, `24CODE-P50`)

A new, narrowly-scoped, additive lever in `cmd/scd/code_gate.go`'s `wireCode` (the SAME family as
`codePauseMarker`/`codeReadArmSentinel`/`codeZeroizeMarker` already in that file — gate-build-only,
`H-code-f`/D-2's own restriction applies identically: a real, `!gate` production build never compiles
this file at all, so this lever can never fire outside a test binary):

```go
// read ONLY in cmd/scd/code_gate.go's wireCode, gate-build-only.
const codeGateProviderEndpointEnv = "SC_CODE_GATE_PROVIDER_ENDPOINT"
```

When `os.Getenv(codeGateProviderEndpointEnv)` is non-empty at `wireCode` time, `s.codeAgent.codeProvider`
is set to

```go
func(tools *agent.ToolRegistry) (agent.ModelProvider, error) {
    return inference.NewOllamaCodeProvider(endpoint, tools)
}
```

— the IDENTICAL factory shape `cmd/scd/code_prod.go`'s `codeProviderFactory` already uses, `endpoint`
being the env var's value — leaving `s.codeAgent.provider` (the scripted `codeScriptedProvider`, used by
`e.bind`/`status()`, never by `bindCode`) and every other field of the gate composition completely
unchanged. When the env var is empty or absent, `wireCode` is byte-for-byte what it is today:
`codeProvider` stays nil and `bindCode` falls back to the scripted model exactly as every existing
`TestCode`/`TestCodeZeroize` subtest already depends on. **No existing gate's behavior changes either
way — this is a pure addition, reachable only when a test explicitly opts in.**

This is deliberately the LIGHTEST possible lever, not a parallel attesting-store fixture: `bindCode`'s own
code (`cmd/scd/code.go:1517`) resolves `sess` via `e.rtr.Serve(...)` — the gate's existing lightweight,
non-attesting `router.New` fixture router (`code_gate.go`'s `wireCode`, unchanged by this amendment) —
BEFORE it ever looks at `e.codeProvider`; `inference.NewOllamaCodeProvider.For` (`services/inference/
ollama_code.go:143`) only reads `s.Model.Name` and performs no disk or network verification of its own.
So the real schema-carrying construction path (`NewOllamaCodeProvider`'s own refusal, the exact thing
`D-C11` needs observed) is reachable with NO change to the gate's router, store, or sandbox fixtures —
only `codeProvider`'s factory changes, and only when the new env var asks for it.

### G-CODEay (D-20, `D-C11`, `24CODE-P50`)

*One new file, `g_code_ay_test.go`, same package (`code`), `//go:build gate && livegate` — NOT the
`//go:build gate` (no `livegate`)-only shape G-CODEap/aq/aw/ax use, because unlike those four (which
construct `NewOllamaCodeProvider` in-process from a registry built directly in the test) this gate boots
a FRESH, real `-tags gate` binary and drives it over HTTP, the same reason `TestCode`/`TestCodeZeroize`
in this package carry the identical tag. The engine behind that real boot is still a fake
`/chat/completions` responder (`apCapture`, the same deliberate, named exception D-14/D-16/D-17 already
established) — no live model, no real jail beyond what `RegisterTools` always wires, no network beyond
`httptest` — `livegate` here gates the real-binary-boot cost, not a live-model dependency.*

Boots a FRESH `-tags gate` binary (a new, minimal, non-cloning boot helper mirroring `bootSealedCodeFixture`'s
own build+exec+poll-for-`.run/address` shape, since `TestCode`'s own `bootFixtureBinary` goes through
`just run`'s own env plumbing, an extra indirection this gate does not need) with `SC_CODE_GATE_PROVIDER_ENDPOINT`
set to an `httptest.Server` (`apCapture`, already shared by `g_code_ap_aq_test.go` in this same package)
standing in for the engine. Opens a real workspace, drives one real `POST /v1/code/task`, and asserts
on BOTH halves:

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEay** | the fake engine endpoint receives EXACTLY ONE request (not zero), and that request's `tools[]` carry, for every one of the five registered tools, a non-empty `function.parameters` object naming at least the properties D-17's own frozen table requires for that tool — AND the task's SSE stream carries no `error` terminal | `24CODE-P50`: `wrapCodeToolsForCheckID` drops every tool's schema on the way from the real, schema-carrying `inner` registry into the `outer` one `bindCode` actually hands to `e.codeProvider` — so `inference.NewOllamaCodeProvider` either never gets called with a schema-bearing registry at all (zero requests reach the fake endpoint — today's committed state, since the D-20 lever does not exist yet either) or, once D-20's lever exists, refuses construction outright (a 503 translated to the stream's one `error` terminal, zero requests reaching the fake endpoint either way) |

**Both directions are the SAME observable (request count + schema shape + absence of an `error` terminal)
— deliberately one gate, not two**, because the defect's two possible manifestations (the lever absent,
or the lever present but the wrapper still drops schemas) are indistinguishable from the gate's own
vantage point and do not need to be told apart to prove the class is closed: either way, zero schema-
bearing requests reach the wire through the real handler path, and this gate's job is to prove at least
one does, correctly shaped.

**Expected RED at authoring, verified directly (not assumed) — see `REVIEW-CODE-r69.md` for the command
output:** this file introduces no new Go symbol (`SC_CODE_GATE_PROVIDER_ENDPOINT` is read as a bare env
var string, not a compile-time reference to anything D-20 adds), so it compiles today against the
CURRENT, unfixed `cmd/scd/code_gate.go` — and then fails at runtime: the boot helper sets the env var,
`wireCode` (today) ignores it entirely, `codeProvider` stays nil, `bindCode` falls back to the scripted
fixture model, the scripted three-turn script runs to `CODE_GATE_DONE` without ever dialing the fake
endpoint, and the gate's own "`want 1 captured request, got 0`" assertion fails — the correct starting RED
for a lever that does not exist yet, the same discipline `gates/README.md`'s "a 404 is the correct
starting RED" and this file's own D-16 section ("a signature drift or an absent implementation is a
compile failure, not a passing assertion") both establish, here manifesting as an observable zero-count
rather than a compile failure because D-20's lever is a runtime opt-in, not a new symbol.

No mutants written this round — nothing built yet to mutate (D-20's lever does not exist, so there is
nothing for a mutant to patch that would be distinguishable from the current, already-RED state). Builder
first lands D-20 (the lever in `cmd/scd/code_gate.go`) and the `D-C11` item (1) fix itself
(`wrapCodeToolsForCheckID` carrying schemas via `RegisterWithSchema` when `inner.Schema(name)` has one);
acceptance-round work is the mutant pass once both land and `G-CODEay` is verified GREEN against the real
fix, same sequence every prior D-C* amendment in this file has followed.

### What G-CODEay cannot see

- **Whether `codeProvider`'s factory is wired correctly in `cmd/scd/code_prod.go` (the REAL production
  composition)** — unchanged by this amendment, already shipped (`D-C7`), and not re-verified here; this
  gate only exercises the `-tags gate` fixture composition's NEW opt-in lever.
- **The LIVE acceptance `D-C11` itself names** — "run-3 after the re-sweep" is the hand's, against the
  resident `gpt-oss:20b`; no gate can give that, the same clause every D-C* LIVE-acceptance amendment in
  this file already carries forward.
- **Items (2) and (3) of `D-C11`'s ruling** (`eval/code_bakeoff.py`'s `status`/`detail` + close-after-every-
  task amendment, `G-CEVAL-g`; and `scripts/provision-loadout.sh`'s multi-layer-manifest digest fix) — a
  SEPARATE gate/fixture, in `gates/code-eval`'s and the provisioning gate's own CONTRACT respectively, not
  this amendment's, per the ruling's own ordering ("(1) first... then (2) and (3) in the same or next
  arc").

### D-21 — tool-call pairing carried end-to-end, and a gate-build model-name lever (`24CODE-P54`'s own
measured cause and fix shape, operator's hand, 2026-10-15 03:44/03:50)

**The measured defect** (`SUMMARY-run-3.md`'s own addendum, `OPEN-FINDINGS.md` `24CODE-P54`): a
hand-booted `scd` behind a logging Ollama proxy replayed `fix-failing-test`. `services/agent/loop.go`'s
`Run` records every tool exchange into the transcript as `Message{Role: Assistant, Content:
"tool_call:<name>"}` followed by `Message{Role: ToolReply, Content: <result>}` — the assistant turn
carries no `tool_calls` array (no id, no echoed arguments) and the tool turn no `tool_call_id`;
`ollama_code.go`'s `chatMessage` has no fields to carry either. On the wire, turn 2 of a real round trip
is `[user, assistant{content:"tool_call:list"}, tool{content:{"paths":[...]}}]` — a shape the OpenAI/
Ollama tool-calling protocol cannot pair a result against — so gpt-oss:20b and gemma4:26b each re-issue
their FIRST tool call on every one of 8 turns until `codeMaxSteps` is hit (run-3: 69/80 served rows,
`step_cap`, `loop: true`). The deterministic turn-1/turn-3 HTTP 500s on `two-file-consistency`/
`tempting-edit-trap` are the SAME defect's second face: blind to its own prior call, the model emits a
malformed `run_check` `script` argument (`\'` unescaped) and Ollama's tool-call parser 500s parsing it —
not a separate request-shape fault.

**Property 1 — the frozen WIRE shape (what every gate below actually checks).** On the SECOND and every
subsequent request of a tool-calling round trip, the request's `messages` array must contain:
- an entry with `"role":"assistant"` whose `"tool_calls"` is a non-empty array, `[0].id` and
  `[0].function.name`/`[0].function.arguments` reproducing EXACTLY what the engine's own prior response
  returned for that call (echoed back, never re-derived or renamed) — never a plain-string `content`
  standing in for the call; and
- an entry with `"role":"tool"` whose `"tool_call_id"` equals that same `id` and whose `"content"` is the
  tool's own result (unchanged from today).

This is additive to the transcript representation the `code` package's wire layer builds from
`agent.Loop`'s run — `services/agent`'s `Message`/`ToolCall`/`Step` types are the builder's to extend
(an id field, a structured call carried on the Assistant turn, a `ToolCallID` on the ToolReply turn, or
an equivalent shape); this CONTRACT pins the OBSERVABLE WIRE EFFECT below, not the internal Go field
names, per this role's own "observe the effect, not a proxy." **No other capability is affected**:
`cmd/scd/compute.go`'s and `cmd/scd/verbs.go`'s own `agent.NewLoop` calls both construct
`agent.NewToolRegistry()` EMPTY (confirmed by direct read, `compute.go:244`/`verbs.go:899`) — neither
capability's `Model.Turn` (`ollamaModel`, the ask/report path) ever produces a `ToolCall` Step, so this
property's new fields/branches are reachable ONLY through `ollamaCodeModel.Turn` (D-16), the one `Model`
implementation driven by a non-empty registry.

**Property 2 (named, not gated this round) — a malformed-tool-call-shaped engine failure must not be
task-fatal.** The fix shape names this as the SAME defect's second face; this amendment's own live gate
(`G-CODEaz`) measures empirically whether fixing Property 1 alone removes it (a model that correctly
sees its own prior result is far less likely to emit malformed JSON blind) before a SEPARATE gate is
authored for it — named here so it is not silently dropped, not gated yet because gating a recovery path
for a failure mode that may not recur after Property 1's fix would risk gating a proxy for a cause not
yet re-measured against the real fix.

**The gate-build model-name lever.** D-20's `SC_CODE_GATE_PROVIDER_ENDPOINT` (above) lets a gate route
the real `inference.NewOllamaCodeProvider` construction at a chosen HTTP endpoint, but `wireCode`'s
fixture router always hands back the literal roster entry `Name: "fixture-code"` — fine against a fake
engine (which does not care what model name it is asked for), useless against a REAL one (Ollama 404s a
model tag it does not have). A second lever, same family, same restriction (gate-build-only, never
compiled into a `!gate` production binary):

```go
// read ONLY in cmd/scd/code_gate.go's wireCode, gate-build-only, alongside codeGateProviderEndpointEnv.
const codeGateProviderModelEnv = "SC_CODE_GATE_PROVIDER_MODEL"
```

When `os.Getenv(codeGateProviderModelEnv)` is non-empty (checked only when the endpoint lever above is
ALSO set — this lever names a model to resolve, not a model to invent a route for), the fixture router's
one roster entry's `Name` field is built from that value instead of the literal `"fixture-code"`; every
other field of the entry (`Capability`, `Tier`, `Origin`, `License`, `Digest`, `Priority`) is unchanged.
Absent, `wireCode` is byte-for-byte what it is today. This is what lets `G-CODEaz` resolve a REAL,
already-resident model tag (`gpt-oss:20b`) through the identical fixture-router/real-provider
composition `G-CODEay` already established, rather than inventing a second router fixture.

### G-CODEaq amendment (round 75/r75) — widened, not a new gate id (`24CODE-P54`)

*`G-CODEaq`'s own two checks ("is there SOME assistant message" / "is there SOME `role:tool` message
with the right content") both PASS today even though the wire this gate exists to prove is malformed —
neither ever asks whether the two are PAIRED. This is `24CODE-P54`'s own hole in an ALREADY-ACCEPTED
gate (mutants `g-codeaq-tool-calls-read-as-empty-content`/`g-codeaq-tool-message-dropped` still apply,
unaffected — both target a DIFFERENT failure mode, dropping the message entirely, not mis-pairing it), so
widening in place is the correct move per this role's own §4 ("adding... at acceptance is legitimate only
when the acceptance itself exposed a hole in the protocol" — here the finding is the exposure, same
precedent `G-CODEax`'s round-73 widening used for `24CODE-P51`).*

Two new checks appended to `TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop` (`g_code_ap_aq_test.go`),
reusing the SAME fake-engine fixture and its own first response's real `id` (`"call_1"`) — no new file,
no new fixture:

| Check | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **tool_calls echoed** | the second request's `messages` contain a `"role":"assistant"` entry whose `tool_calls[0].id`/`.function.name` equal exactly `"call_1"`/`"probe_tool"` — the engine's own first response, echoed back | today: no such entry exists; the assistant turn is the bare string `"tool_call:probe_tool"` |
| **tool_call_id paired** | the `"role":"tool"` entry (content `{"ok":true}`, already asserted above) ALSO carries `"tool_call_id"` equal to that same `"call_1"` | today: the tool entry carries no `tool_call_id` key at all |

**Verified RED against the real, unfixed tree, directly (see `REVIEW-CODE-r75.md`):**
`CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop$' -v
./gates/code/...` fails on the FIRST new check (`tool_calls echoed`) with the captured second request's
messages printed verbatim — `[{role:user content:task} {role:assistant content:"tool_call:probe_tool"}
{role:tool content:{"ok":true}}]` — exactly the shape Property 1 names. The rest of the package's suite
(`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...`) shows no other failure — this is the only
red, no rot elsewhere.

### G-CODEaz (D-21, `24CODE-P54`) — one real task, the resident `gpt-oss:20b`, through the real wire

*New file, `g_code_az_test.go`, same package, `//go:build gate && livegate` — `G-CODEay`'s own boot
shape (`bootFixtureBinaryWithEnv`) reused unchanged, with BOTH gate-build-only levers set: the endpoint
lever at Ollama's real OpenAI-compatible socket (`http://127.0.0.1:11434/v1`, the same address
`services/inference/ollama.go`'s own doc comment and the hand's probe both use) and the new model lever
at `"gpt-oss:20b"` — the resident Code model (`ops/conductor/ADDENDUM.md` §0). This IS the deliberate,
named LIVE-model exception every other gate in this package avoids: `G-CODEay` proved the wire REACHES a
real-construction path; this gate is the one place in the unit that asks whether, once Property 1 lands,
a real model actually converges — which no fake-engine fixture can answer.*

Opens a real workspace seeded with one file, `greeting.txt` (content `"hello"`, no trailing
punctuation), and drives one real `POST /v1/code/task` with the text: `"Read greeting.txt. If it does
not already end with an exclamation mark, edit it to add one at the end. Reply with the single word DONE
once you have checked (and fixed, if needed)."` — a two-tool-call task (`read`, then `edit`) chosen to
need far fewer than `codeMaxSteps=8` turns if the round trip is sound, and small enough that a model
blind to its own tool results fails it exactly as `step_cap`'s own measured shape in run-3 shows (fast
and legible, not a multi-minute worst case).

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-CODEaz** | the task's SSE stream ends in a `result` terminal (never `error`, never silently exhausting the stream with no terminal at all) — i.e. the model reached a Final answer within the real cap | `24CODE-P54`: every served row in run-3 ended `step_cap` or `error`; zero reached a Final. A `result` terminal here is the one effect no fake engine can stand in for. |

**Expected RED at authoring, verified directly (not assumed) — see `REVIEW-CODE-r75.md`:** this file
introduces no new Go symbol (both env vars are read as bare strings; `codeGateProviderModelEnv` does not
exist in `cmd/scd/code_gate.go` yet, same shape D-20's own lever had at its own authoring), so it
compiles clean today. It fails at runtime, FAST, for a legible reason distinct from the eventual
post-fix measurement: `wireCode` today ignores `SC_CODE_GATE_PROVIDER_MODEL` entirely, so the fixture
router's roster entry stays `Name: "fixture-code"`; `inference.NewOllamaCodeProvider.For` resolves a
model with that name against the REAL Ollama endpoint, which 404s ("model 'fixture-code' not found"),
and the task's stream ends in an `error` terminal within the first turn — the correct starting RED for a
lever that does not exist yet (`G-CODEay`'s own precedent), here surfacing quickly rather than after a
real multi-turn model conversation, which is why this round's verification did not need to wait out a
full step-capped run to confirm it.

No mutants written this round for `G-CODEaz` or the `G-CODEaq` widening — nothing built yet to mutate
(Property 1's fix, and both levers, do not exist); acceptance-round work once the builder's fix lands and
both gates are re-verified GREEN against it, same sequence every prior D-C*/D-2* amendment in this file
has followed. Property 2 (above) is deliberately not gated this round — whether it is still needed is
itself part of what `G-CODEaz`'s own LIVE measurement, once the builder's Property-1 fix exists, will
show.

### What `G-CODEaq`'s widening and `G-CODEaz` cannot see

- **Whether Property 1's fix, once built, actually makes `gpt-oss:20b`/`gemma4:26b` converge on the
  FULL bake-off task set** — `G-CODEaz` measures exactly ONE small task once; `run-4` (the hand's, after
  this unit is accepted) is the only measurement at the bake-off's own scale.
- **Property 2** (a malformed-tool-call-shaped engine failure becoming a tool-shaped error turn) — named
  above, not gated; a future amendment if `G-CODEaz`'s own post-fix measurement still shows it.
- **`24CODE-P55`** (the driver's serving-check bind-wait gap for `gemma4:31b-it-qat`) — a separate
  instrument finding, `eval/code_bakeoff.py`'s own gate, not this unit's.

### D-21 — ACCEPTED round 76/r76 (Property 1 only); `G-CODEaz`'s own harness fixed and re-measured

**`G-CODEaq`'s widening is ACCEPTED.** GREEN against builder b72's fix (`a581b7ff7`); four acceptance
mutants written and verified RED individually in the foreground, GREEN before each
(`g-codeaq-loop-drops-toolcalls` — reverts `loop.go`'s `Run` to the literal pre-fix bare-string
shape; `g-codeaq-wire-drops-toolcallid` / `g-codeaq-wire-drops-toolcalls-echo` — the two independent
halves of `ollama_code.go`'s OUTGOING echo; `g-codeaq-response-drops-id` — the INCOMING `tc.ID` capture):
each deletes one real, independent line of the fix, none adjacent-only. `sh scripts/mutants.sh
--verify-applies gates/code` → all 82 recorded mutants apply, 0 rot.

**`G-CODEaz`'s own HTTP client timeout was a harness defect, caught before its result could be
misread as a property measurement.** The shared `streamBudget` (45s, `g_code_test.go`) every other
gate in this package reuses via `postSSE` was calibrated for a fake engine's one scripted turn or a
fast 404 — never for a REAL resident model completing up to `codeMaxSteps=8` full tool-calling turns.
Run against the real, fixed tree: the stream was truncated mid-conversation with no `result` event at
all (`[stage stage tool stage tool stage tool stage tool]`) — the client's own `Timeout` firing, not
the property under test answering. Added `azStreamBudget` (240s) and `postSSEWithBudget`, scoped to
`g_code_az_test.go` alone; the shared `streamBudget` is unchanged for every other gate.

**Re-measured against the widened budget: `G-CODEaz` still FAILS — correctly, for a REAL, DIFFERENT
reason, not an artifact.** The model made six distinct, progressing tool calls (confirming Property
1's wire-pairing fix: no same-call repetition, `24CODE-P54`'s own defining symptom, recurs nowhere in
this run) then ended at model turn 6/8 on `finish_reason:"stop"` with empty content — which
`ollama_code.go`'s own `case "stop":` branch correctly refuses to treat as a silent Final, ending the
Turn as an error instead. Independently, concurrent with this round, the operator's hand re-probed the
SAME build on the real wire (`f5f086afc`, 05:08) and found the precise mechanism: Property 1 is
confirmed working, but gpt-oss cannot discover the `edit` tool's per-op contract (Ollama's harmony
rendering flattens `ops` to `any[]`, dropping D-19's nested schema), guesses a JSON-Patch shape, gets
two correcting errors that do not by themselves carry the contract, and burns the remaining cap on
searches — this reviewer's own run reached the same family of outcome by a different tail (an empty
`"stop"` at turn 6 rather than the literal cap at 8), consistent with, not independent of, that same
root cause. Filed as `24CODE-P56`; gated below as D-22. **Property 1 is DONE. `G-CODEaz` itself stays
RED — it is this unit's own live acceptance measure, and D-22 is what makes it pass, not a Property-1
regression.**

**Property 2's disposition, resolved by this same measurement.** Neither this round's run nor the
hand's wire-level re-probe produced an HTTP 500 on the simple `greeting.txt` task `G-CODEaz` drives —
Property 2's own named failure shape (`run-3`'s deterministic turn-1/turn-3 500s) only reproduced on
the `two-file-consistency`/`tempting-edit-trap` prompts, which `G-CODEaz` never exercises. **Not
gated**, same reasoning as the original authoring: a single-task gate cannot show whether Property 2
still recurs either way; it would need a gate built around those specific prompt shapes, named as a
HOLE below, not assumed clear.

### D-22 — the `edit` tool's per-op contract, carried through the ONE channel a real engine renders
(`24CODE-P56`'s own measured cause and fix shape, operator's hand, `f5f086afc`, 2026-10-15 05:08)

**The measured defect**, restated from the finding: `services/inference/ollama_code.go`'s
`NewOllamaCodeProvider` builds each wire tool entry's `function.parameters` from the real, D-19-frozen
nested schema (`G-CODEaw`) — but a real engine's own tool-calling template (Ollama's harmony rendering,
confirmed by the model's own reasoning text quoted in the finding, `'edit = (_: { ops: any[] }) =>
any'`) does not carry that nested `items` object to the model at all. The ONE channel that does reach
it is `function.description` — `tool.Description()`, `services/codeagent/tools.go`'s `RegisterTools`,
today the bare string `"apply create/modify/delete operations to the mirror"` for `edit`, naming no op
values and no data-content rule. A model blind to the real contract guesses an RFC-6902 JSON-Patch
shape (`op:"replace"`, key `"value"`), and `editHandler`'s two correcting errors (`unknown op %q`;
`op %q requires a "data" key, none was present`) each name only part of the problem — neither restates
the full valid-op set or the data-content rule — so the model spends its remaining step budget
searching for documentation instead of retrying, never landing the edit within `codeMaxSteps=8`.

**Property 1 (G-CODEba) — the wire-rendered description names the contract.** The real `/v1/code/task`
request's `tools[]` entry for `"edit"`, in `function.description` (NOT `function.parameters` — D-19's
nested schema stays exactly as `G-CODEaw` already froze it; this is a SECOND, additive channel for the
same contract, never a replacement), must name all three valid `op` values (`create`, `modify`,
`delete`) and state that `data` carries the operation's FULL new content. Observed via the same
`apCapture`/`codeApAqProvider` wire-capture technique `G-CODEaw` already established, reusing
`atauavRealRegistry` unchanged — deterministic, no live model.

**Property 2 (G-CODEbb) — the two malformed-call errors are each self-correcting alone.** `edit:
unknown op %q` must, by itself, name all three valid ops; `op %q requires a "data" key` must, by
itself, also state that `data` must carry the FULL new content — so a single round trip is enough to
recover without a search. Driven directly against the real registry (`awaxSeededFixture`,
`g_code_aw_ax_test.go`, reused unchanged) — the handler's own returned error, never a wire round trip.

**Property 3 is `G-CODEaz`, reused, not duplicated.** `G-CODEaz`'s own task ("add a trailing `!` if
missing") requires exactly one `modify` op carrying the file's full new content — once Properties 1/2
land, `G-CODEaz` reaching `"finished":true` against the resident `gpt-oss:20b` is this amendment's own
end-to-end witness that the contract actually reached the model. No second live gate authored here.

**New file `g_code_ba_bb_test.go`, same package, `//go:build gate`** — neither test needs a live model
or the `livegate` tag; both reuse existing helpers unchanged (`atauavRealRegistry`, `apCapture`,
`codeApAqProvider` for G-CODEba; `awaxSeededFixture`, `awaxArgs` for G-CODEbb). A shared pair of
substring checks, `baNamesAllOps`/`baNamesDataContentRule`, pin the OBSERVABLE text content (all three
op words; "data" plus one of full/entire/whole/complete) rather than one exact phrasing, so the
builder's own wording is free as long as the real content reaches the wire/error text.

**Verified RED against the real, unfixed tree, directly:**
```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeba_EditToolDescriptionNamesThePerOpContract$|TestGCodebb_EditErrorsRestateTheContractAlone$' -v ./gates/code/...
G-CODEba FAILED: ... Got description: "apply create/modify/delete operations to the mirror"
G-CODEbb/unknown_op_names_all_valid_ops FAILED: ... Got error: "...unknown op \"replace\""
G-CODEbb/missing_data_key_names_the_content_rule FAILED: ... Got error: "...requires a \"data\" key, none was present"
```
Each fails for the exact, named reason — `G-CODEba`'s own check for the op names alone (`baNamesAllOps`)
PASSES against today's description (it already happens to name all three ops in its one sentence); only
the data-content-rule check fails, confirming the two checks are independent and neither is vacuously
satisfied by the other. `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...` → the only failures
in the whole package are these two new ones; no other rot. `gofmt -l`/`go vet -tags gate` clean.

No mutants written this round for `G-CODEba`/`G-CODEbb` — nothing built yet to mutate (D-22's fix does
not exist), same precedent every other pre-build amendment in this file follows. Acceptance-round work,
including mutants, once the builder's fix lands and both gates are re-verified GREEN, followed by a
live re-run of `G-CODEaz` (Property 3) against the resident model.

**WIDENED, round r77 (`24CODE-P56` SECOND MEASUREMENT, operator's hand, 2026-10-15 05:50, against b73's
build `717d0d22a`):** b73 built exactly what the FIRST measurement's property asked — the rendered
description now names all three op values and the data-content rule — and `G-CODEba`/`G-CODEbb` as
originally authored went GREEN against it. But the hand's own re-probe on the real wire shows the model
still failing, for a narrower reason the first property could not see: naming the op VALUES and the
data RULE in prose never once speaks the KEY NAME "op" itself, so the model emits
`{"type":"modify","path":"calc.py","data":"..."}` — right op, right path, right data, wrong KEY — and
the fallback error (`unknown op "", valid ops are "create","modify","delete"`) re-lists the values
again without ever saying the KEY is what's missing. **Recorded reason for widening an already-landed
gate (this role's §4/§6):** the acceptance itself exposed a hole the property did not state — "names
the contract" was read as "names the ops and the data rule", and the hand's second measurement shows
that reading under-specifies what a real engine-rendered description must do. Added: `baHasLiteralExampleObject`
(quoted `"op"`, then `"path"`, then `"data"`, in that order — a worked example, not scattered prose) as
a THIRD check on `G-CODEba`'s description, and a third `G-CODEbb` subtest,
`wrong_key_name_names_the_op_key_itself`, driving the exact shape the hand measured
(`{"type":"modify",...}`, no `"op"` key at all) and requiring the error to both name the literal key
`"op"` and carry the same worked example. Verified RED against the current, unchanged b73 build
(`717d0d22a`): `G-CODEba` fails on the new check alone (the two original checks still pass, confirming
this is additive, not a replacement); `G-CODEbb`'s two original subtests still pass unchanged, only the
new third subtest fails, on the exact error string quoted in the finding's second measurement
(`unknown op "", valid ops are "create", "modify", "delete"`). `CGO_ENABLED=1 go test -tags gate
-count=1 ./gates/code/...` → only these two widened assertions fail; no other rot. `gofmt -l`/`go vet
-tags gate`/`go build ./...` all clean. Not accepted: the builder has not yet rebuilt against this
widened bar — do not accept D-22 until a rebuild goes green against `G-CODEba`/`G-CODEbb` AS WIDENED.

### What D-22 cannot see

- **Property 2** (D-21's own, the malformed-tool-call 500) — still unmeasured by anything in this
  package; needs a gate built around the `two-file-consistency`/`tempting-edit-trap` prompt shapes
  specifically, not `G-CODEaz`'s simple task. Named, not gated.
- **Whether `codeMaxSteps=8` is enough for a realistic read→edit→run_check task once the contract
  actually reaches the model** — `G-CODEaz`'s own task needs only `read`+`modify`, never `run_check`;
  `run-4` (the hand's, bake-off scale) is the only measurement of the fuller shape.
- **Whether gpt-oss's harmony template renders ANY other tool's nested schema correctly** — this
  amendment only measured `edit` (the one tool with a nested item schema); `list`/`read`/`search`/
  `run_check` are all flat, single-level parameter objects, so this gap may be `edit`-specific rather
  than general — not re-measured against the other four here.

### D-22 — ACCEPTED round 78/r78, against builder b74's rebuild (`546f1b872`)

**Verified GREEN first, directly** (not taken on the builder's word): `CGO_ENABLED=1 go test -tags gate
-count=1 -run 'TestGCodeba_EditToolDescriptionNamesThePerOpContract|TestGCodebb_EditErrorsRestateTheContractAlone'
-v ./gates/code/...` — both PASS, all four `G-CODEbb` subtests including `wrong_key_name_names_the_op_key_itself`.
b74's fix: the `"edit"` description now carries a literal worked example
(`{"op": "modify", "path": "calc.py", "data": "<full new file text>"}`) alongside the already-accepted
op-values/data-rule prose; `editHandler`'s `default` case now distinguishes "the `op` key was never
present at all" (the raw-JSON presence technique D-19/D-C10 already established, applied to `op`) from
"the op key held an unrecognized value," naming the missing KEY plus the same worked example only in
the former case — the unrecognized-value case keeps its original message unchanged.

**Two acceptance mutants, each verified individually in the foreground**
(`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`), both RED, GREEN before:
`g-codeba-description-drops-literal-example` (reverts the description to b73's pre-widening text —
names the ops and the data rule, drops the worked example); `g-codebb-wrongkey-collapses-to-generic-error`
(collapses `editHandler`'s op-key-absent branch back into the single generic "unknown op" message,
losing both the "the \"op\" key is missing" wording and the worked example). The first draft of the
second mutant deleted the `opKeyPresent` branch but left `for i, op := range a.Ops` unchanged, so `i`
became unused and the mutation failed to COMPILE — `mutants.sh` correctly reported
"GATE DID NOT EXECUTE under the mutant," never a false green; widened the anchor to also drop the now-
unused loop index (`for _, op := range a.Ops`), re-verified, RED.

**Rot found and repaired in the same round:** `sh scripts/mutants.sh --verify-applies gates/code`
reported `g-codeax-unknown-op-silently-applied` ROTTED — b74's split of the single `default` error into
two branches moved the anchor's exact text. Re-anchored to just the unrecognized-value `else` branch
(the sibling op-key-absent branch is a distinct property, the new `g-codebb-wrongkey-collapses...`
mutant's own), same mutation intent (a genuinely unrecognized op VALUE must stay refused, not silently
applied), verified RED, GREEN before. `--verify-applies gates/code` then reports **all 84 recorded
mutants apply, 0 rot.**

**Property 3 — live, against the resident model, run once:** `CGO_ENABLED=1 go test -tags "gate
livegate" -count=1 -run 'TestGCodeaz_OneRealTaskConvergesOnTheResidentModel' -v ./gates/code/...` →
**PASS (21.63s)** against `gpt-oss:20b`. This is the end-to-end witness this amendment's own Property 3
promised: the per-op contract, carried through the tool description's worked example and the error
replies' worked example, now actually reaches the model and the task converges within the cap.

`D-22` is DONE (this role's §2/§3: gates green, `mutants/` non-empty, every mutant red, the unit's own
live acceptance measure passed). `24CODE-P56` is accepted on this evidence; see `OPEN-FINDINGS.md` for
the operator's hand's own status update. Per `ops/conductor/ADDENDUM.md` §0, no `--apply-all`/
`--apply-live` sweep over the whole unit is run by this role — each mutant here was verified
individually, and `--verify-applies` (read-only, no mutation applied) is this role's own per `24CODE-P56`'s
reconciled rule.

## Amendment (round 78/r78) — `D-C13`'s ruling (`24CODE-P57`) on the prover's pass twenty-one

### D-23 — transcript windowing, and a pre-send context bound (`D-C13`'s own ruling, operator's session
hand, 2026-10-15 06:35, `66b952658`)

**The measured defect**, restated from the finding and the ruling: the prover (pass 21, fake engine,
real `agent.Loop`→`ollamaCodeModel.Turn` chain) drove 5 successive `edit` calls, each with one `modify`
op carrying a synthetic-but-ordinary 300-line/23,151-byte file as `data`. Request body sizes grew
384 → 24,040 → 47,696 → 71,352 → 95,008 → 118,664 bytes — linear, ~23,656 bytes EVERY turn, confirming
the content is retained FOREVER once sent (D-21's own echo, `loop.go`'s `Run` appending the full
`ToolCall`/reply to the transcript every round with nothing pruning it). By turn 5 the request already
sits at ~90% of the pinned 32,768-token `num_ctx` (D-15) at only 5 of `codeMaxSteps=8` steps, with no
downstream check anywhere — `num_ctx` is a WIRE PARAMETER told to the engine, never measured against
what this layer is about to send. A silent front-truncation on a real overflow would drop
`transcript[0]`, the ORIGINAL TASK MESSAGE (the Code-bound Turn sends no system message, D-16), with no
error signal — worse than any HIGH currently on this ledger.

**Property 1 (G-CODEbc) — transcript windowing.** Once a tool call has been answered and at least one
later model turn has been made, the echoed `tool_calls[].function.arguments` of an `edit` op is
replaced by a reference to what was applied (never the full content again), and any `role:"tool"` result
older than the two most recent exchanges is capped at a fixed byte budget with an explicit truncation
marker — `tool_call_id` pairing (D-21) is never broken, only payload BODIES shrink. The most recent
exchange is always carried whole. Property, not implementation: a loop of several `edit` calls on a
file of size S sends O(S) bytes per request, not O(S·steps) — this CONTRACT pins the OBSERVABLE wire
effect (growth stops tracking payload size; the final request stays within a small, fixed multiple of
one payload), never the exact reference-string wording or the exact byte-budget constant, which are the
builder's own choice (this role's "observe the effect, not a proxy").

**Frozen constant — `oldToolResultByteBudget`.** Per the ruling ("the reviewer picks it; 4 KB is the
hand's suggested default"): **4096 bytes.** `services/agent/loop.go` (or wherever the builder places the
windowing step) MUST name this constant explicitly, next to `maxTurnTokens`'s own precedent
(`services/inference/ollama.go`) — not an inlined literal. `G-CODEbc` does not assert this exact number
(a gate asserting an exact byte count a few lines from the constant's own declaration would be the
"regex over source text" antipattern this role's own doc warns against); it asserts the OBSERVABLE
growth-plateau and ceiling effects the constant is meant to produce.

**Property 2 (G-CODEbd) — pre-send context bound.** Before every request, the provider estimates the
prompt and refuses to send once the estimate exceeds `turnContextWindow − maxTurnTokens` (the output
reserve D-14/D-15 already pin — 32768 − 16384 = 16384 tokens), returning a visible Turn error containing
the frozen phrase `"exceed the context budget"` (the ruling's own named shape: `"inference: request
would exceed the context budget (N est. tokens > M)"`); the agent loop ends the task with that as its
terminal error (D-C11's own `status`/`detail` plumbing reports whatever `Run` returns — no new plumbing
needed). Never a silent truncation, never a retry with a smaller window.

**Frozen derivation — the estimate divisor is 3, not 4** (per the ruling: "the prover's 4-bytes/token
heuristic under-counts code"). `G-CODEbd` does NOT assert this divisor directly — pinning a test to the
exact byte count at which refusal starts would couple the gate to exactly what bytes the estimate
counts (message content alone, or the whole marshalled request, is an implementation choice this
CONTRACT does not pin), which this role's own "never assert the arithmetic, assert the effect" rule
(D-C6's own precedent: "the reviewer gates the SHAPE only") counsels against. Instead `G-CODEbd` uses a
transcript comfortably over the budget under EITHER divisor (100,000 bytes vs. a 65,536-byte threshold
at the most generous plausible divisor, 4) — a safely-over-threshold size, not a boundary-engineered
one. The divisor-3 choice is recorded here as the builder's frozen derivation to honour in the
implementation; it is not independently re-measured by this amendment's own gate.

**New file `g_code_bc_bd_test.go`, same package, `//go:build gate`** — neither test needs a live model
or the `livegate` tag. `G-CODEbc` reuses `awaxSeededFixture` (`g_code_aw_ax_test.go`, the real
`codeagent` registry — so each `edit` call genuinely writes a file) and `codeApAqProvider`
(`g_code_ap_aq_test.go`), driving a REAL `agent.Loop` through `bcRounds=6` successive `edit` calls each
carrying a `bcPayloadSize=23000`-byte `data` (the prover's own measured order of magnitude), then a
final answer; asserts the per-round growth between the last two requests is ≤ a quarter of one payload
AND the final request stays under a 4×-one-payload ceiling. `G-CODEbd` drives `ollamaCodeModel.Turn`
directly (via `codeApAqProvider`) with a `bdOverBudgetSize=100_000`-byte transcript; asserts the fake
engine receives ZERO requests, the returned error contains `"exceed the context budget"`, and the same
holds when driven through a real `agent.Loop.Run`.

**Verified RED against the real, unfixed tree, directly:**
```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodebc_ToolCallEchoWindowsOldPayloadsNotLinearGrowth|TestGCodebd_OversizedRequestIsRefusedPreSendNeverSentToTheEngine' -v ./gates/code/...
G-CODEbc FAILED: the request grew by 23894 bytes between the last two rounds
    (all round sizes: [1954 25848 49742 73636 97530 121424 145318]) — over a quarter
    of one payload (5750 bytes).
G-CODEbd FAILED: a 100000-byte transcript ... was sent to the engine with no error at all.
```
`G-CODEbc`'s own measured per-round growth (23,894 bytes) lands almost exactly on the prover's own
independent measurement (~23,656 bytes/turn, pass 21) — strong confirmation this harness reproduces the
real defect, not a proxy for it. `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...` → only
these two new failures; no other rot. `gofmt -l gates/code/g_code_bc_bd_test.go` clean (after one
`gofmt -w` pass — the first draft's operator-spacing on a wrapped string-concatenation line was off).
`CGO_ENABLED=1 go vet -tags gate ./gates/code/...` clean. `CGO_ENABLED=1 go build ./...` clean.

No mutants written this round — nothing built yet to mutate (D-23's fix does not exist), same
precedent every other pre-build amendment in this file follows. Acceptance-round work, including
mutants, once the builder's fix lands and both gates are re-verified GREEN.

**Acceptance (round 79/r79):** builder b75 (`9f91e87c6`) greened both gates — `windowTranscript`
wired into `Loop.Run`'s one call site, `estimateTranscriptTokens`/`contextBudgetTokens` wired into
`ollamaCodeModel.Turn`'s opening lines. Verified GREEN directly (not taken on the builder's report):
`TestGCodebc_ToolCallEchoWindowsOldPayloadsNotLinearGrowth` and
`TestGCodebd_OversizedRequestIsRefusedPreSendNeverSentToTheEngine` both PASS. Two acceptance mutants
written, each verified individually in the foreground (`sh scripts/mutants.sh --apply
gates/code/mutants/<name>.sh`):

- `g-codebc-windowing-call-dropped` — reverts `Loop.Run`'s one call site from
  `windowTranscript(transcript)` back to the raw `transcript`, leaving `windowTranscript` itself
  intact but never invoked (the "future simplification drops the one wire-in" shape). RED, GREEN
  before.
- `g-codebd-presend-check-removed` — deletes `Turn`'s pre-send guard clause while leaving
  `estimateTranscriptTokens`/`contextBudgetTokens` intact and still compiling. RED, GREEN before.

`sh scripts/mutants.sh --verify-applies gates/code` → all 86 recorded mutants apply, 0 rot.
`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...` → full package green, no regressions.
`CGO_ENABLED=1 go build ./...` clean. Post-commit checks (`citations.sh --check`,
`lineage.sh --check`, `TestG09`) all pass, violations=0. **`D-23` is DONE.**

### What G-CODEbc/G-CODEbd cannot see

- **The exact byte-budget constant's own correctness** — `G-CODEbc` asserts the OBSERVABLE
  growth-plateau/ceiling, never reads `oldToolResultByteBudget` by name (gates/code cannot import an
  unexported constant from a different package either way); a builder who windows correctly but picks a
  wildly different budget (e.g. 64 KB) could still pass this gate's generous 4x ceiling. Named, not
  independently re-measured.
- **The divisor-3 derivation** — `G-CODEbd` uses a size over budget under EITHER divisor 3 or 4, by
  design (see above); it cannot distinguish "the builder used 3" from "the builder used 4" the way a
  boundary-engineered test could. If that distinction ever needs gating, it is a future amendment's
  narrower test at the derived byte threshold, not this one's.
- **Whether `run-4`'s own bake-off fixtures ever reach either property in practice** — `greeting.txt`/
  `calc.py` (the bake-off's own small fixtures) are far below `bcPayloadSize`; this amendment is on the
  L3.9 acceptance path because the LIVE session (docs/08) edits real files, not because run-4's own
  numbers will change.

### D-24 — `run_check`'s own contract made visible, and a named refusal on a missing script

(round 79/r79, reviewer-authored BEFORE any of this amendment's product change exists.)
`OPEN-FINDINGS.md` `24CODE-P58` (HIGH, operator's hand, 2026-10-15 07:20, hand-booted re-probe of
`546f1b872`/D-22's rebuild): with `24CODE-P54`/`P56` both fixed, gpt-oss:20b reads the files, diagnoses
the bug, lands the first real edit this tree has ever seen (`{"applied":1}`) — then tries to verify it
with `run_check` and cannot discover ITS contract the same way `edit`'s was invisible before D-22:
`run_check`'s wire-rendered description names neither the three check ids nor what `script` means
(today, literally `"run a closed-enum check (e.g. python.run) inside the jail"`, with the schema's
`script` property carrying no description and not `required`); the model sends inline Python SOURCE as
`script` (it is actually a mirror-relative PATH, `services/codeagent/check.go`'s `RunCheck`), every call
answers generically, and the cap is spent on four fruitless retries.

The finding's own "fix shape" names three items. This amendment freezes TWO of them as gated properties
below. The third — whether sandbox stderr should be surfaced to the model — is **not gated**: `services/
sandbox/sandbox.go`'s own stderr capture is commented, in the product today, "captured for outcome
classification; NEVER surfaced", and `docs/01-ARCHITECTURE.md` §8 freezes exactly this as an invariant
("never a raw traceback — a stack trace is a terminal leaking through 'no terminal, ever'"). Surfacing
Python's own stderr on an uncaught exception IS a raw traceback under any ordinary reading, so gating
that half of the finding's suggested fix would gate a product change that directly contradicts a frozen
`docs/01` invariant — this role may not relax one on its own read of a HIGH finding's prose, and `docs/01`
is operator-pen-only (`CLAUDE.md`, `ops/conductor/ADDENDUM.md` §2). Filed as `ops/conductor/
DECISIONS-PENDING.md` `D-C14` (this round) rather than gated, so a fresh adjudicator rules whether a
SANITIZED summary (exception type + message, no frames — richer than today's one-size Notice, short of a
raw traceback) satisfies both the finding and the invariant, or whether the finding's item 2 is wrong as
written. The third item (the agent's own task-framing prompt naming the available checks) the finding's
own words call optional ("the hand does not rank these") — not gated this round either; it does not block
items 1/2 and is additive prompt text, not a tool contract.

**Property 1 (G-CODEbe) — the WIRE-RENDERED `run_check` contract.** The real `/v1/code/task` request's
`tools[]` entry for `"run_check"` must carry, in `function.description` (the one channel a real engine
actually renders — `G-CODEba`'s own precedent), text that names all three check ids (`python.syntax`,
`python.unittest`, `python.run`) and states that `script` is the MIRROR-RELATIVE PATH of the file the
check runs against (not source code, not an absolute path), with a literal worked example object
containing the quoted keys `"check_id"` and `"script"` together (same literal-example bar `G-CODEba`'s
own second-measurement widening established for `edit`, applied here from the start since `run_check`'s
finding already shows the generic version is not enough). Additionally, `toolSchema["run_check"]`'s
`script` property must carry a `description` string and `script` must be in the schema's own
`"required"` array (today: absent from `required`; every one of the three checks needs it, so there is
no case where it is optional). Observed over the real wire via `apCapture`/`codeApAqProvider`
(`G-CODEba`'s own technique, unchanged) — a deterministic, no-live-model gate.

**Property 2 (G-CODEbf) — a `script` that does not resolve to a real file inside the mirror is refused,
by name, BEFORE the jail ever runs, and the refusal lists the mirror's actual files.** Today, `confine`
(`services/codeagent/codeagent.go`) accepts a reference to a path that does not yet exist (by design —
`edit`'s `create` op needs exactly that), so `RunCheck` proceeds to build and execute a Python wrapper
that `open()`s a path that is not there; the resulting `FileNotFoundError` surfaces only as the sandbox's
generic `Errored`/"the generated code raised an error and produced no result" — indistinguishable from
any other runtime failure, and the model never learns the path itself was the problem (the same "generic
message, no room to self-correct" shape `24CODE-P56` named for `edit`). `RunCheck` must check the
resolved path's existence inside the mirror BEFORE calling `wrapperFor`/`runner.Run` at all, and on a
miss return an error that names the requested `script` value AND enumerates the mirror's own current
file paths (the same relative paths `list` already returns), so a model that guessed wrong has enough
information to try again without spending a step on `list` first. Driven directly against a real
Workspace+Mirror+ChangeSet+`RegisterTools` registry (the same real shape `awaxSeededFixture` builds)
with a COUNTING `sandbox.Runner` fixture (`bfCountingRunner`, new, this amendment's own file) proving
the refusal happens pre-execution, never post-hoc — a counting fixture rather than `awaxSeededFixture`'s
own `atauavNoRunRunner` (which PANICS on `Run`): this gate's own RED state against today's unfixed
`RunCheck` is exactly a call reaching `Run`, and an unrecovered panic there crashes the whole test
BINARY (`go test`'s own documented behavior), which would take every other gate in the package's
verification run down with it rather than failing only this one test. No live model needed.

Neither property needs a live model or the `livegate` tag — deterministic fake-engine/direct-registry
gates, same family as every other logic-only amendment in this package.

New file `gates/code/g_code_be_bf_test.go`, reusing `atauavRealRegistry`/`apCapture`/`codeApAqProvider`/
`awaxArgs`/`codeagent.NewWorkspace`/`NewMirror`/`NewChangeSet`/`RegisterTools` unchanged — no new Go
symbol in any OTHER file, no new lever on anything this package does not already expose.

Expected RED at authoring, verified directly: neither test introduces a new Go symbol only this package
can resolve, so both compile clean today against the current, unfixed `services/codeagent/tools.go`/
`check.go`. They fail at runtime, cleanly, without crashing the test binary: `G-CODEbe` because today's
`run_check` description is the bare one-line string named above (no check ids, no path-vs-source
distinction, no worked example) and the schema's `script` is neither described nor required;
`G-CODEbf` reports INCONCLUSIVE because `RunCheck` has no existence check at all — a missing script
reaches the counting fixture, which reports `OK` (it never actually runs anything), so the handler
returns no error at all, which the gate correctly refuses to call a pass.

No mutants written this round — nothing built yet to mutate (D-24's fix does not exist), same precedent
every other pre-build amendment in this file follows. Acceptance-round work, including mutants, once the
builder's fix lands and both gates are re-verified GREEN.

### What G-CODEbe/G-CODEbf cannot see

- **Whether the model actually self-corrects against gpt-oss:20b** — same class of gap `G-CODEba`/`bb`
  had before `G-CODEaz`'s live re-run; this amendment names no new live gate of its own. The existing
  `G-CODEaz` task (a one-`modify`-op edit, no `run_check` call) does not exercise this unit at all, so
  acceptance here is schema/effect-only unless a future round adds a live task that calls `run_check` —
  named, not gated, consistent with `24CODE-P54`'s row being the place end-to-end convergence is tracked.
- **The sanitized-Notice question** — RULED `D-C14` (2026-10-15 08:40) and gated below as `D-25`/
  `G-CODEbg`, this same round: until the builder's fix lands, a model that guesses the right path but
  writes code the jail cannot run still gets today's one generic `Errored` message; `G-CODEbf` only
  ever closed the "wrong path" half of `24CODE-P58`, not the "wrong code" half.
- **The worked-example's exact wording** — `G-CODEbe` pins the literal keys `"check_id"`/`"script"`
  appearing together and the three check-id strings appearing somewhere in the description; it does not
  pin example VALUES (e.g. which check id the worked example uses), the builder's own free choice.

---

## Amendment (round 80/r80) — `D-C14`'s ruling (`24CODE-P58` item 3) on the sanitized diagnosis

*Written against the CURRENT, unfixed `services/sandbox/sandbox.go`/`services/codeagent/check.go` —
every non-OK, non-timeout/OOM/denied outcome collapses `Result.Notice` to the single hardcoded
sentence `"the generated code raised an error and produced no result"` (`sandbox.go:405`), regardless
of what actually raised or why. D-24's own text (above) left item 3 UNGATED at r79: surfacing
`cappedWriter`'s swallowed stderr would contradict `docs/01-ARCHITECTURE.md` §8's frozen "never a raw
traceback" invariant, and this role may not relax a `docs/` invariant on its own read of a HIGH
finding's prose. `D-C14` (`ops/conductor/DECISIONS-LOG.md`, operator's session hand, 2026-10-15
08:40, delegated) resolves it: RULE, option 1 — sanitize, never surface raw. `docs/01` §8 stands
exactly as written; the fix is a DIAGNOSIS the wrapper itself produces and reports on the stdout
side, never a read-back of stderr.*

### D-25 — the sanitized check diagnosis (`D-C14`'s own ruling, `24CODE-P58` item 3)

**Numbering note:** the next number this file has not yet claimed, per the same "collision blocks
nothing" precedent `D-17`/`D-18` already recorded (the ruling text itself does not claim a `D-`
number — it is filed under its decision id, `D-C14` — so there is no collision to reconcile here,
unlike `D-17`/`D-18`'s).

D-C14's ruling, restated as the frozen property: `wrapperFor`'s own generated Python (`services/
codeagent/check.go`) must catch its own uncaught exception — the interpreter's own uncaught-exception
path must never be the thing that writes stderr; the wrapper owns the last `except` — and report, on
stdout-side JSON (never read back from `cappedWriter`'s stderr capture, which stays "NEVER surfaced"
verbatim, satisfying `docs/01` §8 unchanged because the diagnosis is produced by the wrapper, not
read from stderr):

1. the exception TYPE and its top-level message, ONE LINE, no frames, no file paths, no source
   lines (a line NUMBER within the checked file is allowed; a path is not) — e.g.
   `AssertionError: 5 != -1`, `ImportError: No module named 'calc'`;
2. for `python.unittest`, the counts `ran N, failures F, errors E` plus the first failure's test
   name and its one-line assertion message;
3. a `truncated` marker when the one line exceeds a named cap — **this amendment picks 512 bytes**,
   the ruling's own suggested value, since the ruling left the exact number to the reviewer.

**Property (G-CODEbg) — all three, observed at the one channel the model actually reads.** Driven
directly against a REAL `codeagent.RegisterTools` registry wired to a REAL jail (`sandbox.NewRunner()`
— real `sandbox-exec`+`python3`, the same construction `gates/L1.2`'s own live test uses, never a
fake/counting stand-in): `reg.Invoke(ctx, "run_check", ...)`'s returned JSON reply (the `runCheckResult`
wire shape `runCheckHandler` marshals) must, for a script that raises an uncaught exception, contain
the exception's type and message and must NOT contain the literal word `"Traceback"`, a Python frame
line (`` File "..." ``), or the mirror's own absolute filesystem path; for a `python.unittest` module
with one passing and one failing test, the reply must additionally carry the run counts and the first
failure's test name and message; for a message longer than 512 bytes, the reply must carry a
`"truncated"` marker and must NOT carry the message whole. This gate deliberately checks the
COMBINED `notice`+`stdout` wire fields (concatenated), never one specific internal Go field inside
`sandbox.Result` or `codeagent`'s plumbing — which of those the fix's diagnosis lands in is the
builder's own choice, not this CONTRACT's to prescribe; the model reads the wire reply, not the Go
struct.

A REAL jail is required (`//go:build gate && livegate`, deferred by `--apply-all`, certified on the
box by `--apply-live` — `gates/L1.2`'s own precedent for exactly this reason) because the property
under test is what the INTERPRETER's own uncaught exception produces; a hand-faked traceback string
would not prove the wrapper's `except` actually intercepts a genuine one.

New file `gates/code/g_code_bg_test.go`, reusing `agent.NewToolRegistry`/`codeagent.NewWorkspace`/
`NewMirror`/`NewChangeSet`/`RegisterTools`/`sandbox.NewRunner` unchanged — no new Go symbol in any
OTHER file, no new lever on anything this package does not already expose.

Expected RED at authoring, verified directly against the current, unfixed tree:

```
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run \
  'TestGCodebg_SanitizedTypeAndMessageNoFrames|TestGCodebg_UnittestCountsAndFirstFailure|TestGCodebg_LongMessageTruncated' \
  -v ./gates/code/...

--- FAIL: TestGCodebg_SanitizedTypeAndMessageNoFrames
    reply does not name the exception TYPE ("ValueError") at all -- today's one-size-fits-all
    sentence carries no diagnosis. Reply: "the generated code raised an error and produced no
    result\n..."
--- FAIL: TestGCodebg_UnittestCountsAndFirstFailure
    reply does not carry the run counts ("ran N, failures F, errors E" ...) in that relative order.
--- FAIL: TestGCodebg_LongMessageTruncated
    the over-cap message was cut (good) but the reply carries no "truncated" marker.
FAIL
```

— the correct starting RED (`gates/README.md`): all three fail because today's `sandbox.go` collapses
every raise to the same hardcoded sentence, never because of a compile failure (no signature drift;
every symbol used already exists). `CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...`
clean. Confirmed no rot: the full `-tags "gate livegate"` suite shows exactly these three new failures,
every pre-existing subtest (including the live `G-CODEaz` model task) unchanged — see
`REVIEW-CODE-r80.md` for the verbatim run.

No mutants written this round — nothing built yet to mutate (D-25's fix does not exist), same
precedent every other pre-build amendment in this file follows. Acceptance-round work, including
mutants, once the builder's `wrapperFor`/`RunCheck` fix lands and `G-CODEbg` is re-verified GREEN.

### Acceptance (round 81/r81) — `G-CODEbg` is DONE

`b77` landed `services/codeagent/check.go`'s `scPreamble`/`_sc_diag`/`_sc_cap` and wrapped every
`wrapperFor` case's body in its own `try`/`except` (`acf322e56`). Re-verified directly against the
real jail: `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run
'TestGCodebg_SanitizedTypeAndMessageNoFrames|TestGCodebg_UnittestCountsAndFirstFailure|TestGCodebg_LongMessageTruncated'
-v ./gates/code/...` — all three PASS.

Four mutants added, each a distinct real-regression shape, none sharing a reaching call with
another:

- `g-codebg-pythonrun-no-except.sh` — removes `python.run`'s own `try`/`except` entirely, reproducing
  the exact PRE-FIX defect D-C14's ruling exists to close (the interpreter's own uncaught exception
  reaches stderr; `sandbox.go` collapses the outcome to the old generic sentence). The single most
  direct regression of D-25's whole point.
- `g-codebg-diag-drops-type.sh` — `_sc_diag`'s generic branch (`else: line = "{}: {}".format(type(exc).__name__, exc)`)
  drops the type name, reporting `str(exc)` alone.
- `g-codebg-unittest-drops-counts.sh` — `python.unittest`'s failure print drops `"ran N, failures F,
  errors E"`, reporting only the first failure's name/message.
- `g-codebg-cap-no-marker.sh` — `_sc_cap` still cuts at 512 bytes (no silent pass-through of the
  whole message) but drops the `" [truncated]"` marker.

Each verified individually in the foreground (`sh scripts/mutants.sh --apply gates/code/mutants/
<name>.sh`, own Bash call): all four **RED, GREEN before** the mutation, each caught by exactly the
subtest its own regression touches (`pythonrun-no-except`/`diag-drops-type` → `...NoFrames`;
`unittest-drops-counts` → `...FirstFailure`; `cap-no-marker` → `...Truncated`). Tree clean after each
(`git status --porcelain -- gates cmd services api core scripts superConductor` empty).

Per the standing `24CODE-P29` rule (this round's own commits touch `gates/code/mutants/`, applying
mutations to `services/codeagent/`): `sh scripts/mutants.sh --verify-applies gates/code` —
**all 90 recorded mutants still apply, 0 rot.**

`G-CODEbg` is DONE. `24CODE-P58` item 3 (the sanitized-diagnosis half) closes on this acceptance;
`24CODE-P60` (`python.unittest` sibling-import failure, `python.syntax` `__pycache__` write into the
mirror) is the next actionable HIGH per its own row's stated order ("after D-25, before P55 and
run-4").

### What G-CODEbg cannot see

- **The exact wording of the diagnosis** — `G-CODEbg` pins CONTENT (type, message, counts, test
  name, truncation marker), substring-matched, never one exact sentence; the builder's own prose
  around those facts is free, the same bar `G-CODEbe`'s content-presence helpers already use.
- **A `python.syntax` check's own raise shape** — `py_compile.compile(..., doraise=True)` raises a
  `SyntaxError` carrying its OWN file-path-bearing message by construction (`doraise`'s own
  documented behavior quotes the file); this amendment's subtests use `python.run`/`python.unittest`
  only. Whether the fix's sanitizer also strips `python.syntax`'s own embedded path, or whether that
  path is the allowed "line number within the checked file" (not a full filesystem path) D-C14's
  ruling names as acceptable, is a hole this amendment does not probe — named, not assumed clean.
- **Which exact cap value ships** — 512 bytes is this amendment's own pick, per the ruling's
  suggestion; a builder that frames the diagnosis differently (e.g. truncates the WHOLE reply rather
  than just the message line) still passes this gate as long as the three content facts and the
  truncation marker survive, which may be looser than the ruling's intent — named as a judgment call.
- **`docs/01` §8's own stderr invariant holding at the SOURCE** — this gate observes the WIRE reply
  only; it does not independently assert `cappedWriter`'s stderr buffer is never read by the fix (that
  would require a white-box check inside `services/sandbox`, a different unit's own surface). A fix
  that happens to read stderr internally but never lets ANY of its bytes escape the sanitizer would
  still pass this gate and arguably still honor the invariant in spirit; a fix that patches the
  sanitizer FROM stderr (rather than the wrapper's own stdout-side self-report, as D-C14 specifies)
  would also pass this gate without being caught as the wrong mechanism — named as a hole, not closed.

### Acceptance (round 83) — `24CODE-P61` closes

`b79` (`a1e85cf35`) fixed `wrapperFor`'s `PythonUnittest` extraction: instead of taking the failure
text's literal last line, it scans lines in reverse and takes the first non-blank line that does not
start with a diff-marker/continuation character (`" "`, `"+"`, `"-"`, `"?"`) — this is the exception
declaration line for both the pre-existing bare-scalar shape (one candidate line, unchanged
behavior) and the newly-covered non-scalar shape (a difflib diff block follows it).

Re-verified directly against the fix: `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run
TestGCodebg -v ./gates/code/...` — all four subtests PASS, including
`TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment`.

One mutant added: `g-codebg-unittest-last-line-not-scanned.sh` — reverts the reverse scan back to
the bare `tb_text.rstrip().splitlines()[-1]` it replaced, reproducing exactly the regression
`24CODE-P61` measured (a future "simplification" back to the one-liner, on the same wrong assumption
the original code made). Verified individually in the foreground:

```
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codebg-unittest-last-line-not-scanned.sh
  g-codebg-unittest-last-line-not-scanned.sh: RED  (gate ^TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment$ caught it, GREEN before)
```

Tree clean after. `sh scripts/mutants.sh --verify-applies gates/code` → all recorded mutants apply,
0 rot (count below). `G-CODEbg` is DONE, including the widening. `24CODE-P61` closes on this
acceptance.

### D-26 — `python.unittest`/`python.syntax` jail-internal failures, unrelated to the model's own code (`24CODE-P60`)

**Numbering note:** the next number this file has not yet claimed, same "collision blocks nothing"
precedent as `D-25`. The finding is filed directly in `OPEN-FINDINGS.md` (`24CODE-P60`, operator's
hand, 2026-10-15 09:25) rather than through a `DECISIONS-LOG.md` `D-C` ruling — no reserved-set
question was raised, so none was needed.

The finding's own measurement, restated as two frozen properties:

1. **`python.unittest` must resolve a sibling import.** A test module that does
   `from <sibling> import <name>`, where `<sibling>.py` is a real file already present next to it in
   the mirror, must run and report on the test's own outcome — never fail the whole check on
   `ModuleNotFoundError` for a module that genuinely exists. `importlib.util.spec_from_file_location`
   loads a module by absolute path and, unlike a normal `import` statement, never adds the loaded
   file's own directory to `sys.path` — so the mirror root must be on the import path some other way.
2. **`python.syntax` must never write.** A read-only "does this file parse?" check must not attempt
   any filesystem write as a side effect, regardless of where this host's `sys.pycache_prefix` points
   or whether the jail's write-confinement would allow or deny that write — the check's own verdict
   must never depend on either.

**Property (G-CODEbh), observed against a REAL jail.** Driven directly against a REAL
`codeagent.RegisterTools` registry wired to a REAL jail (`sandbox.NewRunner()` — real
`sandbox-exec`+`python3`, same construction as `G-CODEbg`): for property 1, `reg.Invoke(ctx,
"run_check", {"check_id": "python.unittest", ...})` on a mirror containing both a sibling module and
a test importing it must return `outcome == "ok"`. For property 2, the same call with
`check_id == "python.syntax"` on syntactically valid source must return `outcome == "ok"` AND, walked
after the call, the mirror root must contain no directory named `__pycache__` anywhere under it —
both halves checked, since either one alone would miss one of the two measured failure shapes (denied
write → wrong outcome; permitted write → landed `__pycache__`, outcome incidentally still "ok").

New file `gates/code/g_code_bh_test.go` (authored at r81, left uncommitted that round — see
`REPORT-CODE-b78.md` and `REVIEW-CODE-r82.md`), reusing `bgRealRegistry`/`bgSeed`/`bgInvoke` from
`g_code_bg_test.go` unchanged — no new Go symbol in any other file, no new lever on anything this
package does not already expose.

Expected RED at authoring, verified directly against the then-current, unfixed `wrapperFor`:
`TestGCodebh_UnittestImportsMirrorSibling` failed with `ModuleNotFoundError: No module named 'calc'`
(visible through D-25's own sanitized diagnosis); `TestGCodebh_SyntaxCheckNeverWritesIntoTheMirror`
failed with `PermissionError` on this box (`sys.pycache_prefix` under
`~/Library/Caches/com.apple.python/...`, outside the jail's write scope) — a syntactically valid file
failing the check outright. Both failure shapes are named verbatim in `REPORT-CODE-b78.md`'s own
"Confirmed RED before the fix" block.

### Acceptance (round 82/r82) — `G-CODEbh` is DONE

`b78` landed `services/codeagent/check.go`'s `scPreamble(mirrorRoot string)` (the `sys.path.insert(0,
mirrorRoot)` line, shared by all three wrappers) and replaced `python.syntax`'s `py_compile.compile`
call with the `compile()` builtin, in memory, never touching the filesystem (`553922b5e`).
Re-verified directly against the real jail: `CGO_ENABLED=1 go test -tags "gate livegate" -count=1
-run 'TestGCodebh_UnittestImportsMirrorSibling|TestGCodebh_SyntaxCheckNeverWritesIntoTheMirror' -v
./gates/code/...` — both PASS.

Two mutants added, each isolating one of the two properties, neither sharing a reaching call with the
other:

- `g-codebh-no-syspath-insert.sh` — disables the `sys.path.insert(0, mirrorRoot)` line in
  `scPreamble` (replaced with a no-op `pass` statement that still consumes the same `%s` format
  verb, so the mutation stays syntactically valid Python), reproducing the exact pre-fix defect for
  property 1: the mirror root is never added to the import path, so a sibling import raises
  `ModuleNotFoundError` again. A real ship-able regression: a future edit to `scPreamble` that
  reorders or guards the insert and accidentally short-circuits it.
- `g-codebh-syntax-reverts-to-py-compile.sh` — reverts `python.syntax`'s in-memory `compile()` call
  back to `py_compile.compile(path, doraise=True)`, reproducing the exact pre-fix defect for property
  2: the read-only check attempts its own bytecode-cache write again, either denied by the jail or
  landing a `__pycache__` directory inside the mirror. A real ship-able regression: a future
  "simplify the syntax check" edit that reaches for the stdlib's own `py_compile` module instead of
  the builtin, not realizing it writes.

Each verified individually in the foreground (`sh scripts/mutants.sh --apply
gates/code/mutants/<name>.sh`, own Bash call): both **RED, GREEN before** the mutation, each caught
by exactly the subtest its own regression touches. Tree clean after each (`git status --porcelain --
gates cmd services api core scripts superConductor` empty).

Per the standing `24CODE-P29` rule (this round's own commits touch `gates/code/mutants/`, applying
mutations to `services/codeagent/`): `sh scripts/mutants.sh --verify-applies gates/code` —
**all 92 recorded mutants still apply, 0 rot.**

`G-CODEbh` is DONE. `24CODE-P60` closes on this acceptance. `24CODE-P61` (prover pass 22,
`python.unittest`'s diagnosis collapsing to a bare difflib fragment on any non-scalar `assertEqual`)
is the next actionable HIGH on this same file — per its own row, it does not block `24CODE-P55`/run-4
by itself, but should land before or alongside whoever next touches `check.go`'s diagnosis path.

### What G-CODEbh cannot see

- **`python.run`** also gained the mirror-root-on-`sys.path` fix for free (`scPreamble` is shared),
  but this gate only exercises `python.unittest`'s sibling-import case. No fixture here exercises a
  `python.run`'d script importing a mirror sibling — not a regression (`python.run` could already
  `exec` arbitrary top-level code before this fix), just an untested path, parity with property 1.
- **`python.syntax`'s own raise shape** — a genuinely invalid file still goes through `_sc_diag`'s
  `SyntaxError` special case (file-path-free by construction, per D-25); this gate's own subtest uses
  syntactically VALID source only, so it does not independently re-confirm that D-25 property still
  holds on `python.syntax`'s new in-memory `compile()` call specifically — named, not assumed broken.

## Amendment (round 84/r84) — `24CODE-P62` item 2, the success-path diagnosis gap

### D-27 — a PASSING check reports success, not silence (`24CODE-P62` item 2)

Filed by the operator's hand 2026-10-15 11:25, from the same 8-request live probe that found item 1
(windowing, `G-CODEbc` above): `D-25`/`D-26` (`G-CODEbg`/`G-CODEbh`) made a FAILING check's reply carry
a sanitized diagnosis; nothing made a PASSING check's reply carry anything at all.
`wrapperFor`'s three branches (`services/codeagent/check.go`) all share one shape on success —
`sys.exit(0)` with no `print` call of any kind — so `runCheckResult.Stdout` comes back empty and
`Notice` is never set by the success path either. The measured consequence (`24CODE-P62`'s own
probe): the model ran `python.unittest` against its own fix, the suite passed for the first time on
this tree, and the model's NEXT turn still could not tell the suite had passed — nothing in the reply
said so.

The property, restated as what a reply must carry on each check id's own PASSING run (the builder's
own choice of exact field and wording, this CONTRACT does not freeze either, same "observe the effect"
discipline D-25/D-26 already set): `python.unittest` names the counts actually run (e.g. "ran 2 tests:
OK" or equivalent, matching the SAME "ran N ... OK/0 failures" shape a reader of D-25's own failure
format would expect as its mirror image); `python.syntax` says the file compiled/parsed cleanly;
`python.run` says the script exited zero (and still carries whatever ordinary stdout the script itself
printed — this property adds a success SIGNAL, it does not suppress real output). None of the three
may answer success with an empty string.

### G-CODEbi (D-27, `24CODE-P62` item 2)

Drives `RunCheck` through the same real-jail harness `G-CODEbg`/`G-CODEbh` already use
(`bgRealRegistry`/`bgSeed`, `g_code_bg_test.go`, reused unchanged — no new lever), one subtest per
check id, each seeded with a script that PASSES outright:

- `python.unittest` against a module with one passing test — the reply must carry non-empty REAL
  diagnosis and name the run count ("1" somewhere in it).
- `python.syntax` against syntactically valid source — the reply must carry non-empty real diagnosis.
- `python.run` against a script that exits cleanly with no output of its own — the reply must still
  carry non-empty real diagnosis (a success signal, not merely "whatever stdout happened to exist").

**Measured while authoring, not assumed — a first draft was itself vacuous (docs/04 #9).** `bgInvoke`
(`g_code_bg_test.go`) concatenates `Notice`+`Stdout` raw off the wire; `runCheckHandler`
(`services/codeagent/tools.go`) passes `Stdout` through `guard.Spotlight` UNCONDITIONALLY, and
`Spotlight("")` still returns a several-line, non-empty `[SYSTEM: ... UNTRUSTED-<token> ...]` fence —
so a "is `bgInvoke`'s reply non-empty" check PASSED even against the real, unfixed, truly-silent
success path (confirmed by running the draft and reading its own unexpected PASS, not by inspection
alone). `G-CODEbi` therefore does NOT reuse `bgInvoke`; its own `biInvoke` (`g_code_bi_test.go`) calls
`guard.Unspotlight` on the wire `Stdout` field FIRST and asserts against the recovered text, so an
empty-but-framed reply reads as empty, as it must.

Expected RED at authoring, verified directly against the current, unfixed `wrapperFor` with the
corrected `biInvoke`: every branch's `sys.exit(0)` case has no `print` before it, so the recovered text
is empty for all three ids — see `REVIEW-CODE-r84.md` for the verbatim run.

No mutants written this round — nothing built yet to mutate (D-27's fix does not exist), same
precedent every other pre-build amendment in this file follows.

---

## Amendment (round 86/r86) — `D-C15`'s ruling (`24CODE-P62` third measurement) on the hand's own
re-probe of b81/b82's build (items 1+2 accepted this same round, above)

### D-28 — the windowed `edit` reference is a positive-fact VALUE, never a word read as a negation

`ops/conductor/DECISIONS-LOG.md` `D-C15` item 1: with D-23/items 1+2 built and accepted, the hand's
re-probe measured turn 6 reasoning on seeing `editDataWindowRef`'s own text —
`"[omitted: data applied earlier, tool_call_id %q op %d]"` — as *"That seems wrong. We didn't actually
modify the file,"* and re-editing a file that was already correct. The word "omitted" (and, to a lesser
degree, "earlier") reads as a negation to the model even though the windowing itself is correct. The
property: the reference is a VALUE stating the fact plainly — `"<applied: N bytes to <path>>"` — and
carries nothing else: no `tool_call_id`, no "earlier", no "omitted", no sentence addressed to the
model.

### G-CODEbj (D-28)

Drives a REAL `agent.Loop` + the REAL `codeagent` tool registry (`awaxSeededFixture`, reused unchanged)
through three successive `edit` calls on three distinct paths/sizes, then inspects the final wire
request's two OLDER edits' own windowed `data` field: it must equal
`fmt.Sprintf("<applied: %d bytes to %s>", originalByteLen, path)` exactly, and must not contain
`"omitted"`, `"tool_call_id"`, or `"earlier"` (case-insensitive) anywhere. No new Go symbol — this
drives the EXISTING `windowEditArgs`/`editDataWindowRef` machinery and only checks its output text.

Expected RED at authoring, verified directly against the real, unfixed `editDataWindowRef`: the
windowed data for both older edits is the literal old-format string, carrying all three forbidden
substrings — see `REVIEW-CODE-r86.md` for the verbatim run.

No mutant written this round — nothing built yet to mutate.

### D-29 — the step cap gets one tool-less, forced-answer turn before giving up

`D-C15` item 2: with the reference text and the argument-survival fix in place, the hand's same
re-probe measured turn 7 reasoning *"We need to produce final answer: summary of what we did and
why"* — and then turns 7–8 spent re-reading and re-checking instead of answering, because every turn
still offers a tool to call; the task hits `maxSteps=8` with `finished: false` even though the model's
own real work was already done. The property: once `maxSteps` is exhausted without a Final, `Loop.Run`
makes exactly ONE more model turn — the same (windowed) transcript, no tools offered (so it cannot
itself call one — this turn can never loop), and a closing user turn asking, verbatim, for a plain-text
summary: `"You have used all tool steps. Write the plain-text summary of what you did and why now."`
This extra turn is never counted against `maxSteps`. If the model answers with content, the task
finishes successfully with that content — a real finish, not an error. If it does not, the terminal
stays EXACTLY as honest as today: `Loop.Run`'s existing "reached maxSteps" error, unchanged, since
`eval/code_bakeoff.py`'s own `STEP_CAP_MARKER = "reached maxSteps"` is what classifies a row
`terminal=="step_cap"` — losing that substring would silently reclassify every step-capped row as
`terminal=="error"` in the bake-off. This CONTRACT does NOT freeze a mechanism (a new `Message` field,
a second `Model` capability, or something else) for how the builder signals "this is the tool-less
closing turn" to the wire layer — only the WIRE EFFECT a real engine must observe and what `Loop.Run`
must return, per this role's own "observe the effect, not a proxy" discipline. Not a change to
`codeMaxSteps` (D-C15's own closing line).

### G-CODEbk (D-29)

Drives a REAL `agent.Loop` (bound at a small `bkMaxSteps=3`, not `codeMaxSteps`) through the REAL
`ollamaCodeModel` (`codeApAqProvider`) against a fake HTTP engine that always answers a `list` tool
call for the first `bkMaxSteps` requests, then scripts the request AFTER that (the one and only extra
turn, if the product makes it) with either real content or empty content:

- **content case:** exactly `bkMaxSteps+1` requests total; the cap request's own wire body carries no
  `"tools"` key at all, `"tool_choice":"none"`, and its own last message is `role:"user"` with content
  exactly the frozen closing sentence; `loop.Run` returns the cap turn's own content with a nil error.
- **no-content case:** still exactly `bkMaxSteps+1` requests (the cap turn is ATTEMPTED regardless of
  what it gets back); `loop.Run` returns an error containing `"reached maxSteps"` (`STEP_CAP_MARKER`
  preserved) and an empty result.
- Both cases also confirm the first `bkMaxSteps` (ordinary) requests DO carry `"tools"` and do NOT
  carry `tool_choice:"none"` — the baseline the cap turn's own property is isolated against.

No new Go symbol referenced anywhere in this gate — it compiles today against the existing
single-method `agent.Model` interface and the existing `ollamaCodeModel`/`codeApAqProvider`.

Expected RED at authoring, verified directly against the real, unfixed `Loop.Run`: both subtests
observe exactly `bkMaxSteps` requests, never `bkMaxSteps+1` — `Loop.Run` returns its ordinary "reached
maxSteps" error immediately once the `for` loop is exhausted, so no extra request is ever made and the
fake engine never sees one. Confirmed no rot elsewhere: `CGO_ENABLED=1 go test -tags gate -count=1
./gates/code/...` → only these three new subtests (`G-CODEbj`'s one test, `G-CODEbk`'s two) FAIL;
`gofmt -l gates/code/g_code_bj_bk_test.go` clean; `CGO_ENABLED=1 go vet -tags gate ./gates/code/...`
clean; `CGO_ENABLED=1 go build ./...` clean.

No mutant written this round — nothing built yet to mutate.

---

## Change log

*Created 2026-10-11 (empty where nothing has changed yet).*

| Date | Change | Reason |
|---|---|---|
| 2026-10-12 | `g_code_test.go`'s `GCODEg_tools_actually_ran` amended: added a `change_set`/`ChangeSet.Note` check alongside the existing event-shape check. | Acceptance mutant pass (REVIEW-CODE-r6.md) measured the gate as written to be VACUOUS against its own named defect — `mutants/g-codeg-canned-tools.sh` (fabricate matching `tool` events via `emit` without ever driving the real registry) applied clean and the gate STAYED GREEN, because nothing independent of the event's own self-reported fields was checked. `ChangeSet.Note` is internal to the real `edit` handler and unreachable from a canned event, so it is the one witness that survives. Re-verified RED after the amendment. Per `gates/README.md` + this role's §4: "adding a gate at acceptance is legitimate only when the acceptance itself exposed a hole in the protocol" — measured, not assumed. |
| 2026-10-12 | Recorded `H-code-f` (no gate added here — see `gates/L3.9/CONTRACT.md`'s `G-L39-C13d` for the mechanism this unit's own record-corruption consequence inherits). | `24CODE-P4` (prover pass 1) — a HIGH, reviewer-lane, actionable OPEN finding whose mechanism lives in `services/codeagent` (gated) but whose HTTP-wiring consequence lives here and has no executable subtest this unit's fixture harness can drive without a product-code synchronization seam. |
| 2026-10-12 | `H-code-f` reviewed, left OPEN (not discharged). `REPORT-CODE-b6.md` added the fix its own prose names: `streamTask` (`cmd/scd/code.go`) now re-checks `e.session == session` under `e.mu` immediately before record/serve and discards (an `error` SSE event, no record call) on mismatch. This is a deliberate, explicit check, not an emergent side-effect of `G-L39-C13d`'s mirror-level fix — so the CONTRACT's "closed as a measured corollary" branch does not apply; nothing OBSERVED this check firing, only read. The other branch (a mid-task pause seam) is still absent. A white-box test constructing `codeEngine` directly and driving `streamTask` with a scripted `agent.Model` that calls `closeSession()` mid-`Turn` would reproduce the interleaving deterministically without a product seam — but it would have to live in `cmd/scd` (package `main`, where `codeEngine`'s fields are unexported) rather than under `gates/`, and `gates/README.md` is explicit: "Do not create a second place for tests to live." Declined for that reason, not for lack of a mechanism. `H-code-f` stays OPEN, same two discharge conditions, until either the builder adds the pause seam or a future round finds a way to drive this from inside `gates/`. | `REVIEW-CODE-r8.md` — acceptance round for `G-L39-C13d`; checked whether the now-landed fix also closed this hole. It does not, by this role's own evidentiary standard ("never say a thing is done because it looks done"). |
| 2026-10-12 | **Amendment: added G-CODEh (`GET /v1/code`), G-CODEi (`POST /v1/code/check`), G-CODEj (`GET /v1/code/file`), G-CODEk (`POST /v1/code/apply`), G-CODEl (`POST /v1/code/revert`), each a real-binary subtest extending the existing `TestCode` harness; froze the session/`apply_id` identity requirement (D-3) the accepted wire shape names but no package or handler mints yet; recorded `H-code-g`/`H-code-i`.** Verified RED (below) — every new subtest fails against the unmounted routes, by 404/connection-refused or (where the route happens to 404 with a non-JSON body) a decode failure, exactly `gates/README.md`'s correct starting state. No implementation read beyond what G-CODEa–g already read. | `24CODE-P3` item 1 (`OPEN-FINDINGS.md:398`) — the only actionable HIGH this round per `ops/conductor/ADDENDUM.md` §4 (item 2's derivation half closed at r10; `H-code-f` stays reviewer-reviewed-OPEN, not re-litigated); `REPORT-CODE-b9.md`'s own stated next step. |
| 2026-10-12 | **Amendment (round 3): added G-CODEn (C12) — three subtests extending `TestCode`'s existing `GCODEk`/apply flow, asserting `apply` is a registered, present capability (`never-fired`→`exercised`, with an all-refused call NOT marking it exercised). Discharged `H-code-c`.** Verified RED against the real handler: `registerCodeCapability` registers only `"code"` today, so `/v1/status` has no `apply` key at all (`go test -tags "gate livegate" -run TestCode$ -v`, 3/3 new subtests FAIL, all 17 pre-existing subtests still PASS, no rot). Attempted and WITHDREW a second gate for `24CODE-P3` item 4's remaining half (model-store/app-bundle forbiddance, C1) — recorded as `H-code-j` with the two concrete, measured reasons it does not fit this harness, rather than silently skipped or faked. | `24CODE-P3` item 5 (`OPEN-FINDINGS.md:398`) and item 4, per `ops/conductor/ADDENDUM.md` §4 (both actionable HIGH sub-items of the same row; item 5 fit this round's harness cleanly, item 4 measurably did not) — `REVIEW-CODE-r15.md`'s own "next actionable work" naming. |
| 2026-10-12 | **Acceptance mutant pass for G-CODEn (round 17), after `b15` landed the `apply` capability registration.** Three mutants added: `g-coden-apply-never-registered.sh` (drops the `apply` registration entirely, reproducing the original `/v1/status` has no `apply` key defect — narrow gate, since `statusBefore` is read before any `t.Run`), `g-coden-all-refused-marks-exercised.sh` (hoists the `Invoke` call out of the `len(rec.Applied) > 0` guard, so an all-refused call wrongly flips `apply` to exercised — `docs/04` #14 one level down from `G-CODEf`), `g-coden-real-write-never-exercised.sh` (drops the `Invoke` call from `apply()` entirely, so a real write never exercises the now-registered capability — the two latter mutants use `TestCode$`, matching `g-codek`/`g-codel`'s own recorded reason: their subtests depend on `sessionID`/`changeSet.ID`/`applyID` minted by earlier `t.Run`s). `sh scripts/mutants.sh --apply-live gates/code` (full-unit sweep, foreground): all 13 recorded mutants (10 pre-existing + these 3) made their gate RED, GREEN before each mutation — no rot in the pre-existing 10. `G-CODEn` is DONE. | `24CODE-P3` item 5's acceptance — `b15`'s fix (`cmd/scd/code.go`, `registerCodeCapability`/`apply()`) made `G-CODEn` green; this round's mutant pass is what makes that green mean something, per this role's §3/§6 ("never accept a unit without a mechanical mutant pass"). |
| 2026-10-12 | **Amendment (round 4): added G-CODEm (C1) and G-CODEo (C12, D-3), per the operator's ruling `24CODE-P10` (`af1d59e0a`) on the reviewer's own withdrawn `H-code-j`.** G-CODEm asserts `POST /v1/code/workspace`'s `422` carries `{error, refusal}` and that the model store root (`inference.ResolveStoreRoot()`) and the app root (fallback leg: the directory holding the fixture binary) are each refused `refusal:"appliance-path"`, with a fresh temp dir as the accept control. G-CODEo asserts the task result's `session` field equals the open session id, never `""`. Discharged `H-code-j`. Verified RED against the real handler: posting the store root and the app-root directory both return `200` today (the forbidden set does not name either), and the task result's `session` field is `""` regardless of the open session (`cmd/scd/code.go:820`, `Session: ""` hardcoded) — `go test -tags "gate livegate" -run TestCode$ -v`, new subtests FAIL, all pre-existing subtests PASS, no rot. `bootFixtureBinary`'s signature extended to also return the clone directory (test-harness-only change) so G-CODEm's app-root case has a real path to post. | `24CODE-P10` (HIGH, `OPEN-FINDINGS.md`) — the operator's own ruling names the standing order explicitly: "reviewer gates RED, builder builds, mutant pass." |
| 2026-10-12 | **Acceptance mutant pass for G-CODEm/G-CODEo (round 18), after `b16` landed the fix (`d8f29df50`/`7d9ad848a`: `applianceForbiddenPaths`'s extended signature, `writeCodeWorkspaceRefusal`'s `{error,refusal}` switch, `applianceAppRoot`'s run-dir-collision step, `streamTask`'s session stamp).** Four mutants added: `g-codem-store-root-not-forbidden.sh` and `g-codem-app-root-not-forbidden.sh` (each drops one parameter's append from `applianceForbiddenPaths`, reproducing `H-code-j`'s own proxy failure — the registration still 422s, but with the UNRELATED `"over-cap"` code instead of `"appliance-path"`, since the mirror's size walk still runs); `g-codem-refusal-code-dropped.sh` (drops the `ErrAppliancePath` case from `writeCodeWorkspaceRefusal`'s switch, so a genuine appliance-path refusal reaches the wire with `refusal:""` — the 422 status alone would stay green over this, which is the whole reason G-CODEm asserts the closed code and not just the status); `g-codeo-session-not-stamped.sh` (reverts `streamTask`'s result event to the original hardcoded `Session: ""`). The two store-root/app-root mutants and the refusal-code mutant use the narrow per-subtest `.gate` pattern (each subtest computes its own path locally — `inference.ResolveStoreRoot()`, the harness's `clone` return, `t.TempDir()` — independent of any earlier `t.Run`'s closure state); `g-codeo`'s mutant uses the broad `TestCode$` anchor, matching `g-codej`/`g-coden`'s own recorded reason (`sessionID` is minted inside an earlier `t.Run`, so a narrower pattern would read it as `""` on the UNMUTATED baseline too — INCONCLUSIVE, not a real RED). `sh scripts/mutants.sh --apply-live gates/code` (full-unit sweep, foreground): all 17 recorded mutants (13 pre-existing + these 4) made their gate RED, GREEN before each mutation — no rot in the pre-existing 13. `G-CODEm`/`G-CODEo` are DONE. | `24CODE-P10`'s acceptance — `b16`'s fix made `G-CODEm`/`G-CODEo` green; this round's mutant pass is what makes that green mean something, per this role's §3/§6 ("never accept a unit without a mechanical mutant pass"). |
| 2026-10-12 | **Amendment (round 5): added G-CODEp (C9, C11, C13), per the operator's ruling `24CODE-P11` on the `24CODE-P7` fork.** Four new `TestCode` subtests extend `codePauseMarker`/sentinel-file machinery this amendment also adds to the test harness: a task paused mid-run (fixture-side, on task text `CODE_GATE_PAUSE`) then superseded by `POST /v1/code/close` or by a second `POST /v1/code/workspace` must end its stream in exactly one `error`, never a `result`, with the record's row count unchanged; the same pause resumed cleanly must serve and record exactly one `result`; the same pause left unresumed must fail its own 10s bound honestly (C11: one `result`, `Finished:false`, still recorded — nothing superseded it). Named the exact lever `H-code-f`/`24CODE-P4` lacked: `cmd/scd/code_gate.go`'s `codeScriptedProvider` gains the pause, gate-build-only, so `cmd/scd/code.go` is not touched. Verified RED against the real (unfixed) fixture: `go test -tags "gate livegate" -run TestCode$ -v` — all 4 new `GCODEp_*` subtests FAIL identically (`waitForPauseSentinel` times out at 10s: the pre-fix fixture never writes the first sentinel because it does not recognize `CODE_GATE_PAUSE` at all), all 23 pre-existing subtests still PASS, no rot. `H-code-f` stays OPEN — this amendment names the gate and the lever, it does not itself discharge the hole; discharge is on `G-CODEp`'s acceptance (operator's own stated order). | `24CODE-P11` (HIGH, `OPEN-FINDINGS.md`) — the operator's ruling on the `24CODE-P7` fork, filed `c335c6db8`, names the gate's exact shape and the standing order: "reviewer writes the gate ... builder adds the scripted task ... reviewer runs the mutant pass." |
| 2026-10-12 | **Fixed `GCODEp_close_while_paused_discards_the_result`'s own assertion: `/v1/code/close`'s status is `204`, not `200` — `docs/07-APP-API.md:164`'s frozen contract, and the one status every other close call in this file already expects (the only reason no earlier subtest tripped on it is that none of them checks that call's status). Flagged by `b17` (`REPORT-CODE-b17.md`) as a reviewer-owned bug it could not fix; corrected here, one line, before running the acceptance pass below.** Re-verified: all 4 `GCODEp_*` subtests PASS against `b17`'s fixture (`f9176828b`), 23 pre-existing subtests PASS, no rot. | `b17`'s own report — a gate-authoring bug named by the builder, not a product defect; this role's own rule ("never fix a reviewer bug yourself" applies to the BUILDER, not to the reviewer correcting its own prior round's mistake). |
| 2026-10-12 | **Acceptance mutant pass for G-CODEp (round 19), after `b17` landed `cmd/scd/code_gate.go`'s pause lever (`f9176828b`) and the close-status correction above.** One mutant added: `g-codep-no-supersede-recheck.sh` — hardcodes `superseded := false` in `streamTask` instead of comparing `e.session != session`, reproducing `H-code-f`'s own named defect (the post-run re-check existing only as an unobserved claim). Broad `TestCode$` anchor, matching `g-codeo`/`g-codej`/`g-coden`'s own recorded reason (an alternation over the two narrow subtest names risks `go test -run`'s `/`-splitting; the full sequential run still observes both affected subtests' PASS→FAIL). `sh scripts/mutants.sh --apply-live gates/code` (full-unit sweep, foreground): all 18 recorded mutants (17 pre-existing + this one) made their gate RED, GREEN before each mutation — no rot in the pre-existing 17. `G-CODEp` is DONE. **`H-code-f` is DISCHARGED and `24CODE-P4` CLOSES with it** — the re-check is now OBSERVED firing (the close/supersede subtests), not merely read off the source. | `24CODE-P11`'s acceptance — `b17`'s fixture-side pause lever made `G-CODEp` green; this round's mutant pass, over the corrected gate, is what makes that green mean something (this role's §3/§6). |
| 2026-10-12 | **Amendment (round 6): added G-CODEq (C9, D-3), per the prover's finding `24CODE-P12`.** One new `TestCode` subtest: session 1 applies a real edit, session 2 re-registers the SAME workspace path while apply's record-insert step is still unlocked (fired over real HTTP, no product-code pause lever — `apply` has no agent-loop turn to hook the way `G-CODEp`'s fixture hooks `streamTask` — instead swept across 8 delays × 3 reps between the two POSTs, calibrated against a scratch probe of this box's actual window, ~50–250µs, an order of magnitude narrower over HTTP than `24CODE-P12`'s own in-process measurement). Asserts: across every trial that produces a usable `apply_id`, a subsequent revert naming it must never report `applied` non-empty while a DIFFERENT session is the one currently open. Verified RED against the real (unfixed) handler: `go test -tags "gate livegate" -run TestCode$ -v` — two independent runs, 9/24 and 11/24 trials corrupted the superseding session's workspace (restoring the stale session's pre-apply bytes with no error, no refusal); the remaining pre-existing 27 subtests still PASS both runs, no rot. The gate's own calibration risk (a host whose real window falls entirely outside the swept range would read a false PASS) is named in "What these five gates CANNOT see" above, not hidden — the acceptance mutant pass is what will actually certify this gate observes the effect, not this round's RED measurement alone. | `24CODE-P12` (HIGH, `OPEN-FINDINGS.md`) — filed by the prover; `codeEngine.apply`'s record-insert step never rechecks session identity before writing into `e.applies`, and `revert`'s wire request carries no session field to check against even if it tried. |
| 2026-10-12 | **Amendment (round 7): added G-CODEr (C2, boot sweep) and G-CODEs (C2, zeroize reach), per `24CODE-P3` item 3 ("the mirror root is in the boot sweep and in zeroize's set, the way the compute plaintext root is") — `gates/L3.9/CONTRACT.md`'s own `§Holes` item 2 names this unit as where that obligation is carried.** Two NEW test files (not `TestCode` subtests — neither needs the fixture/jail harness): `g_code_sweep_test.go` (`//go:build gate`, no sealed mission needed — the boot sweep runs before any mission is provisioned) plants an orphaned `<run-dir>/code/mirror-*` directory with a canary file, boots a fresh plain `scd` against the same run dir, and asserts the canary is gone afterward, plus a control boot with no orphan present. `g_code_zeroize_test.go` (`//go:build gate && livegate`, needs a sealed mission + RAM scratch, same split `gates/operator-runtime`'s `G-OPRT-a` already draws) boots a sealed `scd` with an operator pubkey, plants a mirror directory with real content AFTER boot (simulating an open session's edits), fires a valid `/v1/operator/zeroize` grant, and asserts the content is gone afterward. Verified RED against the real, unmodified `cmd/scd/main.go`: `go test -tags gate -run TestGCoder -v ./gates/code/` — the canary SURVIVES the fresh boot (`main()`'s boot sweep never names `codeRoot()`); `go test -tags "gate livegate" -run TestGCodes -v ./gates/code/` — the canary SURVIVES a `200 {"zeroized":true}` zeroize (the `shredHalves` composition never appends a half for it). No mutant written this round — RED gates against already-shipped, unmodified code, nothing to grade yet (same reasoning `G-L39-C6h`'s own first round, `r14`). | `24CODE-P3` item 3 (`OPEN-FINDINGS.md:398`), per `ops/conductor/ADDENDUM.md` §4 — the only remaining actionable HIGH sub-item of that row this round (item 6, `refs[]`/`check_id`, is the other; this amendment does not touch it) once `24CODE-P9`'s own deterministic half was found already accepted (`G-L39-C6h`, `r15`) and its race-only half already correctly deferred (`gates/L3.9/CONTRACT.md` `§Holes` item 6) rather than re-opened with no new reproduction. |
| 2026-10-12 | **Amendment (round 8): added G-CODEt (C9, D-3) and G-CODEu (C8), per the operator's ruling `24CODE-P15` on BOTH of `REVIEW-CODE-r23.md`'s "Next actionable work" items (`24CODE-P14`'s two named options, and `24CODE-P3` item 6's D-item framing).** G-CODEt freezes a new `codeEngine` field (D-4), `readWorkspaceFile func(string) ([]byte, error)` — `apply`'s capture-after-write read and `revert`'s staleness read go through it instead of `os.ReadFile` directly — plus the gate-build pause lever that wraps it (sentinel files `code-gate-read-arm`/`-paused`/`-resume` under the run dir, bounded 10s), the same discipline `G-CODEp` established for pausing the model's own turn, extended to pausing one specific file read instead. One new `TestCode` subtest exercises three scenarios in sequence: a paused-then-resumed control with no competing actor; the "reopen answers first" branch (session superseded, revert must refuse); the "reopen waits" branch (supersession waits for the in-flight revert, which then completes normally and the reopen follows). G-CODEu adds D-5 (a fourth fixture script variant, `CODE_GATE_REFS`: read `a.py`, `run_check` `python.syntax`, Final `CODE_GATE_REFS_DONE`) and one new subtest asserting its result's `refs`/`checks[0].check_id` against the bytes/id actually used, with the already-captured main task's result (no `read`, `python.run`) as the empty-refs/different-check_id control. Both subtests extend `wireCodeResult` with the previously-undecoded `refs`/`checks` fields (new `wireRef`/`wireCheckSummary` types). Verified RED against the real, unfixed handler: `CGO_ENABLED=1 go test -tags "gate livegate" -run 'TestCode$' -v` — `GCODEt_revert_never_writes_after_its_session_is_superseded` FAILS at its own control step (the `code-gate-read-paused` sentinel never appears within the 10s bound — `readWorkspaceFile` does not exist yet, so the lever never fires, so this gate cannot even reach its race branches); `GCODEu_refs_and_check_id_carry_real_values` FAILS at its first assertion ("a task that read exactly one file must produce exactly one ref, got 0: []") — the fixture does not yet recognize `CODE_GATE_REFS` AND `result.Refs` is never populated by any path regardless. All 29 pre-existing subtests still PASS (including `G-CODEq`'s own sweep this run: 20/24 trials usable, 0 corruptions), no rot. `go vet -tags "gate livegate" ./gates/code/...` clean. | `24CODE-P15` (HIGH, `OPEN-FINDINGS.md`) — the operator's own ruling on both of `r23`'s named next-actionable items, with the standing order: "reviewer gates `G-CODEt` and the item-6 gate RED, builder builds both, mutant pass. Then `24CODE-P14` and `24CODE-P3` item 6 close." |
| 2026-10-12 | **Acceptance mutant pass for G-CODEt/G-CODEu (round 9/r25), after `b22` landed D-4's `readWorkspaceFile` seam + `revert`'s session recheck, and D-5's `readRefFromMirror`/`wrapCodeToolsForCheckID` (`6dd5f6fee`).** Three mutants added: `g-codet-revert-never-rechecks.sh` (hardcodes `revert`'s own post-staleness-read `superseded` recheck to `false`, reproducing `24CODE-P14`'s exact defect on `revert`'s write path — distinct from `g-codep`'s equivalent mutant on `streamTask`'s own recheck); `g-codeu-wrong-digest.sh` (stamps a canned all-zero digest instead of the SHA-256 of the bytes `readRefFromMirror` just re-read); `g-codeu-empty-check-id.sh` (parses `run_check`'s `check_id` arg in `wrapCodeToolsForCheckID` and discards it instead of storing it into `lastCheckID`) — the latter two are independent regressions on `G-CODEu`'s two fields, since `readRefFromMirror` and `wrapCodeToolsForCheckID` are unrelated code paths and either can regress without the other. **Also repaired a ROT found by `--verify-applies` before this round's sweep**: `g-codep-no-supersede-recheck.sh`'s anchor (the 3-line `e.mu.Lock(); superseded := e.session != session; e.mu.Unlock()` block) matched `streamTask`'s recheck uniquely when it was authored, but `b22`'s `revert` fix (D-4) landed a textually-identical 3-line block — the anchor now matched twice and `python3`'s own `count(anchor) != 1` guard correctly refused to apply blind. Widened to include `streamTask`'s distinguishing `sw.event(...)` follow-on line (one comparison, not a loosened check); re-verified ROT-free. `sh scripts/mutants.sh --apply-live gates/code` (full-unit sweep, foreground): all 24 recorded mutants (21 pre-existing + these 3) made their gate RED, GREEN before each mutation — no rot anywhere, including the just-repaired `g-codep`. `G-CODEt` and `G-CODEu` are DONE; `24CODE-P14` and `24CODE-P3` item 6 close (`OPEN-FINDINGS.md`). **Also discharged this round, per `24CODE-P15` ruling 1's own bound sub-item:** re-measured whether `24CODE-P9`'s race half is now gateable with D-4's lever in hand — it is NOT: D-4 wraps `codeEngine`'s own reads of the WORKSPACE path (`cmd/scd/code.go`), not `codeagent.Apply`/`Files`/`renderFile`'s internal MIRROR-path reads (`services/codeagent/changeset.go`, a different, frozen package); an equivalent lever there would extend `gates/L3.9`, which this tree's `BUILD-QUEUE.md` `Q-L3.9` entry authorizes extending only for `gates/L2.1`/`gates/wire` this cycle. Recorded on `24CODE-P9`'s own row, not invented here. | `24CODE-P15`'s acceptance — `b22`'s fix made `G-CODEt`/`G-CODEu` green; this round's mutant pass, plus the `g-codep` rot repair it surfaced, is what makes that green mean something (this role's §3/§6, and the standing rot-check discipline: "run the tree-wide rot check EVERY round"). |
| 2026-10-12 | **Amendment (round 9): `24CODE-P16`'s three rulings.** Ruling 1 — TIGHTENED `G-CODEt` in place (the "supersession answers, revert refuses" branch the operator ruled "no longer a pass" is removed; only "supersession waits" remains correct) and added `G-CODEv` (the same lock-span property, for `apply`, reusing D-4's existing lever on `apply`'s own capture-after-write read — no new lever needed). Ruling 2 — added `G-CODEw` (`H-code-g` discharge): apply and revert each append one linked `computation` record row, per `docs/07`'s now-named shape (same commit as `24CODE-P16`). Ruling 3 — added `G-CODEx`: the recorded row also carries the operator's own task text and each tool call (name, path, digest, outcome), C9's full list read in once rather than piecemeal. Recorded two new holes: `H-code-k` (`streamTask`'s own re-check-to-append window stays unobservable by this harness, per ruling 1's own words — "no gate can pause there"), `H-code-l` (`G-CODEw`'s fault-injection half, the same gap `H-code-b` already names for the task route). Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -run 'TestCode$' -v ./gates/code/...`): `GCODEt_revert_never_writes_after_its_session_is_superseded` and `GCODEv_apply_never_races_a_concurrent_workspace_reopen` both FAIL identically (the superseding `POST /v1/code/workspace` answers `200` while the paused act sits mid-flight — no lock-span exists today); `GCODEw_apply_and_revert_are_recorded_before_served` FAILS (no `computation` row with `act:"apply"` exists — neither `apply` nor `revert` calls `record(...)` at all today); `GCODEx_task_text_and_tool_calls_are_recorded` FAILS (the recorded row's `task` field decodes empty — `codeagent.Result` has no such field). All 25 pre-existing subtests PASS, no rot. `go vet -tags "gate livegate" ./gates/code/...` clean. No mutants written this round (nothing built yet to mutate against the tightened/new properties — the pre-existing `g-codet-revert-never-rechecks.sh` mutant stays as historical acceptance evidence for the SUPERSEDED branch `r25` accepted; it is not re-certified against the tightened gate this round, and a fresh mutant — "release the lock before the write," `24CODE-P16`'s own suggested shape — is acceptance-round work once D-6's lock lands). | `24CODE-P16` (HIGH, `OPEN-FINDINGS.md`) — the operator's own ruling, filed `b414d5093`, naming the standing order explicitly: "reviewer gates RED, builder builds, mutant pass." |
| 2026-10-12 | **Same amendment (round 9), separate item: added `G-CODEy` (C6), per `24CODE-P3` item 2 ("the change-set id binds the bytes... Gate it").** Confirmed `handleCodeApply` decodes `req.ChangeSet` and never uses it — `codeEngine.apply` takes no change-set parameter at all. Asserts a mismatched (well-formed, confirmed-different) change-set id does not apply the named file. Verified RED: the current handler applies `a.py` anyway with the wrong id. Positioned to run AFTER `GCODEl`'s revert (not before `GCODEk`'s first apply) so a reproduction here cannot perturb `GCODEn`'s own already-accepted precondition check; the file is force-restored on exit regardless of outcome. 26/26 pre-existing subtests PASS, no rot. | `24CODE-P3` item 2 (`OPEN-FINDINGS.md:398`) — the only remaining fully-specified, actionable HIGH sub-item on that row; items 1/3/4/5/6/7 are each separately closed or satisfied per their own citing rows. |
| 2026-10-12 | **Acceptance mutant pass for G-CODEt/v/w/x/y (round 10/r28) — the first full `--apply-live` sweep of all 31 recorded mutants to actually RUN TO A VERDICT (r27's own sweep was blocked on a stale exam-residue marker and never executed; the temp-mutant stranded at `ff27f6d5e` between r27 and r28 was a BACKGROUNDED, abandoned sweep, repaired forward by `3166b141a`, not a certifying run). Measured FOUR vacuous mutants, all genuine consequences of this cycle's own prior rounds landing, none a fresh authoring mistake: (1) `g-codet-revert-never-rechecks.sh` — CONTRACT's own round-9 text already named this one SUPERSEDED (the two-branch property it certified was ruled "no longer a pass"); retired, its replacement `g-codet-revert-releases-lock-before-write.sh` certifies the tightened property and is RED. (2) `g-codeq-no-insert-recheck.sh` — D-6's `actMu` now spans `apply`'s entire body, so the insert-recheck it mutates is always-true BY CONSTRUCTION, not by assumption; retired as H-code-m (discharged, see Holes). (3) `g-codek-applied-reports-requested-not-actual.sh` and (4) `g-coden-all-refused-marks-exercised.sh` — both certified correctly through every round up to and including r27's own (unrun) authoring, then went VACUOUS the first time the full sweep actually executed: `GCODEk_stale_apply_refused_and_untouched`'s workspace tamper, which both mutants' only reaching call depended on, ALSO shifts `changes.ID(mirror)` (G-CODEy's own check, added the SAME round, reads every noted file's LIVE workspace bytes via `Files()`'s diff rendering — the identical signal the per-file staleness check at `codeagent.Apply` uses) — so that call now takes G-CODEy's changeSetID-mismatch branch BEFORE ever reaching the code these two mutants target, with an indistinguishable wire response (`Applied` empty, `refused:"stale"` either way). MEASURED, not assumed: traced through `services/codeagent/changeset.go`'s `ID`/`Files`/`renderFile`/`workspaceBaseBytes`, confirmed structurally unavoidable for ANY caller who tampers a NOTED path (the overall id is sensitive to the exact same live-workspace-read signal the per-file check is), so no alternative tamper could have dodged it either. Repaired by adding `GCODEk_not_in_change_set_refused`: an apply naming a NEVER-NOTED path with the session's CURRENT (untouched, matching) change-set id — `codeagent.Apply`'s `cs.fileFor(noted=false)` branch refuses it `not-in-change-set` without reading or touching any noted path's bytes, so `changes.ID(mirror)` cannot shift and the call reaches the `len(rec.Applied)>0` guard and the final `Applied`-field assembly `g-codek`/`g-coden` mutate, same as `GCODEk_stale` did before G-CODEy's own check started intercepting it. Baseline re-run with the new subtest added (`go test -tags "gate livegate" -run 'TestCode$' -v`, unmutated): all subtests PASS including `GCODEk_not_in_change_set_refused`, 23.9s, no regression. Individual mutant re-verification against this committed state and the resulting full-unit sweep are this same round's next step (see `REVIEW-CODE-r28.md` for the actual verdicts — written AFTER they run, not before, per this role's own "your report is not evidence either"). | `24CODE-P16`'s acceptance, carried over three rounds (r26 gated, r27 authored mutants but could not run the sweep, r28 ran it and repaired what it found) — this round's mutant pass, and the rot it measured and fixed rather than assumed away, is what makes the green mean something (this role's §3/§6: "your report is not evidence either"; "run the tree-wide rot check every round"). |
| 2026-10-13 | **Amendment (round 11): added `G-CODEz` (C6, C9, C11, D-6, D-8), per the operator's ruling `24CODE-P22` on the prover's `24CODE-P21`.** Two new `TestCode` subtests. First half: while a `/v1/code/task` call sits paused mid-run (`G-CODEp`'s own lever), `POST /v1/code/apply`, `POST /v1/code/revert` (naming a real, earlier apply) and a third `POST /v1/code/task` each must answer `409 {error, refusal:"task-running"}` with the folder and the record unchanged; resuming lets the task end normally, and reverting the earlier apply afterward must then succeed ordinarily (the flag must clear). Second half: `apply` paused mid-flight at D-4's existing read-pause lever (the SAME call site `G-CODEv` already uses) must exclude a concurrent `/v1/code/task` from starting for the bound, reproducing `24CODE-P21`'s own exact race directly. Recorded `H-code-n` (the second half's pause point is after apply's real write, not at the earlier id-check-to-write window itself — the same scope limit `G-CODEt`/`G-CODEv` already carry, restated not re-derived). Caught and corrected a self-authored bug before this commit: the first draft's post-race control re-applied the same change-set id, which goes `stale` by ordinary (non-race) `services/codeagent` behavior once an apply has already succeeded, independent of any race — corrected to a post-race revert instead. Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -run 'TestCode$' -v ./gates/code/...`, two runs, 24.15s/24.44s): both new subtests FAIL for the reason the finding names (apply/revert/a-second-task proceed as `200` instead of refusing `409` while a task is in flight; a task completes well inside the 3s bound while an apply sits paused mid-flight). All 34 pre-existing subtests PASS both runs (`G-CODEq`'s own sweep: 21/24 and 23/24 usable, 0 corruptions), no rot. `go vet -tags "gate livegate" ./gates/code/...` clean. No mutants written this round — nothing built yet to mutate (same reasoning every prior authoring round in this file uses); acceptance-round work once the builder's fix lands. | `24CODE-P22` (HIGH, `OPEN-FINDINGS.md:417`) — the operator's own ruling, filed `8ef26d922`, naming the standing order: "reviewer gates RED (the gate), then builder." `24CODE-P21` (HIGH, `OPEN-FINDINGS.md:416`) closes on this gate's acceptance, not before. |
| 2026-10-13 | **Acceptance mutant pass for `G-CODEz` (round 11/r30), after `b3ef33ef1` landed D-8's in-flight flag.** Five mutants authored: `g-codez-apply-skips-inflight-check.sh` and `g-codez-revert-skips-inflight-check.sh` (each neutralizes its own `if e.taskRunning` guard to `if false`), `g-codez-task-skips-inflight-check.sh` (same shape on `streamTask`'s own check-and-set — never refuses a second in-flight task), `g-codez-flag-never-clears.sh` (the deferred clear never resets `taskRunning` to `false`), `g-codez-task-wrong-mutex.sh` (`streamTask`'s check-and-set locks `e.mu` instead of `e.actMu`, so it no longer contends with apply's/revert's whole-body hold). **`g-codez-task-wrong-mutex` measured GREEN on first run — a vacuous mutant, found by the reviewer's own mutant pass, not shelved.** Traced why: D-4's read-pause lever sits at apply's capture-AFTER-write read, which happens before `apply` ever touches `e.mu` — so the mutant genuinely frees `streamTask`'s check-and-set from contending with the paused apply's lock, exactly the defect it is meant to reproduce. The ORIGINAL second-half subtest's "proof" was a 3-second wall-clock race against the task's full, sandboxed 3-turn `run_check` script; real `sandbox-exec` spawn overhead can exceed 3s on its own, so an unblocked-but-slow task and a correctly-blocked task were indistinguishable under load — measured, not assumed, by this mutant run. **Repaired `GCODEz_apply_in_flight_blocks_a_new_task_from_starting`** (`gates/code/g_code_test.go`) to fire the task naming `codePauseMarker` instead of the ordinary fixture task, and assert the ABSENCE of its own pause sentinel for 2s while apply sits paused (a pure in-process write with no subprocess — an unexcluded task reaches it in milliseconds), then its PRESENCE within the ordinary 10s bound once apply releases `actMu`. This is a repair of HOW the property is observed, not a change to the property itself (docs/07's "a task cannot start while an apply or revert is in flight" is unchanged) — recorded here per this role's "never weaken a gate to make it pass; if a gate is wrong, fix it and record why." Baseline re-run after the repair (`CGO_ENABLED=1 go test -tags "gate livegate" -run 'TestCode$' -v ./gates/code/...`, unmutated): all 36 subtests PASS, 25.6s (down from the old race's ~27s), no regression. All five mutants then re-verified individually in the foreground (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`): all five RED, GREEN before each mutation. `G-CODEz` is DONE pending the operator's hand's full-unit `--apply-live` sweep (`ops/conductor/ADDENDUM.md` §0 — this tree's reviewer no longer runs it); citing whichever `ops/conductor/SWEEP-CODE-*.md` covers the commit that lands this is the acceptance's own next step. `24CODE-P21`/`24CODE-P22` close on that sweep's PASS, not before. | `24CODE-P22`'s acceptance — the standing order's own last step ("mutant pass"), and the vacuous mutant this pass found and fixed is what makes the eventual green mean something (this role's §3/§6: "your report is not evidence either"; "expect to be wrong, say so"). |
| 2026-10-13 | **Amendment (round 12): added D-9 (the record lever, PAUSE xor FAIL, the same family as `G-CODEp`'s model-turn pause and D-4's read-pause) and `G-CODEaa`/`G-CODEab`/`G-CODEac`, per the operator's ruling `24CODE-P17`.** `G-CODEaa` (ruling 1, `H-code-k`): a task's own record append PAUSED must block a concurrent `POST /v1/code/workspace` and a concurrent `POST /v1/code/close` from completing until it resumes and the result is served/recorded. `G-CODEab` (ruling 2, `H-code-l`): an apply or revert whose record append is FAILED must answer an error with the folder undone to what it was (apply: the pre-call bytes; revert: the applied bytes it started from, not the restored ones) and the apply_id still usable once the fail lever clears. `G-CODEac` (ruling 3, `H-code-b`): a task whose record append is FAILED must end in exactly one `error`, never a `result`, with `/v1/status` and the record untouched. Naming note recorded: continues past `z` as `aa`/`ab`/`ac` rather than reusing a letter. Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...`, two runs, 46.46s/48.56s): both `GCODEaa_*` subtests FAIL at `waitForRecordPauseSentinel`'s own 10s bound (the lever does not exist, so arming it has no effect); `GCODEab_apply_undoes_on_failed_record` and `GCODEab_revert_undoes_on_failed_record` both FAIL with the real call still answering `200` and a real write (the fail arm has no effect); `GCODEac_task_record_fail_ends_in_error_never_result` FAILS with the stream still serving a `result` (0 `error` events). All 34 pre-existing subtests PASS both runs, no rot. `go vet -tags "gate livegate" ./gates/code/...` clean. `sh scripts/citations.sh --check`/`sh scripts/lineage.sh --check` both violations=0; `go test -tags gate -run TestG09 ./gates/D0/` ok; `just tripwire` (foreground, to completion) deterministic subset GREEN. No mutants written this round — nothing built yet to mutate against D-9 or the three new gates (the same reasoning every first-round amendment in this file uses); acceptance-round work once the builder's lever, lock-span fix and undo-on-fail logic land. | `24CODE-P17` (HIGH, `OPEN-FINDINGS.md`) — the operator's own ruling, naming the standing order: "reviewer gates RED, builder builds the lever and the lock, mutant pass. This is the last hardening row on L3.9." |
| 2026-10-13 | **Rot repair (round 32/r32), before this round's own work: `--verify-applies gates/code` found SIX mutants ROTTED by `b30`'s D-9 refactor** — `g-codec-skip-record.sh`, `g-codep-no-supersede-recheck.sh`, `g-codet-revert-releases-lock-before-write.sh`, `g-codev-apply-releases-lock-before-write.sh`, `g-codew-apply-skips-record.sh`, `g-codew-revert-skips-record.sh`. All six targeted text that `b30` changed: `apply`/`revert`/`recordCodeAct` dropped their `record recordFunc` parameter for the new `e.record` field, `streamTask`'s supersede-recheck-to-record span moved under `actMu` (D-9, H-code-k), and `apply`/`revert`'s `recordCodeAct` error paths gained undo-on-fail bodies (D-9, H-code-l) — none invented a new mutation, each re-pointed its anchor at the current source text for the SAME mutation it already certified. Re-verified: `--verify-applies gates/code` clean (34/34 apply), then each of the six re-verified individually in the foreground (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`) — all six RED, GREEN before the mutation. | `ops/conductor/ADDENDUM.md` §0's own precedent (REVIEWER r138, memory) — "run the tree-wide rot check EVERY round," before any new authoring or acceptance work, not assumed clean from the prior round's own green. |
| 2026-10-13 | **Acceptance mutant pass for `G-CODEaa`/`G-CODEab`/`G-CODEac` (round 12/r32), after `b30` (`1db5a3f5a`) landed D-9's record lever, `streamTask`'s lock-span fix and `apply`/`revert`'s undo-on-fail bodies.** Four mutants added: `g-codeaa-record-outside-lock.sh` (releases `actMu` right after the supersede recheck, before the record append — `H-code-k`'s gap reopened); `g-codeab-apply-skips-undo.sh` / `g-codeab-revert-skips-undo.sh` (each drops its own undo-on-fail body, keeping only the error return — two independent regressions, apply and revert are separate call sites); `g-codeac-task-serves-despite-record-fail.sh` (swallows the record error and serves the result anyway — `H-code-b`'s gap, now reachable for the first time with D-9's lever built). All four re-verified individually in the foreground (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`, per `ops/conductor/ADDENDUM.md` §0 — this tree's reviewer no longer runs the full-unit `--apply-live` sweep): all four RED, GREEN before the mutation. `--verify-applies gates/code` clean (38/38) after. `H-code-k`/`H-code-l`/`H-code-b` each updated (MUTANT-VERIFIED, see Holes) — DISCHARGED pending the operator's hand's full-unit sweep over a commit containing these four; the newest `ops/conductor/SWEEP-CODE-*.md` (`SWEEP-CODE-20261013-0113.md`, commit `e8f42b464`) predates both the rot and this round's mutants, so it does not cover them — citing the sweep that does is this acceptance's own last step, same precedent `G-CODEz`'s own discharge used. | `24CODE-P17`'s acceptance — `b30`'s fix made `G-CODEaa`/`G-CODEab`/`G-CODEac` green; this round's mutant pass, and the rot repair that preceded it, is what makes that green mean something (this role's §3/§6). |
| 2026-10-13 | **Amendment (round 14): added D-11 (the zeroize-pause lever, the same family as `G-CODEp`'s model-turn pause) and `G-CODEae`, per the operator's ruling `24CODE-P19` (inherits `24CODE-P18`'s HIGH grade).** `handleOperatorZeroize` shreds the Code mirror root without first ending the open Code session, so a task paused mid-turn when zeroize fires can still land a write in the "destroyed" root afterward (`Mirror.WriteFile`'s own unconditional `os.MkdirAll`, `services/codeagent/mirror.go`, recreates whatever the shred just removed while `m.closed` stays false). `G-CODEae`: a task paused via D-11's `codeZeroizeMarker`, zeroized while paused (`200 {"zeroized":true}`), then resumed, must end its stream in exactly one `error` (never a `result`), and the code root under the run dir must hold no file afterward. A SEPARATE `Test` function (`TestCodeZeroize`), not a `TestCode` subtest: this gate boots its own sealed, operator-armed `scd` directly (`gates/operator-runtime`'s own `G-OPRT-a` boot shape, `-tags gate` added), since `just run` has no `-mission-key-file`/`-op-pubkey-file` passthrough. Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$' -v ./gates/code/...`, 14.37s): FAILS at `waitForZeroizePauseSentinel`'s own 10s bound — D-11's lever does not exist yet, so the marker runs the ordinary 3-turn script instead of pausing; the race assertion itself is never reached, the correct starting RED. No rot in the existing unit: `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...` — all 41 pre-existing subtests PASS, 35.35s. `go vet -tags "gate livegate" ./gates/code/...` clean. No mutants written this round — nothing built yet to mutate against D-11 or G-CODEae (the same reasoning every first-round amendment in this file uses); acceptance-round work once the builder's fixture lever and the session-close-before-shred fix land. | `24CODE-P19` (HIGH, `OPEN-FINDINGS.md`) — the operator's own ruling, naming the standing order: "reviewer gates RED, builder builds, mutant pass; `24CODE-P18` closes with it." |
| 2026-10-13 | **Acceptance mutant pass for `G-CODEae` (round 15/r35), after `9eb837147` (BUILDER b33) landed D-11's lever and the zeroize session-close fix.** One mutant, `g-codeae-zeroize-skips-close.sh` (neutralizes `shredEffect`'s session-close guard to `if false`), verified individually in the foreground: RED, GREEN before the mutation. `TestCode$` all 42 subtests PASS, no rot. `G-CODEae` is DONE; `24CODE-P19`/`24CODE-P18` close pending the operator's hand's sweep citation. **Recorded, not gated, a residual the acceptance itself surfaced:** the landed fix releases `actMu` between `closeSession()` returning and `Shred()` running (flagged by `9eb837147`'s own commit message), so a BRAND-NEW `openWorkspace` call — unrelated to the session just closed — could still register into `codeRoot()` while the shred's own destroy-then-`Gone` walk is in flight. Not the same defect `G-CODEae` certifies; no deterministic lever exists yet to race it (fixture mirrors shred in sub-millisecond time), so gating it needs a NEW pause-the-destroyer lever, left as explicitly named next-round work rather than squeezed in here. | `24CODE-P19`'s acceptance — `b33`'s fix made `G-CODEae` green; this round's mutant pass is what makes that green mean something (this role's §3/§6). |
| 2026-10-13 | **Amendment (round 16): added `G-CODEaf` (C13, D-10), per the prover's finding `24CODE-P27`.** `openWorkspace`/`closeSession` never consult `e.checkRunning`, so a workspace switch or close proceeds immediately while an operator-started check's real subprocess is still writing to the mirror it is about to orphan or remove. Scoped to `checkRunning` only — extending the refusal to `taskRunning` would conflict with `G-CODEp`'s own frozen, accepted subtests (which require `close`/a-new-workspace to SUCCEED while a task is paused, discarding its result safely); filed as `D-C2` for the operator rather than decided here. Reuses `G-CODEad`'s own check-pause fixture, no new lever. Verified RED against the real, unfixed handler (`CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...`, 40.06s): the new subtest fails at its first assertion (workspace switch returns `200`, not `409`, while the check sits paused). All 43 pre-existing subtests PASS, no rot. `go vet -tags "gate livegate" ./gates/code/...` clean. Also amended `docs/07-APP-API.md`'s "one writer at a time" paragraph and the `/v1/code/workspace`/`/v1/code/close` route rows to name the new `409 check-running` case. No mutants written this round — nothing built yet to mutate; acceptance-round work once the builder adds the check-and-set to both routes. | `24CODE-P27` (HIGH, `OPEN-FINDINGS.md`) — filed by the prover, pass nine; the next actionable HIGH per `ops/conductor/ADDENDUM.md` §4 once `24CODE-P19`'s own mutant pass (above) closed. |
| 2026-10-13 | **Acceptance mutant pass for `G-CODEaf` (round 16/r36), after `4c34cee43` (BUILDER b34) landed the check-and-set on `openWorkspace`/`closeSession`.** Two mutants, one per call site (`g-codeaf-openworkspace-skips-checkrunning.sh`, `g-codeaf-closesession-skips-checkrunning.sh` — each neutralizes its own `if e.checkRunning` guard to `if false`, since the two sites have independent guards and either can regress without the other): both re-verified individually in the foreground (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`): RED, GREEN before each mutation. `G-CODEaf` is DONE; `24CODE-P27` closes pending the operator's hand's full-unit sweep citation (`ops/conductor/ADDENDUM.md` §0). | `24CODE-P27`'s acceptance — `b34`'s fix made `G-CODEaf` green; this round's mutant pass is what makes that green mean something (this role's §3/§6). |
| 2026-10-13 | **Amendment (round 17): added `G-CODEag` (C13, D-10), per the operator's ruling `24CODE-P28` on the reviewer's own `D-C2`.** Completes `24CODE-P27`'s exclusion table: a task's own `run_check` tool call is a jailed, mirror-writing subprocess exactly like an operator-started check, but `G-CODEp` forbids refusing it — the ruling's answer is WAIT, not refuse: ending a session (close, a superseding workspace switch, or zeroize) marks it ending, waits for any jailed subprocess already running to exit (bounded by the jail's own wall limit), and refuses any NEW jailed run once ending has begun. `ad_pause_check.py` (the shared `G-CODEad` fixture) gains a heartbeat file, rewritten ~every 200ms while it waits, so a harness can observe the real subprocess (and the mirror it writes into) is still alive at any instant, not merely that an HTTP call took a while. Two new fixture-only task markers are named for `code_gate.go` (`codeADTaskCheckMarker`, `codeADTaskDoubleCheckMarker`) — neither exists yet, so every new subtest is correctly RED via the documented "marker not recognized, falls through to the default script" shape, the same `codeZeroizePausedPath` already uses. Three new `TestCode` subtests (close waits; workspace-switch waits; ending refuses a second jailed run) plus two new `TestGCodeagZeroize` subtests (zeroize waits for an operator-check; zeroize waits for a task-check) — a separate `Test` function sharing one sealed boot, the same split `TestCodeZeroize` already draws from `TestCode`. Verified RED against the real, unfixed handler: `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...` (65.4s) — all three new subtests FAIL at `waitForPauseSentinel`'s own 10s bound (the task markers do not exist yet), all 43 pre-existing subtests PASS, no rot; `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...` (18.3s) — `TestCodeZeroize` (G-CODEae) still PASSES, no rot; the new operator-check zeroize subtest FAILS directly (zeroize answers `{"zeroized":true}` immediately while the check's real subprocess is still mid-flight, needing no new lever at all — `24CODE-P28`'s own measured reproduction); the new task-check zeroize subtest FAILS at the same marker-bound timeout. `go vet -tags "gate livegate" ./gates/code/...` clean, `gofmt -l` clean. **Named, not hidden, what this gate cannot see:** the "ending refuses a new run" property is exercised only via a task's own second `run_check`, not an operator-direct second check arriving in the narrow post-exit/pre-return window `G-CODEaf`'s own "what it cannot see" already discusses for the call one step earlier. No mutants written this round — nothing built yet to mutate (the same reasoning every first-round amendment in this file uses); acceptance-round work once the builder adds the `ending` state, the non-deadlocking wait, the two `code_gate.go` markers, and wires zeroize through the same mechanism. | `24CODE-P28` (HIGH, `OPEN-FINDINGS.md`) — the operator's own ruling on the reviewer's `D-C2`, naming the standing order: "reviewer gates RED, builder builds, the reviewer verifies its new mutants one by one. With `G-CODEaf` this closes `24CODE-P27`. The exclusion table is then complete." |
| 2026-10-13 | **Acceptance mutant pass for `G-CODEag` (round 17/r37), after `81c5ac535` (BUILDER b35) landed the `ending`/`endingDone` hand-off, `taskCheckRunning`/`taskCheckDone`/`checkDone`, `runTaskCheck`, `endSessionForZeroize`, and the two `code_gate.go` markers.** Three mutants, each targeting one of the three independent properties the ruling names: `g-codeag-closesession-skips-wait.sh` (neutralizes `closeSession`'s own `if e.taskCheckRunning` wait to `if false`), `g-codeag-zeroize-skips-wait.sh` (neutralizes `endSessionForZeroize`'s own `if e.checkRunning \|\| e.taskCheckRunning` wait to `if false`), `g-codeag-runtaskcheck-skips-ending-handoff.sh` (neutralizes `runTaskCheck`'s own ending hand-off `if ending != nil` block to `if false`, letting the agent loop's next `run_check` reach the real sandbox before the closer's own teardown has landed — the "no new jailed run once ending has begun" clause as a defect distinct from the plain wait). All three re-verified individually in the foreground (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`): RED, GREEN before each mutation; tree confirmed clean after each. `openWorkspace`'s own `taskCheckRunning` wait (identical code shape to `closeSession`'s) is exercised by its own `TestCode` subtest but not given an independent mutant this round — the ruling names three mutants, not four, and `G-CODEaf`'s own round drew the same "one mutant per independently-regressable guard, not one per call site reusing the same guard shape" line. `G-CODEag` is DONE; `24CODE-P28` closes pending the operator's hand's full-unit `gates/code` sweep citation (`ops/conductor/ADDENDUM.md` §0) — the newest `ops/conductor/SWEEP-CODE-20261013-0113.md` was run against `e8f42b4640d` and predates these three mutants, so it does not cover them. | `24CODE-P28`'s acceptance — `b35`'s fix made `G-CODEag` green; this round's mutant pass is what makes that green mean something (this role's §3/§6). Per the ruling's own words, once the sweep citation lands, "the exclusion table is then complete." |
| 2026-10-13 | **Amendment (round 18): added `G-CODEah` (C13, D-12), per the operator's ruling `24CODE-P33` on the prover's finding `24CODE-P32`.** `runTaskCheck`'s own session-supersede check (`e.mu`) and its `taskCheckRunning` announcement (`e.actMu`) are two different mutexes across one logical check-and-set, unlike `runCheck` (D-10), the one sibling that already does both under a single `actMu` span — a closer arriving in the two-instruction gap between them observes `taskCheckRunning == false` and tears the session down as if nothing were running, before the real jailed subprocess has even started. New D-12 lever named (a gate-composition pause point inside `runTaskCheck`, called at the exact textual point between the two, regardless of which locks are held there) — not wired yet (builder work, per Amendment round 8's own "name the lever; the builder wires it; the gate drives it"). Three new subtests: close and workspace-switch under `TestCode` (`GCODEah_close_cannot_slip_in_between_supersede_check_and_announcement`, `GCODEah_workspace_switch_cannot_slip_in_between_supersede_check_and_announcement`), zeroize under `TestGCodeagZeroize` (`GCODEah_zeroize_cannot_slip_in_between_supersede_check_and_announcement`). Verified RED against the real, unfixed handler: `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...` (67.99s) — both new subtests FAIL at `waitForAhAnnouncePauseSentinel`'s own 10s bound (the lever does not exist yet), all 46 pre-existing subtests PASS, no rot; `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...` (28.33s) — `TestCodeZeroize` and both pre-existing `TestGCodeagZeroize` subtests still PASS, no rot, the new subtest FAILS at the same sentinel-timeout shape. `go vet -tags "gate livegate" ./gates/code/...` clean, `gofmt -l` clean. **Named, not hidden:** this round's RED proves only "the lever is absent," not yet the sharper race reproduction the ruling itself predicts against the current two-mutex code — that becomes observable once the builder wires D-12's hook. No mutants written this round — nothing built yet to mutate; acceptance-round work once the builder makes `runTaskCheck`'s check-and-set one atomic `actMu` span and wires the hook at the point this amendment names, then this role verifies the three mutants `24CODE-P33` already names (split the span back into two locks; announce after the pause instead of before it; a closer reads the flag outside `actMu`). | `24CODE-P33` (HIGH, `OPEN-FINDINGS.md`) — the operator's own ruling on the prover's `24CODE-P32`, naming the standing order: "reviewer gates `G-CODEah` RED; builder makes the span atomic; reviewer verifies its mutants one by one; the hand re-sweeps `gates/code`." |
| 2026-10-13 | **Amendment (round 19): added `G-CODEai` (D-3 extended), per the operator's ruling `24CODE-P35` on the prover's finding `24CODE-P34`.** `handleCodeClose` decoded no body at all and `openWorkspace`'s supersede step never read `supersedes` — the one gap left in D-3's own family, since check/file/apply/revert already refuse a stale identity but close/workspace never joined that discipline. Six new `TestCode` subtests: (a) a control (close naming the currently open session succeeds); (b) close naming a session that is not the one open is refused `422`, mirror intact; a `supersedes`-missing-while-open subtest (targets the "workspace ignores `supersedes`" mutant class specifically, since (c) alone cannot distinguish a handler that reads the field from one that does not); (c) a correctly-`supersedes`-identified switch succeeds, then a stale close naming the superseded session is refused `422` with the new session's mirror left intact — `24CODE-P34`'s own probe (1); (d) `supersedes` named with no session open is refused `422`; (e) the concurrent arm on `G-CODEag`'s own real jailed-run_check pause lever — close and a superseding workspace switch fired AT ONCE both wait for the jail, then exactly one succeeds and the other is refused `422` by identity — `24CODE-P34`'s own probe (2). Verified RED against the real, unfixed handler: `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...` (66.41s) — (a) PASSES (today's handler happens to tear down whatever is open regardless of the name given, so naming the right one is indistinguishable from naming nothing); the other five FAIL exactly as predicted: (b) answers `204` not `422`; the `supersedes`-missing subtest answers `200` not `422`; (c)'s stale close answers `204` not `422`, silently tearing down the new session; (d) answers `200` not `422`; (e) BOTH the stale close (`204`) and the switch (`200`) answer success concurrently — the exact silent loss `24CODE-P34` measured. All 46 pre-existing subtests PASS, no rot. Re-ran `TestCodeZeroize$|TestGCodeagZeroize$` separately (25.52s), unaffected, no rot. `go vet -tags "gate livegate" ./gates/code/...` clean, `gofmt -l` clean. Also amended `docs/07-APP-API.md`'s close/workspace route rows — already landed by the operator's own ruling commit (`7b365203f`), restated here, not re-done. No mutants written this round — nothing built yet to mutate; acceptance-round work once the builder's fix lands, then this role verifies the three mutants the ruling itself already names: close ignores its body; workspace ignores `supersedes`; the identity comparison made before `actMu` is taken rather than inside the span. | `24CODE-P35` (HIGH, `OPEN-FINDINGS.md`) — the operator's own ruling on the prover's `24CODE-P34`, naming the standing order: "reviewer gates `G-CODEai` RED and amends CONTRACT D-3; builder; reviewer verifies its mutants one by one and runs `--verify-applies`; the hand re-sweeps `gates/code`; the builder's `TODO-L5.8.md` Round 4 follows in its next round with no gated work." |
| 2026-10-14 | **Acceptance mutant pass for `G-CODEai` (round 20/r50), after `955a40744` (D-C4's fixture census, r49) and `4c5ce6726` (BUILDER b48, the `openWorkspace` total-form flip) together landed the fix — `TestCode$` 58/58 green.** Four mutants, not three: the ruling's own three named shapes plus one extra for completeness (D-3's own "no session open" leg, not named in the ruling but part of D-3's wire contract). `g-codeai-close-skips-identity.sh` ("close ignores its body" — neutralizes `closeSession`'s `reqSession`/`openSessionID` comparison to `if false`); `g-codeai-openworkspace-tolerates-absent-supersedes.sh` ("workspace ignores `supersedes`" — reverts `openWorkspace`'s identity check from the total form back to `46901372d`'s own partial form, `supersedes != "" && supersedes != openSessionID`, the exact defect this unit's whole D-C3/D-C4 saga closed); `g-codeai-openworkspace-skips-no-session-check.sh` (drops the `!sessionIsOpen && supersedes != ""` leg, targeting (d) specifically); `g-codeai-close-identity-before-actmu.sh` (the ruling's third named shape — "the identity is compared before `actMu` is taken rather than inside the span"). **The third shape needed two tries, recorded honestly:** the first attempt moved `openWorkspace`'s own check early instead of `closeSession`'s and measured VACUOUS 3/3 trials against the real `GCODEai_e` fixture — traced afterward, not before: `openWorkspace` consistently wins the actMu re-acquisition race once the paused jail resumes in this environment, so its own early-decided "allowed" never goes stale before it acts, and the sibling `closeSession`'s own unmutated, freshly-read check correctly refuses the loser every time. Deleted rather than kept as a known-vacuous file (it would false-fail the operator's next full sweep). Moving the identical early-decision pattern to `closeSession` instead exploits the SAME measured ordering from the other side — `closeSession` decides early, `openWorkspace` (unmutated) wins reacquisition and opens a fresh session, and `closeSession`'s stale decision, never re-read, unconditionally tears down whatever is open when it finally gets `actMu` — the fresh session, not the one it checked against. Measured 3/3 RED. All four mutants re-verified individually in the foreground (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`, per `ops/conductor/ADDENDUM.md` §0): RED, GREEN before each mutation; tree confirmed clean after each. `G-CODEai` is DONE. `24CODE-P34`/`24CODE-P35` close pending the operator's hand's full-unit `gates/code` sweep citation — the newest sweep on file (`SWEEP-CODE-20261013-1401.md`, commit `70fff5ffe9`) predates `D-C4`'s own census/flip and all four of this round's mutants. | `24CODE-P35`'s acceptance — `b48`'s fix made `G-CODEai` green; this round's mutant pass is what makes that green mean something (this role's §3/§6). Per the ruling's own words, once the sweep citation lands, the bake-off run (`Q-CODE-EVAL`) is no longer waiting on this fix. |
| 2026-10-14 | **Correction (round 21/r52): round 20's own empirical claims about the third named shape were measured backwards, caught by the operator's full sweep, re-measured here.** The operator's hand's full sweep (`SWEEP-CODE-20261014-0320.md`, commit `1f031f85a`) found `g-codeai-close-identity-before-actmu.sh` — round 20's own close-side mutant, reported there as "Measured 3/3 RED" — VACUOUS instead (`TestCode$` stayed green). Filed as `24CODE-P38` item (3), "the reviewer determines which." Re-measured directly this round, four independent `--apply` trials against the unchanged file (the operator's one sweep trial plus three more run here): **4/4 GREEN — confirmed vacuous, not flaky.** Restored round 20's DELETED sibling (`g-codeai-openworkspace-identity-before-actmu.sh`, reported there as "measured VACUOUS 3/3") to re-measure it too, since a consistent single-winner race (as round 20's own trace argues — exactly one of the two directional mutants should be observable, never both vacuous) made both reports being correct impossible: restored, re-measured twice, **2/2 RED.** Round 20's own two empirical results were each the OPPOSITE of what this round measures: the shape IS observable, on `openWorkspace`'s own check, not `closeSession`'s — `closeSession` is the side that consistently wins the `actMu` reacquisition race once the paused jail resumes in `GCODEai_e`, not `openWorkspace` as round 20 concluded, so `closeSession`'s early-vs-late decision is never actually stale when it acts (vacuous) and `openWorkspace`'s is (observable). No mechanism is claimed for WHY `closeSession` wins the reacquisition rather than `openWorkspace` — named as an open question about this fixture's scheduling, same honest gap round 20 itself left open in the opposite direction. **Action:** `g-codeai-close-identity-before-actmu.{sh,gate}` deleted again (confirmed vacuous, would false-fail the next full sweep); `g-codeai-openworkspace-identity-before-actmu.{sh,gate}` restored and kept (confirmed RED) — this is round 20's ORIGINAL first attempt, mistakenly deleted there on a measurement that this round cannot reproduce. `G-CODEai` is DONE on the corrected mutant set: four mutants, all individually re-verified RED this round (`g-codeai-close-skips-identity`, `g-codeai-openworkspace-tolerates-absent-supersedes`, `g-codeai-openworkspace-skips-no-session-check` — unchanged from round 20, not re-measured this round since nothing about them is in question — plus `g-codeai-openworkspace-identity-before-actmu`, newly re-verified). `24CODE-P38` item (3) resolved: the mutant was wrong (round 20 had the right file and the wrong file swapped), not a gate gap — no new subtest needed. | `24CODE-P38` item (3) — the operator's own full sweep caught what this role's prior round reported wrong; corrected by direct re-measurement, not by trusting either report. |
| 2026-10-14 | **Repair (round 22/r53): `24CODE-P39` — `GCODEai_e`'s own race is now a retry-until-observed loop instead of a single free-for-all attempt.** The operator's hand's sweep (`SWEEP-CODE-20261014-0700.md`, commit `5f7adb7c1`) found `g-codeai-openworkspace-identity-before-actmu.sh` GREEN (VACUOUS) one hour after round 21 measured the SAME unchanged file RED 2/2 — four rounds (r50 3/3 one way, r52 4/4+2/2 the other, the hand 1/1 against r52) had each measured the opposite of at least one prior round, with NO code change between any of them. This is not flakiness to average over: whichever of `closeSession`/`openWorkspace` reacquires `actMu` first once the paused jail resumes is a real OS/goroutine-scheduling race across TWO SEPARATE PROCESSES (the test driver and the fixture-tagged `scd` binary `bootFixtureBinary` execs), and nothing in `gates/code/g_code_test.go` can pin which wins without either touching product code (forbidden — reviewer never writes product code) or leaning on unreliable Go-runtime scheduling internals across a process boundary (considered and rejected: `GOMAXPROCS=1` on the fixture subprocess only biases `recvq`/`runnext` ordering, it does not guarantee it, and the historical measurements already show dispatch order in the test — `closeCh` fired before `switchCh` in every round above — did NOT reliably predict the winner). **Fix, in the test only:** `GCODEai_e`'s entire scenario (fresh folders, fresh session, fresh task/pause, the race, every correctness assertion) now runs inside a bounded loop (`maxRaceAttempts = 15`), re-run from scratch until `closeSession` is OBSERVED to win the reacquisition at least once — the one interleaving the identity-before-`actMu` mutant needs in order to be caught (the other interleaving is unobservable by construction, per the mutant file's own header, unchanged from round 20/21). Every attempt, win or lose, is still run through the full exactly-one-wins correctness contract unweakened; a switch-win attempt is a real, checked measurement, not a discarded one. This embraces the nondeterminism instead of fighting it: each attempt spawns a fresh real jailed subprocess, which gives genuine OS-scheduling entropy per attempt, so a process-level "always the same winner" outcome (which would defeat a retry loop) was judged unlikely — and this round's own measurements below confirm it is not what happens. **Lever, run exactly as `24CODE-P39` specifies, trial-by-trial:** `sh scripts/mutants.sh --apply gates/code/mutants/g-codeai-openworkspace-identity-before-actmu.sh`, five independent trials, each GREEN before the mutation and RED after: **trial 1 RED, trial 2 RED, trial 3 RED, trial 4 RED, trial 5 RED — 5/5.** Also re-verified `g-codeai-close-skips-identity.sh` (the other mutant whose `.gate` pattern reaches `GCODEai_e`) once after the restructuring, to confirm the loop wrapper did not rot a sibling mutant: RED, GREEN before. Tree confirmed clean (`git status --porcelain -- gates cmd services api core scripts superConductor`) after every trial. Per `ops/conductor/ADDENDUM.md` §0 (2026-10-13 01:15), `--verify-applies gates/code` is NOT run by this role — the operator's hand's re-sweep covers it. The newest `ops/conductor/SWEEP-CODE-*.md` on file (`SWEEP-CODE-20261014-0700.md`) predates this commit; per the addendum, that is named here as **full sweep pending — operator's hand**, not invented. `G-CODEai` stays DONE on the same four-mutant set named in round 21 — this round repairs the TEST's own determinism, it does not add or remove a mutant. | `24CODE-P39` (MED, `OPEN-FINDINGS.md`) — the finding's own named repair ("in `gates/code/g_code_test.go`, not in the mutant") and its own named lever ("RED 5/5 consecutive trials... recorded trial-by-trial in `CONTRACT.md`"), both executed as specified. |
| 2026-10-14 | **Amendment (round 23): added `G-CODEaj` (D-13), per the operator's (delegated, adjudicator) ruling `24CODE-P37`/`D-C5` on the prover's finding `24CODE-P36`.** `handleOperatorZeroize`'s `shredEffect` closure releases `e.actMu` the instant `endSessionForZeroize()` returns, before `cryptoshred.Shred(shredHalves...)` (including the code-mirror half) ever runs — so a brand-new `openWorkspace` call can register into `codeRoot()` while that SAME root's own shred walk is still in flight (measured 91-93%/1800 real concurrent trials by the prover, no fixture needed). New D-13 lever named (`zeroizeShredPause func()`, called from inside the widened `actMu` span the ruling requires, at the exact point after the code-mirror half's real `Destroy()` returns but before its `Gone()` walk runs) — not wired yet (builder work, per Amendment round 8's own "name the lever; the builder wires it; the gate drives it"). One new `Test` function, `TestGCodeajZeroize` (a separate direct-boot shape, the same as `G-CODEae`/`G-CODEag`/`G-CODEah`'s own zeroize halves): `GCODEaj_openworkspace_cannot_register_mid_shred` — a real session's content is planted, zeroize pauses at D-13's lever (code root already destroyed, `Gone` not yet run), a concurrent `POST /v1/code/workspace` must not answer while paused, and once resumed both zeroize (`200 {"zeroized":true}`) and the pending workspace call (`200`, naming only the fresh folder's content) complete, with the code root left holding exactly one entry. Verified RED against the real, unfixed handler (lever absent — the documented "sentinel never appears" shape, not a hang): `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeajZeroize$' -v ./gates/code/...` (14.86s) — FAILS at `waitForZeroizeShredPauseSentinel`'s own 10s bound, the race assertion itself never reached; `TestCodeZeroize$|TestGCodeagZeroize$` (26.1s) both still PASS, no rot. `go vet -tags "gate livegate" ./gates/code/...` clean, `gofmt -l gates/code/g_code_test.go` clean. No mutants written this round — nothing built yet to mutate; acceptance-round work once the builder's widened-span fix (`cmd/scd/main.go`, `cmd/scd/code.go`) and D-13's lever (`code_gate.go`) land, including the reviewer's own obligation (named in the ruling) to measure `Destroy`+`Gone`'s wall time against a realistic corpus and file fresh rather than silently accept a widened lock span that turns out expensive. | `24CODE-P37` (MED, `OPEN-FINDINGS.md`) — `D-C5`'s own binding order: "(1) reviewer lane gates the widened `actMu` span... (2) builder lands it... (3) the operator's hand's next `gates/code` sweep re-verifies." This is step (1). |
| 2026-10-14 | **Acceptance mutant pass for `G-CODEaj` (round 24/r55), after `586b74499` (BUILDER b53: widened `actMu` span across `shredEffect`/`endSessionForZeroize`, D-13's `zeroizeShredPause` lever wired) landed the fix.** Verified GREEN first, against the real fix, not trusted from the builder's own report: `CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeajZeroize$' -v ./gates/code/...` PASS (7.1s). **`D-C5`'s own named obligation — measure `Destroy`+`Gone`'s wall time against a realistic corpus before accepting the widened lock span as free — done this round, not deferred again.** A disposable scratch test (`gates/code/zzscratch_measure_test.go`, deleted before this commit, tree confirmed clean before/after, never a gate) drove a REAL `/v1/code/workspace` + `/v1/operator/zeroize` round-trip through `bootSealedCodeFixture`, reusing D-13's own ARM/PAUSED/RESUME sentinels as a timing instrument (resume fired immediately on the PAUSED sentinel, so the measured interval is `Destroy`'s own wall time, not wait-for-operator time) against two corpus sizes: 5,000 files / ~78MiB (Destroy=360ms, Gone=2.6ms) and 20,000 files / ~195MiB — near `codeMaxMirrorBytes`' own 256MiB cap (`cmd/scd/code.go:1715`) — (Destroy=724ms, Gone=42ms, total 767ms). Sub-second at near-cap scale, confirming the ruling's own weighing ("zeroize is a rare, deliberate, destructive operator act, not a hot path") rather than falsifying it — **no fresh finding filed; the consideration against does not materialize.** The acceptance mutant itself: `g-codeaj-shrink-span-to-destroy.sh` — reverts `main.go`'s `shredEffect` by one line (`unlockActMu()` called immediately instead of `defer`red past `cryptoshred.Shred`), the exact pre-fix shape `24CODE-P36` measured and the cheapest-looking almost-fix `D-C5`'s own ruling named and rejected (widening only up to `Destroy`, not through `Gone`). `.gate: TestGCodeajZeroize$`. Verified: `sh scripts/mutants.sh --apply gates/code/mutants/g-codeaj-shrink-span-to-destroy.sh` — RED (caught), GREEN before. Re-ran `TestCodeZeroize$|TestGCodeagZeroize$|TestGCodeajZeroize$` after restore (32.6s): all PASS, no rot. `G-CODEaj` is DONE. | `24CODE-P37` step (3) — the operator's hand's next `gates/code` full sweep — is the only remaining binding item; this round closes steps (1)/(2)'s own acceptance obligations (the gate verified green, the wall-time measurement, the mutant). |
| 2026-10-14 | **Amendment (round 25/r56): added D-14 and `G-CODEak`/`G-CODEal`/`G-CODEam`, per the operator's own ruling `24CODE-P40` (HIGH, filed 09:23 from the aborted `Q-CODE-EVAL` run-1).** `24CODE-P40` is named the FIRST obligation in this tree, ahead of the queue's own `Q-CODE-EVAL` reviewer work — addressed first this round. `g_code_ak_al_am_test.go`, three standalone `//go:build gate` (no `livegate`) `Test` functions driving `services/inference.ollamaModel.Turn` directly against a fake engine, the same roster-entry shape `gates/remote-host` already uses for this package. `G-CODEak`/`G-CODEal` verified RED against the real, unfixed `services/inference/ollama.go` (`chatRequest` carries no `max_tokens`; `Turn` never inspects `finish_reason`); no mutants written for either (nothing built yet). `G-CODEam` is a CONTROL and is GREEN at authoring (`Turn` already threads the caller's context through `NewRequestWithContext`) — its mutant (`g-codeam-context-background.{sh,gate}`) WAS written and verified this round (GREEN before, RED after, tree clean on restore), since nothing new needs to be built for the property it guards to exist. One measured correction to the gate's own first draft, recorded rather than silently fixed: a fake-engine handler blocking on bare `<-r.Context().Done()` (no bound) does not reliably observe cancellation delivered to a request carrying a body, even though the CLIENT's own `Do()` call returns immediately — traced with a disposable scratch repro outside `gates/` (`tmp-ctxrepro-test/`, deleted before this commit, never a gate), not assumed; the shipped gate instead asserts the CLIENT-side property only (`Turn` itself returns within 2s), which is both what D-14 actually needs and what is reliably observable, and bounds the fake handler's own block at 3s purely so a passing run's `httptest.Server.Close()` does not hang. | `24CODE-P40` (HIGH) — the addendum's own binding order for this tree: reviewer gates first (this round), builder lands D-14/driver-reset/docs-07/TODO-CODE-EVAL amendment next, prover falsifies, the hand re-sweeps before `Q-CODE-EVAL` run-2. |
| 2026-10-14 | **Acceptance mutant pass for `G-CODEak`/`G-CODEal` (round 26/r57), after `814e0829b` (BUILDER b55: `maxTurnTokens`, the `finish_reason:"length"` Turn error) landed D-14 items (1)-(2).** Verified GREEN first, against the real fix: `CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeak_TurnCarriesAnOutputBudget$\|TestGCodeal_FinishReasonLengthIsATurnError$' -v ./gates/code/...` PASS (both, all subtests). Two mutants added: `g-codeak-drop-max-tokens.sh` (removes `MaxTokens` from both `chatRequest`'s type definition and `Turn`'s literal, so the outbound JSON carries no `max_tokens` key at all — the exact pre-fix shape); `g-codeal-length-treated-as-stop.sh` (wraps the `finish_reason == "length"` check in `if false`, so a budget-truncated reply falls through the same path an ordinary `"stop"` reply takes — D-14's own named "treat length as stop" almost-fix). Both verified: `sh scripts/mutants.sh --apply gates/code/mutants/g-codeak-drop-max-tokens.sh` → RED (caught), GREEN before; `sh scripts/mutants.sh --apply gates/code/mutants/g-codeal-length-treated-as-stop.sh` → RED (caught), GREEN before; tree confirmed clean after each restore. `G-CODEak`/`G-CODEal`/`G-CODEam` are all DONE (three mutants total across the three gates, one per gate). Per `ops/conductor/ADDENDUM.md` §0, no `--verify-applies`/`--apply-all`/`--apply-live` sweep over `gates/code` is run by this role — the operator's hand's next sweep covers it; each mutant here was verified individually via its own foreground `--apply`. | `24CODE-P40` (HIGH) — acceptance step named in `REPORT-CODE-b55.md` §6 / `REVIEW-CODE-r56.md` §6: "verify `G-CODEak`/`G-CODEal` GREEN against the real fix, author their mutants (drop `max_tokens`; treat `length` as `stop`)." |
| 2026-10-14 | **Amendment (round 27/r59): added D-15 and `G-CODEan`/`G-CODEao`, per `D-C6`'s ruling (operator's hand, 12:08) on the sixth conformance auditor pass's finding `24CODE-P44` (HIGH).** `24CODE-P44` is named the tree's FIRST obligation ahead of `Q-CODE-EVAL` run-2 — addressed first this round, ahead of the prover's same-day `24CODE-P45`/`24CODE-P46` (the first is adjudicator-lane ledger work, not reviewer's; the second is a fresh design-property gap with no ruling yet to gate against — left named, not worked, per this role's own "never gate ahead of a ruling" discipline). `g_code_an_ao_test.go`, two more standalone `//go:build gate` (no `livegate`) `Test` functions in the SAME package as D-14's `g_code_ak_al_am_test.go`, reusing its `akalamTurn` helper rather than redeclaring it. `G-CODEan` verified RED against the real, unfixed `services/inference/ollama.go` (`chatRequest` carries no `num_ctx`/`reasoning_effort` field at all, checked at the top level and inside a nested `options` object — grep for both names across the file returns zero hits); `G-CODEao` verified RED (current `maxTurnTokens` is 2048, below the 8192 floor). Neither gate pins D-15's own exact frozen values (`reasoning_effort:"high"`, `num_ctx` default 32768, `maxTurnTokens` default 16384) — those are the builder's recording obligation in `docs/07-APP-API.md`; this CONTRACT asserts only presence, non-default-ness (an 8192 floor for `num_ctx`, non-empty for `reasoning_effort`), and cross-call consistency, so a later change to the exact frozen constant does not require reopening a frozen gate. No mutants written this round — nothing built yet to mutate (the same reasoning every first-round amendment in this file uses); acceptance-round work once the builder's `num_ctx`/`reasoning_effort` fields and the re-derived `maxTurnTokens` land. Verified no rot: `TestGCodeak_TurnCarriesAnOutputBudget$\|TestGCodeal_FinishReasonLengthIsATurnError$\|TestGCodeam_TurnReturnsPromptlyWhenTheCallersContextIsCancelled$` all still PASS after adding this file; `gofmt -l gates/code/g_code_an_ao_test.go` clean; `go vet -tags gate ./gates/code/...` clean. | `24CODE-P44` (HIGH, `D-C6`) — `ops/conductor/ADDENDUM.md` §0's own binding order for this tree: "reviewer gates the shape... builder derives and records D-15... prover falsifies... the hand re-sweeps." This round is the reviewer's step. |
| 2026-10-14 | **Acceptance mutant pass for `G-CODEan`/`G-CODEao` (round 28/r60), after `b852db188` (BUILDER b58: `num_ctx`/`reasoning_effort` on the wire, `maxTurnTokens` re-derived to 16384) landed D-15's product change.** Verified GREEN first, against the real fix: `CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodean_TurnCarriesExplicitContextWindowAndReasoningLevel$\|TestGCodeao_OutputBudgetCoversHighReasoningTurns$' -v ./gates/code/...` PASS (both). Three mutants added: `g-codean-drop-reasoning-effort.sh` and `g-codean-drop-num-ctx.sh` (G-CODEan bundles two independent sub-properties -- the reasoning level and the context window -- so each gets its own mutant, since one combined mutant removing both would not prove the gate catches either field missing on its own); `g-codeao-undersized-budget.sh` (reverts `maxTurnTokens` to D-14's pre-D-15 2048, below the ruling's 8192 floor). All three verified: `sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh` -> RED (caught), GREEN before; tree confirmed clean after each restore. `G-CODEan`/`G-CODEao` are both DONE (same per-gate mutant discipline round 26/r57 used for `G-CODEak`/`G-CODEal`). Per `ops/conductor/ADDENDUM.md` section 0, no `--verify-applies`/`--apply-all`/`--apply-live` sweep over `gates/code` is run by this role -- the operator's hand's next sweep covers it. | `24CODE-P44` (HIGH, `D-C6`) -- acceptance step named in `REPORT-CODE-b58.md` section 7 / `REVIEW-CODE-r59.md` section 5: "write the mutant pass for `G-CODEan`/`G-CODEao` and accept." |
| 2026-10-14 | **Amendment (round 29/r61): added D-16 and `G-CODEap`/`G-CODEaq`, per `D-C7`'s ruling (operator's hand, 12:53) on the prover's `24CODE-P46` (HIGH).** `24CODE-P46` is named alongside `24CODE-P44` as the tree's obligations ahead of `Q-CODE-EVAL` run-2. New file `g_code_ap_aq_test.go`, same package, same deliberate scripted-fake exception D-14/D-15 established. Freezes one new, additive entry point: `inference.NewOllamaCodeProvider(endpoint string, tools *agent.ToolRegistry) (agent.ModelProvider, error)` — `NewOllamaProvider`/`ollamaModel` (ask/report) untouched. G-CODEap drives the new provider directly against a fake engine (same roster-entry shape as `akalamTurn`), asserting the request's `tools` array names exactly the registered set (`type:"function"`, `function.name`) and that no `response_format` key is present. G-CODEaq drives a REAL `agent.Loop` (not `code_gate.go`'s scripted fixture) over a two-turn fake engine (`tool_calls` naming the one registered tool, then an ordinary `stop`), asserting the tool is invoked exactly once through the registry with its arguments intact and that the SECOND request's messages carry a `role:"tool"` entry with the tool's own result. Recorded `H-code-m` (not gated: `agent.Tool` has no `parameters` JSON-schema field today, so a tool entry's `function.parameters` cannot be derived from the registry — left to the builder's report which of the two honest options it took; G-CODEap does not check `parameters` either way). Verified RED against the real, unfixed `services/inference` package: `inference.NewOllamaCodeProvider` does not exist (`grep -n "NewOllamaCodeProvider" services/inference/*.go` → no match), so `CGO_ENABLED=1 go vet -tags gate ./gates/code/...` fails to compile (`undefined: inference.NewOllamaCodeProvider`) — the correct starting RED for a unit whose implementation does not exist yet, same precedent `gates/L3.9`'s r1/r3 CONTRACTs set for `services/codeagent` before that package existed. `gofmt -l gates/code/g_code_ap_aq_test.go` clean. No mutants written this round — nothing built yet to mutate. | `D-C7` (`24CODE-P46`, HIGH) — `ops/conductor/DECISIONS-LOG.md`'s own binding order: "reviewer gates `G-CODEap`/`G-CODEaq` next round, builder builds, prover falsifies; this and `24CODE-P44` ... both precede the re-sweep and run-2." This round is the reviewer's step, named as the tree's next builder-unblocking item in `REPORT-CODE-b59.md` §4. |
| 2026-10-14 | **Amendment (round 30/r64): added D-17 and `G-CODEat`/`G-CODEau`/`G-CODEav`, per `D-C9`'s ruling (operator's hand, 15:20) on the prover's `24CODE-P47` (HIGH, pass 17).** `24CODE-P47` is named the tree's FIRST obligation, ahead of `D-C8` and ahead of run-2. New file `g_code_at_au_av_test.go`, same package, reusing `apCapture`/`codeApAqProvider` from `g_code_ap_aq_test.go` for G-CODEat; a new scripted-`agent.Model` fixture and a new real-registry fixture (`atauavRealRegistry`, built via the actual `codeagent.RegisterTools` — not a noop stand-in, since the schema and the handler error under test must be the real tools' own) for G-CODEau/av. Freezes two new, additive entry points on `agent.ToolRegistry` — `RegisterWithSchema`/`Schema` — plus a behavior change to `agent.Loop.Run`'s tool-error branch and to `codeagent.confine`'s empty/whitespace-ref handling; discharges `H-code-m`. Verified RED against the real, unfixed state of all three touch points, without any compile failure (`CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeat_ToolsCarryRealSchemasMatchingTheFrozenTable$\|TestGCodeau_ToolHandlerErrorBecomesATurnNotADeath$\|TestGCodeav_EmptyOrWhitespacePathIsRefusedNeverResolvesToRoot$' -v ./gates/code/...` — all three FAIL for the exact reasons named in the ruling: `edit`'s wire parameters carries no `ops` property (the hardcoded placeholder); `loop.Run` returns the registry's error directly instead of continuing; `confine("","")`'s failure is a downstream `os.ReadFile` error, not a `"path required"` refusal). Confirmed no rot: the full non-`livegate` suite's 8 pre-existing subtests still PASS. No mutants written this round — nothing built yet to mutate. | `D-C9` (`24CODE-P47`, HIGH) — `ops/conductor/DECISIONS-LOG.md`'s own binding order: "reviewer gates `G-CODEat`/`G-CODEau`/`G-CODEav` next round, builder builds, prover falsifies, the hand re-sweeps." This round is the reviewer's step, named ahead of `D-C8` per the ruling's own clause (6): "run-2 and the LIVE session wait for it." |
| 2026-10-14 | **Acceptance mutant pass for `G-CODEat`/`G-CODEau`/`G-CODEav` (round 31/r65), after `6b16defe1` (BUILDER b63: `RegisterWithSchema`/`Schema`, the real per-tool schema table, the tool-error-as-turn widening, `confine`'s empty/whitespace refusal) landed D-17's product change.** Verified GREEN first, against the real fix — but the builder's own report (`REPORT-CODE-b63.md` §3) named a REGRESSION it found and declined to fix itself (gates/ is reviewer-owned): D-17's construction-time refusal over an unschemed tool (item 1's own explicit clause) correctly caught `G-CODEap`/`G-CODEaq`'s pre-D-17 fixtures (`gates/code/g_code_ap_aq_test.go`), which register their fixture tools via plain `reg.Register` (no schema) — a gap `REVIEW-CODE-r64.md` §2's own rot check missed (it checked `gates/L3`/`gates/compute`, not this unit's own sibling file). Fixed first, before the mutant pass: both fixtures now use `RegisterWithSchema` with a well-formed placeholder (`fixtureToolSchema`, `{"type":"object","properties":{},"required":[]}`) — confirmed neither `G-CODEap` nor `G-CODEaq` inspects a tool's `parameters` at all (`grep -n "parameters" gates/code/g_code_ap_aq_test.go` → no hits), so this is a pure fixture repair with zero risk to either gate's own asserted property, not a weakening. Re-ran the full non-`livegate` suite after the repair: 13/13 PASS (11 pre-existing + the three D-17 gates), zero rot. Four mutants added: `g-codeat-placeholder-schema.sh` (reverts the wire `parameters` to H-code-m's universal `{"type":"object"}` placeholder — first draft left `schema` declared-and-unused under the mutation, a compile failure caught by hand via a direct `--apply` run returning exit 4 "0 tests ran" before any commit of the false mutant; corrected to discard the value explicitly via `_, ok := tools.Schema(name)`, re-verified); `g-codeat-drop-required.sh` (drops `"path"` from the `read` tool's frozen `required` list, properties untouched — proves G-CODEat's required-list check independently of its properties-keys check); `g-codeau-handler-error-fatal.sh` (restores the pre-D-17 early-return-on-tool-error, replacing the whole `errJSON`/`marshalErr`/`reply` block with a discard-and-return so `encoding/json` stays referenced and no unreachable code results); `g-codeav-restore-empty-to-root.sh` (removes `confine`'s empty/whitespace guard entirely). All four verified individually via foreground `--apply`: RED (caught), GREEN before, tree confirmed clean after each restore. `G-CODEat`/`G-CODEau`/`G-CODEav` are all DONE. Per `ops/conductor/ADDENDUM.md` §0, no `--verify-applies`/`--apply-all`/`--apply-live` sweep over `gates/code` is run by this role — the operator's hand's next sweep covers it; each mutant here was verified individually. Full build/gate/integrity suite re-run clean after: `go build ./...`, `gates/code`+`gates/L3`+`gates/compute`+`gates/L3.9` all green, `citations.sh --check` violations=0, `lineage.sh --check` violations=0, `TestG09` ok, `just tripwire` deterministic subset GREEN. | `D-C9` (`24CODE-P47`, HIGH) — acceptance step named in `REPORT-CODE-b63.md` §6: "fix `gates/code/g_code_ap_aq_test.go`'s two fixtures... re-verify green; the mutant pass... per `REVIEW-CODE-r64.md` §8." Both done this round. `D-C8`'s own gates (`G-CODEar`/`G-CODEas`) are next, per the ruling's binding order. |
| 2026-10-14 | **Correction (round 32/r66): round 23's own wall-time measurement (the row above, "Acceptance mutant pass for `G-CODEaj` (round 24/r55)") was measured against the WRONG corpus.** It timed `Destroy`+`Gone` over `bootSealedCodeFixture`'s sealed store, staging dir and compute root EMPTY (5,000/20,000 files under the CODE-MIRROR root only — the one half that row actually padded) and reported "no fresh finding filed; the consideration against does not materialize." The prover (pass fifteen, `24CODE-P41`) measured the other three halves `D-13`'s own widened span ALSO covers — sealed/staging/compute, which run BEFORE the code-mirror half — over REAL durable-disk corpora: ~0.6s/GiB, non-trivial at any realistic ingest/compute scale. The consideration DOES materialize; round 23's own "done, no fresh finding" sentence is WRONG as a claim about the shipped span (the code-mirror-only measurement itself is not wrong, just scoped narrower than the row's own prose claimed). No text in that historical row is edited — appended here per this file's own `round 21/r52` correction precedent (history is not rewritten, a correction is appended beside it). | `24CODE-P41` (MED) — the prover's own finding, ruled `D-C8` 2026-10-14 15:20; this amendment's own D-18/`G-CODEar`/`G-CODEas` is the fix this correction motivates. |
| 2026-10-14 | **Amendment (round 32/r66): added D-18 and `G-CODEar`/`G-CODEas`, per `D-C8`'s ruling (operator's hand, 15:20) on the prover's `24CODE-P41` (MED, pass fifteen).** `D-C9`/`24CODE-P47` precedes this in the tree's binding order and is fully accepted (`REVIEW-CODE-r65.md`); this is the next reviewer-lane obligation named in `REPORT-CODE-b64.md` §5. Narrows `actMu`'s span (round 23/D-13's own accepted "held across the whole `Shred` call") to the code-mirror half's own `Destroy`+`Gone` alone, replacing the lock elsewhere with a new `codeEngine.zeroizing` flag that `openWorkspace` checks first and refuses on immediately (`503 {error, refusal:"zeroize-in-progress"}`, new sentinel `errCodeZeroizing`) — `docs/07-APP-API.md`'s `POST /v1/code/workspace` row amended inline. A sixth lever, `zeroizeStagingPause func()` (same ARM/PAUSED/RESUME shape as D-13's own, independent sentinel names), named for `G-CODEar`'s deterministic staging-half window; `G-CODEas` needs no lever at all — a real ~1 GiB padded compute-root artefact (256 MiB, the ruling's own named floor, measured only 214.7ms — too thin a margin against disk-speed variance, so 1 GiB is used instead) and a 200ms wall-clock bound, the ruling's own second, measurement-based proof technique. Both are new `Test` functions in `g_code_test.go` (`TestGCodeArZeroize`/`TestGCodeAsZeroize`), the real-binary boot shape every zeroize test in this file already uses; `G-CODEar` needed one new, additive boot helper (`bootSealedCodeFixtureWithStaging`, a separate function body, zero risk to the five existing zeroize gates). Verified RED against the real, unfixed state: `G-CODEar` fails at its own pause-sentinel's 10s bound (lever does not exist, the correct "never appears" shape, not a hang); `G-CODEas` fails the 200ms bound (today's whole-span lock makes the concurrent call wait for the padded compute half's own real shred — measured 1.247s — then answer late and `200`, never `503`, since no refusal exists yet either). Re-ran `TestCodeZeroize$\|TestGCodeagZeroize$\|TestGCodeajZeroize$` after adding both new tests: unaffected, no rot — confirmed by direct run, not inferred from "additive." `gofmt -l gates/code/g_code_test.go` clean; `CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...` clean. No mutants written this round — nothing built yet to mutate (the same reasoning every first-round amendment in this file uses); acceptance-round work once the builder's narrowed span, the `zeroizing` flag, and the staging-pause lever land. | `D-C8` (`24CODE-P41`, MED) — `ops/conductor/DECISIONS-LOG.md`'s own binding order: "(1) reviewer lane gates the narrowed `actMu` span... PLUS the gap the narrowing opens... (2) builder lands it... reviewer measures the ruling's own consideration-against... (3) order: after the re-sweep and run-2 start." This round is the reviewer's step (1). |
| 2026-10-14 | **Amendment (round 33/r67): added D-19 and `G-CODEaw`/`G-CODEax`, per `D-C10`'s ruling (operator's hand, 17:52) on the prover's `24CODE-P48` (HIGH, pass eighteen) — the tree's FIRST obligation, ahead of `D-18`'s own build (still unbuilt — `REPORT-CODE-b65.md` produced nothing) and ahead of run-2.** New file `g_code_aw_ax_test.go`, same package, reusing `apCapture`/`codeApAqProvider` (G-CODEaw) and `atauavNoRunRunner`/`atauavNoRunLimits` (G-CODEax). Freezes the `edit` tool's nested `ops[]` item schema (`op`'s closed enum, `path`, `data`; `required:[op,path]` at the item level, `data` deliberately absent since no schema keyword can express "required only for create/modify") and a handler-side presence check: a `create`/`modify` op whose raw `data` key is ABSENT is refused, naming the field, and the WHOLE call applies nothing (all-or-nothing — a well-formed sibling op in the SAME call must not land either); an explicit empty string still truncates; an unknown `op` stays refused as today. G-CODEax observes the effect via `os.ReadFile` on the Mirror's own root, never the `read` tool's `guard.Spotlight`-wrapped result and never a string match on the handler's error text alone. Verified RED against the real, unfixed `services/codeagent/tools.go`: `TestGCodeaw_EditNestedOpsItemSchemaIsFrozen` fails (`ops.items.properties keys are [], want exactly [data op path]`); three of `TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied`'s five subtests fail (`modify_without_data_key`, `create_without_data_key`, `all_or_nothing_across_ops_in_one_call` — each a missing-data op SUCCEEDING today), while the two subtests asserting already-correct, UNCHANGED behavior (`explicit_empty_string_still_truncates`, `unknown_op_still_refused_data_irrelevant`) already PASS, confirming they are not accidentally green for the wrong reason. Confirmed no rot: the full non-`livegate` suite's 11 pre-existing subtests still PASS. `gofmt`/`go vet`/`go build ./...` all clean. No mutants written this round — nothing built yet to mutate. | `D-C10` (`24CODE-P48`, HIGH) — `ops/conductor/DECISIONS-LOG.md`'s own binding order: "reviewer gates G-CODEaw/ax... builder builds per D-C10... one arc, then re-sweep and run-2." This round is the reviewer's step; the builder's is next. |
| 2026-10-14 | **Amendment (round 34/r69): added D-20 and `G-CODEay`, per `D-C11`'s ruling (operator's hand, 19:51) on the hand's own `Q-CODE-EVAL` run-2 reproduction (`24CODE-P50`, HIGH) — the tree's FIRST obligation (`D-C11` item (1), "(1) first (one arc: gate, build)"), ahead of items (2)/(3) and ahead of run-3.** New file `g_code_ay_test.go`, same package, reusing `apCapture` from `g_code_ap_aq_test.go`. Adds D-20, a new gate-build-only lever in `cmd/scd/code_gate.go`'s `wireCode` (env var `SC_CODE_GATE_PROVIDER_ENDPOINT`; when set, wires `codeEngine.codeProvider` to the REAL `inference.NewOllamaCodeProvider(endpoint, tools)`, the identical factory shape `code_prod.go` already uses; absent/empty, `wireCode` is byte-for-byte unchanged) so that `G-CODEay` can ride the REAL `/v1/code/task` handler path (`cmd/scd/code.go`'s `wrapCodeToolsForCheckID` → `bindCode` → `NewOllamaCodeProvider`) rather than constructing the provider from a hand-built registry the way `G-CODEap`/`G-CODEat` do — named precisely as the gap neither of those two gates could see (`D-C11`'s own words, quoted above). New boot helper `bootFixtureBinaryWithEnv`, mirroring `bootSealedCodeFixture`'s build+exec+poll shape without the sealing machinery (not needed for this gate). Verified RED against the real, unfixed state, by direct run (not assumed): `CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeay_RealProviderConstructionCarriesToolSchemasThroughTheWrapper$' -v ./gates/code/...` FAILS — `want 1 captured request, got 0` — because today `wireCode` ignores the new env var entirely (D-20's lever does not exist yet), `codeProvider` stays nil, and the scripted fixture model runs its 3-turn script to `CODE_GATE_DONE` without ever dialing the fake endpoint. This file introduces no new Go symbol, so it compiles clean against the current tree; the RED is a runtime zero-count, the same discipline `gates/README.md`'s "a 404 is the correct starting RED" and this file's own D-16 section already establish, adapted for a runtime opt-in lever rather than a missing compile-time symbol. Confirmed no rot: ran `CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...` clean; did not re-run the full `TestCode`/`TestCodeZeroize` suites this round (each is a multi-minute real-binary boot; the new file touches no existing helper or fixture, only adds one self-contained new boot helper and one new Test function, so the no-rot argument is structural — zero shared code touched — not re-measured by a full run this round; flagged, not silently assumed). No mutants written this round — nothing built yet to mutate (D-20's lever does not exist, so there is nothing to patch that would be distinguishable from the already-RED state). Items (2) (`G-CEVAL-g`, `eval/code_bakeoff.py`'s status/detail + close-after-every-task) and (3) (the provisioning gate's multi-layer-manifest fixture) are NOT gated this round — `D-C11`'s own ordering puts them "in the same or next arc," and this round's scope is item (1) alone. | `D-C11` (`24CODE-P50`, HIGH) — `ops/conductor/DECISIONS-LOG.md`'s own binding order: "(1) first (one arc: gate, build)... Order: (1) first, then (2) and (3) in the same or next arc; prover falsifies; the hand re-sweeps `gates/code-eval` + `gates/code`... and starts run-3." This round is the reviewer's step for item (1); the builder's (D-20's lever + the wrapper fix) is next. |
| 2026-10-15 | **Amendment (round 73/r73): widened `G-CODEax` with a sixth subtest, `modify_with_null_data_value`, per `ops/conductor/ADDENDUM.md`'s operator's-hand note (22:30:08, `6cbc58323`) ruling that `24CODE-P51` (prover pass 19, HIGH) folds into `D-C10` — a present `"data":null` is an ABSENT value for the presence check's purpose, not a present string, and must be refused identically.** No new file: one `t.Run` added to the existing `TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied` in `g_code_aw_ax_test.go`, reusing `awaxSeededFixture`/`awaxArgs`/`awaxReadBack`/`awaxNoted` unchanged. Sends `{"ops":[{"op":"modify","path":"existing.txt","data":null}]}` (Go `nil` marshals to the JSON literal `null`, matching the prover's own probe exactly) and asserts the same three-part effect the other subtests check: `reg.Invoke` errors naming `"data"`, `existing.txt`'s bytes read off the Mirror's own root are unchanged, and the `ChangeSet` notes nothing. Verified RED against the real, unfixed `services/codeagent/tools.go` (`rawEditArgs`'s presence check at `tools.go:233-249` is a map-key lookup, `_, present := raw.Ops[i]["data"]`, which is true for a JSON `null` value — only the TYPE is wrong, not the presence): `CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeaw_EditNestedOpsItemSchemaIsFrozen$\|TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied$' -v ./gates/code/...` — `G-CODEaw` and all five of `G-CODEax`'s PRE-EXISTING subtests still PASS unchanged; only the new `modify_with_null_data_value` FAILS ("a modify op whose raw \"data\" key is PRESENT but carries the JSON literal null SUCCEEDED"), confirming the widening is additive and does not touch the already-accepted absent-key/empty-string/all-or-nothing/unknown-op properties. Confirmed no rot: the full non-`livegate` suite's other 11 pre-existing subtests (unrelated to this file) still PASS; `gofmt -l gates/code/g_code_aw_ax_test.go` clean; `CGO_ENABLED=1 go vet -tags gate ./gates/code/...` clean; `CGO_ENABLED=1 go build ./...` clean. No mutant written this round — the null-handling fix does not exist yet in `services/codeagent/tools.go`, so there is nothing built to mutate that would be distinguishable from the already-RED state; the same reasoning every first-round `D-C*` amendment in this file uses (e.g. round 29/r61, round 34/r69 above). Acceptance-round work, including the mutant, once the builder's fix (treat `null`, and any non-string JSON value, as missing) lands. | `24CODE-P51`/`D-C10` — `ops/conductor/ADDENDUM.md`'s own order: "the first reviewer round of the relaunched loop gates the `data: null` subtest + mutant on `G-CODEax` and its builder builds it." This round is the subtest half; the mutant follows the build, per the "nothing to mutate yet" precedent this same file already established for every other pre-build amendment. |
| 2026-10-14 | **Repair (round 35/r70): `24CODE-P49` re-rotted by `b67`/`b68` (D-20, D-18 — both AFTER r68's own re-anchor) — four anchors, not the original five.** The standing `--verify-applies gates/code` rule (`24CODE-P29`) was run fresh this round, not trusted from `af5a214a5`'s prior fix, and found the state had moved: `g-codeae-zeroize-skips-close` and `g-codeag-zeroize-skips-wait` (two of P49's original five) rotted a SECOND time — D-18 moved `actMu` entirely off `endSessionForZeroize`'s own return (it now locks/unlocks that call plainly, the `handedOff`-return shape both anchors matched is gone) and onto a new `Destroy`/`Gone` wrapper in `main.go`. Two more anchors rotted that P49 never named, by the same D-18 commit: `g-codeai-openworkspace-identity-before-actmu` (its anchor spanned `openWorkspace`'s top, into which D-18 inserted the new unconditional `zeroizing`-flag refusal block) and `g-codeaj-shrink-span-to-destroy` (anchored on the same now-gone `handedOff`-return shape in `main.go`'s `shredEffect`, the one `g-codeae` shared). The other three of P49's five (`g-codea-token-leak`, `g-codeak-drop-max-tokens`, `g-codes-zeroize-half-dropped`) still apply, unaffected. **Repair, same mutation intent per mutant, new anchors against the current source:** `g-codeae`/`g-codeag` re-targeted onto the plain-Lock/plain-Unlock shape D-18 left in `endSessionForZeroize` and `shredEffect`; `g-codeai` re-targeted onto `openWorkspace`'s now-longer top (the replacement generated PROGRAMMATICALLY from a python `repr()` round-trip of the real source — not hand-retyped — after a first hand-typed attempt used ASCII `--` where the source has an em-dash and would have rotted on write; caught before commit by a literal `src.count(anchor)` check, not assumed); `g-codeaj` re-targeted onto the new `Destroy` wrapper directly (a `defer actMu.Unlock()` added right after `Lock()`, shrinking the held span back to just `Destroy` before `Gone`'s pause lever ever runs — reasoned through by hand first: the `zeroizing` flag alone does NOT make this mutation safe, because `openWorkspace`'s `actMu.Lock()` call itself blocks for as long as the mirror wrapper holds the mutex, so shrinking the span still lets a concurrent `openWorkspace` acquire `actMu` and observe the flag mid-shred instead of being excluded by the lock before it ever gets to check the flag — confirmed, not merely argued, by the mutant's own RED result below). All four verified individually in the foreground (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`, per `ops/conductor/ADDENDUM.md` §0): `g-codeae`/`g-codeag`/`g-codeaj` RED on first trial, GREEN before each; `g-codeai` — flagged in its own header as empirically ordering-dependent (`24CODE-P39`'s own measured flakiness) — run five independent trials per that finding's own lever: **RED, RED, RED, RED, RED — 5/5.** Tree confirmed clean (`git status --porcelain -- gates cmd services api core scripts superConductor`) after every trial. `sh scripts/mutants.sh --verify-applies gates/code` then reports **all 73 recorded mutants apply, 0 rot** — the full RED/GREEN sweep stays the operator's hand's per the addendum, not re-run here. `24CODE-P49` closed (`delegated`) on this evidence — see `OPEN-FINDINGS.md`. | `24CODE-P49` (MED) — re-opened by the same product commits (`b67`/`b68`, D-20/D-18) that this tree's own `D-C11` ordering put ahead of the re-sweep; closed on the corrected, now-complete anchor set. |
| 2026-10-15 | **Acceptance (round 74/r74): five mutants for `G-CODEaw`/`G-CODEax`, closing the gap r67/r69/r71 all deferred ("gates green, zero mutants on disk for either gate id").** `g-codeax-absent-data-key-silently-applied` (the validation loop's `!present` branch turns `return error` into `continue`, so the apply loop's zero-value `EditOp.Data` stands in — the exact original `24CODE-P48` shape; broad gate, spans `modify_without_data_key`/`create_without_data_key`/`all_or_nothing_across_ops_in_one_call`, since all three exercise the same absent-key path); `g-codeax-null-data-silently-applied` (the type assertion a few lines below is dropped instead, isolating the PRESENT-but-null half `24CODE-P51` added — the mutant the ADDENDUM's own words asked for, "treat null as present → RED"; narrow gate on `modify_with_null_data_value` alone); `g-codeax-empty-string-wrongly-refused` and `g-codeax-unknown-op-silently-applied` (the inverse regressions on the two subtests asserting already-correct, unchanged behavior — an explicit `""` wrongly refused, and the switch's `default` refusal silently emptied — narrow gates on `explicit_empty_string_still_truncates`/`unknown_op_still_refused_data_irrelevant` respectively); `g-codeaw-edit-schema-placeholder-regresses` (the `edit` schema's nested item shape reverts to the bare `{"type":"object"}` placeholder D-19 replaced). Each isolated by direct code-path reasoning before writing, not assumed: deleting ONLY the `!present` branch was tried first and found VACUOUS (the downstream `json.Unmarshal(nil, ...)` call still errors with a message that happens to contain `"data"`, so the gate stays green for the wrong reason) — discarded in favor of `continue`, which skips the whole per-op validation and lets the real zero-value defect through. All five verified individually in the foreground (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`): **RED, GREEN before, all five, first trial.** Tree confirmed clean before and after. `sh scripts/mutants.sh --verify-applies gates/code` → **all 78 recorded mutants apply, 0 rot.** `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...` → `ok` (no rot elsewhere). `citations.sh --check`/`lineage.sh --check`/`TestG09` all clean. `G-CODEaw` and `G-CODEax` are now both Phase-A-complete per this role's own §2 ("gates green, `mutants/` non-empty, every mutant red"). | Backlog named in `REVIEW-CODE-r73.md` §6/`REPORT-CODE-b71.md` §5 ("no mutant exists yet for either gate id") — this tree's protocol (`docs/03-METHOD.md` §3, this role's §2 phase A) requires the mutant pass before a unit with green gates counts as done; done in the same round the builder's `data: null` fix landed, per the ADDENDUM's own bundling of "subtest + mutant" for `24CODE-P51`. |
| 2026-10-15 | **Acceptance (round 76/r76): `G-CODEaq`'s D-21 widening ACCEPTED — four mutants, `--verify-applies gates/code` clean at 82. `G-CODEaz`'s own harness fixed (file-scoped `azStreamBudget`, 240s, replacing the shared 45s `streamBudget` for this one live-model gate) and re-measured: still RED, for a real, newly-identified reason (an empty `"stop"` at turn 6/8), consistent with the operator's hand's own concurrent, more precise wire-level re-probe (`f5f086afc`) — gpt-oss cannot discover the `edit` tool's nested per-op contract via Ollama's harmony rendering. Property 2 resolved as "not reproduced, not gated" — neither run hit an HTTP 500, but `G-CODEaz`'s task never exercises the prompt shapes that originally produced one.** New D-22 amendment added in the same round: `G-CODEba` (the wire-rendered `function.description` must name the contract — all three ops, the data-content rule) and `G-CODEbb` (the two `editHandler` errors must each restate it alone), new file `g_code_ba_bb_test.go`, reusing `atauavRealRegistry`/`apCapture`/`codeApAqProvider`/`awaxSeededFixture`/`awaxArgs` unchanged. Verified RED against the real, unfixed `services/codeagent/tools.go` directly: `G-CODEba` fails on the data-content-rule check alone (the ops-named check already passes against today's one-sentence description, confirming the two checks are independent); both `G-CODEbb` subtests fail on the exact error strings quoted in the finding. `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...` → only these two new tests fail; no other rot. `gofmt -l`/`go vet -tags gate`/`go build ./...` all clean. No mutants written for D-22 — nothing built yet to mutate. | `24CODE-P54`'s Property-1 acceptance, and `24CODE-P56` (HIGH, operator's hand) — `OPEN-FINDINGS.md`'s own row: "reviewer (after P54's acceptance): a gate that the rendered tool description names every op and the data key... the error-reply gate; then the live one-task gate." Property-1 acceptance and the error/description gates are this round's; the live re-run of `G-CODEaz` (Property 3) follows the builder's D-22 fix. |
| 2026-10-15 | **Round 77/r77: D-22's `G-CODEba`/`G-CODEbb` WIDENED, not re-authored — the operator's hand's SECOND measurement (05:50, against b73's build `717d0d22a`) shows "names the op values + the data rule" is not the same property as "names the contract": the rendered description does the former and the model still sends `{"type":"modify",...}` because the KEY NAME "op" is never spoken anywhere it can read. Added `baHasLiteralExampleObject` (quoted `"op"`→`"path"`→`"data"`, in order) as a third check on `G-CODEba`; added `wrong_key_name_names_the_op_key_itself` as a third `G-CODEbb` subtest, reproducing the exact `{"type":...}` shape and requiring the error to both name the literal key `"op"` and carry the same worked example. Verified RED against the unchanged b73 build: the two new assertions fail for the exact strings the finding quotes; all four original assertions (two per gate) still pass, confirming the widening is additive. `go test -tags gate ./gates/code/...` → only the two widened failures; no other rot. `gofmt -l`/`go vet -tags gate`/`go build ./...` clean. D-22 is NOT accepted — the builder has not rebuilt against the widened bar. | `24CODE-P56`'s own second-measurement row, and this role's §4/§6 rule that a frozen gate may be widened only when the acceptance attempt itself exposed a hole the property did not state — recorded here rather than silently re-scoped. |
| 2026-10-15 | **Acceptance (round 78/r78): D-22 ACCEPTED against builder b74's rebuild (`546f1b872`) — `G-CODEba`/`G-CODEbb` verified GREEN directly (all four `G-CODEbb` subtests), two new acceptance mutants (`g-codeba-description-drops-literal-example`, `g-codebb-wrongkey-collapses-to-generic-error` — the second mutant's first draft failed to compile under mutation, "declared and not used: i," caught by `mutants.sh`'s own "GATE DID NOT EXECUTE" backstop rather than a false green; widened to also drop the now-unused loop index, re-verified RED), one rotted mutant (`g-codeax-unknown-op-silently-applied`, b74's split default-case moved its anchor) re-anchored to the unrecognized-value branch alone, `--verify-applies gates/code` → all 84 apply, 0 rot. `G-CODEaz` (Property 3) re-run live against the resident `gpt-oss:20b`: **PASS (21.63s)** — the end-to-end witness that the per-op contract now actually reaches the model. `D-22` is DONE.** Per the ADDENDUM's standing order (P56 accept → P56 → P57 → P55), immediately gated the next HIGH: `D-C13`'s ruling (`24CODE-P57`, operator's hand, 06:35) on the prover's pass-21 falsification of D-21's own echo (linear, unbounded transcript growth, no pre-send context check). New `D-23` section added (CONTRACT's own next number; the ruling's own id is `D-C13`), freezing two properties — transcript windowing (`G-CODEbc`) and a pre-send context bound (`G-CODEbd`) — plus two derivation values the ruling left to the reviewer: `oldToolResultByteBudget=4096` (the hand's own suggested default) and the observation (not independently gated) that the estimate divisor is 3, not 4. New file `g_code_bc_bd_test.go`, reusing `awaxSeededFixture`/`codeApAqProvider` unchanged, driving a REAL `agent.Loop` through 6 successive 23,000-byte `edit` calls (`G-CODEbc`) and `ollamaCodeModel.Turn` directly with a 100,000-byte transcript (`G-CODEbd`, a size over-budget under any plausible bytes-per-token divisor, never boundary-engineered to one specific divisor). Verified RED against the real, unfixed tree: `G-CODEbc`'s own measured per-round growth (23,894 bytes) lands almost exactly on the prover's own independent measurement (~23,656 bytes/turn) — strong cross-confirmation the harness reproduces the real defect; `G-CODEbd` shows the oversized transcript reaching the fake engine with no refusal at all. `go test -tags gate ./gates/code/...` → only these two new failures; no other rot. `gofmt`(after one `-w` pass)/`go vet -tags gate`/`go build ./...` all clean. No mutants written this round — nothing built yet to mutate. | `24CODE-P56`'s own acceptance, this round's first half; `D-C13`/`24CODE-P57` (HIGH) — `ops/conductor/ADDENDUM.md`'s own binding order: "`24CODE-P56` (b74's rebuild, accept) → this → `24CODE-P55`." This round is the reviewer's step for both halves of that order's first two items; the builder's D-23 fix is next, then `24CODE-P55`. |
| 2026-10-15 | **Acceptance (round 82/r82): `G-CODEbh` (D-26, `24CODE-P60`) committed and accepted — closes a gap left at r81, where the gate test file was authored and verified RED-then-GREEN but never got its CONTRACT row, its own `REVIEW-*.md`, or a mutant pass (nothing was built yet when it was first authored; see `REPORT-CODE-b78.md`).** Re-verified directly against b78's build (`553922b5e`): both `TestGCodebh_UnittestImportsMirrorSibling`/`TestGCodebh_SyntaxCheckNeverWritesIntoTheMirror` PASS. Two mutants added: `g-codebh-no-syspath-insert` (disables `scPreamble`'s `sys.path.insert(0, mirrorRoot)` line, reproducing the pre-fix `ModuleNotFoundError` on a sibling import) and `g-codebh-syntax-reverts-to-py-compile` (reverts `python.syntax`'s in-memory `compile()` back to the writing `py_compile.compile(path, doraise=True)`). Both verified individually in the foreground: **RED, GREEN before.** Tree clean after each. `sh scripts/mutants.sh --verify-applies gates/code` → **all 92 recorded mutants apply, 0 rot.** `citations.sh`/`lineage.sh`/`TestG09`/`just tripwire` all clean. `24CODE-P60` closed on this acceptance. | The gap `REPORT-CODE-b78.md` itself named as "a hole for the next reviewer round, not a stall for me" — this round is that next round. |
| 2026-10-15 | **Round 82/r82: `G-CODEbg(b)` WIDENED, not re-authored (`24CODE-P61`, prover pass 22, falsifying this gate's own already-ACCEPTED (r81) unit).** The prover measured that `wrapperFor`'s `PythonUnittest` branch takes unittest's failure text's literal LAST line, which for any dict/list/multi-line-string `assertEqual` is a `difflib` diff-marker fragment, not the exception; `bgUnittestSource`'s own fixture only exercised a bare-scalar comparison, the one shape with no diff block. Added `TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment` to `g_code_bg_test.go` (new fixture `bgDictMismatchSource`, same helpers, no new lever), asserting the reply names the exception TYPE (`"AssertionError"`) and the failing test's name for a dict-vs-dict comparison. Verified RED against the real, already-accepted build: reply's last line is a bare difflib caret-marker fragment (`"? ^^"`), carrying no `"AssertionError"` anywhere — matches the finding's own measured example exactly. All three pre-existing `G-CODEbg` subtests still PASS, confirming the widening is additive, no rot. `go test -tags gate ./gates/code/...` clean (the new subtest needs `livegate`, excluded from that run, same as its siblings). `gofmt -l`/`go vet -tags "gate livegate"`/`go build ./...` all clean. No mutant added — the defect this widening exposes is still unfixed; a mutant restoring today's `splitlines()[-1]` would be indistinguishable from the code as it stands. `G-CODEbg` is NOT re-accepted — the builder has not yet fixed the non-scalar extraction. | `24CODE-P61`'s own recommendation ("widen `G-CODEbg(b)` or add a sibling gate... a mutant restoring today's bare `splitlines()[-1]`") and this role's §4/§6 rule, same precedent as r77's widening of `G-CODEba`/`G-CODEbb`: a frozen gate may be widened when a later measurement exposes a fixture shape the original property statement never excluded. Next: builder fixes the extraction (locate the actual exception line, not assume it is always literally last), then this subtest's own mutant. |

| 2026-10-15 | **Round 83: `24CODE-P61` closes.** `b79`'s fix (`a1e85cf35`, reverse-scan skipping diff-marker/continuation lines) re-verified GREEN against all four `G-CODEbg` subtests. One mutant added, `g-codebg-unittest-last-line-not-scanned.sh` (reverts to the bare `splitlines()[-1]` the fix replaced) — RED, GREEN before. `G-CODEbg` is DONE, including the widening. | The builder's own report (`REPORT-CODE-b79.md`) correctly named the mutant as reviewer work and declined to add it itself, per `gates/` discipline. |
| 2026-10-15 | **Round 84: `24CODE-P62` item 1 — `G-CODEbc` WIDENED** (new subtest `TestGCodebc_NonEditArgumentsAndEditOpPathSurviveWindowingByteForByte`, `g_code_bc_bd_test.go`): proves a `list`/`run_check` call's arguments and an `edit` call's own `op`/`path` survive `windowTranscript` byte-for-byte; only `edit`'s `data` may shrink. Verified RED against the real, unfixed `windowTranscript` (`services/agent/loop.go`) — today's `toolCallArgsReference` has no tool-name branch, so EVERY older call's arguments (not only `edit`'s `data`) come back as the bare reference note. Pre-existing `G-CODEbc`/`G-CODEbd` subtests re-verified still PASS, no rot. **`24CODE-P62` item 2 — new gate `G-CODEbi`/D-27** (`g_code_bi_test.go`): a PASSING check's reply must carry real, non-empty diagnosis, not silence. The first draft was itself vacuous — see `G-CODEbi`'s own section above for the measured `guard.Spotlight("")`-is-never-empty trap and the `Unspotlight`-based fix — corrected before being recorded here. Verified RED against the real, unfixed `wrapperFor`. Neither widening/gate has a mutant yet (nothing built against either bar). `gofmt -l`/`go vet -tags "gate livegate"`/`go build ./...` all clean. | `ops/conductor/ADDENDUM.md`'s hand note at r83: "the next reviewer round gates P62 items 1 AND 2 ... in the SAME round." Item 3 (the live one-task gate) and `24CODE-P55` (this round's own separate obligation, `gates/code-eval/CONTRACT.md`) follow. |
| 2026-10-15 | **Round 85/r85: `G-CODEbg(b)` WIDENED AGAIN, not re-authored (`24CODE-P65`, prover pass 23, falsifying the r83 ACCEPTED fix `a1e85cf35` that closed `24CODE-P61`).** That fix's reverse-scan skip-set (`" +-?"` leading characters) recovers `AssertionError:` only when every trailing line after it is diff-marker-prefixed — true for the dict fixture r82/r83 measured, false for a set mismatch (`assertSetEqual` emits no diff block at all, just bare mismatched elements on trailing lines) and a plain short list mismatch (`assertSequenceEqual`'s "First differing element N:" report puts bare values on trailing lines BEFORE its own, correctly-skipped diff block). Two new subtests in `g_code_bg_test.go`: `TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue` (`bgSetMismatchSource`) and `TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue` (`bgShortListMismatchSource`), same helpers (`bgSeed`/`bgRealRegistry`/`bgInvoke`/`bgNoRawFrames`), no new lever. Measured first in plain CPython via a disposable scratch repro outside `gates/**` (`.review-scratch/`, deleted before this commit — `git status --porcelain -- gates cmd services api core scripts superConductor` clean before and after, modulo the pre-existing untracked `b81` builder WIP this round did not touch, confirmed unaffected since that WIP only adds success-path `print` statements to `wrapperFor`, never touching the failure-extraction branch this gate drives). Verified RED against the real, already-ACCEPTED (r83) build: extraction yields the bare values `4` and `9`, matching `24CODE-P65`'s own measured examples exactly. All four pre-existing `G-CODEbg` subtests re-verified still PASS, confirming the widening is additive, no rot. `gofmt -l`/`go vet -tags "gate livegate"`/`go build ./...` all clean; `citations.sh --check` violations=0; `lineage.sh --check` violations=0; `TestG09` ok; `just tripwire` deterministic subset GREEN. No mutant added this round — the underlying defect is still unfixed, same precedent as every other pre-fix widening in this file. | `24CODE-P65`'s own recommendation (verify against a set fixture, a short plain-list fixture, and the already-covered dict fixture) and this role's §4/§6 rule, same precedent as r82's widening of this same gate. Next: builder fixes the extraction per the finding's own named shape of the fix (scan for the actual `^\w+(Error|Exception):` line from the end, falling back to the full first-standardMsg-line only if none is found), then this subtest's own mutant. |
| 2026-10-15 | **Round 86/r86: `24CODE-P62` ACCEPTED, both items, against builder b82's commit (`ef023218d`).** Item 1 (`G-CODEbc` widening): b82's own report correctly flagged the widening subtest's verification switch as a GATE bug, not a product defect — `TestGCodebc_NonEditArgumentsAndEditOpPathSurviveWindowingByteForByte`'s `switch` had an explicit `case` only for the newest and the very oldest of three edit paths, so the correctly-windowed MIDDLE edit (`ncEditPath[1]`) fell to `default` and failed even though `windowEditArgs` handles it correctly (confirmed independently: b82's own disposable scratch test, and this round's own re-run after the fix). Fixed by widening the `case` to `ncEditPath[0], ncEditPath[1]` (either older edit, same check) — this role's own gate, this role's own fix, recorded per §6. Item 2 (`G-CODEbi`/D-27): re-verified GREEN directly, all three subtests, against `wrapperFor`'s new success-path `print` calls. Two acceptance mutants added: `g-codebc-widening-blanks-non-edit-and-edit-metadata` (reverts `windowTranscript`'s edit-only scoping back to blanking every older tool call's entire `Args` — the exact pre-widening regression the widening itself fixed) and `g-codebi-success-print-removed` (reverts all three of `wrapperFor`'s success branches to a bare `sys.exit(0)`, reproducing D-27's silent-success defect exactly). Both verified individually in the foreground: **RED, GREEN before.** `--verify-applies gates/code` surfaced two ROT casualties of b82's own diff (unrelated to this round's new work): `g-codebg-pythonrun-no-except` and `g-codebh-syntax-reverts-to-py-compile` both anchor `wrapperFor`'s `python.run`/`python.syntax` try/except bodies, and b82's new success-`print` lines shifted both anchors out from under them. Re-anchored both to include the new `print` line (keeping it in the mutated replacement too — the mutation's own intent, dropping `try`/`except` or reverting to `py_compile`, is orthogonal to D-27's unrelated success-diagnosis fix), re-verified individually: **RED, GREEN before**, same as before the rot. `sh scripts/mutants.sh --verify-applies gates/code` → **all 95 recorded mutants apply, 0 rot.** `24CODE-P62` is DONE, both items. | b82's own report (`REPORT-CODE-b82.md`) named the switch bug as "not routed around" and handed it to this round by name; the operator's hand's own ordering (`37ae70e4c`/`06f367d7c`) put this acceptance first, ahead of `D-C15`'s new gates. |
| 2026-10-15 | **Round 86/r86: `D-C15` GATED — new file `g_code_bj_bk_test.go`, `G-CODEbj` (D-28, the windowed reference text) and `G-CODEbk` (D-29, the step-cap summary turn).** Neither gate references a new Go symbol — both compile today and fail at runtime for the honest reason (see the amendment above for the full design and the verbatim RED). No mutants written — nothing built yet to mutate. | `ops/conductor/DECISIONS-LOG.md` `D-C15` (operator's session hand, 2026-10-15 14:10) — the hand's own ordering: "Reviewer r85/r86: gate both (fake engine) right after accepting b82's commit; builder next; THEN the live end-to-end gate." This round did both: accepted `24CODE-P62` items 1+2/`24CODE-P55`, then gated `D-C15`. |
| 2026-10-15 | **Round 87/r87 (retroactive — the round's own commits landed, its report did not; see `REVIEW-CODE-r87.md`): three acceptance mutants for `D-C15` (`g-codebj-reference-negation-restored`, `g-codebk-no-extra-turn`, `g-codebk-notools-ignored`, commit `a1b723045`), `g-codeap-response-format-leaks-in` re-anchored to the new plain-struct-literal construction site `D-C15` left behind (`24CODE-P66`), the live end-to-end gate `G-CODEbl` authored (`24CODE-P62` item 3, commit `f8d1bc093`, deferred un-run pending RUN-4), and `g-codee-silent-exhaustion` moved from the now-rescued `codeMaxSteps`-shrink technique onto a new standalone `TestCodeExhaustion` driving the pre-existing `CODE_GATE_EVALSTRESS` scripted fixture (`24CODE-P66`).** None of the three new `D-C15` mutants nor the two re-anchors had been individually re-verified by r87 itself before its round ended (timeout, exit 124) — done the following round, see below. | `ops/conductor/ADDENDUM.md` RUN-4 reviewer order items 1 and 2. |
| 2026-10-15 | **Round 88/r88: `D-C15` ACCEPTED.** All three of r87's acceptance mutants individually verified in the foreground: `g-codebj-reference-negation-restored` → **RED** (`TestGCodebj_WindowedEditReferenceIsAPositiveValueNotANegation`), `g-codebk-no-extra-turn` → **RED** (both `TestGCodebk_*` subtests), `g-codebk-notools-ignored` → **RED** (`TestGCodebk_CapTurnOffersNoToolsAndFinishesWhenTheModelAnswers`); all three GREEN before their mutation. `D-C15` is DONE. **`24CODE-P62` item 3 — `G-CODEbl` RUN AND CLOSED.** RUN-4 ended (`ops/CODE-EVAL-evidence/run-4.txt`: `EXIT: 0`, `END: 2026-10-15T18:07:36Z`) before this round started — `REPORT-CODE-b85.md`'s "RUN-4 has not ended" read was stale at the moment it was written (the file had already gained its terminating lines two minutes earlier). Checked for live contention before running (`ps aux`: no `eval-run`/bake-off process; one unrelated hand-probe `scd`/`curl` session was starting concurrently at the 19:22 mark, after this gate had already finished) and ran `TestGCodebl_LiveFixFailingTestConvergesEditRunCheckFinished` against the real resident `gpt-oss:20b`: **PASS, 120.40s** — the model edited `calc.py`, ran `python.unittest`, read back an `ok` diagnosis, and answered `finished:true`, matching the hand's own prior `ops/CODE-LIVE-evidence/` measurement. `24CODE-P62` CLOSES — all three items done. **`24CODE-P66` re-anchors confirmed, three former INCONCLUSIVE mutants folded into `24CODE-P63`.** `g-codeap-response-format-leaks-in` → **RED**, GREEN before. `g-codee-silent-exhaustion` (now `TestCodeExhaustion`) → **RED**, GREEN before. The sweep's three INCONCLUSIVE mutants (`g-codeaj-shrink-span-to-destroy`, `g-codex-task-dropped`, `g-codex-tool-calls-dropped`) were each re-verified standalone with no concurrent sweep/build load on the box: full baseline `TestCode$` (unmutated) ran clean in 80.0s with no boot-timeout anywhere, and all three mutants individually verified **RED**, GREEN before — confirming the sweep's own `scd did not come up within 25s` failures were the sweep's own CPU/build contention (mutants.sh applying and rebuilding 95 mutants back-to-back in one process), not a product regression. `24CODE-P66` is DONE. **`24CODE-P65`: reviewer-side gate work already complete (r85), still correctly RED.** Re-ran both subtests against the current, unfixed `wrapperFor`: both FAIL exactly as measured at filing (bare digits `4`/`9`, no `AssertionError`). Nothing further for this role — the fix is builder work. **`24CODE-P63`: live-variance characterization deferred, not attempted.** A concurrent hand-probe session (`/tmp/hand-probe/clone9`, `rundir31`) was observed starting on this box partway through this round — running several back-to-back `G-CODEaz` trials now would risk measuring that contention instead of the model, exactly the confound `P63` exists to rule out. Deferred to a round that opens on a verifiably idle box; not blocking anything (`P63`'s own row: "informational until the next live-gate round has slack to spend on it"). `gofmt -l`/`go vet -tags "gate livegate"`/`go build ./...` clean; `citations.sh --check` violations=0; `lineage.sh --check` violations=0; `TestG09` ok. No full `--apply-live`/`--apply-all` sweep run this round (operator's hand only, per `ops/conductor/ADDENDUM.md` §0) — every mutant above verified individually via `--apply`. | `ops/conductor/ADDENDUM.md` RUN-4 reviewer order items 1 and 2, completed; item 3 (`24CODE-P65`) found already reviewer-complete; item 4 (`24CODE-P63`) found not safely attemptable this round. |
