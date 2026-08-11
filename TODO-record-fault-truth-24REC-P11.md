# TODO — `gates/record-fault-truth` `G-RFT-d` / `24REC-P11`

**Unit:** `gates/record-fault-truth`, the `d` arms only. `a`/`b`/`c` are `24REC-P10`, ACCEPTED at `r87`
(5/5 mutants RED) and **frozen** — every change below is read as "does this red `a`, `b`, `c1` or `c2`?"

**The gate was authored at `r86`, before this fix, and is RED at HEAD. Measured this pass, verbatim:**

```
$ go test -tags gate ./gates/record-fault-truth/ -count=1 -run TestGRFTd
--- FAIL: TestGRFTd1_ATamperThatBreaksTheReaderMustNotBecomeSilence   (4 cells)
--- FAIL: TestGRFTd2_TwoBytesOnAPageMustNotBecomeSilenceEither        (20 of 20 leaf pages)
```

`d1`'s four cells, at BOTH detectors, are exactly two (table, column) pairs:

| cell written | the error handed back | branch |
|---|---|---|
| `record.time_unix_ns` | `record read: scan: … this stored cell is not an integer` | `walkChainFrom`'s `intCell` scan |
| `record_anchor.count` | `record anchor read: … this stored cell is not an integer` | `readAnchorFrom`'s `intCell` scan |

`d2`'s twenty pages are a THIRD branch: the engine reports the image malformed, `withheldEngineWords`
replaces the sentence, and nothing carries the sentinel. On page 5 the audit surface still served 200/200.

---

## 1. THE PROPERTY, AND THE ONE SHAPE THAT SURVIVES ALL FOUR NAMED CHEAP GREENS

> **NO ACT AVAILABLE TO A TAMPERER MAY MOVE A RECORD FROM THE PUBLISHED BIN TO THE SILENT ONE.**

`CONTRACT.md` §8.3 names four cheapest greens and refuses each. What is left is the shape the previous
builder already argued and deferred (`H-b87-1`): **a THIRD state — attested / tampered / CANNOT BE
ATTESTED — carried on the ONE frozen discriminator `ErrRecordUnattested`.**

**THE INVERSION THAT MAKES IT A CLASS AND NOT A LIST.** Every named cheap green is a POSITIVE list of
failures that count ("the integer cell", "the malformed image"), and a positive list is wrong the day the
driver learns a new sentence — `intCell`'s own doc records that exact mistake being made twice. So the
classification is stated by its SAFE side, which is `attestedPrefix`'s own law in this package
(*"EVERY OTHER OUTCOME FALLS THE SAFE WAY"*):

