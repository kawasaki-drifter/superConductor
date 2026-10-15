# TODO — `24GROUND-P45` / `gates/grounding-premise-construction` (G-PCX) — builder lane

## Orientation

Gated `r261` (`2191c1492`). Task per `REVIEW-r261`'s "Next": make `G-PCX-head`/`-foot`/`-headop` admit
while `G-PCX-ctl` stays refused, without touching `G-FPR`'s or `G-CWP`'s already-accepted/gated arms.

Confirmed RED at session start exactly as `CONTRACT.md` §3 measured:
`CGO_ENABLED=1 go test -tags gate -run TestGroundingPremiseConstruction -v ./gates/grounding-premise-construction/`
→ `head`/`foot`/`headop` REFUSED (want ADMITTED), `ctl` correctly REFUSED.

## PHASE 1 — gap analysis

Read `CONTRACT.md` in full. Its own §0/§1/§3 name ONE mechanism for all three admit-rows: `splitSentences`
glues a markdown heading, list-bullet marker, or footnote/citation marker onto the following/preceding
sentence (no sentence boundary between them), and `frameGuard`/`adjunctGuard` then read that glued material
as if it were part of the cited sentence, misreading it as a dropped frame/adjunct.

Before writing any fix, I instrumented the actual call path with scratch, uncommitted debug tests (per
"you may write your own tests, anywhere, as many as you like — they do not count") to confirm WHERE in the
pipeline each admit-row is actually refused, using the exact fixture text (verified byte-identical to
`ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` rows 4/0/13/14).

## MEASURED — the named mechanism is not what refuses any of the three rows

`splitLines` (called inside `factBacks`, via `splitClauseUnits`, BEFORE `sentenceBacks`/`frameGuard`/
`adjunctGuard` are ever reached — confirmed by reading the call chain: `ChunkBacksClaim` → `factBacks`
→ `splitClauseUnits` (=`splitLines`+`splitAndClauses`) → `sentenceBacks` → `frameGuard`/`adjunctGuard`)
ALREADY separates the glued heading/bullet text from the sentence it was glued to, onto its own
`chunkFact`, in every one of the three admit-row premises. That separate chunkFact independently fails to
back the claim (no lexical overlap with an unrelated heading) and plays NO role in the verdict — confirmed
directly, three ways:

