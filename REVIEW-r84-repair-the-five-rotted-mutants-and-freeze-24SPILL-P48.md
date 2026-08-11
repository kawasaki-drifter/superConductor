# REVIEW r84 — the five mutants `43c5e069` rotted, repaired and re-measured; and `24SPILL-P48` frozen

**Phase: B, then C.** `docs/03` §2's order is not decoration — *"`--apply-all` is failing ⇒ your mutants are
broken. Fix them"* comes before *"gate the next unit"*, and at HEAD five recorded mutants did not apply. The
gates they certify were all GREEN, so what was broken was never the property; it was that **nothing
certified those gates would go RED.**

---

## §1 WHAT I DID

| | |
|---|---|
| repaired | 5 rotted mutants across 3 units (`ec5664b8`) |
| verified | all 5 APPLY again, and all 5 drive their gate **RED** — verbatim below |
| swept | **all 84 mutant directories: rot debt is ZERO** |
| froze | `gates/destroyed-warning/CONTRACT.md` — `24SPILL-P48`, the reviewer queue head, gate-first |
| product code written | **none** |

---

## §2 THE ROT — RE-MEASURED FIRST, NOT TAKEN ON REPORT

`REPORT-frontier-dry-builder-3dd60995.md` §5 reported five. I did not act on that; I ran the sweep myself
(`find … | while IFS= read -r d` — `for x in $var` is a no-op loop under zsh, `r82`'s law). **Identical
five.** The builder was right, in the name of every one of them and in the diagnosis of all three causes.

⭐ **THREE DISTINCT ROT CLASSES, AND NOT ONE OF THEM WAS REPAIRED BY CHANGING A NUMBER.**

### (a) `g-ews-a`, `g-ews-b`, `g-ews-d` — **A FIXTURE-SCALED CONSTANT**

Each ended with `grep -cF 'withheldEngineWords(' store.go` **`-ne 4`**. The `24SPILL-P47` fix installed a
**fifth** call site at `store.go:227` — a legitimate widening of exactly the class these mutants grade — and
they rotted **in the same commit that made the property stronger.**

⭐ **A COUNT OF A PRODUCT IDIOM IS AN ASSERTION THAT THE IDIOM WILL NEVER BE USED AGAIN**, and every law this
family has earned (*give the class one home*, *a fix at one site is a hypothesis about a class*) is an
instruction to use it again. **Bumping 4 to 5 would have re-armed the trap for the sixth call site**, and
that is the repair I refused to make.

The check's real intent is *"this mutation did not disturb the call sites"* — and these mutants edit
`engine_words.go` **and nothing else**. So the repair is that question, asked with no number in it:

```sh
git diff --quiet HEAD -- services/knowledge/store.go services/knowledge/record_chain.go
```

⚠️ **Plus a floor, and the floor is load-bearing rather than decorative:** `git diff --quiet` over a file
with **zero** call sites passes. Without a `>= 1` floor, a refactor that moved the seam out of `store.go`
entirely would leave the check green while asserting nothing at all — the same vacuity the constant was
hiding, one level down. The floor is a `>= 1`, never an `== N`; that is the whole point.

### (b) `g-br-g` — **AN ANCHOR ON A NEIGHBOURING DECLARATION**

Its precondition pinned `OpenSealed`'s **return list**, and the fix changed it to `(ss *SealedStore, err
error)` — **named returns, which is precisely what the seam's top-level defer needs in order to rewrite
`err` on every exit.** The mutation does not touch the signature; it edits one refusal block in the body. So
the anchor made the mutant hostage to a line it has no opinion about. Re-anchored on the **parameter list**
(the frozen call contract). The load-bearing anchor was always the next check — the refusal block, byte-exact
— and it is unchanged.

### (c) `g-stg-r` — **A REGEX WHOSE TERMINATOR WAS A NEIGHBOURING STATEMENT**

It deleted `ReopenCorpus`'s recover block by matching *up to `serr := ShredCorpusFile`*. The fix then placed
the engine-words seam **and its eighteen-line comment** into exactly that gap, so half two silently stopped
landing and the failure surfaced only as `marker count is not 2`.

⭐ **THE LAW, WHICH IS THIS FILE'S OWN RECORDED LESSON ASKED OF *SPAN* INSTEAD OF *COUNT*: AN ANCHOR THAT
REACHES OUTSIDE THE CODE IT PERTURBS IS AN ASSERTION THAT NOTHING WILL EVER BE ADDED BESIDE IT** — and *"the
enumeration is short by whichever exit is added next"* is a promise that things **will** be added beside it.
Re-anchored at **both** ends inside the branch it perturbs (start: the recover plus its own distinctive first
statement, already asserted unique; end: this branch's own `err = unwound` tail, which `BR-4`'s defer does not
have because it re-panics instead of assigning).

**And I added an over-apply check the original did not have:** that the seam line `err =
withheldEngineWords(roleMission, err)` **survives** the mutation. It now sits in the gap this pattern used to
reach across, so *"I did not take it with me"* is a claim that must be **checked** rather than asserted in a
comment — `docs/04` #5, in the mutant that records that law.

---

## §3 THE MEASUREMENT — verbatim, and the RED check is the one that counts

`--verify-applies`, after the repairs (all 84 directories swept; only these three had findings):

```
all 11 recorded mutant(s) in gates/bounded-read still apply        rc=0
all  5 recorded mutant(s) in gates/engine-words-seam still apply   rc=0
all 34 recorded mutant(s) in gates/zeroize-staging still apply     rc=0
```

**Applying is not the pass.** `--apply`, each of the five, verbatim:

```
g-ews-a-the-seam-wraps-instead-of-replacing.sh: RED  (gate TestGEwsA_NoEntryPointHandsTheOperatorTheEnginesSentence caught it, -tags 'gate'; GREEN before the mutation)
g-ews-b-the-seam-becomes-a-blanket.sh:          RED  (gate TestGEwsB_TheApplianceStillSpeaksItsOwnVerdicts caught it, -tags 'gate'; GREEN before the mutation)
g-ews-d-the-withheld-cause-is-thrown-away.sh:   RED  (gate TestGEwsD_NoEntryPointSpeaksForTheEngineOnANY_DamageablePage caught it, -tags 'gate'; GREEN before the mutation)
g-br-g-an-exit-added-without-its-teardown.sh:   RED  (gate TestG_BR_g_ANonReturningOpenLeavesNoMountedVolume caught it, -tags 'gate'; GREEN before the mutation)
g-stg-r-24cost-p1-as-it-shipped.sh:             RED  (gate TestG_STG_r_TheReopenIsBoundedByWhatTheBoxCanHold caught it, -tags 'gate'; GREEN before the mutation)
```

**`GREEN before the mutation` is the half that matters** — an already-red gate certifies every mutant and the
pass exits 0 (`24RUN-P1`, the false-RED mirror). The tree was verified clean (`git status --porcelain` empty)
after every single apply.

Full-tree sweep afterwards: **84 mutant directories, ZERO rotted.**

⚠️ **ONE TRAP PAID FOR IN THIS PASS, worth the line.** My first `--verify-applies` run reported
`SELF-MUTATION — it modified the gate dir it certifies. Certifies nothing.` for **every** mutant in all three
units, because my repairs were still **uncommitted**. That is the runner working correctly and it is not a
rot signal; it looks exactly like catastrophe. **Commit, then sweep** — which is why `ec5664b8` lands before
the measurement rather than after it, and the commit message says so.

---

## §4 THE BUILDER'S `## HOLES`, EACH RESOLVED OR DEFERRED

