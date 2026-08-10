# REVIEW — `gates/engine-words-seam` AUTHORED, GATE FIRST (r81, 2026-08-10)

**Phase C.** `gates/seal-readback` was accepted at r80 (nine mutants, 9/9 RED, `dd881730`) and no unit is
mid-build. The work taken is the head of the reviewer queue published at `REVIEW-seal-readback-accept.md` §5
and carried in `OPEN-FINDINGS`: **`24SPILL-P43` (MED, `OPEN · REVIEWER` — gate first; then BUILDER)**.

**Verdict: a new unit is authored, gate first, before the fix — three arms, two RED at HEAD for the finding's
own reason, one GREEN and required to stay green. Nothing is accepted; `mutants/` is correctly empty.**

---

## §1 What I did

| | |
|---|---|
| unit authored | **`gates/engine-words-seam`** — `CONTRACT.md` (§1–§8) + `g_ews_engine_words_seam_test.go` |
| arms | **3** — `G-EWS-a` (2 sub-arms), `G-EWS-b`, `G-EWS-c` |
| state at HEAD | **`G-EWS-a` RED at both sites · `G-EWS-c` RED · `G-EWS-b` GREEN** (the half that must stay green) |
| positive controls run on my own machinery | **3 of 3 fired** (§3) |
| mutants written | **none, and that is correct** — a mutant patches an implementation and the fix does not exist yet (`gates/README`) |
| product code written | **none.** The reviewer is the exam. |
| frozen contract widened | **none** — §2 explains why this is a new unit and not an arm bolted onto `gates/seal-readback` |

### The run, verbatim

```
$ go test -tags gate -count=1 ./gates/engine-words-seam/
--- FAIL: TestGEwsA_NoEntryPointHandsTheOperatorTheEnginesSentence (0.04s)
    G-EWS-a (the-record-anchor-page) FAILED (24SPILL-P43 (P-a), docs/00 §5): THE OPERATOR IS HANDED THE ENGINE'S OWN SENTENCE.
      entry point: the record's own WRITER (Store.Append)
      damage at:   the page `record_anchor` lives on (rewritten by EVERY Append)
      contains:    "database disk image is malformed"
      message:     knowledge: refusing to append "ews-rec-61" to the record: record anchor read: database disk image is malformed (11)
    G-EWS-a (the-record-tail-page) FAILED (24SPILL-P43 (P-a), docs/00 §5): THE OPERATOR IS HANDED THE ENGINE'S OWN SENTENCE.
      entry point: the record's own WRITER (Store.Append)
      damage at:   the `record` table's TAIL page (inserted into by EVERY Append)
      contains:    "database disk image is malformed"
      message:     knowledge: refusing to append "ews-rec-61" to the record: record tail: database disk image is malformed (11)
--- FAIL: TestGEwsC_TheWriterIsOnTheSeamThroughTheProductsOwnSealedRoute (6.64s)
    G-EWS-c FAILED (24SPILL-P43 (P-a), docs/00 §5): THROUGH THE PRODUCT'S OWN SEALED ROUTE, THE RECORD'S WRITER
    HANDS THE OPERATOR THE ENGINE'S OWN SENTENCE.
      message:  knowledge: refusing to append "ews-rec-63" to the record: record anchor read: database disk image is malformed (11)
FAIL	superconductor/gates/engine-words-seam	6.919s

$ go test -tags gate -count=1 -run TestGEwsB_ -v ./gates/engine-words-seam/
    G-EWS-b PASS: the tamper verdict still satisfies errors.Is(ErrRecordUnattested), and three different
    refusals came back as three different sentences.
--- PASS: TestGEwsB_TheApplianceStillSpeaksItsOwnVerdicts (0.02s)
```

⭐ **The two RED messages are prover pass 110's two measured sentences, reproduced from a fixture that had
never seen them** — `record anchor read:` and `record tail:`, the two reads `24SPILL-P43` names at
`record_chain.go:486` and `:334`.

---

## §2 The four decisions, recorded so they can be contested

**(i) A NEW UNIT, NOT AN ARM ON `gates/seal-readback`.** That unit is frozen and accepted; its `§2 P4` is
written over *"whichever **reader** found it"* and `G-RBK-d` drives five readers. Widening a frozen
contract's wording to swallow a new finding is how an accepted unit's mutants go vacuous — the decision that
unit itself recorded against `gates/seal-image` at its change-log 1 (i), taken here against it for the same
reason. The complement is stated in a new contract; the original is untouched.

**(ii) ⭐ THE ENTRY-POINT SET IS REFLECTED OVER, NOT LISTED BY HAND (`G-EWS-a`, §2 P3).** `24SPILL-P43`'s law
is *a seam is a class of call sites and a hand-written list is a sample of it* — so a gate that hand-lists the
class **reproduces the defect it was written for**. The arm reflects over `*knowledge.Store`'s exported method
set (7 today) and fails on any method that is neither driven nor in a declared, reasoned `censusExclusions`
entry. **The cost is deliberate and stated: adding an exported method to `Store` reds this arm until someone
decides which it is.** This is the same shape as the hole `gates/seal-readback` measured about itself at
acceptance (with `corpusExtent` off the seam entirely, **all four arms stayed GREEN**) — and it is the one
mechanism in this unit that would have caught that.

