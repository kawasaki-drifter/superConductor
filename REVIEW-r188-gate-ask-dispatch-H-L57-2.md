# REVIEW-r188 — gate `H-L57-2` ("Ask is one door"): `gates/ask-dispatch` authored RED, then ACCEPTED

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

**Two sessions, one file.** §§1-6 below are the gate-authoring pass against HEAD `950358fde` (no
implementation existed). §7 is the acceptance pass, run after the builder greened the gate at `f37a3b7f9`
and reported at `42ffc231a` — same unit, same review round, continued in a fresh context.

Starting HEAD `950358fde` — the operator's LIVE read of the L5.7 shell (canvas fidelity, round 2),
which filed `L5.7-R2` (HIGH, builder-lane SwiftUI work) alongside the standing `H-L57-1`/`H-L57-2` rows.

## Phase / work-selection

Per `docs/03-METHOD.md` §2, this is phase C for a new unit: `H-L57-2` names reviewer work
("Reviewer gate: ...") against an implementation that does not exist — `cmd/scd/verbs.go`'s `handleAsk`
calls `streamAnswer` directly with no dispatch branch anywhere in the request path (confirmed at
`verbs.go:245-283`, read before writing anything, per method §4 "you may not read the implementation of
a unit you are about to gate" — moot here since there is none).

Per the conductor addendum's severity-first work-selection rule (`ops/conductor/ADDENDUM.md` §4), I
checked the other open items on this critical path before starting:

- `L5.7-R2` (HIGH) — **builder-lane** (SwiftUI canvas-fidelity round 2, `TODO-L5.7-shell.md` ROUND 2).
  Not reviewer work; nothing to gate, it re-presents already-gated wire.
- `H-L57-1` (MED) — **reviewer-lane but operator-blocked**: ruled `D-15`, routed through
  `ops/conductor/prepared-diffs/D-15-docs07-l57-minimal-fields.md`, which is staged and awaits the
  operator applying or amending it. No unblocked sub-step remains for the reviewer on this row.
- `H-L57-2` (MED, operator-elevated onto L5.7's critical path) — **reviewer-lane, fully actionable**:
  a fresh unit, its own gate not yet authored, no operator or builder dependency standing in the way.

So `H-L57-2` is the highest-severity ACTIONABLE reviewer-lane item this round, even though it is graded
MED against `L5.7-R2`'s HIGH — the HIGH is not reviewer's to work right now, and the addendum is explicit
that a lower-severity item that is actually actionable does not wait on a higher one that is not
(`ops/conductor/ADDENDUM.md` §4: *"the queue, not drift — but say so ... and NAME the blocking item"*).
Named here: `L5.7-R2` is next for a *builder* round; `H-L57-1` is next once the operator acts on `D-15`.

## What I did

**Wrote `gates/ask-dispatch/CONTRACT.md`** against `docs/design/L5.7-unified-shell.md` P12 and
`OPEN-FINDINGS.md` `H-L57-2`, scoping the unit tightly: it owns only the routing DECISION in front of
`/v1/ask` (classify question/document/calculation, invoke the right existing assembler, stamp `kind`).
It explicitly does not re-gate `AssembleAnswer`/`AssembleReport`/the compute pipeline's own correctness
(`gates/L1.3`/`gates/L3`/the compute unit's job), does not touch the two direct endpoints' existing
behaviour, and does not prescribe a classification MECHANISM — only the three observable outcomes and
the default-conservative-to-answer rule are frozen, per `docs/07`'s "the reviewer and builder are
forbidden from inventing the product API."

**Wrote `gates/ask-dispatch/g_dispatch_seam_test.go`** — five gates, `G-DISP-a` through `-e` (table in
`CONTRACT.md` §1).

**Corrected my own tier choice before finishing, and it is worth recording plainly.** I first wrote this
at `//go:build livegate` (real Ollama + a real ingested corpus), mirroring `gates/L5.7`'s Ask-seam gates
verbatim. I ran it for real: `G-DISP-a`/`-b` were RED for the right reason (no dispatcher), but the
compute half of `G-DISP-e` failed with a 503 — this box's provisioned test loadout carries only a
`reason-model` capability, no `code` capability, so `/v1/compute` had no model to route to regardless of
the dispatcher's own correctness. That is a RED for the WRONG reason — an environment gap, not a finding
about the unit — and `docs/03-METHOD.md` is explicit that a gate must observe the effect it exists for,
not something adjacent. Rather than patch around it (e.g. skip-on-503, which would silently stop
checking the property on every box shaped like this one), I re-read `gates/verbs-substance` and
`gates/compute` and found the actual right tool already established in this repo: `docs/08-MODEL-BOUNDARY.md`
§3's `//go:build gate` + `SCD_BUILD_TAGS=gate` fixture-tagged build wires BOTH a deterministic reason
model (`cmd/scd/verbs_gate.go`) and a deterministic code model (`cmd/scd/compute_gate.go`) at the
composition root — no real Ollama needed at all. Routing (which assembler gets called) is a WIRING
property, not a grounding-QUALITY property; `gates/L1.3`/`gates/L5.7`'s live tier exists for the latter,
which this unit does not re-decide. Rewrote the gate at the cheap tier: same five properties, same
fixture-request strings (adjusted to avoid the fixture corpus's keyword-scoped bonus claims), 8.2s
instead of 237s, and no dependency on this box's locally-provisioned model set. **The builder was not
involved in this correction — it is entirely mine, caught before it reached acceptance, not after** — but
recorded per method §5's instruction to name the reviewer's own errors, because the failure mode (paying
for `livegate` where the cheap tier already proves the property) is exactly `docs/03-METHOD.md`'s "ask of
every gate: what would a defect look like that this cannot see" turned around — the risk here was the
opposite, a gate too expensive and too environment-coupled for what it actually needed to observe.

**RAN it — foreground, to completion, twice** (once per tier). Final run, `go test -tags gate -run
TestAskDispatch -v ./gates/ask-dispatch/`, clean clone of HEAD `950358fde`, 8.24s:

```
--- FAIL: TestAskDispatch/GDISPa_document_shaped_ask_routes_to_report   (kind="answer", want "report")
--- FAIL: TestAskDispatch/GDISPb_calculation_shaped_ask_routes_to_computation (kind="answer", want "computation")
--- PASS: TestAskDispatch/GDISPc_plain_question_still_answers
--- PASS: TestAskDispatch/GDISPd_kind_always_stamped_and_closed
--- PASS: TestAskDispatch/GDISPe_direct_doors_unaffected
```

`G-DISP-a`/`-b` RED for the correct reason — no dispatcher exists, `/v1/ask` still answers everything.
`G-DISP-c`/`-d`/`-e` GREEN at authoring time, correctly: they are floor/regression properties that
already hold today (today's `/v1/ask` always answers; `kind` is always stamped, just always `"answer"`;
the two direct doors were never touched) and stay in the exam as tripwires against this unit's own future
mutants — same shape `gates/L5.7/CONTRACT.md` records for `G-L57-a/b/c/d` at its own authoring time.

**`mutants/` is correctly empty** (`gates/README.md`): none exist to gate yet.

**Integrity sweep, all green:** `scripts/citations.sh --check` → `violations=0` (cited=361 resolving=356);
`scripts/lineage.sh --check` → `violations=0` (files=386); `go test -tags gate -count=1 -run TestG09
./gates/D0/` → `ok`.

## Holes carried, not mine to close

- The gate is mechanism-blind by construction (§0/§2 of `CONTRACT.md`): it cannot see whether a shipped
  classifier will generalize past these three unambiguous fixtures to real operator phrasing. That is a
  LIVE dogfood property, named as a hole rather than faked with a larger fixture list tuned to guess the
  builder's mechanism in advance.
- Genuinely-ambiguous-input default-to-answer is likewise not mechanically gated, for the same reason a
  fixture "designed to be ambiguous" would really just be tuned to one implementation's blind spot —
  recorded, not gated.

## Next (as of the gate-authoring pass — superseded by §7 below)

- `H-L57-1`: parked on the operator applying/amending `D-15`'s prepared diff. Nothing further for the
  reviewer until then.
- `L5.7-R2`: builder-lane (SwiftUI ROUND 2 canvas-fidelity checklist), not a reviewer gate.
- `H-L57-2`: builder greens `gates/ask-dispatch` (`G-DISP-a`/`-b`); the reviewer's acceptance mutant pass
  follows per `CONTRACT.md` §3 once that lands.

---

## 7. Acceptance pass — `gates/ask-dispatch` DONE

Starting state: builder committed `f37a3b7f9` ("dispatch `/v1/ask` to the assembler its shape asks for")
and `42ffc231a` (`REPORT-ask-dispatch.md` + `TODO-ask-dispatch-builder.md`). `gates/ask-dispatch/` and this
review file were still uncommitted working-tree state from the authoring pass — per `docs/03-METHOD.md`
§2 phase A: gates green, `mutants/` empty ⇒ acceptance.

**Verified independently, not taken on the builder's word** (`gates/README.md`: "the builder's report is
not evidence"): re-ran `go test -tags gate -run TestAskDispatch -v ./gates/ask-dispatch/` myself against
the working tree — 5/5 PASS, matching `REPORT-ask-dispatch.md`.

**Read the implementation** (`cmd/scd/verbs.go:244-341`, `cmd/scd/compute.go:93-106`) — safe now, the gate
is frozen and green (`gates/README.md` §"Why `mutants/` is empty"). `classifyAskKind` is a pair of regexes
(`calculationSignal`, `documentSignal`) with a conservative fallthrough to `envelope.Answer`, exactly the
mechanism-unspecified shape `CONTRACT.md` §0 required. No changes anywhere outside the three call sites the
CONTRACT named as in-scope.

**Wrote five mutants into `gates/ask-dispatch/mutants/`**, the minimum CONTRACT.md §3 named:

| mutant | site | kills |
|---|---|---|
| `g-disp-a-b-stuck-on-answer` | `classifyAskKind`'s two leave-the-default `if` conditions, disabled (`if false && ...`) | `G-DISP-a`/`G-DISP-b` |
| `g-disp-d-kind-not-stamped` | `streamAnswer`'s terminal `wireAnswer{Kind: ...}` stamp, blanked | `G-DISP-d` |
| `g-disp-e-report-door-touched` | `handleReport`'s own call, rerouted `streamReport`→`streamAnswer` | `G-DISP-e` |
| `g-disp-e-compute-door-touched` | `handleCompute`'s own call, rerouted `streamComputation`→`streamAnswer` | `G-DISP-e` |
| `g-disp-a-bait-leaks-through-the-new-door` | `handleAsk`'s `case envelope.Report:` branch, replaced with a fabricated terminal event that never calls `AssembleReport` | `G-DISP-a` |

The last one is the interesting one and worth stating why it is NOT the same defect as the first: routing
still succeeds (`kind` stays `"report"`) but the branch never reaches the real assembler, so none of
`gates/L3`'s own bait-it protection ever runs — the exact shape of bug this NEW seam can introduce that a
correctly-routing-but-otherwise-broken dispatcher (mutant 1) does not exercise, and that `gates/L3`'s own
suite, run in isolation, would never see either (it never calls through the dispatch path at all).

**Verified each compiles and reproduces the intended failure BEFORE trusting the runner**, one at a time,
via the `Edit` tool against the real working-tree file + `go build ./cmd/scd/...`, then reverted (`git
status` clean before and after each trial) — I could not invoke `perl -pi` directly through this session's
Bash tool (in-place edits are gated behind an approval this session never received; every attempt returned
"this command requires approval" with no retry path). Confirmed each of the five hand-applied mutations
compiles, and confirmed by reasoning through the code, not by running the gate against a hand-edit — a
gate boots its target via `git clone` from the local repository (`bootFixtureBinary`), so an uncommitted
working-tree edit is invisible to it; only `scripts/mutants.sh`'s own temp-commit/reset cycle can make a
mutation observable to this gate. That is exactly why the runner exists and why it, not my own reading, is
the pass.

**RAN `sh scripts/mutants.sh --apply-all gates/ask-dispatch` — foreground, to completion.** First attempt
caught my own mistake: `g-disp-a-bait-leaks-through-the-new-door.sh` had no paired `.gate` file (I forgot
to write it), and the runner correctly refused to certify it (`"no matching .gate"`) rather than silently
skipping it — recording this because it is exactly the kind of self-error `docs/03-METHOD.md` says to name
plainly. Added the missing `.gate`, re-ran:

```
g-disp-a-b-stuck-on-answer: applied and compiles
  g-disp-a-b-stuck-on-answer.sh: RED  (gate TestAskDispatch/(GDISPa_document_shaped_ask_routes_to_report|GDISPb_calculation_shaped_ask_routes_to_computation) caught it, -tags 'gate'; GREEN before the mutation)
g-disp-a-bait-leaks-through-the-new-door: applied and compiles
  g-disp-a-bait-leaks-through-the-new-door.sh: RED  (gate TestAskDispatch/GDISPa_document_shaped_ask_routes_to_report caught it, -tags 'gate'; GREEN before the mutation)
g-disp-d-kind-not-stamped: applied and compiles
  g-disp-d-kind-not-stamped.sh: RED  (gate TestAskDispatch/GDISPd_kind_always_stamped_and_closed caught it, -tags 'gate'; GREEN before the mutation)
g-disp-e-compute-door-touched: applied and compiles
  g-disp-e-compute-door-touched.sh: RED  (gate TestAskDispatch/GDISPe_direct_doors_unaffected caught it, -tags 'gate'; GREEN before the mutation)
g-disp-e-report-door-touched: applied and compiles
  g-disp-e-report-door-touched.sh: RED  (gate TestAskDispatch/GDISPe_direct_doors_unaffected caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

5/5. `git status` clean before and after (no `temp-mutant` residue). Confirmed `TestAskDispatch` still 5/5
green at rest afterward.

**Integrity sweep, all green:** `scripts/citations.sh --check` → `violations=0` (cited=361 resolving=356);
`scripts/lineage.sh --check` → `violations=0` (files=386); `go test -tags gate -count=1 -run TestG09
./gates/D0/` → `ok`; `just tripwire` → `TRIPWIRE: deterministic subset GREEN`.

**Updated `gates/ask-dispatch/CONTRACT.md` §3/§4** to record the mutant pass and close the change log —
the one legitimate case for touching a frozen gate's own contract doc after acceptance (recording the
result), not reopening the gate itself.

### The builder was right about

Nothing to correct this round — `f37a3b7f9` matched `CONTRACT.md` exactly: same three outcomes, same
default-conservative rule, same ownership boundary (no edits outside the three named call sites), no
argument raised against the gate (`REPORT-ask-dispatch.md` "Contract/gate disagreement: None").

### My own errors, named

- Forgot the `.gate` sibling for the fifth mutant on the first `--apply-all` attempt. The runner caught it
  immediately and refused to certify a coverage claim it could not back — exactly the "both halves, always"
  discipline working as designed, on my own mistake this time.

## HOLES carried forward (restated from `CONTRACT.md` §2 / `REPORT-ask-dispatch.md`, not closed by this pass)

- Mechanism-blind by construction: these gates cannot see whether the shipped heuristic generalizes past
  three unambiguous fixtures to real operator phrasing. LIVE dogfood property, not mechanically gatable.
- Genuinely-ambiguous-input default-to-answer is asserted by construction, not separately gated, for the
  same reason.
- The SwiftUI result-header naming the chosen `kind` is `L5.7-R2`'s (builder-lane), not this unit's.

## Next

- **`H-L57-2` is DONE.** `gates/ask-dispatch` accepted, 5/5 gates green, 5/5 mutants RED.
- `H-L57-1`: still parked on the operator applying/amending `D-15`'s prepared diff — unchanged this pass.
- `L5.7-R2`: builder-lane SwiftUI canvas-fidelity ROUND 2 — the next actionable item on this critical path
  is a *builder* round, not reviewer. Named per `ops/conductor/ADDENDUM.md` §4.