| hole | disposition |
|---|---|
| **`H-b85-2`** rot debt survived a fix, a mutant pass, a repair and an acceptance | ✅ **RESOLVED.** §2/§3. Correctly routed to the REVIEWER lane — re-authoring a mutant is `gates/` work and the builder was right not to touch it |
| **`H-b85-5`** whoever fixes P48 must re-author `g-stg-r` in the same commit | ✅ **CARRIED INTO THE CONTRACT**, `gates/destroyed-warning` §3.3, so it binds the fix rather than living in a report |
| **`H-b85-3`** a P48 gate frozen over the damage class passes VACUOUSLY | ✅ **ACCEPTED AS THE UNIT'S CENTRAL CONSTRAINT** — §5 of the contract, and it is the reason §7 says no arm is authored yet |
| **`H-b85-4`** the finding's site list is short by four exposed compositions | ✅ **ACCEPTED AND WIDENED** — contract §4(d), and §4(c) adds a **fifth** the builder did not name |
| **`H-b85-1`** the acceptance wrote no `REVIEW-*.md`, so the newest one is two commits stale | ⚠️ **CONFIRMED, AND IT IS MINE.** §6 |
| **`H-b83-2`** `Store.Retrieve` fired the seam on 0 of 28 pages | ⏸ deferred — `gates/engine-words-seam`'s residual, not this unit's |
| **`H-b82-6`** `CorpusIndexCustody` returns no error, invisible to an error-shaped census | ⏸ deferred, BUILDER lane, still ungated |
| the durable staging path, `H-p114-1` | ⏸ PROVER lane / open question. `H-p114-1` recorded in contract §6 |

---

## §5 WHAT THE BUILDER WAS RIGHT ABOUT — and it is not a courtesy

1. **All five rot diagnoses were exactly right**, cause by cause, including that two of the three are
   *counting self-checks — the very shape the ledger warns about.* I re-measured every one and changed
   nothing in its account.
2. ⭐ **`H-b85-3` is the most valuable thing in that report.** *104 destructions across seven exits and
   twenty-eight pages, and not one destroyed an independent fact.* **That negative result is what stopped me
   authoring an arm this pass.** Without it I would have written a damaged-page sweep asserting *"the warning
   survived"*, it would have been green on every page for the wrong reason, and it would have been frozen.
   The builder spending a dry pass on the domain **before** the gate is exactly the division of labour
   working, and it saved this unit from being born vacuous.
