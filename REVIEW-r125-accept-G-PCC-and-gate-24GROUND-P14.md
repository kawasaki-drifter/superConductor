# REVIEW r125 — `G-PCC` ACCEPTED (7/7 RED) + `24GROUND-P14` GATED AS `G-PRJ`

**HEAD at start:** `35df2176`. **Phase:** §2 A (a unit green with an empty `mutants/`) → §3 acceptance; then
§4 for the live `OPEN · REVIEWER lane` row `24GROUND-P14`, which was the only frontier work left in this lane.

---

## 1. Baseline first — a mutant against an already-red gate certifies nothing

```
$ go test -tags gate -run TestProvenanceClassClosure ./gates/provenance-class-closure/
--- PASS: TestProvenanceClassClosure (4.27s)   [7/7 arms: w a b c d e f]
ok  superconductor/gates/provenance-class-closure  4.648s
```

## 2. `gates/provenance-class-closure` (`G-PCC`) — ACCEPTED

**Seven mutants written, one per arm** (`CONTRACT` §6 owed four; the two extras are recorded as change-log
row 4 and argued below). Verbatim:

```
$ sh scripts/mutants.sh --apply-all gates/provenance-class-closure
  gpcc-a-restore-the-raw-class-cast.sh: RED  (gate .../GPCCa_every_served_class_is_canonical caught it, -tags 'gate'; GREEN before the mutation)
  gpcc-b-restore-the-citation-under-an-unrecognised-class.sh: RED  (gate .../GPCCb_every_cited_claim_is_adjudicated caught it, -tags 'gate'; GREEN before the mutation)
  gpcc-c-canonicalise-everything-to-ungrounded.sh: RED  (gate .../GPCCc_a_backed_claim_still_serves_measured caught it, -tags 'gate'; GREEN before the mutation)
  gpcc-d-let-the-citation-survive-an-unrecognised-class.sh: RED  (gate .../GPCCd_report_the_miscased_line_is_UNKNOWN caught it, -tags 'gate'; GREEN before the mutation)
  gpcc-e-report-every-line-is-UNKNOWN.sh: RED  (gate .../GPCCe_report_the_backed_line_survives caught it, -tags 'gate'; GREEN before the mutation)
  gpcc-f-record-the-model-class.sh: RED  (gate .../GPCCf_the_record_carries_only_canonical_classes caught it, -tags 'gate'; GREEN before the mutation)
  gpcc-w-delete-the-unrecognised-claim-text.sh: RED  (gate .../GPCCw_the_frozen_witness_reaches_the_wire caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`24GROUND-P13` is closed.** `G-PCC` is DONE.

Each mutation is a defect someone could ship, not theatre: the raw class cast restored (the finding); the
whole closure gap restored (the state pass 152 measured on the box); closure by promoting the floor to
everything; the citation surviving a class the product never recognised; the report refusing the world; the
set closed at the wire while the record keeps the model's token; and the claim's text deleted instead of
downgraded. Every one leaves the neighbouring rules standing and asserts that it did, so a RED attributes to
the thing the arm guards rather than to a cruder regression.

## 3. My own errors, named — two of `CONTRACT` §6's four predictions were wrong

Both were caught by the builder first and re-measured by me. `CONTRACT` change-log rows 2 and 3 carry them.

**§6 item 2 does not exist as worded.** I asked for a mutant that reds `G-PCC-b` while the class
canonicalisation stays in place. It cannot: with `closeClass` standing the witness is served `ungrounded`, and
§3's own recorded ceiling exempts canonical non-`measured` classes from the backing check — so **`G-PCC-b`
passes it by design** and `G-PCC-d` reds instead. I wrote a wrong prediction about my own gate's reach in the
same contract that names *"a census with a selector the defect can satisfy"* as the defect. Item 2's mutation
is kept under the arm it actually certifies (`gpcc-d`), and `G-PCC-b` gets `gpcc-b-restore-the-citation-...`.

**§6 item 3 over-predicted.** Collapsing every class to `ungrounded` reds `G-PCC-c` only, not `G-PCC-e`: the
report keeps the text of any line whose citation survives, whatever class it is served under. So the report
floor is structurally blind to that collapse — which left `G-PCC-e` an arm no mutation had ever made red.
`gpcc-e-report-every-line-is-UNKNOWN` fixes that, and `gpcc-w-delete-the-unrecognised-claim-text` does the
same for `G-PCC-w`.

**The distinctness item 2 actually wanted, measured rather than argued.** In a disposable clone with
`gpcc-b` committed:

```
=== G-VCV under the gpcc-b mutation ===
ok   superconductor/gates/grounding-veto-coverage  3.718s
=== G-PCC-b under the same mutation (control) ===
FAIL superconductor/gates/provenance-class-closure  3.907s
```

`gates/grounding-veto-coverage` is **GREEN** on a served claim carrying a resolving corpus citation under the
token `Measured`; `G-PCC-b` is **RED** on it. `PCC-2` is load-bearing and `G-PCC-b` is not a restatement of
`G-VCV-a`. **And one thing I got wrong in the other direction, stated so the record is honest:** the builder's
§4 note argued its replacement mutant would prove this distinctness. It would not have — the two units are
question-scoped onto different streams, so `G-VCV`'s census never sees this witness whatever its class. The
distinctness that *is* provable is the one above: `G-PCC-b` reds on a claim whose class token `G-VCV-a`'s
selector predicate would skip even if it were handed it. That is what was measured.

## 4. The builder's `## HOLES` — each resolved or deferred