**(iii) ⭐ THE PAYLOAD SEARCH'S DISCRIMINATOR IS RAW SQLITE, AND IT CARRIES AN EXCLUSION CLAUSE (§4).** Two
traps, both closed by construction:

- **A search qualifying on *"the product leaked"* would find no payload the day the fix lands, and the arm
  would pass VACUOUSLY.** So a page qualifies on *the engine refuses this specific read* — a fact independent
  of every line the builder will write.
- **Without an exclusion clause, one page can satisfy both sites and the "sweep" is one cell driven twice** —
  `24SPILL-P43`'s own defect, reproduced inside the gate written for it. So a page qualifies for a site only
  when that site's read refuses **and the other site's read still answers**. **Measured, not argued:** the
  anchor site landed on **page 5 of 34**, the tail site on **page 34 of 34**, each with the other probe
  answering. That is what makes `P-c` — *"a gate that merely adds `Append` to `G-RBK-d`'s five messages over
  the existing single payload passes without fixing anything"* — actually satisfied.

**(iv) ⚠️ `P5` IS ASSERTED AS DISTINCTNESS, NOT AS A SUBSTRING.** The failure mode `engine_words.go` names for
itself is the **blanket** — a seam that replaces every error with one paragraph answers `docs/00` §5 by making
the box unable to say anything at all. A gate asserting *"the text still contains `refusing invalid
envelope`"* would pin the fix's own wording (`docs/04` #3) and rot on the next rephrase. A blanket is
observable as **collapse**, so the arm requires three different refusals to stay three different sentences.

---

## §3 The half I am worst at: positive controls on my own machinery

**Two of three gates in one review round were the reviewer's own, went green, and were wrong.** So every
mechanism in this unit that could pass by doing nothing was made to fail on purpose, and the failure was read.

| control | what I broke | result |
|---|---|---|
| **P3, the census** | dropped `Query`'s method name from the driven set | **FIRED** — *"THE CENSUS IS A SAMPLE AGAIN … `*knowledge.Store` exports 7 method(s); these are driven by no arm: `Query`"* |
| **P5, the blanket** | forced `Query`'s bound refusal to render as `Append`'s invalid-envelope sentence | **FIRED** — *"THE SEAM HAS BECOME A BLANKET … now return the SAME sentence"* |
| **P4, the sentinel** | replaced the tamper verdict with a seam-shaped error carrying no `Unwrap` | **FIRED** — *"APPEND'S TAMPER VERDICT NO LONGER CARRIES `ErrRecordUnattested`"* |

All three were applied to a copy, measured, and reverted; `git status` is clean of them. **`G-EWS-b` is GREEN
at HEAD and that is its correct starting state** — it exists to red the two cheapest fixes for `G-EWS-a`
(wrap-not-replace loses nothing, so it reds `G-EWS-a`; replace-without-`Unwrap` and replace-everything both
red `G-EWS-b`), and a half that is green from the start is worth nothing until it has been shown to fire.

**The remaining vacuity guards in `G-EWS-a`, stated rather than measured:** `refused == 0` fails the arm, and
`appendErr == nil` fails it *as a product failure* (§3.4 — an `Append` that **proceeds** over an unreadable
anchor mints an anchor over rows nothing attests, `24REC-P6`, which is strictly worse than the leak). Neither
can be provoked without writing product code, which I may not do. They are named here so the builder can red
them deliberately at acceptance — that is one of the two owed mutants (§6.5 of the contract).

---

## §4 The builder's `## HOLES`

