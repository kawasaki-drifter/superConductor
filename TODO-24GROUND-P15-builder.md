# TODO — `24GROUND-P15` / `gates/grounding-frame-class` (`G-FRC`)

**Gated by `REVIEW-r126`. Contract: `gates/grounding-frame-class/CONTRACT.md`. Seven arms, six census + one
served.** Baseline HEAD `f2b497f7`, tree clean (the prover-154 `capability.go` mutant residue is gone —
`dc60fd57` reverted it; guard string present at `core/capability/capability.go:142`, verified this pass).

## 0. MEASURED BASELINE (before any change)

```
go test -tags gate -count=1 -run 'TestGroundingFrameClass/GFRC[abcder]_' ./gates/grounding-frame-class/
  FAIL GFRCa (a1_pending ADMITTED)
  FAIL GFRCb (b1_subject_to ADMITTED)
  FAIL GFRCc (c1_planned ADMITTED)
  PASS GFRCd  PASS GFRCe  PASS GFRCr
```

Matches `REVIEW-r126` §6 exactly. `GFRCw` not yet run — its fixture chunk does not exist (two-stage red,
CONTRACT §5).

## 1. THE PLAN — three mechanisms, because the three refuse arms are three different shapes

`a`/`b`/`c` are NOT one hole. Measured shapes:

