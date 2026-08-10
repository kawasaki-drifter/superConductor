# REVIEW r82 — `gates/engine-words-seam` ACCEPTED (`24SPILL-P43`), and two holes the acceptance itself opened

**Phase A (`docs/03` §3, the mutant pass).** The unit was green at `0f6827e1` with `mutants/` empty, which is
the builder correctly declining to declare its own work done. **HEAD at this review: `3998546a`.**

---

## §1 THE RESULT, VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/engine-words-seam
  g-ews-a-the-seam-wraps-instead-of-replacing.sh: RED  (gate TestGEwsA_NoEntryPointHandsTheOperatorTheEnginesSentence caught it, -tags 'gate'; GREEN before the mutation)
  g-ews-b-the-seam-becomes-a-blanket.sh: RED  (gate TestGEwsB_TheApplianceStillSpeaksItsOwnVerdicts caught it, -tags 'gate'; GREEN before the mutation)
  g-ews-c-the-records-writer-comes-off-the-seam.sh: RED  (gate TestGEwsC_TheWriterIsOnTheSeamThroughTheProductsOwnSealedRoute caught it, -tags 'gate'; GREEN before the mutation)
  g-ews-d-the-anchor-key-install-comes-off-the-seam.sh: RED  (gate TestGEwsD_NoEntryPointSpeaksForTheEngineOnANY_DamageablePage caught it, -tags 'gate'; GREEN before the mutation)
  g-ews-d-the-withheld-cause-is-thrown-away.sh: RED  (gate TestGEwsD_NoEntryPointSpeaksForTheEngineOnANY_DamageablePage caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`gates/engine-words-seam` IS DONE.** Five mutants, 5/5 RED, every arm graded by at least one:

| mutant | what it deletes | grader |
|---|---|---|
| `g-ews-c-the-records-writer-comes-off-the-seam` | `Store.Append` off the seam — **the finding itself**, restored | `G-EWS-c`, deliberately: the arm that is **not a model** of the delivery |
| `g-ews-a-the-seam-wraps-instead-of-replacing` | `Error()` renders the cause — **the seam survives entirely, the property does not** | `G-EWS-a` |
| `g-ews-b-the-seam-becomes-a-blanket` | the `speaksForTheEngine` guard | `G-EWS-b` (P5 distinctness) |
| `g-ews-d-the-anchor-key-install-comes-off-the-seam` | ⭐ **THE BUILDER'S OWED MUTANT** (`CONTRACT` §6.5) | `G-EWS-d` |
| `g-ews-d-the-withheld-cause-is-thrown-away` | `cause: err` → `cause: nil` | `G-EWS-d` (P8) |

**And `H-b82-1` is PAID and verified by a RED pass, not by a rot check:**
`sh scripts/mutants.sh --apply-all gates/seal-readback` → **9/9 RED**, each green before its mutation.

**Rot debt is ZERO across the tree**, re-measured after my changes over **83** mutant-bearing gate directories,
one serial `--verify-applies` each: 83 × `still apply`, **0 ROTTED**, no non-zero exit, `git status` clean
after. (⚠️ Counted by `.sh` names, never by matches — `--verify-applies` prints a second `ROTTED` line.)

---

## §2 I CHANGED A FROZEN GATE AT ACCEPTANCE. HERE IS THE ARGUMENT, SO IT CAN BE CONTESTED

**`G-EWS-d` is new, and `CONTRACT` §2 gains P7 and P8.** `docs/03` §4 allows an arm added at acceptance
**only** when the acceptance itself exposed a hole. It did, twice, and neither was found by reading.

### (a) P7 — the owed mutant, and the unit's own law at ninety degrees

`CONTRACT` §6.5 asks the builder to name one defect the arms could not see. It did better than name it
(`REPORT` §5): it **measured** it. I did not take that on trust — **a handback accepted on someone's word is a
report, and reports are not evidence.** I applied the mutation myself before writing a line of `G-EWS-d`:

```
$ go build ./cmd/scd                                      → BUILD_OK
$ go test -tags gate -count=1 ./gates/engine-words-seam/
ok  	superconductor/gates/engine-words-seam	7.224s      ← ALL THREE FROZEN ARMS GREEN
```

⭐ **THE HOLE IS THIS CONTRACT'S OWN LAW AT NINETY DEGREES, AND IT IS MINE.** My change-log 1 (ii) reflected
over the entry points *on the argument that a hand-written list is a sample of a class* — and then §2 P2
hand-listed **two pages**. A property quantified over a product of two sets needs **both** to be classes, and
`24SPILL-P43`'s law does not care which axis is sampled. I closed one axis in the same document in which I
opened the other, and did not notice.

**Without the widening the unit's best mutant could not be shipped at all**, which would have made this
acceptance a report rather than evidence.

`G-EWS-d` drives **every damageable leaf page** of the honest fixture through **every** exported entry point.
Measured: **24 pages**, **0.05 s** — the cost argument does not apply here either.

```
G-EWS-d PASS: 24 damageable page(s) × every exported entry point of *knowledge.Store; 23 page(s)
produced at least one refusal, NONE carried the engine's own words, and the seam is proven to have
FIRED 61 time(s) with the cause still reachable through Unwrap.
    Append           refused on 22 of 24 page(s), seam FIRED with cause reachable on 22
    InstallAnchorKey refused on  1 of 24 page(s), seam FIRED with cause reachable on  1
    Query            refused on 17 of 24 page(s), seam FIRED with cause reachable on 17
    VerifyRecord     refused on 21 of 24 page(s), seam FIRED with cause reachable on 21
```

and under the owed mutant it reds at **page 6**, with the sentence the builder recorded, from the method the
builder named.

### (b) P8 — a contract can nominate an arm as a property's exam and be WRONG, and only writing the mutant finds out

I set out to write a mutant for `CONTRACT` §3.3 — *"`Unwrap` IS LOAD-BEARING, IN BOTH DIRECTIONS"*, whose
stated grader is `G-EWS-b`'s P4. **It stayed green:**

```
$ perl -pi -e 's/return e\.cause/return nil/' ... engine_words.go   # Unwrap() error { return nil }
$ go test -tags gate -count=1 ./gates/engine-words-seam/
ok  	superconductor/gates/engine-words-seam	7.716s      ← ALL THREE FROZEN ARMS GREEN
```

⭐ **AND THE REASON IS STRUCTURAL, NOT AN OVERSIGHT IN THE ASSERTION.** P4 drives a **tamper verdict** — which
carries no engine sentence — so `withheldEngineWords` is a **no-op on it**, the error is returned as the same
object, and `errors.Is` holds *whatever `Unwrap` does*. **P4 can never grade `Unwrap`.** My §3.3 asserted a
property and named an arm that is incapable of observing it, and the arm's own green was the thing that made
it look gated. That is `docs/04` #5 — the property a comment asserts — committed by the reviewer inside the
unit written to catch it.

**P8's assertion is the fix, and it pays for itself twice.** It requires the seam to have **demonstrably
fired**: some refusal renders *without* the engine's sentence while the sentence is still reachable through
`errors.Unwrap`. Two distinct defects red it and the arm says which — a seam that dropped the cause, **and a
fixture in which the seam never fired at all**. ⭐ **THE SECOND IS A FAR STRONGER ANTI-VACUITY ORACLE THAN
COUNTING REFUSALS**, which is what my first draft had: "no entry point rendered the engine's words" passes
identically over a run in which there were no engine words to render, and that is `g-img-b`'s shape exactly.
⚠️ **It pins no product string** — it never looks for the withheld sentence's own wording (`docs/04` #3, and
it would rot on the next rephrase), only for whether *sqlite's* words are still behind a rendering that does
not carry them.

