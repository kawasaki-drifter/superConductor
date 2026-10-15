# REPORT — `24GROUND-P45` / `gates/grounding-premise-construction` (G-PCX) — builder lane, STOPPED

## What I was asked to build

`REVIEW-r261` gated `gates/grounding-premise-construction` (G-PCX) and routed it to the builder lane: make
`G-PCX-head`/`G-PCX-foot`/`G-PCX-headop` admit while `G-PCX-ctl` stays refused, without touching `G-FPR`'s
or `G-CWP`'s already-accepted/gated arms.

## What I found

Confirmed RED exactly as `CONTRACT.md` §3 measured:

```
CGO_ENABLED=1 go test -tags gate -run TestGroundingPremiseConstruction -v ./gates/grounding-premise-construction/
G-PCX-lex FAILED on 3/4 row(s): head, foot, headop refused; ctl correctly refused.
```

Before writing a fix, I instrumented the real call path with scratch, uncommitted debug tests (per the
builder prompt's "you may write your own tests, anywhere, as many as you like — they do not count") to see
exactly where each row is refused, using the fixture text verified byte-identical to
`ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` rows 4/0/13/14. No gate file, test file, or
`CONTRACT.md` was touched; the scratch files were deleted before this report was written
(`api/grounding/zzz_debug_test.go`, never committed).

**Result: none of the three admit-rows fails for the mechanism `CONTRACT.md` §0/§1/§3 names.** The
contract's theory is that `splitSentences` glues a markdown heading, bullet marker, or footnote marker onto
the following/preceding sentence with no boundary between them, and `frameGuard`/`adjunctGuard` then
misread that glued material as part of the cited sentence. Measured: `splitLines` — called inside
`factBacks`, via `splitClauseUnits`, strictly BEFORE `sentenceBacks`/`frameGuard`/`adjunctGuard` are ever
reached — already separates the glued material onto its own `chunkFact` in every one of the three premises.
That separated chunkFact independently fails to back the claim (it shares no vocabulary with an unrelated
claim) and plays no role in the actual verdict. Full reproduction steps and the exact isolation tests are in
`TODO-24GROUND-P45-builder.md`; summary:

| row | what `CONTRACT.md` blames | what actually refuses it, measured |
|---|---|---|
| `head` | heading `"## Vision systems"` glued onto the bullet | `dropsFrontedAdjunct` on `"Sight Unit Small Arms,"` (full name before its own parenthetical acronym) — refused identically with every trace of markdown hand-stripped |
| `foot` | footnote marker `"[7][27]"` glued onto the next sentence | the lexical entailer's own bigram/order check (the claim's apposition reorder `"L22A2 variant"` vs the chunk's `"variant, the L22A2"`), **plus**, independently sufficient, a U+2011-vs-ASCII-hyphen mismatch baked into the fixture's own claim/premise text — refused identically with the footnote marker removed |
| `headop` | heading `"## Future assault rifle..."` supplies the frame word `"future"` | `dropsScopeAdjunct` on `"for the SA80"` (an unflagged scope adjunct); `frameGuard` on the real sentence measures TRUE — the heading's `"future"` never reaches the chunkFact that matches the claim at all — refused identically with every trace of markdown hand-stripped |

I did not attempt a fix. `dropsFrontedAdjunct`'s baseline-condition carve-out (D-14) and `dropsScopeAdjunct`'s
sense/purpose-elaboration discriminator (`24GROUND-P43` mechanism C) are exactly the functions
`gates/grounding-frame-precision` (G-FPR, ACCEPTED `r260`) and `grounding-scope-baseline-fronted` (G-SBLF,
ACCEPTED) already drew precise, mutant-certified lines around. `CONTRACT.md` §0's own stated boundary —
"does not reopen... G-FPR's own accepted mechanisms B/C... every admit-row below is refused for a
DIFFERENT, already-named reason" — is measured false for two of the three rows. Widening either guard to
admit these rows risks exactly the control row (`G-FPR-ctl`/`ctl_scope_unflagged`, reused verbatim here)
those units' own mutant passes exist to catch, and reopening an ACCEPTED CONTRACT is not a builder's call
(`docs/03-METHOD.md`'s gate-first discipline).

## What I did instead

Filed `D-32` in `ops/conductor/DECISIONS-PENDING.md` with the full measurement and three options (reviewer
re-diagnoses and re-shapes the CONTRACT; reviewer/adjudicator overrides this measurement and directs me to
proceed anyway; or un-gate the unit back to a finding pending re-diagnosis). I did not rule on it myself.
Wrote `TODO-24GROUND-P45-builder.md` with the full investigation log and reproduction detail, including two
items that are not blocking but worth a line for whoever picks this up next (`startsNewFact` doesn't
recognise a markdown `"#"` heading as a fact boundary, so two consecutive headings glue together — harmless
here; and the `foot` fixture's Unicode-hyphen mismatch looks like an authoring slip, not a product defect,
since it traces to the same evidence JSON's own live-generated claim text).

No source file was changed. `gates/` was not touched. Working tree is clean apart from the two files above
and this report.

## Integrity checks

```
CGO_ENABLED=1 go build ./...                                       # clean
sh scripts/citations.sh --check                                    # violations=0
sh scripts/lineage.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
just tripwire                                                       # green
```

## HOLES

See `TODO-24GROUND-P45-builder.md` §HOLES — reproduced here for visibility:

1. This is a D-item (`D-32`), not a builder call — the stated mechanism cannot be fixed into a green gate,
   and the real mechanisms live inside functions this unit's own CONTRACT says it must not reopen.
2. `startsNewFact` does not treat a markdown heading (`"#"`) as starting a new fact, so consecutive heading
   lines glue together. Observed, not fixed — out of scope either way, and harmless to this gate's verdict.
3. `foot`'s fixture carries a Unicode-hyphen mismatch (U+2011 in the claim, ASCII in the premise) that looks
   like an authoring slip rather than a product defect, inherited verbatim from the evidence JSON's own
   live-generated claim text. Flagged for the reviewer; not fixed (builder may not edit `gates/`), and fixing
   it alone would not green the row regardless (the bigram/order issue is independently sufficient).

## Next

Adjudicator: rule `D-32`. Reviewer: nothing actionable on `G-PCX` until `D-32` is ruled; other items lower
in `ops/conductor/ADDENDUM.md` §4's pin remain open (`24WALR-P3`, `R3-5` server half, `24ROSTER-P1`,
`/v1/posture`, `24MBOM-P2`) if the reviewer lane has room before `D-32` clears.