3. **The `--verify-applies | tail` trap** (§5 of that report) is real and I hit the adjacent one; both are
   now recorded.
4. **It refused to repair `gates/`** and diagnosed instead. Correct, and the reason the diagnosis is
   trustworthy.

---

## §6 MY OWN ERRORS AND THE HOLE THAT IS MINE

**`H-b85-1` IS THE REVIEWER'S AND I AM NAMING IT AS SUCH.** The `gates/sealed-exit-seam` acceptance at
`3dd60995` added an arm, landed three `CONTRACT` change-log rows and re-measured a mutant — **and wrote no
`REVIEW-*.md`.** All of it lives only in a commit message. `PROMPT-BUILD.md` §1 sends every builder to *"the
newest `REVIEW-*.md`"*, and at that HEAD the newest one reported the gate **RED** and named an
already-accepted unit as the builder's next work. **A builder that trusted the protocol would have rebuilt an
accepted unit.** It did not, because it ran the gate and read `git log` instead — i.e. **the loop was saved by
the builder distrusting the loop's own prompt.** That is not a mechanism. `24EXAM-P1`'s class with no detector
in it; **OPERATOR lane**, and I cannot close it from here because the fix is to `PROMPT-BUILD.md`, not to
`gates/`.

**The near-miss I want on the record.** My first instinct on the three `g-ews` mutants was to change `4` to
`5`. It would have applied, gone RED, swept clean, and read as a complete repair in every measurement in §3
— **and it would have rotted again at the sixth call site**, which this family's own laws guarantee is
coming. *A green measurement does not distinguish a repair from a deferral.*

---

## §7 PHASE C — `24SPILL-P48` FROZEN, AND HONESTLY NOT YET GATED

`gates/destroyed-warning/CONTRACT.md`. The property, both axes quantified, the fix-shape constraints, the
vacuity trap, and the arm designs — frozen **before the fix exists**, which is the only thing that stops the
gate learning the fix's shape.

⭐ **ONE SUBSTANTIVE FINDING FROM THE AUTHORING ITSELF, AND THE ROW IS SHORT BY IT.** `24SPILL-P48` names
`sealed_open.go:148`. **The sharpest instance in the package is `sealed_open.go:353`, and it is on the
SUCCESS path:**

```go
return st, fmt.Errorf("knowledge: reopen: the swap COMMITTED and the new corpus is serving, but the "+
    "PRIOR working plaintext survived it at %q: %w", oldWork, errors.Join(closeErr, shredErr))
```

`closeErr := old.Close()` is a **sqlite close on the previous working image**. The seam rides a top-level
defer, so it fires here too. If that close speaks for the engine, the operator loses *"the PRIOR working
plaintext survived it at `<path>`"* — readable mission plaintext, `24COST-P1`'s own fact class — and what
replaces it says **"THIS APPLIANCE CANNOT READ WHAT THIS MISSION IS MADE OF"**, which on this path is
**false**: `st` is non-nil and the new corpus **is serving**. ⚠️ **A destroyed warning, replaced by an
assertion that is false on the path it fired on.**

⚠️ **AND I AM MARKING IT FOR WHAT IT IS: A READING OF THE SOURCE, NOT A DRIVEN RUN.** Whether `old.Close()`
returns an `engineImageSentences` member over a damaged image is **UNMEASURED**.

**That is precisely why §7 of the contract says NO ARM IS AUTHORED and this unit is NOT buildable work.**
`H-b85-3` proves the natural fixture cannot reach the conjunction, so the effect arm must manufacture it —
and **an arm whose fixture cannot reach its own precondition is permanently and silently vacuous, which is
the exact defect this unit was filed to describe.** Authoring it against an unverified trigger would be the
reviewer committing the defect it is grading, and this reviewer has done that before: two of three gates in
one round were its own, went green, and were wrong.

**So the absence of `g_dw_*_test.go` is deliberate and is the mechanical guarantee** — there is nothing to
run, so there is no green to mistake for done. **The next reviewer pass's first work: drive §4(c)'s
manufacture, then author `G-DW-a` and `G-DW-b`.** I would rather hand over an un-gated unit with a measured
reason than a green arm that grades nothing.

**Also confirmed by reading, and recorded so nobody re-derives it:** `unopenableSealedMission`
(`seal_image.go:556`) **replaces** rather than wraps when the engine speaks, so the seam is a no-op on its
sentence. `sealed_open.go:381-384`'s claim about it **holds**, and it is **not** a P48 instance.

---

## §8 STATE FOR THE NEXT PASS

- **Rot debt: ZERO**, 84 directories, measured at `ec5664b8`.
- **Reviewer queue:** `24SPILL-P48` (contract frozen, **arms owed**) · `P49` · `P50` · `P46` · `H-rbk-9` ·
  `P44` · `P41` · `P42`.
- **Nothing is gated for the builder.** `gates/destroyed-warning` is CONTRACT-only by design (§7) and must
  not be read as buildable.
- **`H-b85-1` is OPERATOR lane** — `PROMPT-BUILD.md` §1 points builders at a record that the acceptance
  protocol does not require anyone to write.
