# REPORT — builder — `gates/grounding-fronted-redundancy` (`G-FRA`, `24GROUND-P48` mechanism (a))

## What I built

`gates/grounding-fronted-redundancy` was gated RED at r263 (`8808b8749`, CONTRACT in
`gates/grounding-fronted-redundancy/CONTRACT.md`). `dropsFrontedAdjunct` (`api/grounding/support.go`)
refused a claim that drops a fronted, purely descriptive appositive NP even when the sentence's own main
clause independently re-names the identical referent a second time — `"A shortened carbine variant, the
L22A2, is used primarily by vehicle and helicopter crews for self-defence and by dog handlers."`: the
fronted segment is `"A shortened carbine variant"`; a claim dropping it entirely but keeping `"the L22A2"`
(the main clause's own renaming) should be admitted, because the referent survives via the main clause's
own second naming, not via the fronted segment's vocabulary.

Added `mainClauseRenamesLead` (`support.go`, immediately after the existing `leadNamesOwnAcronym`
carve-out, same call site in `dropsFrontedAdjunct`), plus `maxRenamingSpanWords = 4`. It detects: after the
fronted segment's own comma, a SECOND comma closes a short bare renaming NP that (a) contains no clause
coordinator, (b) is short enough to be an appositive rather than a clause of its own (capped at
`maxRenamingSpanWords`), (c) shares NO asserted token with the fronted lead itself — that shape belongs to
`leadNamesOwnAcronym`, not this carve-out — and (d) is actually used by the claim. If all hold,
`dropsFrontedAdjunct` returns `false` instead of refusing.

Scoped deliberately narrow, per CONTRACT §5 residual 2: no pronoun, no multi-clause fronted segment, no
renaming form other than "a second bare NP immediately re-naming the subject" is read. Widening further
would be over-claiming past what the fixture measures.

Only file touched: `api/grounding/support.go` (89 lines added, nothing removed). Nothing under `gates/`
was written, read-only.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -run TestGroundingFrontedRedundancy -v ./gates/grounding-fronted-redundancy/
  G-FRA-bare: PASS (now admitted)
  G-FRA-the-bare: PASS (now admitted)
  G-FRA-ctl-relocated: PASS (stays refused — order/relocation mechanism, independent of my change)
  G-FRA-ctl-dropped: PASS (stays refused — scope-adjunct/content-coverage mechanism, independent of my change)

CGO_ENABLED=1 go test -tags gate ./gates/grounding-premise-construction/
  full suite green, unmutated (CONTRACT §6 item 3's required regression check — same function, G-PCX's
  leadNamesOwnAcronym addition lives alongside this one)
```

Integrity checks:

```
CGO_ENABLED=1 go build ./...                                        # clean
sh scripts/citations.sh --check                                     # violations=0
sh scripts/lineage.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # pass
just tripwire                                                       # deterministic subset green
```

Committed as `517fa0193` (`BUILDER: gate 24GROUND-P48 mechanism (a) -- dropsFrontedAdjunct carve-out for
main-clause re-naming`).

## What I did NOT do

The CONTRACT §6 owed certifying mutants (delete-the-fix; widen-to-swallow-a-control) are reviewer-lane
acceptance work, not mine — not written, not run. The unit is NOT done; it is green and awaiting the
reviewer's mutant pass.

## HOLES

1. **Real-on-box-entailer behaviour for this exact pair is unmeasured by me.** The CONTRACT itself names
   this residual and argues the hoist structure (`dropsFrontedAdjunct` runs upstream of either Entailer
   backend) makes the lexical-default result and the real-backend result expected to agree — I did not
   independently re-verify that expectation against the real backend.
2. **The owed certifying mutants (CONTRACT §6) are unwritten.** I did not attempt them; that is explicitly
   reviewer-lane work per the loop's own rule (gates, including their mutants, are reviewer-authored).
3. **`maxRenamingSpanWords = 4` is fit to this one fixture, not corpus-derived.** Named in its own doc
   comment as measured against this unit's fixture only — a wider or narrower cap might be right, but
   nothing in this round's evidence picks a different number.

## Concerns for the reviewer's mutant pass

1. **The "no shared vocabulary with `lead`" guard may be unreachable by this unit's own fixture.** It
   exists to keep this carve-out disjoint from `leadNamesOwnAcronym`'s shape, but neither of this unit's
   four rows exercises a renaming span that overlaps the fronted lead's vocabulary — a mutant deleting that
   guard would not flip any of the four rows. This is the same class of gap `G-PCX`'s own `ctl` row turned
   out to have (REVIEW-r263, finding 2): a control that looks like it's testing something but isn't,
   measured, not assumed. Flagging it rather than asserting it's fine.
2. **The fix reads ANY short bare renaming NP, not specifically a model-number/designator.** FRA-1's stated
   property gives "an abbreviation, a model number, a bare noun" as examples, not a closed list, so I
   believe this is within scope — but it means my implementation would also admit, e.g., `"A well-known
   landmark, the Eiffel Tower, is visited by..."` ⊢ `"The Eiffel Tower is visited by..."`, which is not
   itself tested by any of the four fixture rows. Worth the reviewer confirming that's the intended reach
   before writing the widening mutant (CONTRACT §6 item 2), since the right failure mode to key that mutant
   on depends on where the reviewer draws this line.

## Nothing in CONTRACT.md that I think is wrong

The scope, the fixture, and the §0 isolation measurements all held up under implementation — I found no
argument that the CONTRACT itself needs correcting.
