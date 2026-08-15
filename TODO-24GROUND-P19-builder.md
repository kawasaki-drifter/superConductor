# TODO — `24GROUND-P19` / `gates/grounding-determiner` (`G-DET`)

**Builder pass opened 2026-08-15 at HEAD `a8bdbf6b` (r136).** Queue head: `REVIEW-r136` §7 item 1 — *"`G-DET`
is RED at HEAD — four arms … It is a product-invariant regression on `docs/00:47` and it outranks everything
else on this list."*

---

## 1. THE STATE I MEASURED, NOT THE ONE I WAS TOLD

```
$ go test -tags gate -count=1 ./gates/grounding-determiner/
  --- FAIL TestGDETa_TheVerdictDoesNotTurnOnTheEntitysLabel      (label=A admits, label=B refuses)
  --- FAIL TestGDETb_TheVerdictDoesNotTurnOnADeterminerTheClaimNeverSaw (det=a admits, det=the refuses)
  --- FAIL TestGDETc_TheMeasuredWitnessesAreRefused/the witnesses are REFUSED   (w1 ADMITTED)
  --- PASS TestGDETc_.../the determiner-deleted controls are REFUSED too
  --- PASS TestGDETd_TheAdmitFloorStandsInBothLabelForms
  --- FAIL TestGDETe_NoAdjunctHeadAnswersTwoWays/head=under, /head=for   (12 heads PASS)
  --- PASS TestGDETf_TheTablesCanStillProduceAWitness
```

Four arms red, and they are the four the contract's §4 table says are red. **The gate reproduces.**

### THE WHOLE-TREE BASELINE, taken BEFORE a line was edited

| package | at `a8bdbf6b` |
|---|---|
| `grounding-frame-class` · `-position` · `-punctuation` · `grounding-projection` | ok |
| `grounding-support` · `-per-fact` · `grounding-veto-coverage` | ok |
| `known-set` · `provenance-class-closure` · `verb-injection` · `L3/l33` · `L3/l34` · `SPINE/s2` · `SPINE/s3` | ok |
| `grounding-determiner` | **FAIL — the unit under build** |
| `grounding-support-per-clause` · `grounding-support-within-sentence` | **FAIL — STANDING** (r136 §3 verified them standing at a pinned commit) |
| `antipattern` | **FAIL — STANDING**, the A03 ledger's committed RED, 14 entries, unchanged |
| `gates/L3` (the directory itself) | **FAIL — `no Go files`**, structural, not a verdict |

**Anything on that list that moves is mine.** `gates/D0` is not in the table because running it makes HEAD
non-quiescent for ~6 minutes (`REVIEW-r136` §4) — it is run once, alone, at the end, with nothing else
touching the tree.

---

## 2. THE DEFECT, TRACED IN THE CODE RATHER THAN READ OFF THE ROW

`api/grounding/support.go:379`, inside `dropsScopeAdjunct`'s 24GROUND-P17 bound:

```go
claimSet := make(map[string]bool, len(claimToks))   // claimToks = contentTokens(claim)
…
    if claimSet[clean[j]] {                        // clean[j] = the RAW field, lowercased and trimmed
        break                                      // "the claim kept this token"
    }
```

`claimSet` is built by **`contentTokens`**. `clean[j]` is built by **`strings.ToLower(strings.Trim(raw, …))`**
and nothing else. **Two tokenisers, one membership test** — and the finding's census is right that this is the
only one in the file (`:300` and `:394` test `contentTokens` output against `contentTokens` output).

They disagree on exactly one input class, and it is reachable:

- `contentTokens:657` keeps a **single capital letter as an entity label** and lowercases it, so a claim
  naming `Valve A` puts the token **`a`** in `claimSet`.
- `clean[j]` for the **article `a`** is also `"a"` — but the article is a `structuralStopword`, so
  `contentTokens` would have **dropped** it. It is not a token the claim kept; it is not a token at all.

So `Valve A closes under a sustained overpressure condition.` truncates its own adjunct at the article: the
phrase becomes the bare head `under`, `contentTokens("under")` is empty because `under` is itself a stopword,
`:390` `continue`s as *"a phrase of pure structure"*, and the refusal disappears. Traced by hand and confirmed
by the two arms that pin it: `under` and `for` are **the only two of fourteen swept heads that are themselves
structural stopwords**, which is why they are the two that flip.

**Verdict on the shape of the fix:** the membership test must range over one tokenisation. It is the smallest
statement of the property and it needs no new table, no new lexicon and no new exported surface (CONTRACT §2:
*"a fix that needed a new exported function would be a fix nobody could reach"*).

---

## 3. PRIORITISED WORK

1. **[done] Reproduce the four reds and take the whole-tree baseline.** §1.
2. **[done] Trace the defect to a line and predict the delta by hand.** §2, §4.
3. **[done] ONE tokeniser.** Lift `contentTokens`' per-field rule into `contentTokenOf(raw) (string, bool)`;
   `contentTokens` becomes its loop, so the two cannot drift. `:379` asks `contentTokenOf` whether the field
   is a content token **and** whether the claim kept it. Blocked nothing; blocks 4–7.
4. **[done] Prove the refactor is behaviour-preserving on its own**, before the one-line semantic change is
   judged — otherwise a green is two changes deep and neither is measured.
