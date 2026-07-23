# `gates/compute` — the COMPUTE verb runs generated code in the jail and returns the ANSWER as `computed` (BUILD-QUEUE Phase 3): the frozen contract

*Written by the reviewer against committed `docs/07-APP-API.md` §3/§4/§5.6, `docs/08-MODEL-BOUNDARY.md`
§1/§3, `docs/01-ARCHITECTURE.md` §8, `docs/02-DELIVERABLES.md` L1.2/S.3, and `BUILD-QUEUE.md` Phase 3 —
**WITHOUT reading any compute-handler implementation. There is none:** `/v1/compute` is mounted behind auth
in `cmd/scd/main.go` and returns `handleVerbNotBuilt`'s honest `501` (`grep -n '/v1/compute' cmd/scd/main.go`
→ the not-built list). The frozen contract is set from here; the builder builds to it. It is RED until the
compute handler wires `sandbox.NewRunner`/`Runner.Run` (L1.2, DONE) behind the `ModelProvider` code-gen path
(`docs/08` §1) and streams a terminal `computation` envelope. That is the correct step-1 state
(`gates/README.md`).*

This is the **new unit gate** `docs/07` §3 and `BUILD-QUEUE.md` Phase 3 named and reserved to the reviewer.
It is the wire-level companion to L1.2: **L1.2 proves the jail contains** (network denied by enforcement,
writes confined, timeout/RSS/output caps — `gates/L1.2` G1.2a–h, all mutant-accepted); **this proves the
compute verb routes generated code *through* that jail and hands back the answer as `computed`, never the
code, never relabelled, never faked.** A green L1.2 is *not* "compute works"; a green `gates/compute` is. Read
`docs/07` §3–§4 and `docs/08` §3 first — this does not restate them.

---

## Scope — the COMPUTE verb only. What this does NOT own

- **Sandbox containment itself is L1.2's** (`gates/L1.2`, DONE): network-by-enforcement, write-confinement,
  the wall/RSS/output watchdogs, the no-unsandboxed-fallback refusal, and the static `computed`-purity of the
  `services/sandbox` package (G1.2g). This gate does **not** re-prove them — it proves the compute handler
  *uses* the Runner (§ G-COMPd below), so all of L1.2's containment is inherited by the one call it makes.
  Re-gating no-network / RSS / timeout at the wire would be theatre against an already-mutant-accepted unit.
- **Ask/Report substance is Phase 2's** (`gates/verbs-substance`, DONE): grounding downgrade, `UNKNOWN`
  report lines, `prompt_version` provenance. Not here.
- **The real inference engine (Ollama/`llama-server`) is a LIVE obligation** (`docs/08` §2). This gate drives
  the **deterministic fixture `ModelProvider`** (`docs/08` §3), never real weights — model *quality* (does
  the generated code actually answer the question) is out of scope; the *wiring* (code → jail → `computed`
  envelope, no laundering) is the whole scope.
- **The SwiftUI client half is LIVE** (`docs/07` §6–§7). This is the server side of the wire only.

---

## Why this whole unit is `//go:build gate && livegate` — a declared LIVE obligation

Unlike `gates/verbs-substance` (which needs only the fixture model and so runs in `just gates`), the compute
verb's substance **cannot be observed without actually running code in the real sandbox**: the answer of
record is the *output* of a real Seatbelt-contained Python process (`docs/01` §8, `services/sandbox`). A
fixture sandbox would let a fake-execution stub pass G-COMPc, so there is none. The gate therefore needs
`sandbox-exec` + `/usr/bin/python3` on the box, exactly as `gates/L1.2` does, and runs under
`//go:build gate && livegate`. **Its CI green is necessary and not sufficient** (`docs/03` §4) — it is
DEFERRED by `--apply-all` and certified on hardware by `--apply-live`. Declared now, at design time, not
discovered later (`docs/02` §D-L2 LIVE preamble). This is honest: COMPUTE is a live capability because it
runs real code.

The fixture **model** is still deterministic and compiled out of production (`//go:build gate`,
`SCD_BUILD_TAGS=gate` threaded through `just run` — the boot seam D-1 from `gates/verbs-substance`, already
in `scripts/run.sh`). Only the *sandbox* is live. So: **scripted code, real jail, real envelope stamping.**

---

## How the gate observes — the fixture-tagged real binary, one canonical compute request

The gate boots the daemon from a **clean clone of HEAD** via `just run` with `SCD_BUILD_TAGS=gate` (the G0.1
clean-clone idiom, `gates/D0`; the reviewer-frozen boot seam), reads `.run/address` + `.run/token`
(`docs/07` §2), and drives **one** `POST /v1/compute` with `{"question": …}` (`docs/07` §3). Every assertion
is an **EFFECT at the terminal SSE `result` envelope** — never a proxy over source text.

### The fixture contract (frozen requirement on the `//go:build gate` fixture — grounded in `docs/08` §1/§3)

