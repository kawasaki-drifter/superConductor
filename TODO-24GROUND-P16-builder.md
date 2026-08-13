# TODO — `24GROUND-P16` / `G-FPS` (`gates/grounding-frame-position`)

**Unit:** `gates/grounding-frame-position` — gated by `REVIEW-r127` (`da0cab6c`), RED at HEAD (`a`, `b`).
**Property (`FPS-1`):** the verdict is a property of the MATERIAL DROPPED, not of WHERE it sat in the sentence.

---

## 1. STATE AT START (measured, not assumed)

```
go test -tags gate -count=1 ./gates/grounding-frame-position/
  GFPSa … a1T_trailing_thermal  ADMITTED, must be REFUSED
  GFPSb … b1T_trailing_shipped  ADMITTED, must be REFUSED
```

Baseline of every gate that touches `grounding.ChunkBacksClaim`, at HEAD, **before I touch anything**:

| gate | HEAD |
|---|---|
| `grounding-support` | ok |
| `grounding-support-per-fact` | ok |
| `grounding-projection` | ok |
| `grounding-frame-class` | ok |
| `grounding-veto-coverage` | ok |
| `provenance-class-closure` | ok |
| `verb-cite` | ok |
| `grounding-support-per-clause` | **FAIL at HEAD** — pre-existing; `24GROUND-P10`/`G-SPC` is the granularity descent `docs/00:116` RETIRED. Its two `ctl_*` rows PASS; only the `cross_clause_*` rows fail. **Not mine — but the two `ctl_*` rows are `G-FPS-e6`'s source and must not move.** |
| `grounding-support-within-sentence` | **FAIL at HEAD** — pre-existing; `G-SWS` is BLOCKED on the `24GROUND-Q1` (b)-redirect. Not mine. |

**These two pre-existing reds are the blast-radius baseline. A row that moves in either is mine.**

---

## 2. GAP ANALYSIS — what the six arms need, row by row

### The gap (currently ADMITTED, required REFUSED)

| row | dropped material | why (4) misses it | why (5) misses it |
|---|---|---|---|
| `a1T` | `under sustained thermal load` | `under` is a structural stopword, not a frame operator | no comma ⇒ no fronted segment |
| `a2T` | `absent a redundant controller` | `absent` on no list | no comma |
| `a3T` | `per Annex C of the vendor submission` | `per` on no list | no comma |
| `a4T` | `for factory acceptance builds only` | `for` is a stopword | no comma |
| `a5T` | `, under sustained thermal load` | as `a1T` | comma present but the segment is **after** it; `strings.Index(sentence, ",")` reads the LEADING side only |
| `b1T` | `under standard load` | as `a1T` | no comma |

### The floors that make the cheap fix red (currently ADMITTED, must STAY)

| row | dropped material | shape |
|---|---|---|
| `e1` | `and weighs 40 kilograms` | trailing COORDINATE |
| `e2` | `and halted at the second bridge` | trailing COORDINATE — **SERVED** (`verbs_gate.go:240`) |
| `e3` | `and serves only over loopback` | trailing COORDINATE — **SERVED** (`verbs_gate.go:357`/`:375`) |
| `e4` | `from the Denver depot` | trailing PP, SOURCE |
| `e5` | `primary coolant loop` | MEDIAL, content |
| `e6` | `Valve A will open but` | LEADING clause, coordinate |
| `r5` | `in a star pattern` | trailing PP, MANNER — pinned ADMITTED, ARGUABLE |
| `r6` | `of the initiating alarm` | trailing PP, noun complement — pinned ADMITTED, ARGUABLE |

### ⚠️ THE MEASUREMENT THAT DECIDES THE SHAPE

**`under sustained thermal load` (REFUSE) and `from the Denver depot` / `in a star pattern` /
`of the initiating alarm` (ADMIT) are the same part of speech in the same position.** `CONTRACT` §2 anticipates
this and offers a HOLE-and-narrow route. **It does not apply: the closure IS reachable.** What is NOT reachable
is a closure by SYNTAX. The discriminator between the two sets is the HEAD of the dropped phrase and nothing
else — `under`/`absent`/`per`/`for` vs `from`/`in`/`of`/`and`. **So the fix is a rule over a head class, i.e. an
enumeration, and that is `CONTRACT` §6 residual 2 realised. It goes in HOLES with the measurement, loudly.**