1. **`head``**: `splitLines("## Vision systems\n\n- Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS
   Lightweight Day Sights (LDS) - for use with the SA80.")` → `["## Vision systems", "Sight Unit Small
   Arms, Trilux (SUSAT) or SpecterOS Lightweight Day Sights (LDS) - for use with the SA80."]` — heading
   already its own fact. `frameGuard`/`adjunctGuard` on the bullet's own line alone: `adjunctGuard=false`.
   Isolation test — hand-stripped ALL markdown (`"Sight Unit Small Arms, Trilux (SUSAT) for use with the
   SA80."` vs the claim) — **still refused, identically.** Actual cause: `dropsFrontedAdjunct` reads
   `"Sight Unit Small Arms,"` (the full designation before its own parenthetical acronym) as a dropped
   fronted adjunct, because the claim cites the entity by acronym (`"SUSAT"`) alone, not by the full name
   before the comma.
2. **`foot`**: `frameGuard`/`adjunctGuard` both PASS on the real sentence (`"[7][27] A shortened carbine
   variant, the L22A2, is used primarily by vehicle and helicopter crews for self-defence and by dog
   handlers."`), with or without the glued `"[7][27]"` footnote marker — confirmed identical either way.
   `sentenceBacks` still refuses. Cause: the lexical entailer's own condition (3) (bigram/order check) —
   the claim's bigram `(l22a2, variant)` is the REVERSE of the chunk's own apposition `(variant, l22a2)`
   (`"...carbine variant, the L22A2,..."` vs claim's `"The L22A2 variant..."`), and `admitsBlockRelocation`
   does not recognise this appositive flip as a relocation. **Separately, independently sufficient on its
   own**: the gate's own fixture (verbatim from the evidence JSON) spells `"self‑defence"` with U+2011
   (non-breaking hyphen) in the CLAIM, and `"self-defence"` with the plain ASCII hyphen in the PREMISE —
   different tokens, so condition (1) content-coverage refuses on that alone, before the bigram check is
   even reached. Confirmed by testing with the hyphen normalized to match: still refused, now by the
   bigram mechanism alone.
3. **`headop`**: the heading's lexicon word `"future"` (`"## Future assault rifle, Project Grayburn"`)
   never reaches `frameGuard` for the chunkFact that actually matches the claim — `splitLines` already put
   it on a separate line, and `frameGuard` on the real sentence (`"Project Grayburn is the replacement
   project for the SA80, expected to be delivered in 2026."`) measures **TRUE**. `adjunctGuard` is what
   refuses: `dropsScopeAdjunct` reads `"for the SA80"` (headed by `"for"`) as a dropped, unflagged
   scope-restricting adjunct the claim never mentions. Isolation test — the real sentence alone, zero
   markdown anywhere in the input — **still refused, identically.**

**None of the three rows fails for the mechanism `CONTRACT.md` §0/§1/§3 names.** All three fail inside
`dropsFrontedAdjunct` / `dropsScopeAdjunct` / the lexical entailer's own order check — and these are not
unclaimed territory: `dropsFrontedAdjunct`'s SBLF-1/SBLF-2 baseline-condition carve-out (D-14) and
`dropsScopeAdjunct`'s sense/purpose-elaboration discriminator (`24GROUND-P43` mechanism C) are exactly the
functions `gates/grounding-frame-precision` (G-FPR, ACCEPTED `r260`) and `grounding-scope-baseline-fronted`
(G-SBLF, ACCEPTED) already drew precise, mutant-certified lines around. `CONTRACT.md` §0 states this unit
"does not reopen... G-FPR's own accepted mechanisms B/C... every admit-row below is refused for a
DIFFERENT, already-named reason" — measured, that premise is false for `head` and `headop`.

## HOLES

1. **This is a D-item, not a builder call.** Filed `D-32` (`ops/conductor/DECISIONS-PENDING.md`) rather than
   guessing at a fix: the stated mechanism (segmentation) cannot be fixed into a green gate (it is not what
   refuses any row, confirmed by direct isolation with zero markdown present), and the actual mechanisms
   live inside functions this unit's own CONTRACT says it must not reopen. Widening `dropsFrontedAdjunct`/
   `dropsScopeAdjunct` unilaterally risks `G-FPR-ctl`/`ctl_scope_unflagged` (the reused, accepted control
   `headop`'s own mechanism sits beside) — a collision only the reviewer/adjudicator may resolve.
2. **A real, separate, minor bug found in passing, NOT fixed (out of scope for this gate either way):**
   `splitLines`'s `startsNewFact` does not recognise a markdown heading (`"#"`) as starting a new fact (only
   uppercase-letter or digit leads do), so two consecutive heading lines glue together (observed in
   `headop`'s own fixture: `"## Small-arms equipment"` and `"## Future assault rifle, Project Grayburn"`
   merge into one chunkFact). Harmless here (that merged chunkFact never backs anything either way), but
   worth a line in whatever unit eventually owns heading-awareness.
3. **`foot`'s Unicode-hyphen mismatch (U+2011 in the claim fixture vs ASCII in the premise fixture) looks
   like an authoring slip in `CONTRACT.md`/the test file, not a product defect** — both copied verbatim
   from the same evidence JSON row, so the mismatch originates in the model's own live-generated claim
   text, not in this gate's authoring. Flagging for the reviewer rather than fixing (builder may not edit
   `gates/`), since even normalizing it would not by itself green `foot` (the bigram/order issue is
   independently sufficient).

## Status: STOPPED, handed to adjudicator (D-32) and reviewer. No source change made. See
`REPORT-24GROUND-P45-builder.md`.