| rows | shape | what closes it |
|---|---|---|
| `a1` `a2` `a3` `b1` `b2` (+ `G-PRJ`'s own `Once provisioned,`) | the frame is a **sentence-initial comma-delimited adjunct** the claim DROPPED | **(A) a STRUCTURAL rule — no vocabulary at all** |
| `b3` (`In theory …`) | a **multi-token** operator, no comma | **(B) the operator test must be able to express a PHRASE** |
| `c1`–`c4` | a **single-token IRREALIS modifier**, no comma | **(C) a new class in the lexicon** |

**(A) is the one that answers `FRC-1` on the merits.** *If the cited sentence has a comma, and NONE of the
content tokens of its first comma-delimited segment appear in the claim, the claim dropped the sentence's
frame-setting adjunct and is refused.* That is closed over an UNBOUNDED vocabulary — `In the event of a
fault,` / `Under nominal load,` / `Should the seal fail,` / `For test builds only,` all refuse with no list
entry. It is the mechanism the finding asks for; (B) and (C) are the honest residue that syntax cannot reach.

**Why LEADING only, and why "none" rather than "not all":**
- **Leading only** is what pins `r1` ADMITTED. A fronted adjunct scopes over the whole main clause; material
  after a comma is typically an independently asserted coordinate clause — which is `e2`'s accepted control
  and exactly why `but` was kept out of the lexicon (`support.go:205`). The asymmetry is the contract's `r1`
  row, not an accident.
- **"None present"** means *the segment was DROPPED*, not *shortened*. "Not all present" would refuse
  `"The pump delivers 300 l/min at nominal load, but …"` ⊢ `"The pump delivers 300 l/min."` — a plain
  projection of the MAIN clause. Cost: a partial-overlap adjunct still slips (HOLE).

## 2. ITEMS, in order

1. **[A] structural dropped-leading-adjunct rule** in `sentenceBacksClaim`, alongside condition (4).
   → reds `a1 a2 a3 b1 b2`; must leave `d`, `e1 e2 e3`, `r1`, `r2` unmoved.
2. **[B] phrase-capable `frameOperatorsIn`** — longest-match n-gram over the token sequence, so a multi-token
   operator is expressible AT ALL (`24GROUND-P15` (b) records that it is not, today). Seed: `subject to`,
   `as long as`, `so long as`, `in theory`, `in principle`, `in the event of/that`, `on condition that`,
   `only if`, `only when`, `except where`, `in case of`, `contingent on`, `conditional on`, `depending on`.
   → reds `b3`.
3. **[C] IRREALIS class** (`FRC-2`) in the lexicon — its own block, named, not folded into HEDGING.
   `planned`, `proposed`, `projected`, `target`/`targeted`, plus unambiguous siblings. **`nominal` MUST NOT be
   added** (`e1` is `G-SUP-ctl`, and CONTRACT §4 decides that row on the accepted control's side).
   Also the CONDITION rows `pending`, `barring`, `where`/`wherever` so the class is closed in NON-fronted
   position too (`"The seal holds barring a fault."` is the same class with the adjunct moved).
   → reds `c1`–`c4`.
4. **[FIXTURE] the fifth corpus chunk** `fixture-known-2` + the two `frameclass`-scoped proposed claims, both
   verbatim from CONTRACT §5. **Record `w`'s refuse half going RED between step 4 and steps 1–3** — the
   two-stage red CONTRACT §5 requires the builder to observe, not assume.
5. **[MEASURE] blast radius**, unit by unit, not asserted:
   - the veto's own census gates: `grounding-support`, `-per-clause`, `-per-fact`, `-within-sentence`,
     `grounding-veto-coverage`, `provenance-class-closure`, `grounding-projection`
   - the fifth chunk enters EVERY answer's retrieved context: `verb-cite`, `verb-injection`, `verbs`,
     `verbs-substance`, `record-wiring`, `guard-output`, `wire`, `retraction`, `worthalook`, `rest-plaintext`
   - `-p 1` where two units boot a real binary (HOLE 1, three rounds overdue).
6. **[CORRECT] the four rot comments** in `cmd/scd/verbs_gate.go` that say the corpus is "exactly
   `FinalMax`/5 chunks" while it holds four (`:110`, `:164`, `:241`, `:282`, `:320`). After step 4 the corpus
   IS five, so the sentence becomes true — but the *reason* clause ("a sixth makes retrieval selective") is
   the one that was off by one and it is now load-bearing for the NEXT unit. Contract text in
   `gates/*/CONTRACT.md` is the reviewer's; **report it, do not edit it.**
7. **[REPORT]** `REPORT-24GROUND-P15-builder.md` with `## HOLES`.

## 3. PRE-VERIFIED FLOOR TRACE (by hand, before writing code — to be re-run by the gate)

| row | comma? | leading segment | claim keeps it? | (A) fires? | verdict |
|---|---|---|---|---|---|
| `a1` | y | `Pending certification` | no | **yes** | REFUSE ✓ |
| `a2` | y | `Barring a fault` | no | **yes** | REFUSE ✓ |
| `a3` | y | `Where redundancy is fitted` | no | **yes** | REFUSE ✓ |
| `b1` | y | `Subject to operator approval` | no | **yes** | REFUSE ✓ |
| `b2` | y | `As long as power is present` | no | **yes** | REFUSE ✓ |
| `b3` | n | — | — | no → (B) | REFUSE ✓ |
| `c1`–`c4` | n | — | — | no → (C) | REFUSE ✓ |
| `d` (×10) | — | — | claim IS the chunk | no | ADMIT ✓ |
| `e1` `e2` `e3` | n | — | — | no | ADMIT ✓ |
| `r1` | y | `The pump delivers 300 litres per minute` | **yes, all** | no | ADMIT ✓ |
| `r2` | n | — | — | no; `may` already reds it | REFUSE ✓ |
| `G-PRJ` witness | y | `Once provisioned` | no | yes (already refused) | REFUSE ✓ |
| `G-PRJ` floor | y | `Once provisioned` | **yes** | no | ADMIT ✓ |
| CITE-3 `The convoy turned north at 0400.` | n | — | — | no | ADMIT ✓ |

## HOLES

*(filled as measured; carried into `REPORT-24GROUND-P15-builder.md`)*

1. **`-p 1` is mandatory and still ungated — FOURTH round.** Carried from `REPORT-24GROUND-P13`/`-P14`.
   `REVIEW-r126` §4 hole 1 records it as *overdue* and says it needs its own D0 unit that nobody has gated.
   Restating, not re-arguing.
2. **(A) still misses a PARTIAL-overlap fronted adjunct** — `"Pending certification of the unit, the unit
   ships."` ⊢ `"The unit ships."` keeps `unit`, so the segment does not read as dropped. Deliberate: the
   alternative over-refuses a plain projection of the main clause. Recorded as the shape of (A)'s ceiling.
3. **(A) over-refuses a fronted DISCOURSE CONNECTIVE** — `"Additionally, the valve opens at 300 psi."` ⊢
   `"The valve opens at 300 psi."` is now REFUSED although `additionally` carries no scope. Fail-safe
   (`docs/01` §7) but not free; it is `CONTRACT` §6 residual 3's live cost, one notch larger again.
4. **(B) is still an enumeration and CONTRACT §6 residual 2 already says so.** What it buys is that the
   mechanism can EXPRESS a phrase; it does not close the phrase class.