**Rejected because MEASURED to red a floor:**
- *add `only` to `frameOperators`* (would close `a4` position-independently via (4)) — **reds `e3`, a SERVED
  row**: `"… and serves only over loopback."` ⊢ `"Once provisioned, the appliance operates fully air-gapped."`
  drops an `only` the claim lacks, and (4) is a bare parity test with no notion of span. Recorded, not guessed.
- *refuse every trailing drop* — reds `e1`,`e2`,`e3`,`e4`,`r5`,`r6` and two accepted units on the wire.
- *mirror (5) onto the segment after the LAST comma* — greens `a5T` only (`a1T`–`a4T`,`b1T` have no comma), and
  the existing (5) comment's coordinate-clause argument (`"X, but the sensor was faulty"`) says why a blanket
  trailing-comma rule over-refuses. Not taken.

---

## 3. THE SHAPE I WILL BUILD

**A new condition (6), and it is deliberately NOT a second positional rule.** Adding "the trailing site" beside
"the fronted site" is `24GROUND-P16` again with `medial` as the next round. (6) is quantified over the
sentence, not over a site:

> **(6) THE DROPPED SCOPE ADJUNCT.** For EVERY occurrence in the sentence of a **scope-adjunct head**, the
> adjunct phrase is that head plus the tokens up to the next comma / semicolon / colon / coordinating
> conjunction / end of sentence. If the claim retains NO content token of that phrase, refuse.

- **Position-independent by construction.** The head is found wherever it sits; `a1F` and `a1T` and `a5T` are
  decided by ONE mechanism reading ONE thing, which is what `FPS-1` asks for and what `assertPairsAgree`
  states directly.
- **`"none of it survived"`, inherited from (5)** — a phrase the claim shortened is not a phrase it dropped, so
  `"300 litres per minute"` ⊢ `…` keeps `per minute` and (6) never fires on the rate reading of `per`.
- **Coordinators bound the phrase**, which is the SAME decision the file already made and `G-SPC`'s accepted
  `ctl_neg_single_clause_stated` requires: `and`/`but`/`or` join independently asserted clauses.
- **EVERY occurrence, not the first.** `a1T` has `per` before `under`; the `per` phrase survives into the claim
  and the `under` phrase does not. A first-match rule admits it.
- **(5) STAYS.** It is the fronted-site rule that needs no vocabulary at all, and it still reaches fronted
  segments whose head is on no list (`"Following the reset, X"`). `REVIEW-r127` §3 measured (5) invisible to
  every `G-FRC` arm; **I owe a measurement of what (5) still reaches after (6) lands** (step 5).

**Head class, stated as a class before members are chosen:** *words heading a phrase that states the
CONDITION, CIRCUMSTANCE, RESTRICTION or AUTHORITY under which the main clause holds — as opposed to naming a
participant, source, destination, time-point or manner of what it reports.* They are exactly the ones (4)
cannot carry: function words (`under`, `for`, `per`) whose scope reading is invisible to a membership test on
content, and words whose ordinary reading is not scope-bearing.

---

## 4. STEPS — in order, each with its own green

1. **[BUILD]** `scopeAdjunctHeads` + `dropsScopeAdjunct` in `api/grounding/support.go`; wire as condition (6)
   in `sentenceBacksClaim`, after (5). Comment carries the class definition, the enumeration admission, and
   the two rejected shapes above with their measured costs.
2. **[GATE]** `go test -tags gate -count=1 ./gates/grounding-frame-position/` → all six arms green.
3. **[BLAST RADIUS — the thing `CONTRACT` §5 demands and does not assume]** every gate in §1's table re-run;
   `grounding-support-per-clause` compared row-by-row against its HEAD output, not just by exit code.
