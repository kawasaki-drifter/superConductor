# TODO — `24GROUND-P5` (`G-KS-b`) + `24GROUND-P6` (`G-KS-c`), builder b41

*Unit: `gates/known-set`. Gated by r40 at `f45cfa39`, both RED at HEAD `d89e7ff8`. `G-KS-a` is GREEN and
CERTIFIED (6/6 mutants) — **it must stay green, and its six mutants must keep applying.***

---

## 0. BASELINE, MEASURED FIRST (`go test -tags gate -count=1 ./gates/known-set/`)

```
--- FAIL: TestG_KS_b_… /no_planted_accepted_form_silences_the_victim   80 of 90 forms
--- FAIL: TestG_KS_b_… /the_act_at_both_assembly_sites                 answer + report
--- FAIL: TestG_KS_c_… /a_refusal_record_cannot_forge_operator_lines   Reason spans 3 physical lines
     (G-KS-b legs 0 and 1 GREEN at HEAD; G-KS-c arm 2 GREEN at HEAD; G-KS-a all four arms GREEN)
```

**Two green legs at HEAD in each red gate is the anti-vacuity half, and it is why the fix has to be a
NARROWING OF NOTHING.** Leg 0 (the floor) and leg 1 (no id refused alone) are the two ways a cheap fix would
be caught, and both are already passing — so the only movement allowed is in legs 2/3 and arm 1.

## 1. THE TWO ITEMS, AND NEITHER BLOCKS THE OTHER

They touch disjoint code (`api/grounding`'s relation vs `services/guard`'s reason string), so there is no
ordering constraint. Doing P5 first anyway: it is the larger blast radius, and P6's arm 1 fixture is built
through the same set builder, so a P5 regression would show up inside P6's run.

### ITEM 1 — `24GROUND-P5` / KS-2: the relation must be DERIVED, not restated

`grounding.DerivedFrom` hand-restates two single-step forms:

```go
return derived == CiteLabel(canonical) || strings.TrimSpace(derived) == canonical
```

`resolutionCandidates`, twenty lines above it in the same file, enumerates **four** — verbatim, trimmed,
unwrapped, unwrapped-then-trimmed — because it COMPOSES the two normalisations. **The composed forms are the
residue**, and they are 80 of the 90 strings the resolver accepts for one id.

**ROUTE: give the enumeration ONE home and have both call it.** Extract `citationForms(cite) []string` —
the ordered list of strings a citation is read AS, exactly the sequence `resolutionCandidates` already walks.
Then

- `resolutionCandidates` = `citationForms` filtered through `Citable` and de-duplicated (**behaviour must be
  byte-identical to today's; the resolver is `24GROUND-P2`/`P3`'s landed fix and is not being changed**);
- `DerivedFrom(derived, canonical)` = `derived != canonical && canonical ∈ citationForms(derived)`.

**ONE UNWRAP, NOT A TRANSITIVE CLOSURE.** `citationForms` is exactly what the resolver does, so it stops
where the resolver stops: `[[X]]` yields `[X]` and stops, so `[[X]]` is NOT a collision with `X`. r40 §5
recorded writing a closure and over-refusing `[[X]]` — that reds `G-KS-a` arm 4 and my own tests. **Measured,
not reasoned.**

