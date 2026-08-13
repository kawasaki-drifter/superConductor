# TODO — `gates/grounding-veto-coverage` (`G-VCV`), builder

**Unit:** `gates/grounding-veto-coverage` — gated r123 (`bf3a5bf9`), RED at HEAD, routed to the builder by
`REVIEW-r123` §5. **Do NOT touch `G-SWS`** (DEFERRED with its reason in its own contract §5).

**The property (`VCV-1`):** the support veto governs EVERY `measured` claim that carries a citation — whoever
supplied the citation — not only the ones `attribute()` upgrades. Anti-vacuity: a claim its cited chunk
genuinely states IS still served `measured`, with its citation.

---

## 1. Gap analysis (measured by reading, before any edit)

| what the contract requires | state at HEAD |
|---|---|
| §4 fixture: one question-scoped `measured` claim citing `fixture-known-1` that contradicts it | **ABSENT** — `cmd/scd/verbs_gate.go` proposes 4 standing claims + the convoy-scoped CITE-3 claim; no `unbacked`-scoped claim |
| `AssembleAnswer`/`AssembleReport` carry the cited chunk's TEXT (the authorised seam widening, §2) | **ABSENT** — both take `known grounding.KnownSet` (`map[string]bool`) only |
| the veto is consulted for a model-supplied citation | **ABSENT** — `attribute.go:55` skips already-cited claims; both assemblers check only that the citation RESOLVES (`grounding.ResolveCitation`) |
| the veto keeps its ONE home (`grounding.ChunkBacksClaim`) | holds today (single call site, `attribute.go:62`) and MUST still hold after the fix |

## 2. The constraint that shapes the whole fix, and it is already recorded in this repo

`services/agent/artefact.go` §"IT ARRIVES AS A TRAILING VARIADIC AND THAT IS NOT A STYLE CHOICE":
`gates/L3/CONTRACT.md` freezes both assemblers' POSITIONAL signature and **`gates/L3/l33`, `gates/L3/l34`
and `gates/known-set` call them with exactly those arguments** (14 call sites, measured by grep). An eighth
POSITIONAL parameter makes three frozen, accepted, mutant-certified units fail to COMPILE — a red gate, not
a fix, and gate files are not mine to edit.

**So the widening must be trailing and optional**, exactly as `Artefact` was: the variadic becomes a closed
option list carrying EITHER an `Artefact` OR a `Backing` (id → the chunk's text). Every frozen 7-argument
call site keeps compiling and keeps meaning what it meant.

## 3. Order of work (each step commits — the gate boots from a CLEAN CLONE of HEAD, so an uncommitted
change is invisible to it)

1. **[P0] The §4 fixture claim** in `cmd/scd/verbs_gate.go`, verbatim, scoped by the token `unbacked` on
   BOTH `/v1/ask` and `/v1/report` (they share `run`'s `"\nQuestion: "` seam, so `gateAskedAbout` covers
   both). Expected after this step: `G-VCV-w` GREEN, `G-VCV-a` and `G-VCV-c` **RED** — the finding
   reproduced IN THE TREE, which is the state `REVIEW-r123` §4 item 1 says is missing.
2. **[P0] The seam widening + the veto**, `services/agent`: `Backing`, the closed option list, and ONE
   shared citation filter used by both assemblers — a citation survives iff it RESOLVES in `known` AND
   `grounding.ChunkBacksClaim(backing[id], claim.Text)` admits it. Both existing downstream rules then do
   the right thing unchanged: `AssembleAnswer` downgrades a measured claim with no surviving citation to
   `ungrounded` (text intact), `AssembleReport` emits the literal `UNKNOWN`.
3. **[P0] Supply the backing** at the two product call sites (`cmd/scd/verbs.go:240`, `:337`) from
   `admitted` — the screened, citable chunks `retrieveKnown` already returns.