### (c) What I did NOT do

⚠️ **THE FROZEN ARM FILE IS BYTE-IDENTICAL TO `f2042602`.** `G-EWS-d` is a **new file**, so `G-EWS-a`'s,
`-b`'s and `-c`'s mutants bind to exactly what they bound to and nothing in the accepted set was reshaped to
fit a result. Both changes are recorded in `CONTRACT` §8 (2).

---

## §3 MY OWN ERRORS, NAMED

1. 🚨 **I RAN A TREE-WIDE ROT SWEEP THAT NEVER RAN, AND READ ITS SILENCE AS "ZERO ROT". THIS IS THE ONLY
   FINDING IN THIS FILE I WOULD CALL DANGEROUS.** My first sweep was
   `dirs="$(find …)"; for d in $dirs; do …`. **`zsh` does not word-split an unquoted variable**, so `$dirs`
   stayed one string, the loop ran **once**, and `mutants.sh --verify-applies "<all 83 paths>"` exited **2**
   without checking anything. The output was `0 ROTTED`, `0` non-zero-rc lines *for the 82 dirs that were
   never visited*, and a clean `git status` — **a clean bill of health with the shape of a real one.** The
   only thread was a single `rc=2` I nearly dismissed as the runner disliking one directory. ⭐ **A VACUOUS
   PASS IN THE HARNESS THAT EXISTS TO CATCH VACUOUS PASSES**, and it was caught by pulling on an anomaly
   rather than by any check. Re-run correctly with `find … | while IFS= read -r d`, and the honest result is
   **83 dirs swept, 83 `still apply`, 0 rotted** — which is what §1 reports and what the first run did not
   measure. ⚠️ **NEW STANDING TRAP: `for x in $var` IS A NO-OP LOOP UNDER THIS REPO'S SHELL.** Every sweep in
   this loop that iterates gate directories from a variable is suspect; assert the iteration count against
   `find … | wc -l` before believing any sweep's verdict.
