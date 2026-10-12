# REPORT — builder, `gates/grounding-coordinated-disjunct` (`G-CLD`), `CLD-3` companion fix

## What I built

`api/grounding/support.go`'s `dropsFrontedAdjunct` now gates its `secondDisjunctByFullName` call on
`leadDenotesEntity(sentence[:i])` — the same precondition `mainClauseRenamesLead`'s own call site one
block below already uses (`FRA-3`, `24GROUND-P50`). Before this fix, `secondDisjunctByFullName` fired
regardless of what `lead` actually was, so a genuine scope-limiting fronted adjunct ("In early trials,")
was mistaken for a coordinated entity's own name, and a claim naming only the second coordinated member
wrongly dropped the trial-scoping and still admitted.

```go
// CLD-3 (24GROUND-P52): secondDisjunctByFullName presupposes `lead` denotes the first coordinated
// entity's own name, the same precondition FRA-3 already established for mainClauseRenamesLead below.
// Without it, a genuine fronted adjunct ("In early trials,") is mistaken for that entity's name, and a
// claim naming only the second coordinated member wrongly keeps admitting regardless of the frame.
if leadDenotesEntity(sentence[:i]) && secondDisjunctByFullName(sentence[i+1:], claimSet) {
    return false
}
```

No new discriminator — per CONTRACT §1's own text, `leadDenotesEntity` already exists and is shared with
`mainClauseRenamesLead`. No other function touched; `leadNamesOwnAcronym`'s call site above and
`mainClauseRenamesLead`'s call site below are byte-for-byte unchanged.

## Gate's state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-coordinated-disjunct/...
--- PASS: TestGroundingCoordinatedDisjunct (1.81s)
```

All 8 rows green against the real, pinned on-box entailer — the 6 pre-existing (already-accepted) rows
plus the 2 new `CLD-3` adversarial rows (`ctl_fronted_adjunct_then_coord_1`/`_2`), which were RED before
this fix (`REVIEW-r270`) and are green now. `G-CLD` has never been accepted for `CLD-3` — the reviewer's
mutant pass (CONTRACT §6, items 4–5 new, 1–3 pre-existing) is owed and not run by me.

**Sibling gates re-run in full, unaffected** (same file, `leadDenotesEntity` shared call graph per
CONTRACT §6 item 5):

```
go test -tags gate -count=1 ./gates/grounding-frame-clause-boundary/...   -> ok
go test -tags gate -count=1 ./gates/grounding-premise-construction/...    -> ok
go test -tags gate -count=1 ./gates/grounding-fronted-redundancy/...      -> ok
```

## Integrity checks

```
CGO_ENABLED=1 go build ./...             -> clean
sh scripts/citations.sh --check          -> cited=429 resolving=424 violations=0
sh scripts/lineage.sh --check            -> files=423 json-bindings=12 violations=0
go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

## HOLES

1. **CONTRACT §6 mutants 1–5 are all still owed** — I ran the gate green, I did not write or run any
   mutant. In particular item 5 (re-run `G-FCB`/`G-PCX` against whatever call site the fix adds) I did as
   a sanity check above, but the reviewer's own mutant-pass framing (deleting the fix, widening it) is
   unrun.
2. **Residual §5 item 7 (no survey beyond the two `frontedFramePrepositions` entries "in"/"following")
   stays exactly as scoped** — this fix reuses the existing map read, so it inherits that scope without
   widening or narrowing it.
3. Not independently re-measured against anything beyond the gate's own fixture — no `gates/L3.8` harness
   run, no served-wire check (CONTRACT §5 item 4, pre-existing residual, unaffected by this fix).

## What I think is right in `CONTRACT.md`, named rather than silently accepted

Pointing at `mainClauseRenamesLead`'s own call site as the precedent ("no new discriminator needed") was
exactly right — `leadDenotesEntity` already existed, already had the right signature, and reusing it was a
one-line change with no new surface to measure. Nothing in the amendment struck me as wrong.