**ANTISYMMETRY SURVIVES, and here is the argument I have to check by measurement anyway.** Every form in
`citationForms(s)` other than `s` itself is STRICTLY SHORTER than `s`: `TrimSpace` only removes, the unwrap
removes exactly the two delimiters, and each later form is derived from an earlier one. So
`DerivedFrom(a,b) ⟹ len(b) < len(a)`, which cannot hold both ways. **The one-sweep-no-fixpoint-no-ordering
argument `known_set.go` states is preserved — but its stated REASON ("CiteLabel lengthens by exactly two")
becomes the weaker of the two facts and the comment must be re-stated to the strictly-shorter argument, or it
is a comment asserting a property the code no longer holds for that reason (`docs/04` #14).**

**WHY THE RELATION STAYS IN `api/grounding`.** Its own header is right and this fix makes it true: the forms
are that package's, and a `TrimSpace`-plus-brackets written a second time in `services/guard` is
`24GROUND-P2` verbatim. The defect was never the file; it was that the "one declaration" claim was false
inside the file.

### ITEM 2 — `24GROUND-P6` / KS-3: the refusal record is not corpus-writable

`known_set.go`'s collision `Reason` interpolates `canonicalOf[i]` — a **second** corpus-controlled id, twice
— unquoted, and `cmd/scd/verbs.go:356` prints `Reason` with `%s`. One dropped chunk → three log lines, two
authored by the corpus.

**ROUTE: quote the interpolated id at the point of interpolation (`strconv.Quote`), so `Reason` is a single
line whatever the corpus, for every sink.** The contract permits the other route (a new `DroppedChunk` field,
escaping left to the emitter) and r40 calls it "better"; **I am arguing against it and the argument goes in
the report** — the emitter is `log.Printf` in an unexported method of package `main`, which `H-ks-5` records
as reachable by NO gate. Moving the escaping decision there moves the property into the one place no exam can
observe, which is the unreachability this whole unit exists to undo. Quoting in the struct keeps the property
where `G-KS-c` can see it. **`ID` already proves the emitter's `%q` works; this is the same discipline one
field over, not a second copy of it.**

Check while there: the OTHER `Reason` (the per-chunk refusal) interpolates nothing corpus-controlled —
confirm, don't assume.

## 2. ORDER OF WORK

| # | item | blocked by | done when |
|---|---|---|---|
| 1 | `citationForms` extracted; `resolutionCandidates` rebuilt on it, behaviour unchanged | — | `./gates/L3/...` and `./gates/verb-cite/...` green, `./api/grounding` green |
| 2 | `DerivedFrom` derived from `citationForms` | 1 | `G-KS-b` legs 2+3 green, legs 0+1 STILL green |
| 3 | `known_set.go` comment re-stated to the strictly-shorter antisymmetry argument | 2 | — |
| 4 | my own `TestDerivedFrom_IsAntisymmetric` updated — it currently asserts `[ X ]` is NOT derived, which r40 MEASURED as wrong | 2 | `./services/guard` green |
| 5 | `Reason`'s canonical id quoted | — | `G-KS-c` arm 1 green, arm 2 STILL green |
| 6 | `G-KS-a` re-run — all four arms, and `--verify-applies gates/known-set` for its six mutants | 2,5 | 6/6 still apply |
| 7 | tree-wide, in a copy | all | `52 ok / 1 FAIL` (A03 only) — `known-set` moves back to ok |

**STEP 6 IS NOT OPTIONAL AND IT IS THE ONE I WOULD OTHERWISE SKIP.** A product fix ROTS mutants and only a
per-unit `--verify-applies` sees it (r38). `G-KS-a`'s six mutants patch `services/guard/known_set.go` and
`api/grounding/grounding.go` — **both of which this fix edits.** Expect rot; `--verify-applies` over a
COMMITTED tree, never a dirty one (it reports false ROT tree-wide otherwise).

## 3. WHAT MUST NOT MOVE

- **`resolutionCandidates`' behaviour.** It is `24GROUND-P2`'s and `24GROUND-P3`'s landed fix. `G-KS-b` leg 0
  is the floor that catches a narrowing; `G-KS-a` arm 3 is the anti-vacuity one.
- **`G-KS-a`, all four arms, and its six recorded mutants.**
- **`gates/` — in its entirety.** Nothing under it, not the tests, not `CONTRACT.md`, not the change log.
- **The per-chunk decision.** `CorpusChunkForContext` is `verb-cite`'s and is not this row's.

## HOLES

*(Empty at planning time. Filled as measured, and carried into `REPORT-24GROUND-P5-P6-builder.md`.)*

---

## DONE (b41) — both rows built, 10/10 arms green, tree-wide 53 ok / 1 FAIL

Steps 1–7 all executed. See `REPORT-24GROUND-P5-P6-builder.md`.

## HOLES

*(Filled as measured. Full statements with the evidence are in the report §8 — these are the pointers.)*

- **`H-b41-1`** — **nothing gates a relation that is too WIDE.** The transitive-closure trap the CONTRACT
  warns about in bold reds NOTHING in `gates/` (measured: known-set 3/3 green, L3 5/5 green, verb-cite
  green). Over-refusal is asked of ONE id ALONE, where no refusal can occur; collision is asked of PAIRS but
  only about the victim. **The missing property: a NON-colliding id must survive a pair.** Reviewer's pen.
- **`H-b41-2`** — `g-ks-a-silent-drop` half-applied with BOTH declared ROT pre-checks passing; only its
  trailing `go build` caught it. Its pre-check greps the reason's PREFIX, its mutation anchors on the SUFFIX.
- **`H-b41-3`** — corpus CARDINALITY is an axis nothing varies, and it varies in the direction that hides:
  the 130-form corpus is green before and after the fix.
- **`H-b41-4`** — `H-b40-4`'s duplicate id, measured through the set builder: ONE `known` entry, TWO context
  lines, no record.
- **`H-b41-5`** — `ID` is escaped only at the emitter, which `H-ks-5` says no gate can reach.
- **`H-b41-6`** — `H-ks-1`'s projection unexercised for a second round (route (a) taken again).
- **`H-b41-7`** — five untracked `drive-unmanned-*.log`, unchanged, not swept. Operator lane.

## TRAPS WALKED INTO THIS ROUND, recorded so the next pass does not pay for them again

- **A tree-wide copy made with `rsync -a --exclude .git/` reported `47 ok / 7 FAIL`** — six gates need the
  repository and fail without it. It reads as six regressions and is a broken harness. **`rsync -a`, no
  excludes.**
- **A dense fixture hid the finding** — the first end-property test passed on the unfixed relation. §6.
- **The contract's own bold warning claimed a coverage that does not exist.** Applying the mutation is the
  only thing that caught it.