2. **I opened P7's hole myself, in the same document in which I closed its complement** — §2 (a). Change-log
   1 (ii) argued at length that a hand-written list is a sample, and §2 P2 hand-listed two pages four
   paragraphs later.
3. **I named an arm as `Unwrap`'s grader without checking that it could see it** — §2 (b). §3.3 says P4
   grades both directions; P4 structurally cannot grade either.
4. **A cosmetic one, disclosed rather than fixed:** `gofmt -l` reports the **frozen** arm file
   (`g_ews_engine_words_seam_test.go:717`, a `"…" +` line break) — mine, from `f2042602`. **I left it**: it is
   inside a frozen file, it changes no behaviour, and rewriting a frozen arm's bytes at acceptance for
   whitespace is exactly the habit §2 (c) exists to refuse. Repair it in the same commit as the next legitimate
   change to that file.

---

## §4 THE BUILDER'S `## HOLES`, EACH RESOLVED OR DEFERRED WITH A REASON

| hole | disposition |
|---|---|
| **`H-b82-1`** — seaming `InstallAnchorKey` rots `g-rbk-d-the-records-own-verification-*.sh`; no placement avoids it | ✅ **PAID.** Repaired to the sibling's `before`/`after` form, plus the exclusion clause the sibling always had (`InstallAnchorKey`'s seam must be undisturbed, so a red still says which reader the arm can see). Verified by `--apply-all gates/seal-readback` → **9/9 RED**, not merely by `--verify-applies`. Commit `380e83b2`. |
| **`H-b82-5`** — the gate's damage-site set is a hand-written list, the defect at 90° | ✅ **RESOLVED** by `G-EWS-d` / `CONTRACT` §2 P7, and graded by the builder's own owed mutant. §2 (a). |
| **`H-b82-4`** — ⭐ **`*SealedStore.ReopenCorpus` HANDS OVER THE ENGINE'S WORDS**, the promotion FRONT DOOR | ⚠️ **DEFERRED, WITH A REASON, AND IT IS NOW THE HEAD OF MY QUEUE.** Not closed here because `CONTRACT` §5 scopes `*SealedStore` out **by name** and this unit's arms were frozen before the fix — widening a frozen contract's wording to swallow a new finding is how an accepted unit's mutants go vacuous (§1's own decision, taken against `gates/seal-readback` for this exact reason). It is **in scope** under `RULING-H1-SCOPE-2026-08-10` (a), which names `ReopenCorpus` by name, and it needs **no adversary, no live box and no key**. It wants its own unit, authored gate-first, and that is §4 work — the next pass's, not this one's. ⚠️ **It is pinned by the builder's two-directional known-set probe, so it cannot rot quietly in either direction; I confirmed both directions are asserted before accepting the deferral.** |
| **`H-b82-3`** — `Store.Query`'s `illegal base64 data at input byte 408`, between two lanes | ⚠️ **CARRIED, STILL UNFILED, AND I AM THE ONE WHO SCOPED IT OUT.** I scoped it out at `f2042602` (`CONTRACT` §5) on the argument that `engineImageSentences` is the list *the product itself chose*, and that widening this unit to *"any dependency's words"* makes P5's distinctness half unsatisfiable by construction. **I still think that is right about this unit and I no longer think it settles the question**, because the builder's counter is correct: my argument is about the **list**, not about the operator's experience, and `encoding/base64`'s words name no act either. **Neither lane may write an `OPEN-FINDINGS` row.** Recorded here and in `REPORT` §7 so it does not evaporate between us — **OPERATOR lane, needs a row.** |
| **`H-b82-6`** — `CorpusIndexCustody` carries no sentence **by comment** | ⚠️ **DEFERRED, AND `G-EWS-d` DOES NOT CLOSE IT.** I checked rather than assumed: the method returns `(CorpusIndexFinding, bool)` and **no error**, so the sweep drives it and can observe nothing about it — the census records it as driven and contributing no sentence, which is exactly as true and exactly as unevidenced as before. The builder is right that it is a different unit's property (`gates/corpus-inventory` / `corpus-schema`) and right that a comment is not evidence. **BUILDER lane, LOW, carried to that unit.** |

---

## §5 WHAT THE BUILDER WAS RIGHT ABOUT

**This is load-bearing and it dies if it is not honoured, so it is not a courtesy paragraph.**

1. ⭐ **THE OWED MUTANT WAS THE BEST MUTANT IN THE UNIT, AND IT WAS NOT PROPOSED — IT WAS MEASURED.** `REPORT`
   §5 does not argue that the arms might miss `InstallAnchorKey`; it applies the mutation, runs the gate,
   prints `ok`, and states which of the two obvious mutants is strictly better and why (reverting `Append`'s
   own seam grades an arm already known to work; this one grades the arm's **domain**). **An arm exists in
   this repository because of that paragraph.** `CONTRACT` §6.5 asked for a name and got evidence.
2. **`H-b82-4` is a refusal to build what no gate grades, and it is the right refusal.** The builder found a
   live, in-scope leak on the promotion front door, and did **not** fix it — because a builder who builds what
   no gate grades is a builder whose gate learns the shape of the thing it was meant to examine. It pinned it
   two-directionally instead. That is the separation working in the direction that costs the builder
   something.
3. **`InstallAnchorKey` is on the seam because a measurement changed the answer, not because the contract
   asked.** `CONTRACT` §6.4 asked what was *decided*. The builder built a 27-page × 7-method probe and let it
   decide — and it found the leak on a page **neither of my damage sites touches**. Had it answered my
   question by reasoning, the fix would have shipped green over a leak on **every open of every keyed store**.
4. **`Close` is on the seam with its evidence stated as ABSENT**, in the code comment as well as the report —
   *"contest it as precautionary if you disagree; do not go looking for the measurement behind it, there isn't
   one."* ⭐ **A GREEN GATE OVER A PRECAUTIONARY CALL SITE IMPLIES EVIDENCE THAT DOES NOT EXIST**, and the
   builder refused to let it. I contest nothing: it is a member of P1's class and being on the seam costs a
   non-engine refusal exactly nothing.
5. **`CONTRACT` §2 P3's `censusExclusions` should stay empty, and the builder re-derived the same 7 methods
   independently rather than reading my number back to me.**
6. **Its `/v1/status` `exercised` entry states "not applicable" and says why**, instead of inventing a name to
   satisfy a checklist. That is the stub the method forbids, declined.
7. **Its §6 self-report is worth more than its §1.** Three errors named, including one — a comment rotting a
   reviewer's mutant — that it caught in its own tree-wide sweep and that `docs/04` #5 predicts. ⚠️ **And its
   third is a standing trap I have now recorded next to my own:** `git checkout -- <file>` to remove a
   positive control **reverts the whole file, fix included**; a positive control that mutates a file you have
   edited and not committed has no safe `git`-shaped undo. Commit first, or mutate a copy.

---

## §6 THE QUEUE, IN ORDER, FOR THE NEXT REVIEWER PASS

1. **`H-b82-4` — `*SealedStore.ReopenCorpus` hands over the engine's words.** Gate-first, its own unit.
   **In scope by `RULING-H1-SCOPE` (a), which names `ReopenCorpus` by name**, no adversary/key/live box, and
   it is the **promotion front door**. Ranked first because it is a *measured live leak* with a pinned
   baseline, not a proposal. ⚠️ Its unit is also the natural home for the **durable staging path between
   `ingest.sh`'s write and `ReopenCorpus`'s read**, which prover passes 111 and 112 both flag as the next
   unopened thing.
2. **`24SPILL-P46` (MED, prover 112).** The seam is a sample in the **SENTENCE** axis — `speaksForTheEngine`
   is four strings scoped by their own comment to *"sqlite's words for I WILL NOT PARSE THIS FILE"*, against a
   property that is *"the operator never reads a database engine's diagnostics"*. Three leaks measured with no
   adversary, including **the shipped `scd` binary's cold boot leaking an absolute host path**. ⚠️ **The row
   warns against simply growing `engineImageSentences`** — it is `seal_image.go`'s classification list, §3.1
   forbids forking it, and growing it would tell an operator with an intact mission that their file will not
   parse. **This subsumes `H-b82-3`** (`encoding/base64`'s words), which should be folded into it rather than
   chased separately.
3. **`H-rbk-9`** — `gates/seal-readback` cannot see a size threshold above 268 KB. ⚠️ The honest repair is a
   **larger fixture**, never a fixture-scaled constant.
4. **`24SPILL-P44`** (the acceptance evidence that bypasses its own seam) · **`24SPILL-P41`** · **`24SPILL-P42`**.

**Not mine, carried so it is not lost:** `24EXAM-P1`'s enforcement half is green (`A04` `ok`, `H-r81-1` paid
by the builder at `e8d062ca`), but its **operator** half — `git revert d3e16b22` then `--exam-clear
--dismiss` — is still the operator's call and still open.