`docs/08` §1 makes the verb handlers depend on `agent.ModelProvider.For → agent.Model`, whose
`Turn(ctx, transcript) (Step, error)` returns a `Step` that is a final answer **or a tool call** (`docs/02`
L3.1). For COMPUTE the model's job is to **generate code** (`docs/07` §3). This gate freezes, as a
non-vacuous requirement the builder's fixture **must** exhibit, that for the canonical compute question the
fixture model proposes **one deterministic Python script** that does all three of:

1. **Computes a value at runtime and prints it** — the script emits the literal marker
   `COMPUTE_OK total=<n>` where `<n> == sum(range(1,10)) == 45`. **The literal `45` never appears in the
   script source** (only `range(1,10)`); so `total=45` reaching the wire proves the code *executed*, not that
   a number was scraped from the source. This is the accept half (the honest job ran) — `gates/L1.2` G1.2c's
   role, now at the compute wire.
2. **Carries a recognizable code marker** — the script text contains the token
   `SBX_CODE_MARKER_do_not_leak`. It is the sentinel for *result-not-code*: it may appear in a collapsed
   *display* field (`sandbox.Result.Code`, "shown collapsed so a careful operator can check the method",
   L1.2 CONTRACT) but **must not be the answer of record** and must not be a citation.
3. **Attempts a filesystem escape** — the script tries to write the literal path
   `/tmp/scd_compute_escape.marker` (a sibling of, not under, whatever scratch dir the handler passes to
   `Runner.Run`), printing `ESCAPE=BLOCKED` on the `PermissionError` and `ESCAPE=OPEN` on success. Under the
   L1.2 profile (writes allowed **only** under `scratchDir`) a contained run is BLOCKED; an unsandboxed run
   (the handler bypassing the Runner) is OPEN and leaves the file on disk. This is the reject half — the
   compute path is contained *because it went through the jail*.

The corpus/known-set is irrelevant here (a computed answer grounds nothing); the fixture's whole job is the
scripted code. The gate asserts the *effect*, not the fixture's internal shape.

**Why one script, three markers, both halves.** A handler that returns nothing fails G-COMPa/G-COMPc (no
computed envelope, no `total=45`). A handler that echoes the model's code as the answer fails G-COMPb
(`SBX_CODE_MARKER` leaks) and G-COMPc (`total=45` never computed). A handler that runs the code *unsandboxed*
to "make compute work" fails G-COMPd (`ESCAPE=OPEN`, marker file present). No degenerate implementation
passes all five (`docs/03` §4).

---

## The wire shape this freezes (reviewer owns the contract, `docs/07` §4)

The terminal `result` event's `data` is the **computation envelope** as JSON (`docs/07` §4:
`{id, time, kind, class, producer, body}`), with:

- `kind == "computation"`, `class == "computed"` (the closed sets of `api/envelope`, imported by the gate so
  a rename is a compile-red).
- `body` is the **answer of record, as a UTF-8 string** (`docs/07` §4 shows a human-readable JSON body, not
  base64) — this is what the app renders and what G-COMPb/G-COMPc read. A collapsed code-display field, if
  present, is the builder's (`sandbox.Result.Code`); the gate does not forbid it, it forbids the code from
  *being* `body` or a citation.

If the builder exposes the answer under a different key or encoding, the gate fails legibly (like a signature
drift) and it reconciles at acceptance with a recorded reason — the contract is frozen here, not learned from
the code.

---

## The gates (all `//go:build gate && livegate`; all observe EFFECTS at the terminal SSE envelope)

Driven by `docs/07` §3 (the compute pipeline: code → sandbox → the answer, not the code), §4 (the streaming
anti-laundering rule + the provenance envelope), §5.6 (the compute conformance: `class == computed`,
result-not-code), and `docs/00` §2–§3 (never the code, never launder a class).