> **A failure to attest is a statement that the record CANNOT BE ATTESTED — unless the appliance can name
> the act, ITS OWN or ITS CALLER'S, that stopped it asking.** There are exactly two such acts and neither
> is a property of what came back:
>
> 1. **the caller withdrew the question** — `ctx.Err() != nil`, or the error carries `context.Canceled` /
>    `context.DeadlineExceeded` (both, because `pinWriteConn`'s own comment records that a cancellation can
>    arrive disguised as the driver's `interrupted (9)`);
> 2. **this process closed the door it was reading through** — `Store.Close` ran. A fact the appliance
>    OWNS, not a string it matches: `database/sql`'s `errDBClosed` is unexported and unreachable by
>    `errors.Is`, so matching it would be the prose match §8.3 refuses.
>
> Everything else — an unreadable cell, a malformed page, a disk error, a shape nobody has enumerated —
> is the third state. **The tamperer cannot choose a bin, because the bins are no longer selected by the
> failure they induce.**

This is `24REC-P10`'s fix and its dual held at once: (1) and (2) are *"a read that failed having established
nothing"*; everything else is *"a read that failed and that failure IS about the record"*.

## 2. WHERE IT LIVES — ONE SEAM PER DETECTOR, NEVER A LIST OF RETURN SITES

`24REC-P11`'s own §(i) is that the defect was an **absent domain member** produced by a hand-listed sample.
Tagging the six-or-so plumbing returns one at a time would commit the same defect in the fix.

| detector | its attestation attempt | seam |
|---|---|---|
| `attestRecord` → `VerifyRecord` | **the whole function** — everything `verifyRecord` does is read the record | classify `s.verifyRecord(ctx)`'s result at `VerifyRecord`'s single exit |
| `recordEnvelope` → `Append` | **NOT the whole function** — it also validates envelopes and writes | classify only the PRE-WRITE ATTESTATION PHASE (`anchorAgreementTx` + `chainAgreementTx`), behind ONE call |

The writer's two agreement calls are wrapped today by two `fmt.Errorf` lines whose format strings are
**byte-identical**, so collapsing them behind one attestation call changes no operator sentence — and a
third agreement check added later is classified by construction, which is `walkChainFrom`'s own law
(*"both detectors now call THIS function, so a class added to the walk is added to both"*).

Ordering against the engine-words seam: **classify FIRST, withhold SECOND.** `unattested.Error()` is its
cause's text, so `speaksForTheEngine` still sees the engine's words and still replaces them; and
`engineWordsWithheld.Unwrap` keeps `errors.Is(err, ErrRecordUnattested)` reachable underneath.

## 3. WORK ITEMS, IN ORDER

1. **[done] Measure the red.** Verbatim above.
2. **[done] Establish that the fix must not touch these anchors** — three mutants in `gates/record-wiring`
   and one in `gates/record-fault-truth` anchor on PRODUCT SOURCE TEXT this fix is near:
   - `g-rft-a-a-failed-read-becomes-a-verdict-again.sh` → `return fmt.Errorf("record read: %w", werr)`
     ⇒ **that line must survive byte-identical.** (It does: the seam is one frame out, at `VerifyRecord`.)
   - `grec-c-…`, `grec-e-the-operator-is-never-told`, `grec-e-the-verdict-reaches-only-the-client` →
     `s.publishRecordFault("the BOOT-TIME verifier walked the append-only record's hash chain and its "+
     "out-of-table anchor at a store-install seam and they do not verify (24REC-P5)", err)`
     ⇒ **`cmd/scd/main.go`'s publish sites must survive byte-identical.** See `## HOLES` `H-b88-1`.
3. `Store.closed` (`atomic.Bool`), set by `Close`. The only fact that answers exemption (2) honestly.
4. `attestationOutcome` in `record_chain.go` — the classifier, and the third state's own sentence.
5. `VerifyRecord` routes through it.
6. `attestBeforeAppendTx` collapses the writer's two agreement calls; routes through it.
7. Run `G-RFT-d`, then `G-RFT-a`/`b`/`c` (frozen, must stay green), then the whole gate tree with `-p 1`.
8. Re-run every mutant of `gates/record-fault-truth` + `gates/record-wiring` + `gates/L2.2` by EFFECT
   (`--apply-all`), because **every fix is a candidate rot event for every mutant in the tree.**
9. `REPORT-record-fault-truth-24REC-P11.md`.

## 4. WHAT MUST NOT MOVE

- `cmd/scd/main.go` — **not touched at all.** The publication guard stays the single
  `errors.Is(err, knowledge.ErrRecordUnattested)`. A second `errors.Is` at the publication site is
  `CONTRACT.md` §2's and §8.3's named refusal, and it would re-open the drift `24REC-P8` closed.
- `return fmt.Errorf("record read: %w", werr)` and `return unattestedf("record verify: %s", …)` inside
  `verifyRecord` — both are mutant anchors and both are `24REC-P10`'s own fix.
- `ErrRecordUnattested`'s text, and every existing refusal's format string.
- `gates/` — in its entirety.

---

## HOLES

**`H-b88-1` — THE PUBLISHED LOG SENTENCE IS NOW FALSE IN ITS PARTICULARS FOR THE NEW MEMBER OF THE CLASS,
AND REPAIRING IT ROTS THREE MUTANTS IN ANOTHER UNIT. REVIEWER'S.**
`attestRecord` publishes with a per-call-site constant: *"the BOOT-TIME verifier walked the append-only
record's hash chain and its out-of-table anchor at a store-install seam and they do not verify
(24REC-P5)"*. For the third state the verifier did **not** walk the chain — it could not read it — and
*"they do not verify"* invites exactly the destructive remedy `24REC-P10` was filed about. The honest
clause is something like *"…put the record's hash chain and its out-of-table anchor to the question at a
store-install seam, and they did not come back attested (24REC-P5) — the sentence below says whether they
DISAGREED or COULD NOT BE READ"*. **I have not written it**, for two reasons and both are recorded rather
than assumed: (a) `CONTRACT.md` §6 puts *where the discrimination lives* outside this unit, and no arm
requires it; (b) that exact literal is the apply-anchor of `grec-c-the-verifiers-error-is-swallowed`,
`grec-e-the-operator-is-never-told` and `grec-e-the-verdict-reaches-only-the-client`, so rewording it rots
three of the reviewer's mutants in `gates/record-wiring` — and a builder repairing a reviewer's mutant is
the separation failing. **Mitigated, not hidden:** the third state's own sentence, which the same log line
prints verbatim after the colon, opens by saying the record could NOT BE READ and that the appliance is
NOT saying it was tampered with. The operator gets the correction in the same line as the claim, which is
worse than one true sentence and better than one false one.

**`H-b88-2` — THE THIRD STATE'S SENTENCE IS DESTROYED ON THE `d2` BRANCH, BY `24SPILL-P48`.**
`withheldEngineWords` REPLACES the whole value, so on a malformed image the operator gets the
`24SPILL-P38` paragraph and not the third state's sentence. The paragraph is truthful and says the right
thing for that case, so nothing is lost that the operator needed — but it is one more measured instance of
`gates/destroyed-warning` §4(f) (an inner sentence enclosed by a seamed exit), and it is the reason the
classification travels in the UNWRAP TREE and not in the prose. Recorded, not repaired: `24SPILL-P48` is
`REVIEWER`-lane and un-authored on purpose.

**`H-b88-3` — A SEAM WHOSE READ WAS WITHDRAWN IS STILL NEVER RE-ATTESTED.** Exemption (1) is the same
window `H-b87-3` (PROVER lane, `REVIEW-r87` §5) already names: a client that hangs up leaves that seam
unverified until the next seam or the next boot. This fix does not widen it — the exemption set is exactly
`24REC-P10`'s "established nothing" set — and it does not close it either. Not this unit's: `CONTRACT.md`
§5 parks *"whether the ingest's attestation should run on the client's context at all"*.

**`H-b88-4` — `ctx.Err() != nil` IS AMBIENT STATE, AND THAT IS DELIBERATE.** The stricter test — *the
error itself carries `context.Canceled`* — is the one I would have preferred, and `pinWriteConn`'s own
comment is the measurement that refuses it: a cancellation that arrives mid-iteration reaches the caller as
the driver's `interrupted (9)` and `errors.Is(err, context.Canceled)` stops holding. So both are asked, and
the ambient one is load-bearing. The cost is that a caller whose context happened to end also silences a
genuine unreadable-record finding on that reading — which is `CONTRACT.md` §3.1's indeterminate quadrant
(tampered × broken read), the one this unit refuses to grade in either direction.