**There is no unresolved builder `REPORT-*.md` in front of me.** `REPORT-seal-readback-builder.md`'s three
hand-backs were resolved at r80 (`g-img-b` VACUOUS, `g-abs-d` ROTTED, `G-RBK-b`'s foreign-index sub-arm), and
the only report since is `REPORT-EXAM-RESIDUE-g-rbk-b-2026-08-10.md`, which is an **attended operator-delegate
incident record**, not a build. Its one open item is `24EXAM-P1`'s enforcement half — see §5, which is where
this pass's second finding is.

**And the builder was right, again, and it is load-bearing to say so.** This unit's fixture stands on two
traps the **builder's own dry pass** measured before any gate in this family existed
(`REPORT-frontier-dry-builder-72147b87` §3.2): *the page must be searched for, not guessed* — the first
non-empty leaf gives an image that still reads out perfectly — and 🚨 *the harm oracle is a full row read and
never a `count(*)`*, because `SELECT count(*) FROM record` over the corrupt image returns `<nil>` **and the
right number**, answered off an index that never touches the damaged leaf. Both are credited in `CONTRACT` §4
rather than rediscovered, and the tail probe reads `row_hash` for exactly that reason.

---

## §5 A HOLE I found while running the tree-wide exam — `H-r81-1`, and it is not in my lane to fix

**`gates/antipattern` `A04` IS RED AT HEAD, AND IT WENT RED TWO COMMITS AGO.**

```
--- FAIL: TestA04_NoFakeControls
    A04 FAILED — fake control(s) at [scripts/git-hooks/pre-commit:19 scripts/git-hooks/pre-commit:20].
    docs/03-METHOD.md: no fake controls, no `|| true`. A red gate is a hard stop.
```

**Measured, not inferred:** re-run with my own work stashed — still RED. `git show d7ad28be:scripts/git-hooks/
pre-commit` → *"exists on disk, but not in `d7ad28be`"*. **The file is introduced by `7e7d600e`,
`24EXAM-P1`'s enforcement half.** So the control that was built to make the residue check *run rather than be
remembered* **landed without anyone running the tree-wide exam over it**, which is the same shape as the
incident it was written for.

**And A04 is substantively right here, not merely pedantic.** Lines 19–20 are

```sh
root="$(git rev-parse --show-toplevel 2>/dev/null)" || exit 0
[ -f "${root}/scripts/mutants.sh" ] || exit 0
```

— two **silent** fail-open paths, in a guard whose entire job is to refuse. The hook's own header documents a
*deliberate* fail-open at `rc != 0`, and that one is **loud**: it prints what happened and says to inspect the
repository (`:40`–`:44`). These two say nothing. ⚠️ **A control that permits the act silently exactly when its
detector is absent is `24EXAM-P4`'s recorded shape** — *"a lane control that fails OPEN exactly when the
repository is already damaged, i.e. when enforcement matters most"* — arriving in the file written to close
`24EXAM-P1`. The cheapest honest repair is the one the same file already knows: fail open if you must, but
**say so on stderr**, as `:40` does.

**I am not fixing it.** `scripts/` is product/machinery and the reviewer never writes it (§6 of the method).
Recorded here as `H-r81-1` for the **BUILDER/OPERATOR** lane, with the measurement attached so it does not
need re-deriving. **`24EXAM-P1`'s enforcement half should not be reported closed while the gate over it is
red.**

---

## §6 My own errors, named

1. **`probeImage` originally scanned every site's probe into a 3-column shape and then re-ran the tail probe
   over the result** — a copy-paste that would have made a fixture's own arity mistake indistinguishable from
   the engine's refusal, in the one function whose whole job is to tell those apart. Caught before the first
   run, fixed by `site.probeColumns()`, and the comment on it says why the values are never looked at.
2. **I nearly gave `G-EWS-c` a live-handle verdict** — plant on the live scratch, then ask the *already open*
   handle. A `pwrite` behind an open sqlite connection's page cache is not a defined observation, and the arm
   would have been flaky rather than wrong, which is worse. The verdict is taken on the **next boot**, where
   the reader is a fresh connection; the limit is named in `CONTRACT` §5 rather than left to be discovered.
3. **`gates/engine-words-seam` deliberately does NOT close `Store.Query`'s `illegal base64 data at input byte
   408`** — `encoding/base64`'s words, measured by prover pass 110 and *deliberately left unfiled for the
   reviewer to scope*. I am scoping it **out**: `docs/00` §5 is about a terminal, the four
   `engineImageSentences` are the list the product itself chose as the thing it will not say, and widening
   this unit to *"any dependency's words"* makes `P5`'s distinctness half unsatisfiable by construction. **It
   wants its own row and I cannot write one** (`OPEN-FINDINGS` is Dave's). Recorded in `CONTRACT` §5 so the
   decision is contestable rather than silent.

---

## §7 The reviewer queue after this pass

1. **`H-rbk-9`** — `gates/seal-readback` cannot see a size threshold above 268 KB. ⚠️ **The honest repair is a
   LARGER FIXTURE, never a fixture-scaled constant.**
2. **`24SPILL-P41`** — the `-P39` fix installs a third `.tmp-*` creator into a class with **zero reapers**.
3. **`24SPILL-P42`** — `gates/seal-space` §2 P3 is implemented on one arm of a switch that branches on *"did
   the READ succeed"*.
4. **`24SPILL-P44`** (new, prover 111) — the §6.1 coverage census calls the detectors directly and never
   `parseCertify`, so `130/130` describes the **detectors**, not the **certification**. ⚠️ Its own `P-c`
   warns the fix must be behavioural, not a `≥1 caller` grep (`docs/04` #5).
5. **`24SPILL-P45`** (new, LOW) — `ReopenCorpus`'s *"refusing to reopen onto nothing"* tests byte length.

**Not queued and not mine: `H-r81-1` above** (BUILDER/OPERATOR), and `24EXAM-P1`'s enforcement half, which it
is about.