4. **[P1] The `G-GO-cite-b` collision** (`G-VCV` CONTRACT §5). Resolution 2: give the CITE-3 claim a text
   its chunk genuinely states. Only if measured to red — the arm named in §5 may not be the arm that moves.
5. **[P1] Regression**: every gate dir that boots the fixture binary (`verbs-substance`, `verb-injection`,
   `verb-cite`, `guard-output`, `known-set`, `L3`), plus `go test ./services/agent/ ./api/grounding/`.
6. **[P2] `REPORT-grounding-veto-coverage-builder.md`** with the holes.

## 4. Decisions I am making, so the reviewer can overturn them by name

- **The veto governs `measured` claims only.** `envelope.Inferred` is *"the model's reasoning over measured
  material"* — a chunk it reasoned FROM does not state it, so `ChunkBacksClaim` would refuse every inferred
  citation and strip the operator's route back to the basis (`docs/01` §7 over-refusal). `VCV-1` is written
  for `measured` and that is exactly the class the wire word `measured` promises. See HOLE 2.
- **A citation the backing cannot resolve is REFUSED, not passed** — but a caller that supplies NO backing
  at all gets no veto (see HOLE 1). Fail-closed within a supplied backing, so a widening that silently
  loses one chunk's text cannot launder that chunk's citations.
- **One filter, used by both assemblers**, not two copies — `report.go`'s own comment (*"a fix at one site
  is a hypothesis about a class, and this is the same class at the sibling site"*) is the standing rule.

## 5. FINAL STATE (2026-08-13, HEAD `4913bbde`) — G-VCV GREEN

All six steps done. `24GROUND-P12` closed on the deterministic path AND reproduced-then-closed LIVE on the
box (the QX-1190 fabrication: `measured` cites=[ecafc2e4…] before, `ungrounded` uncited 4/4 after). The four
CONTRACT §6 mutant SHAPES were applied, committed, run and reverted — each reds exactly the arms §6 names.
Step 4's collision landed differently than §5 predicted, twice over: see HOLE 3.
**Full argument and every measurement: `REPORT-grounding-veto-coverage-builder.md`.**

## HOLES

*(the report carries the argument for each)*

1. The seam is FAIL-OPEN when no `Backing` is supplied — the shape of the fixed defect, one level down.
2. `inferred`/`computed` citations are unvetoed by design; `docs/` does not freeze what they mean.
3. **`G-VCV` CONTRACT §5 names the wrong arm (`G-GO-cite-a`, not `-b`) and its resolution 2 is unavailable
   as written** — `gates/record-wiring/CONTRACT.md` §4 freezes that same sentence for a different property.
   Resolved by SPLITTING the fixture claim; both gates green, no frozen text edited.
4. **The fix makes the lexical veto's Wall-B over-refusal visible on the served surface for the first time**
   — measured live, one word-order apart. `24GROUND-Q1`'s (b)-redirect is now load-bearing for USEFULNESS,
   not only correctness. The operator item of this pass.
5. `attribute()`'s veto is now the second consultation on its path; left in place, with the argument.
6. `gates/L3` + `gates/known-set` certify the pre-veto behaviour only; `G-VCV` alone certifies the reach.
7. No contract row landed by me — three are owed (reviewer's pen).

1. **A caller that omits the `Backing` gets no veto.** The widening cannot be mandatory without reding three
   frozen units (§2), so absence must mean "nothing was established" — the same rule `stamp` already uses
   for `Artefact`. The two PRODUCT call sites supply it and `G-VCV` observes them END TO END at the served
   wire, so a regression that stopped supplying it reds this unit — which is the whole point of a
   served-surface gate. But the seam itself is fail-open, and that is the same SHAPE as the defect being
   fixed, one level down. Named for the reviewer, not hidden.
2. **`inferred`/`computed` citations are unvetoed by design.** Recorded above; `docs/` does not freeze what
   a citation on a non-`measured` claim means.