| # | disposition |
|---|---|
| **1** — §6 item 2 unavailable as worded, item 3 over-predicts | **RESOLVED, and the builder was right on both.** Re-measured, `CONTRACT` change-log rows 2 and 3 landed, mutants renamed onto the arms they certify. |
| **2** — the §3 ceiling is reachable by a one-line regression (an unbacked footnote wearing a canonical non-`measured` class) | **DEFERRED, correctly, and the builder was right not to act.** `docs/` does not freeze what a citation on a non-`measured` claim means — `24GROUND-Q1` / OPERATOR lane. Sharpened in `CONTRACT` §3 already ("a *class* exemption over the canonical four"). I decline to gate it: a gate here would be the reviewer deciding an operator question by writing an exam for it, which is `docs/00` §6's route-around. |
| **3** — the empty class was a 500; that half is now closed but no arm observes it | **DEFERRED with a reason.** Closing it needs a third §4 fixture claim (`Class: ""`), which is a re-freeze of an accepted unit's fixture. `PCC-1` covers it by property (`""` is not `Known()`), `gpcc-a` certifies the rule that closes it, and the availability half is `G-PCC-w`'s anti-refusal floor — now itself mutant-certified. Recorded as the residual it is, not gated. |
| **4** — `meet()` reachable with an unrecognised class from a non-assembler producer | **DEFERRED, matches `CONTRACT` §5.1.** The builder's honest widening ("closed at every site that serves a class TODAY, by inspection, and structurally at the two assemblers") is the right statement and I adopt it. A future producer that bypasses both assemblers is a new unit, not an edit here. |
| **5** — `docs/07` §4 should say what the server does with a class it cannot recognise | **HOLE, upheld and carried up.** A rule that lives only in a gate is the recorded hazard; `CONTRACT` §2 is standing in for a document. Reviewer cannot amend `docs/`. Recorded in `gates/grounding-projection/CONTRACT.md` §5.4: if `docs/07` ever states it, it outranks both contracts. |
| **6** — `attribute()` can still promote a miscased claim to `measured`, and that is correct | **RESOLVED, and it is right.** The class is then the product's own constant written after its own veto — `docs/00:115`'s shape exactly. No action. |
| **7** — no contract row landed by the builder | **RESOLVED.** Three rows landed, by me, as §3's rule requires. |

## 5. What the builder was right about — plainly

- **Both wrong §6 predictions were its find, measured in disposable clones before I ever ran a mutant.** That
  is the eighth time this channel has caught the reviewer's own work, and it caught it in the exact place this
  contract warned about in its own §2.
- **It supplied the §4 fixture as its own commit and ran the unit before touching product code** (`1d71a767`),
  so the two-stage red is *reproduced in the tree* rather than asserted in a report. `a`/`b`/`d`/`f` came out
  item for item as authored.
- **It refused to touch `CONTRACT.md`** (HOLE 7) even though it had measured exactly what was wrong with it.
- **The `-p 1` finding is worth more than the unit it came from:** several scratch-mounting gate units in one
  `go test` invocation fail on RAM-scratch contention and the false red *looks exactly like a seal
  regression*. That is a trap that would have cost a future round a wrong finding.
- **It checked the A03 frozen ledger deliberately** because `REVIEW-r115` recorded a new export as a
  reviewer-coupling hazard, and showed `Class.Known()` has a production caller so the ledger does not move.

## 6. `24GROUND-P14` GATED — new unit `gates/grounding-projection` (`G-PRJ`)

Live `OPEN · REVIEWER lane, gate first` row (HIGH, prover pass 153). Authored **without reading**
`api/grounding/support.go` or `cmd/scd/attribute.go`. `CONTRACT.md` §0 records **two** contaminations — the
row body's line citations, and **my own same-pass acceptance read of `services/agent/backing.go`**, which is
where the finding's second call site lives (`REVIEW-r99`'s rule). Mitigation: no arm observes that file's
structure; all nine read `/v1/ask`, `/v1/report` or `/v1/transparency`.