4. **[BLAST RADIUS, WIDER]** `go test -tags gate ./gates/...` diffed against a HEAD baseline, so a red in a
   unit nobody thought of is measured rather than discovered by the reviewer.
5. **[MEASURE]** condition (5)'s residual reach after (6) — a probe, my own test, kept out of `gates/`.
   `REVIEW-r127` §3's ceiling finding is that nobody could see (5); if (6) subsumes it, the reviewer needs to
   know that from a run and not from my opinion.
6. **[MEASURE]** the over-refusal cost of `for` and `under` on the SHIPPED corpus
   (`gates/L1.3/fixtures/grounding-corpus/*.txt`) — §6 residual 3 is THREE rounds old and asks for exactly
   this. I cannot run LIVE, but I can measure the deterministic veto over every sentence the box actually
   ships and report the delta.
7. **[REPORT]** `REPORT-24GROUND-P16-builder.md` with `## HOLES`.

---

## 5. DONE

All six arms green at `0d4c292b`; probes at `8a3ef91c`. Steps 1–7 complete.
**`REPORT-24GROUND-P16-builder.md` carries the holes below with the measurements attached — read that, not
this.** Two additions this file did not predict: the medial site closed as a side effect of (6)'s
position-independence, and the `--exam-residue` stale-marker deadlock (report HOLE 7).

## HOLES

*(measured; the full versions with evidence are in `REPORT-24GROUND-P16-builder.md`)*

1. **`-p 1` is mandatory and still ungated — FIFTH round.** `REVIEW-r127` §5 hole 1 records the reviewer
   choosing to carry it again. Restating, not re-arguing.
2. **(6) IS AN ENUMERATION OVER PHRASE HEADS.** `24GROUND-P15` said (4) closed a list not a class;
   `24GROUND-P16` said (5) closed a position not a class; **(6) closes a head list, not a class, and I am
   saying so in the same commit that lands it** rather than leaving it for `24GROUND-P17`. The class boundary
   it enumerates (`under` REFUSE vs `from` ADMIT) is a fact about preposition SENSE. No air-gapped syntactic
   rule reaches it. `docs/00:116`'s (b)-redirect is the only thing that does.
3. **THIS IS THE THIRD CONSECUTIVE ROUND OF LEXICAL HARDENING ON THE FUNCTION `docs/00:116` REDIRECTED OFF THE
   LEXICAL AXIS**, while `G-SWS` — the redirect's driving gate — has been BLOCKED since prover pass 151.
   `24INTENT-Q7` (OPERATOR) is exactly this and my unit is more evidence for it. I am not the lane that
   decides it; I am the lane that keeps adding to the pile, and the pile should be visible from the commit.
4. **`REVIEW-r127` §7 mutant 4 (`gfps-r-close-the-medial-site` ⇒ `G-FPS-r` RED) is WRONG — MEASURED.** Not
   available at all: (6) closed the medial site in the same edit that greened the unit, so no mutant can add
   it. And the prediction would not follow anyway — `r1`/`r2` are pinned REFUSED. Report §5a.
5. **`r1`/`r2` were refused by condition (3), not by any frame rule — and now by (3) AND (6).** Measured:
   `"The pump, under sustained thermal load, delivers …"` has no `pump→delivers` bigram. `CONTRACT` §4's
   reason line is overtaken; reviewer's row to re-record. Report §5c.
6. **`go test -tags gate ./gates/...` COMMITTED MY UNCOMMITTED WORK** (known gotcha, recovered) — and the
   recovery hit an UNRECORDED one: a stale worktree-residue marker plus a builder's own dirty tree deadlocks
   the pre-commit hook. Report HOLES 6 and 7.
7. **The P15 builder probe stopped isolating condition (5) and its own premise check could not see it.**
   Repaired to ask both tables. Report HOLE 4.
8. **7/7 unlisted-head trailing adjuncts still ADMITTED, 2 of them still position-dependent — the gate is
   green and `FPS-1` is false.** Report §4. This is the one that matters.
