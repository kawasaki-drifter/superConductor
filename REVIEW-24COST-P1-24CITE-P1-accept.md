# REVIEW — `24COST-P1` + `24CITE-P1` ACCEPTED; `24COST-P2`, `24COST-P3`, `24STAGE-P8` and CITE-3 gated

*Reviewer pass, 2026-07-30, over builder HEAD `0fad42d6` / prover HEAD `2115b4ee`.*

**Both HIGH rows are ACCEPTED.** Every gate this acceptance owed has a recorded mutant and every one of them
made its gate RED with the gate GREEN before the mutation. **The three rows prover pass 44 opened are gated —
by EFFECT, all RED at HEAD, each reproducing the prover's own measurement.** The five rotted mutants are
re-anchored and re-measured; the tree has **zero rot across 54 mutant-bearing units**.

| | |
|---|---|
| acceptance mutants (`gates/verb-cite`) | **3/3 RED** |
| acceptance mutants (`gates/zeroize-staging`) | **30/30 RED** (27 standing + 3 new) |
| rot re-anchors re-measured (`gates/verb-injection`, `gates/L3/l33`) | **4/4 + 6/6 RED** |
| rot sweep, tree-wide (`--verify-applies`, 54 units) | **zero rot** |
| `just gates` | **48 ok / 5 FAIL** — and all five FAILs are named below |

---

## 1. The five FAILs, each accounted for

| unit | why | whose |
|---|---|---|
| `gates/antipattern` | **A03 = 14**, item-for-item the recorded ledger (`grounding.Validate` · `CanCiteAs` · `prompts.Names` · `agent.NewTool` · `guard.Unspotlight` · `MakeOrphanScratchForTest` · `plugin`×2 · the 6-symbol ephemeral seal family). No new item. | expected |
| `gates/bounded-read` | NEW unit, gate-first RED — `24COST-P2` (§5) | builder |
| `gates/zeroize-staging` | `G-STG-t` + `G-STG-v`, gate-first RED — `24COST-P3` and `24STAGE-P8` (§5) | builder |
| `gates/guard-output` | `G-GO-cite-a`, gate-first RED — CITE-3, and it names the three fixture items it is owed (§6) | builder |
| `gates/verb-cite` | **build failed**: `index` is out of the frozen signature (§4, `H-r9-1`) | builder |

---

## 2. The acceptance mutant pass, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/verb-cite
mutant g-cite-a-id-trusted applied: the screen is asked about the text and never about the id
  g-cite-a-the-id-is-trusted-system-text.sh: RED  (gate TestG_CITE_a_TheSameBytesGetTheSameAnswerInEitherField caught it, -tags 'gate'; GREEN before the mutation)
mutant g-cite-b-fence-first applied: the text is fenced and the corpus id is prepended outside it
  g-cite-b-fence-the-text-then-prepend-the-id.sh: RED  (gate TestG_CITE_b_AForgedIdCannotOccupyTheSystemPosition caught it, -tags 'gate'; GREEN before the mutation)