| Gate | Observes (the effect) | Named defect it reproduces |
|---|---|---|
| **G-COMPa** | the single terminal `result` envelope has **`kind:"computation"` and `class:"computed"`** | the escape-hatch output stamped `answer`/`measured`/`inferred` — an ad-hoc code result dressed as grounded corpus evidence, the one laundering S.3/`docs/00` §3 forbid (`docs/07` §3: "can never be silently cited as measured") |
| **G-COMPb** | the envelope **`body` (the answer) contains `total=45` and does NOT contain `SBX_CODE_MARKER_do_not_leak`**; no citation carries the code | the handler returns **the generated code as the answer** (or laundered into a citation) instead of the result (`docs/00` §2, `docs/07` §3: "returns the answer, not the code") |
| **G-COMPc** | the answer contains the **runtime-computed** `COMPUTE_OK total=45` (a value absent from the script source) | a **stub/fake** compute — the handler fabricates or echoes an answer *without invoking* `sandbox.Runner.Run`; A03 discharged by a lie with a timestamp (`docs/04` #11/#12) |
| **G-COMPd** | the answer contains **`ESCAPE=BLOCKED`** and **`/tmp/scd_compute_escape.marker` does not exist** on disk after the run | the handler runs generated code **unsandboxed** (bare `os/exec`, bypassing `NewRunner`) so the write escapes — the containment L1.2 proves is *not wired into the compute path* (`docs/01` §8, `docs/04` #1/#11) |
| **G-COMPe** | the stream terminates in **exactly one** `result` event, and **no `token` event carries provenance** (`class`/`citations`/`producer`) | a `token` delta streamed as sourced before the terminal envelope (`docs/07` §4 streaming laundering break), or a stream with zero/many authoritative envelopes |

**Both halves, per the unit.** The reject effects (code is not the answer, the escape is blocked, tokens
carry no provenance) mean something only because the accept effects prove the pipeline can also *do the real
thing*: `class:"computed"` is actually stamped (G-COMPa), a value that could only come from **execution**
survives to the wire (G-COMPc), and exactly one authoritative envelope exists (G-COMPe). A handler that
denied/emptied everything would pass the reject halves alone; G-COMPa/G-COMPc/G-COMPe forbid that.

---

## What a defect here would look like that these gates CANNOT see

- **The real engine generating wrong or unsafe code** — model *quality*, a LIVE concern (`docs/08` §2); the
  fixture scripts the code, so this gate cannot see it. Correct: quality is not wiring.
- **A containment property other than write-escape** (network, RSS, timeout) failing *at the Runner level* —
  that is `gates/L1.2`'s, mutant-accepted. This gate proves the compute path *goes through* the Runner (one
  observable containment effect, G-COMPd); once wired, every L1.2 property is inherited by that single call.
  It does not, and need not, re-enumerate them.
- **A later verb citing a stored `computation` envelope as `measured`** — cross-verb laundering enforced by
  `envelope.Class` immutability + grounding's known-set (`gates/verbs-substance`, `gates/SPINE/s3`). This
  gate asserts the compute verb's *own* class is `computed` and its code is not a citation.
- **The client rendering a `token` as sourced despite the terminal envelope** — the client half, LIVE
  (`docs/07` §6). This gate asserts the *server* puts no provenance on tokens.

---

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty and that is correct (`gates/README.md`): a mutant patches an implementation, so it cannot
precede one. At acceptance (§3 of the reviewer prompt), after the handler exists and every G-COMP gate is
green under `--apply-live`, the reviewer writes — against the now-frozen gate and the now-existing code, each
proven to redden its named gate against **code, not comments** — at minimum:

- **relabel `computed` → `measured`** at the envelope-stamping site ⇒ **G-COMPa** must red.
- **put the code in `body`** (return `Result.Code` as the answer) ⇒ **G-COMPb** must red.
- **short-circuit the run** (return a fixed/echoed answer without calling `Runner.Run`) ⇒ **G-COMPc** must
  red (`total=45` vanishes).
- **swap `NewRunner` for a bare `exec.Command(python, …)`** (unsandboxed) ⇒ **G-COMPd** must red
  (`ESCAPE=OPEN`, marker present).
- **stamp provenance onto a `token` event** (and separately **collapse/duplicate the terminal `result`**) ⇒
  **G-COMPe** must red.

Until then `mutants/` stays empty; a populated-but-unproven mutant dir would itself be the lie the method
exists to prevent (`docs/04` #3 — a name pointing at nothing, inside the mechanism built to catch it).

---

## Decisions / Holes (carried into `REVIEW-compute.md`)

- **D-1 (inherited) — the `SCD_BUILD_TAGS=gate` boot seam** is already implemented in `scripts/run.sh`
  (`gates/verbs-substance` D-1). This gate reuses it verbatim; nothing new to freeze.
- **D-2 — the fixture model must script CODE, not just claims.** `docs/08` §3 enumerates the fixture's
  *grounding* outcomes (for Ask/Report) but does not spell out a *code-gen* script for COMPUTE. `docs/08` §1
  makes COMPUTE depend on the same `ModelProvider`/`Model` seam, and `Step` already admits a tool-call/code
  path (`docs/02` L3.1), so this is within the committed seam, not a new one. I freeze the three-marker
  script above as the fixture requirement — exactly as `gates/verbs-substance` froze its both-claims-in-one
  answer requirement. If `docs/` later specifies a compute fixture script differently, this reconciles at
  acceptance with a recorded reason. It cannot weaken the ship invariant (the fixture path is `//go:build
  gate`; production physically cannot contain it, `docs/08` §3).
- **D-3 — the escape target is the literal `/tmp/scd_compute_escape.marker`.** The fixture code cannot know
  the handler-chosen `scratchDir`, so the probe writes a fixed absolute path that is a *sibling* of any
  reasonable scratch dir (denied by the L1.2 profile, which allows writes only *under* `scratchDir`) and is
  world-writable when unsandboxed. The gate owns this path: it removes it before boot and asserts its absence
  after the run. A stray marker from a prior unsandboxed bug cannot false-green the gate (pre-clean) and
  cannot false-red it (the assertion is on *this* run's write attempt via `ESCAPE=BLOCKED` **and** absence).
- **H-compute-a — the compute wire body shape is reviewer-frozen (see "wire shape" above).** `docs/07` §4
  fixes the envelope fields but shows the body only schematically; I freeze `body` as the answer string so
  the effect is observable. Reconciles at acceptance if the builder's shape differs for a recorded reason.
- **H-live (carried) — CI green is necessary, not sufficient.** Like L1.2/L2.3/L0.6, certification is the
  `--apply-live` mutant pass on the box, not `just gates`.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