5. **[done] Run `G-DET` — all six arms.** Blocked by 3.
6. **[done] Re-run the whole §1 baseline and diff it.** The fix moves verdicts in the **ADMIT → REFUSE**
   direction, which is `docs/01` §7's over-refusal wall, so this is where its cost is, if it has one.
7. **[done] Run the builder probe `api/grounding` carries** (`zz_p17_punctuation_cost_probe_test.go`) and
   read the delta over the shipped corpus. It is not a gate and it cannot green anything; it is the only
   instrument in the tree that prices this change on real text.
8. **[done] `gates/D0` whole package, alone, at the end.** Then `just tripwire`, `scripts/citations.sh --check`.
9. **[done] `REPORT-24GROUND-P19-builder.md` with `## HOLES`.**

---

## 4. THE DELTA I PREDICTED BEFORE RUNNING IT — so a green cannot be read backwards

Written at step 2, before step 3 was applied. `contentTokenOf` and `clean[j]` return the same string for
every field **except** one class, so the fix's total reach over the whole tree is that class:

> a field whose surface form is the **lowercase article `a`** stops truncating a scope adjunct — and it could
> only ever have truncated one when the claim named an entity by the **single capital `A`**, because `"a"`
> enters `claimSet` by no other route.

Everything else is byte-identical: a stopword field can only be in `claimSet` via the single-capital branch,
and of the twenty-six single capitals only `A` lands on a stopword (`i`, `b`, `v` … are not stopwords, and no
single letter is a negation marker). A capital `A` **in the chunk** still truncates, because it is a content
token under both readings — which is the discrimination that makes this a fix and not a deletion.

**Predicted arm-by-arm, before the run:**

| arm | prediction |
|---|---|
| `G-DET-a` | green — `label=A` joins the other six at REFUSED |
| `G-DET-b` | green — `det=a` joins the other six at REFUSED |
| `G-DET-c` | green — all four witnesses REFUSED; the three controls never moved |
| `G-DET-d` | **stays green** — every floor row truncates at a token the claim genuinely kept, which is still a truncation after the fix |
| `G-DET-e` | green — `under` and `for` agree at REFUSED; the other twelve never entered this path |
| `G-DET-f` | **stays green, and must** — it calls no verdict (CONTRACT §5 mutant 7) |

Recorded so that step 5's result is a test of this paragraph and not a description of it.

**MEASURED after the change — the prediction held in all six rows, and the direction is the safe one.**
All six arms green; `ceiling/` prints `backs=false` uniformly down both axes, so the groups agree at
**REFUSED** and not at ADMITTED (the levelling-down degenerate CONTRACT §5 mutant 4 exists to catch). The
seven heads that admit in both columns still admit in both columns — another unit's ceiling, not reopened.

---

## 5. CLOSED — the unit is green and the report is written

`G-DET` 6/6 at `f0d74209f`; `gates/D0` ok (whole package, run ALONE); `just tripwire` GREEN; census
`violations=0`; exam residue rc 0; `go build ./...` and `go vet ./...` clean; working tree clean.
**`REPORT-24GROUND-P19-builder.md` is the deliverable and its `## HOLES` is the argued version of the list
below.** Two of those holes are measurements nobody asked for and neither is closed:

- **the collision survives in TITLE CASE** (`Valve A Closes Under A Sustained…` ⊢ `Valve A Closes.` ADMITTED,
  `Valve B …` REFUSED) — pre-existing, measured in both trees, not reachable by any arm of this unit;
- **the "none of it survived" test can only be falsified by the adjunct's HEAD** after 24GROUND-P17's bound —
  19,860 firings, 0 from the phrase body, which is a ceiling the file's comment still claims it has.

---

## HOLES

*(Written as they were found. The report's `## HOLES` is the same list with the argument attached.)*

1. **The finding row's second fix property does not survive contact with the admit floor.** `24GROUND-P19`
   says *"an empty phrase AFTER truncation is not a neutral skip"*. Read as *"truncated to empty ⇒ dropped"*
   it REFUSES every self-citation in `G-DET-d`: `Valve A closes under a sustained overpressure condition.`
   cited for itself truncates at `sustained` — a token the claim really did keep — and the residue `under a`
   really is pure structure. The property is true only of a truncation at a token the claim did NOT keep, and
   the same-tokeniser fix is what makes that the only kind there is. Argued, not silently ignored.
2. **`G-DET-d` was green before this pass and is green after it, and I did not make it so.** Same shape as
   `REPORT-24TRIP-P21` HOLE 6. Its certification is CONTRACT §5 mutant 5 and it is the reviewer's.
3. **The floor rows and the witnesses are separated by one token of the claim, and nothing in the unit says
   so.** `G-DET-d`'s `self-closes-A` and `G-DET-c`'s `w1` share a chunk byte-for-byte; the claim differs. That
   is the design, and it is also the reason §7 error 1 nearly happened — worth a sentence in the contract that
   is not there.
4. **The A03 ledger names `api/grounding/provenance.go:65 CanCiteAs` and `grounding.go:329 Validate` as
   production-callerless.** Not this unit's business, standing red, unmoved by this pass — recorded because I
   read it while taking the baseline and a builder that reads a red and says nothing is how a red becomes
   furniture.
5. **`gates/D0` moves HEAD.** r136 §4 filed it for the operator. It bit me in the ordering too: it is why
   step 8 is a step of its own rather than a background run alongside step 6.