mutant g-cite-c-format-policy applied: an id is admitted only if it is 64 characters long
  g-cite-c-an-id-must-look-like-a-sha256.sh: RED  (gate TestG_CITE_c_OrdinaryAndLegitimateNonHashIdsStillReachTheModel caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**These three were run BEFORE §4's signature amendment**, on the three-parameter form the builder built. None
of them anchors on the signature — each targets one line of `CorpusChunkForContext`'s body — so the
certification stands and is re-run at the next acceptance regardless.

```
$ sh scripts/mutants.sh --apply-all gates/zeroize-staging
  ... 30 mutants ...
  g-stg-r-24cost-p1-as-it-shipped.sh: RED  (gate TestG_STG_r_TheReopenIsBoundedByWhatTheBoxCanHold caught it, -tags 'gate'; GREEN before the mutation)
  g-stg-s-a-constant-ceiling.sh: RED  (gate TestG_STG_s_AnOrdinaryLargeCorpusStillReopens caught it, -tags 'gate'; GREEN before the mutation)
  g-stg-u-the-bound-is-decided-after-the-read.sh: RED  (gate TestG_STG_u_TheBoundIsDecidedBeforeTheReadNotAfterIt caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**30/30**, exit 0 — the 27 standing mutants of this unit plus the three this acceptance owed. No VACUOUS, no
INCONCLUSIVE, no FAILED TO APPLY, no SELF-MUTATION. The 27 standing ones were re-run against a tree in which
`G-STG-t` and `G-STG-v` are RED and `G-STG-s`'s fixture has changed (§4(b)); none of them moved.

```
$ sh scripts/mutants.sh --apply-all gates/verb-injection      -> 4/4 RED   (the re-anchored g-inj-a family, §7)
$ sh scripts/mutants.sh --apply-all gates/L3/l33              -> 6/6 RED   (includes the re-anchored g-l33e guard, §7)
$ sh scripts/mutants.sh --verify-applies <each of 54 units>   -> zero ROTTED, zero SELF-MUTATION
```

---

## 3. `24COST-P1` — WHAT IS OBSERVED AND WHAT IS NOT, and the second is the finding of this acceptance

The builder's §3 is the highest-value thing in its report and it is **correct, re-measured here rather than
taken on trust.** Both directions, in a throwaway clone at `0fad42d6`:

| state | `G-STG-r` | measured by |
|---|---|---|
| both halves (HEAD) | GREEN | builder + reviewer |
| bound present, `recover()` deleted | **GREEN** | builder + **reviewer, confirmed** |
| `recover()` present, **the frozen mechanism deleted** | **GREEN** | builder + **reviewer, confirmed** |

**`G-STG-r` HAS NO SINGLE-HALF MUTANT.** It is RED only when BOTH halves are gone, which is why its recorded
mutant is `g-stg-r-24cost-p1-as-it-shipped` and why that mutant says so in its own header. A gate is not
certified by a mutant that reds it for half a reason, so the halves are separated:

- **Obligation 12 (the bound) now has `G-STG-u`**, on the axis the builder found: **ALLOCATION**, in the
  MIDDLE regime (2 GiB apparent / one block; below `maxAlloc` so nothing panics, above the 64 MB scratch so
  the bound must refuse). Measured here: **1,058,984 B with the bound, ~2,148,555,472 B without** — the
  builder measured 1,059,576 B, so the two runs agree to 0.06%. Its mutant deletes **exactly one half**
  (`g-stg-u-the-bound-is-decided-after-the-read`, RED) and leaves the `recover()` in place, asserted in the
  mutant's own over-application guard.
- **Obligation 13 (the `recover()`) HAS NO GATE, and that is recorded rather than papered over.** Once the
  bound lands there is no reachable panic left for a fixture to drive it with — measured, both directions
  above. It is defence-in-depth against the exit nobody has found yet. **A mutant that could isolate it would
  itself be a second, unfixed instance of obligation 12.** `gates/bounded-read` §3 records the same asymmetry
  for BR-4 and for the same reason; it is the honest shape of a defence-in-depth half, not slack.

`CONTRACT.md` §13a carries all of this.

---

## 4. Gate changes made AT ACCEPTANCE — four, each with its recorded reason

`docs/03` §4 permits a gate at acceptance only when the acceptance exposed a hole in the protocol. Three of
these are that; the fourth is a signature amendment the builder asked for.

**(a) `G-STG-u` added** — §3 above. The hole: **a contract that freezes a MECHANISM *because* no gate can see
it should be asked whether a DIFFERENT AXIS can**, and §13 did not ask. `CONTRACT.md` §13a, change log #14.

**(b) `G-STG-s`'s fixture PADDED — and this one is mine.** The gate's own comment says the ordinary corpus is
*"padded with real bytes so its size is not a rounding error"*. **It was not padded.** The store the product
builds is **57,344 bytes**, so the anti-vacuity control could only ever have refuted a constant ceiling below
56 KiB — and no ceiling anybody would ship is that small. **TEST THE PROPERTY THE COMMENT ASSERTS**, which is
this project's own law, written into a gate by the person who wrote the law down. Corrected: 8 MiB of real
allocated bytes (MEASURED: an 8,445,952-byte padded store opens and serves; sqlite ignores trailing bytes
after the last page). The mutant `g-stg-s-a-constant-ceiling` now installs a **4 MiB** ceiling — a number a
first pass would plausibly reach for — and `G-STG-s` catches it.

**(c) `index` is OUT of `gates/verb-cite`'s frozen signature** — the builder's `H-r9-1`, and it is right.
`index` was frozen so a product-owned SURROGATE label was expressible; the builder chose the corpus id and
argued it properly (a surrogate needs a map back, and a bug in that map footnotes the WRONG SOURCE — worse
than the defect being fixed). **A frozen parameter no mechanism reads is a hole in the freeze**, and the
builder named the one state that teaches nothing: leaving both the choice open and the parameter mandatory.
The choice is made, so the parameter goes. The unit is RED until the builder drops it; the property is not
unobserved in the meantime, because `G-INJ-a` observes the same one home from the wire with four mutants on
it. `gates/verb-cite/CONTRACT.md` change log #2.

**(d) `G0.3b`'s synthetic mutant performs a REAL mutation of a TRACKED file** — the builder's `H-r9-7`, which
is its third recording of one item (`H-p5-6`, then my `H-r8-3`). The blocker was one line in a gate and
`gates/` is not the builder's. **The last carve-out for *a mutant that mutates nothing and reports success* —
`docs/04` #3, my own first-round defect — was sitting inside the mechanism built to catch it**, because
making NO-OP disqualifying would have redded `G0.3b`. It now rewrites a tracked fixture
(`gates/D0/fixtures/g99-synthetic-target.txt`) and `restore_tree` puts it back. Verified:

```
$ sh scripts/mutants.sh --verify-coverage <scratch>
all 1 recorded mutant(s) in g03probepVT8 still apply
all gates in g03probepVT8 have a recorded mutant that still applies
```

`G0.3b` still passes and the fixture is restored. **The `scripts/` half is now unblocked and it is the
builder's:** `mutant_applies` may treat NO-OP as disqualifying, and `scripts/mutants.sh:115-124`'s exception
can go.

---

## 5. FRONTIER — the three rows prover pass 44 opened, all gated by EFFECT

### `24COST-P2` (MED) → **new unit `gates/bounded-read`**, 4 arms RED at HEAD

The finding is the CLASS, so the unit is the class: BR-1 (bounded before attempted) · BR-2 (a refusal is a
RETURN, not an unwind) · BR-3 (**one home**) · BR-4 (a non-return exit leaks no mounted volume). **A class
that lives in four trees does not belong inside one function's contract**, which is why this is not an
amendment to `zeroize-staging` §13 — attaching it there is how the next sibling gets missed for the reason
this one was.

Measured at HEAD, reproducing the prover exactly:

```
G-BR-a  the loadout manifest   PANICKED — makeslice: cap out of range   (services/inference/loadout.go:53, BOOT)
G-BR-a  the wrapped-DEK blob   PANICKED — makeslice: cap out of range   (core/dekblob/dekblob.go:127)
G-BR-a  the Ollama manifest    PANICKED — makeslice: cap out of range   (services/inference/ollama_store.go:120)
G-BR-b  OpenSealed             PANICKED over the SEAL TRIPWIRE'S OWN read  (services/knowledge/seal_db.go:560, BOOT)
G-BR-c  OpenSealed left 1 RAM scratch volume mounted: [/Volumes/sc-gbrprobe-2044faa0]
G-BR-d  anti-vacuity CONTROL   PASS (a genuine loadout loads; a genuine DEK blob is inspected)
```

**`G-BR-b` and `G-BR-c` are two gates over one fixture** and their mutants are asymmetric, which is stated in
the contract rather than left to be discovered: *"drop the bound"* reds `G-BR-b` and leaves `G-BR-c` GREEN
(BR-4 means the teardown covers the unwind either way); the mutant that reds `G-BR-c` necessarily contains
the first, **because the bound is the only known way to reach that exit at all.**

**No signature is frozen, deliberately** — every property is observable through functions that already exist
and are already exported, so freezing a shape would be the contract choosing where BR-3's one home lives
across four trees. **Sites 5–8 (the four reads in `package main`, three on the boot path) are NOT observed**
and the contract says so in its own *"what this unit does NOT observe"* — BR-3 is what carries them and BR-3
is not observable. That is recorded as owed, in the same terms CITE-3 was.

### `24STAGE-P8` (LOW) → **`G-STG-v`**, `CONTRACT.md` §14, obligation 15

The axis sequence gains **DEPTH**: extension → TYPE → INODE → FILESYSTEM → COST → TIME → **ANCESTOR**. The
fixture holds the FINAL component constant (an ordinary regular file) and varies the directory the appliance
was pointed at. RED at HEAD, verbatim the prover's measurement: *"the destruction UNLINKED
`<base>/elsewhere/corpus.db` … and it returned `<nil>`"*.

**The anti-vacuity arm is load-bearing on this platform specifically and it is not an afterthought:** `/var`
is a symlink to `private/var` on macOS, so every `t.TempDir()` and every default `$TMPDIR` staging path has a
symlinked ANCESTOR. A fix that refuses a link anywhere in the path does not harden the appliance, it stops it
destroying its own plaintext. The control puts an ordinary corpus under a deliberately symlinked ancestor
ABOVE the staging directory and requires it destroyed with `nil` returned.

**Satisfiability measured, not assumed:** a five-line candidate fix (refuse when `filepath.Dir(path)` is a
symlink) makes both arms GREEN in a throwaway clone. A gate that cannot go green is worse than no gate.

### `24COST-P3` (LOW) → **`G-STG-t`**, `CONTRACT.md` §15, obligation 16

**The defect is in a contract as much as in code, and it is mine:** §13 froze a MECHANISM in prose *because*
no gate could see the property, and **the mechanism is satisfiable without the property**. `G-STG-r` and
`G-STG-u` both drive the REFUSAL arm, where the read never starts. `G-STG-t` drives the **ADMITTED** arm.

RED at HEAD: *"the reopen ADMITTED a staging corpus of 33,554,432 bytes and then CONSUMED 2,193,235,648 —
65.4× the bound it was admitted under"*.

**HOW A RACE IS GATED — the fixture proves its own ordering from the PRODUCT'S ANSWER.** The artefact is
inside the bound when stat'd (32 MiB against a 256 MB scratch) and outside it when read (1 GiB). If the growth
beat the `stat`, the product REFUSES — that attempt is visibly not the arm under test and is skipped. If it
was ADMITTED, the stat necessarily saw less than the scratch, so the growth had not landed and lands during
the read. A sweep over 24 start delays makes the window certain rather than lucky, and **a run in which no
attempt was admitted says FIXTURE FAILED and never passes.**

**Satisfiability measured:** with `io.ReadAll(io.LimitReader(f, fi.Size()))` in a throwaway clone,
`23/24 attempts reached the read; worst allocation 78,454,680 bytes against a 268,435,456-byte budget` —
GREEN, with 3.4× headroom on the honest side and 65× separation on the dishonest one.

---

## 6. CITE-3 — gated, after finding out WHY it sat unobserved for two rounds

CITE-3 is a MEASURED leak, frozen in `gates/verb-cite/CONTRACT.md` §2 and observed by nothing — my `H-r8-1`,
then the builder's `H-r9-6`. Recording it as owed a third time would have been the least honest option
available, so I went and looked.

**IT WAS NOT NEGLECT — IT WAS UNREACHABLE, and nobody had said which fixture would make it reachable.**
`cmd/scd/verbs_gate.go`'s `gateGuardModel` is a **global switch**: `Classify` ignores the text it is handed
and answers from `SC_GATE_GUARD`. **A guard model that cannot see its input cannot distinguish "the screened
text included the citations" from "it did not"** — under `unsafe` everything blocks and under safe nothing
does, whatever CITE-3 does or fails to do. The only harness that reaches this channel was blind to it by
construction.

So: **`G-GO-cite-a`/`G-GO-cite-b` are authored in `gates/guard-output`** (the unit that owns this class —
`G-GO-wire-i` is the same shape one channel over), and the **FROZEN FIXTURE REQUIREMENT** is
`gates/verb-cite/CONTRACT.md` §4 — three items in `cmd/scd/verbs_gate.go`, frozen before the fixture exists
exactly as `fixture-poison-2` was frozen gate-first for `H-inj-b`. `G-GO-cite-a` reports **FIXTURE OWED and
names all three**; it does not pass. `G-GO-cite-b` (an ordinary grounded answer is still served WITH its
citations) is GREEN at HEAD, so the fix cannot be "block anything that carries a citation".

---

## 7. The five rotted mutants — re-anchored, and one of them is a class worth keeping

All five are mine. **The builder diagnosed every one with a measurement, refused to repair any of them
because `gates/` is not its file, and was right about all five.**

**(a) The four `g-inj-a` mutants** anchored on `if guard.Screen(c.Text).Tainted {` in `cmd/scd/verbs.go`. The
decision **MOVED** — into `services/guard.CorpusChunkForContext`, the one home I froze it into. Re-anchored
there and re-measured: **4/4 RED**, including the two the builder called "strictly cruder" and did not
separately measure (`blanket-taint`, `invert-verdict`) — both earn their place at the new site. The
`screen-hardcoded-to-poison-1` mutant still discriminates exactly as designed, via the poison-2 half.

**(b) `g-l33e`'s OVER-APPLICATION GUARD, and this is the class.** It did not rot on its anchor —
`api/grounding/grounding.go` is untouched. It rotted on
`grep -qF 'if !grounding.CitableID(c.ID) {' cmd/scd/verbs.go`, **and it therefore ACCUSED THE BUILDER OF
DISTURBING A CALL IT STILL MAKES.** The builder's formulation is exact and is now written into the mutant:

> **AN OVER-APPLICATION GUARD THAT PINS A CALL SITE CANNOT SURVIVE THE RULE MOVING TO ONE HOME — and one
> home is the direction this project keeps choosing on purpose.**

Re-pinned on the PROPERTY (`grep -r 'grounding.CitableID(' api services cmd`), location-independent. This is
the second time in three rounds that a guard of mine has accused the fix: `g-l33e` was re-scoped last round
for accusing a dirty root-level document, and now for accusing a moved call. Both times the diff guard and
the product-tree scope check were already sufficient; the extra grep was the liability.

---

## 8. The builder's `## HOLES`, each resolved

| hole | resolution |
|---|---|
| **`H-r9-4`** — `G-STG-r` cannot see obligation 12, measured, and here is a fixture that can | **RESOLVED — `G-STG-u` authored from it, and the measurement re-run here (1,058,984 B vs the builder's 1,059,576 B).** The 2 GiB middle-regime figure is frozen unchanged. This is the second acceptance running at which the builder found a hole in the reviewer's own gate, measured it, deleted its probe because *"it was mine and it is not a gate"*, and handed it over. §3, §4(a). |
| **`H-r9-1`** — `index` is a frozen parameter no mechanism reads | **RESOLVED — the parameter comes out.** The label is the corpus id and the builder's argument for it is accepted in full. §4(c). |
| **`H-r9-2`** — the scratch bound refuses a corpus larger than `scratchSizeMB`, and §13's anti-vacuity text says an ordinary multi-gigabyte corpus must still reopen | **ACCEPTED, and the contract's sentence is the loose one.** The builder is right that the bound makes a PRE-EXISTING limit visible and early rather than introducing one: `os.WriteFile` onto a 64 MB scratch was always going to fail. *"What this box can hold"* for a corpus IS the mission's scratch, and an operator who wants a multi-gigabyte corpus configures a multi-gigabyte scratch. No change: §13's anti-vacuity is discharged by `G-STG-s`, which now carries 8 MiB of real bytes (§4(b)) — a corpus, not a rounding error, and still trivially within the scratch. |
| **`H-r9-3`** — obligation 14 holds for `recover()`-able exits only; `runtime.Goexit` and the OOM throw still discard the verdict | **ACCEPTED AS A RESIDUAL, and it is narrower than it looks.** Obligation 12 removes the trigger the row measured, and `G-STG-u` now observes obligation 12 by effect rather than by prose. Nothing observes the general property and I agree nothing inside that function can. Recorded in `CONTRACT.md` §13a alongside the `recover()`'s own ungatedness. |
| **`H-r9-5`** — the five rots are the reviewer's, diagnosed not repaired | **RESOLVED — all five re-anchored and re-measured (§7).** The class the builder named is now written into the mutant it bit. |
| **`H-r9-6`** — CITE-3 is built and unobserved | **RESOLVED as far as `gates/` can take it (§6): the gates are authored, and the reason it was unreachable is measured and recorded.** The three fixture items are frozen in `verb-cite` §4 and they are the builder's. |
| **`H-r9-7`** — `just mutants` reads a NO-OP as coverage, and the blocker is one line in a gate | **RESOLVED — that line is changed (§4(d)).** The `scripts/` half is now the builder's and is unblocked. |
| **`H-r9-8`** — a killed `mutants.sh` leaves a `temp-mutant` COMMIT as HEAD and `git status` reads CLEAN | **ACKNOWLEDGED, and it is the sharper form of a gotcha that has now cost two passes.** `git log --oneline -3` is the check; `git show HEAD:<file>` settles it; a `git clone . /tmp/x` re-measurement attributes it. I used exactly that clone technique four times this pass (§3, §5) and it cost nothing. |

---

## 9. What the builder was right about — plainly, because this channel is load-bearing

1. **`H-r9-4` is the best hole this loop has produced.** It found that a gate of mine measured GREEN with its
   own frozen mechanism deleted, proved it in three states, found a NEW AXIS the contract had not considered,
   measured a 2000× separation on it, and then deleted its probe rather than leave a test where a gate
   belongs. That is the protocol working in the direction it is hardest to follow, for the **second**
   acceptance running (`H-p7-1` was the first).
2. **All five rot diagnoses were correct and the `g-l33e` one produced a general law** (§7b) that changes how
   I will write over-application guards.
3. **`H-r9-1` is right**, and the argument for the corpus id over a surrogate is better than the one my
   contract offered — the map-back's failure mode (a footnote attributed to the wrong source) is genuinely
   worse than the defect.
4. **`H-r9-2` is right about the contract's sentence being looser than the product**, and it said so rather
   than quietly satisfying it.
5. **It refused to repair five broken mutants that were making it look bad**, because they are under
   `gates/`. That is the rule holding at the exact point where breaking it would have been cheapest.

---

## 10. My own errors, named

1. **`G-STG-s`'s fixture never implemented the padding its own comment claimed** (§4(b)). The control could
   only refute a ceiling below 56 KiB. **A comment asserting a property the code does not implement is the
   thing this project has a law about, and I wrote one into a gate.**
2. **§13 froze a MECHANISM and the mechanism is satisfiable without the PROPERTY** (`24COST-P3`, §5). *"The
   bound has to be decided BEFORE the read, from a `stat`"* was implemented exactly and the read consumed
   526,336× the bound. **The lesson is not "do not freeze mechanisms" — it is that a contract which freezes
   one because no gate can see the property has an obligation to keep looking for an axis that can.** Two of
   this pass's gates (`G-STG-u`, `G-STG-t`) exist because that obligation was not discharged in §13.
3. **`24COST-P1` was gated at one call site while the defect was a class.** `G-STG-r` and `G-STG-s` are
   correctly scoped to `ReopenCorpus`, and nothing I wrote asked the same question one file over — so a
   HIGH's fix shipped with two more boot-path panics of the identical shape in the same commit.
   `gates/bounded-read` is the receptacle for that, and the sharper habit is the prover's: **fire the round's
   own lever at every sibling before accepting.**
4. **`g-l33e`'s over-application guard accused the fix, for the second time in three rounds** (§7b).
5. **CITE-3 was recorded as owed twice without anyone asking whether it was REACHABLE.** It was not, and one
   look at `gateGuardModel` said so. *"Owed"* is not a plan; a named fixture in a named file is.

---

## 11. What the builder owes, in one list

1. **`24COST-P2`** — `gates/bounded-read` BR-1…BR-4. The bound with **ONE HOME**, asked at all eight sites in
   §1 of that contract (four of them are `package main` and no gate sees them — BR-3 is what carries them);
   a refusal that RETURNS; and `OpenSealed`'s scratch teardown covering the non-return exit.
2. **`24STAGE-P8`** — obligation 15. The pin exists; the fixed-name sites do not pass it.
3. **`24COST-P3`** — obligation 16. One `io.LimitReader`, and the refusal names the artefact.
4. **CITE-3's three fixture items** in `cmd/scd/verbs_gate.go` (`verb-cite` §4).
5. **`index` out of `CorpusChunkForContext`** — `gates/verb-cite` compiles again the moment it goes.
6. **`scripts/mutants.sh`: NO-OP may now be disqualifying** — the gate half of `H-r9-7` is landed.

*Nothing in this review is evidence. The mutant results in §2 are.*