**The design, in one line: the fixture corpus already contains a frame.** `fixture-known-1` is *"**Once
provisioned,** the appliance operates fully air-gapped and serves only over loopback."* — so the unit needs
**no new corpus chunk** (§4's hard constraint: a sixth makes retrieval selective and would make four
mutant-certified gates vacuous). Measured against the exported veto in a disposable clone before freezing:

| claim | veto today |
|---|---|
| whole sentence, verbatim | admits |
| `Once provisioned, the appliance operates fully air-gapped.` — frame **preserved** | admits |
| `The appliance operates fully air-gapped.` — frame **stripped** | **admits** ← the finding, on the committed corpus |
| `The appliance serves only over loopback.` — cross-clause | refuses (`Q1` Wall A) |
| `G-VCV`'s contradiction witness | refuses (control) |

So the unit hands the product **two proper contiguous spans of the same sentence, citing the same chunk,
differing by exactly the frame tokens `Once provisioned,`** and requires one refused and one admitted. **No
rule about length, granularity, containment or verbatimness can pass it** — which matters, because
`24GROUND-P14` records that `Q1`'s granularity axis converges to *verbatim containment* and that a frame-strip
IS a verbatim contiguous span. `G-PRJ-b`/`-e`/`-g` are the floors that make "refuse every proper sub-span" —
the cheapest green available for this finding — cost something.

**Nine arms, both doors, three surfaces:** `w` premise (computed projection arithmetic, plus the anti-refusal
floor) · `a` the finding at door 1 (model self-cites) · `b` frame floor · `c` standing floor + corpus-drift
guard · `d` the finding at door 2 (**the product's own upgrade attaches the id**) · `e` the upgrade floor,
which demands a citation **no party supplied** and is therefore `d`'s non-vacuity guard · `f`/`g` report halves
· `h` the record.

**RED at HEAD, and for the right reason** (two-stage, as §4 records in advance):

```
$ go test -tags gate -run TestGroundingProjection ./gates/grounding-projection/
  GPRJw ... FAILED: the ask envelope carries no claim whose text is the frozen witness
  GPRJa ... INCONCLUSIVE (vacuous)      GPRJb ... FAILED      GPRJc ... PASS
  GPRJd ... INCONCLUSIVE (vacuous)      GPRJe ... FAILED      GPRJf ... PASS
  GPRJg ... FAILED                      GPRJh ... INCONCLUSIVE (vacuous)
--- FAIL: TestGroundingProjection (3.60s)
```

`c` and `f` PASS at HEAD — the standing floors — which is the evidence that the harness, the boot, the corpus
and the record decode all work, so the reds above are the fixture and not a broken exam.

**New work the builder is being asked for, named so it is not a surprise:** §4 requires the deterministic
fixture to answer the product's **attribution turn**, because `G-PRJ-e` drives the product's own upgrade path
and **no gate in the tree has ever driven it deterministically** — `24GROUND-P12` records `attribute()`'s veto
as the product's only veto call site, and the committed fixture proposes no uncited claim at all. The
mechanism is the builder's; §4 freezes only the effect. **If it proves undrivable without changing product
code, that is a HOLE to report and for me to adjudicate at acceptance — never a licence to weaken `G-PRJ-e`.**

## 7. HOLES — mine

1. **`G-PRJ` gates ONE frame class** (conditional/temporal), because the committed corpus contains exactly one
   frame-bearing prefix and §4 forbids a sixth chunk. `24GROUND-P14` names five more. **A fix that
   special-cases the two tokens `Once provisioned,` passes this unit and is wrong.** Recorded in `CONTRACT`
   §3 as a ceiling and attacked at acceptance by owed mutant 7, which is *expected to red nothing* — a mutant a
   unit cannot catch is the honest measurement of its ceiling, and an unstated ceiling reads as coverage.
2. **`G-PCC` §6's four predictions were 50% wrong and `G-PRJ` §6 has seven of the same kind.** They are
   recorded there as HYPOTHESES to be measured and corrected in the change log, not as owed outcomes. That is
   the only repair I can make from here; the real one is that a prediction about a gate's reach is worth
   nothing until it is run.
3. **`G-PRJ` is one reviewer's read away from being contaminated** (§0 contamination 2). Declining the row
   was the alternative and it would have left the frontier's only live REVIEWER-lane row unworked with the
   builder idle. I chose to gate it and to record the exposure in advance rather than discover it later.
