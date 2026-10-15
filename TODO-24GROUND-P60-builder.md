# TODO — `24GROUND-P60` (`gates/grounding-frame-clause-boundary` FCB-7/FCB-8) — builder

Gated r306 (`c9fdd8c09`), RED by construction (`G-FCB-rest-subclause-shared-hedge` wrongly admitted under
the real on-box entailer). Prover found this against `FCB-5`/`FCB-6`'s own shipped fix — the SAME residual
(§5 item 2) named since `FCB-1`'s original authoring, opposite sub-shape: `FCB-5` fixed a later `rest`
sub-clause wrongly INHERITING an unrelated hedge; `FCB-7` fixes a later sub-clause wrongly FAILING to
inherit a hedge it actually shares (a coordinated bare complement of the same hedged predicate).

## Done

1. **`api/grounding/support.go`'s `frameOperatorsScoped`** — when iterating `rest`'s own comma-bounded
   sub-clauses (`frameRestSubclauses`), a piece with NO frame operator of its own is no longer
   unconditionally treated as independent. If it is the SECOND of exactly two pieces, begins with the
   coordinator `"with "`, and the FIRST piece carries both an operator AND an infinitival complement
   (`"expected TO ENTER trials..."` — detected via `frameHedgeTakesInfinitive`, a regex for `\bto\s+\w+`),
   the first piece's operators are inherited into `required` unconditionally — the hedge is read as
   covering the coordinated complement, not just the piece it is literally written in.
2. **`frameHedgeTakesInfinitive` / `frameHedgeTakesInfinitiveRe`** (new) — the discriminator: a hedge that
   governs a verb phrase (infinitival complement present) can have a later bare "with" piece coordinate
   with that verb phrase; a purely attributive hedge (`"likely OF a conventional layout..."`, no
   infinitive) governs no verb phrase for a later piece to coordinate with, so `FCB-5`/`FCB-6`'s own shape
   (an independent, unhedged later sub-clause) is untouched.
3. Scoped deliberately narrow, matching CONTRACT §5 residual 11's own framing ("ONE coordinator word in
   ONE position... a fix narrow enough to special-case the exact two-piece 'with' shape would not be
   caught by this unit's own rows, a mutant-pass question for whoever widens it"): the inheritance only
   fires for exactly two `rest` pieces, second starting with `"with "`, first having both an operator and
   an infinitival complement. A third coordinated piece, a different coordinator ("and"), or the hedge
   sitting in `lead` are all unmeasured by this fix, same as the CONTRACT names.

## Gate state

```
CGO_ENABLED=1 go test -tags gate -v ./gates/grounding-frame-clause-boundary/
--- PASS: TestGroundingFrameClauseBoundary
--- PASS: TestGroundingFrameClauseBoundaryRestSubclause
PASS
```

Sibling regression (CONTRACT §6 item 11 — every unit calling `frameGuard`/`frameOperatorsIn` re-run in
full, unmutated): `gates/grounding-frame-precision`, `gates/grounding-frame-class`,
`gates/grounding-frame-position` (+ `/ceiling`), `gates/grounding-frame-punctuation` (+ `/ceiling`),
`gates/grounding-fronted-redundancy`, `gates/grounding-coordinated-disjunct` — all green, no regressions.
Also ran the full `gates/grounding-*` family: all green except `grounding-absence-cap`,
`grounding-absence-scope`, `grounding-veto-coverage` — confirmed PRE-EXISTING and unrelated (their own
failure messages: "HARNESS BROKEN (or not yet built)" / missing `cmd/scd/verbs_gate.go` fixture claims;
this round touched only `api/grounding/support.go`, never `verbs_gate.go`).

`CGO_ENABLED=1 go build ./...` clean. `sh scripts/citations.sh --check` / `sh scripts/lineage.sh --check`:
violations=0. `TestG09`: pass.

## No mutants yet

No `gates/grounding-frame-clause-boundary/mutants/` entries for FCB-7/FCB-8 — reviewer writes mutants at
acceptance (CONTRACT §6 items 9-11: delete-the-fix mutant, widen-to-unconditional-inherit mutant, sibling
regression re-run).

## HOLES

- **Only ONE coordinator ("with") in ONE position (second of exactly two `rest` pieces) is covered** —
  CONTRACT §5 residual 11's own scope. "and" as the coordinator, a third coordinated piece, or the hedge
  sitting in `lead` rather than `rest`'s first piece are all unmeasured.
- **The infinitive-complement discriminator (`frameHedgeTakesInfinitive`) is a narrow, lexical heuristic**
  (regex for `to <word>`), not a real parse. It correctly separates the two fixture shapes measured
  (`FCB-5`'s attributive "likely of X" vs `FCB-7`'s verbal "expected to enter X") but is not claimed to
  generalize beyond what CONTRACT §5 residual 13 already names as unmeasured.
- **`grounding-absence-cap`/`grounding-absence-scope`/`grounding-veto-coverage` stay red** — pre-existing,
  unrelated to this unit (missing fixtures in `cmd/scd/verbs_gate.go`, a different lane's territory).
