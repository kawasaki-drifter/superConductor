# REVIEW r74 — accept `gates/corpus-address`; repair `g-inv-e`; and the hole the mutant pass found

**HEAD at start:** `3abec309` (prover pass 104). **Phase:** ACCEPTANCE (§2 A) — `gates/corpus-address` 4/4
green, `mutants/` empty. **Result:** the unit is **DONE at 5 arms and 5/5 RED**, and the rot debt is back to
zero.

**The one-line version:** ⭐ **THE MUTANT PASS FOUND A FIX THAT IS 4/4 GREEN OVER THE FROZEN ARMS AND
REOPENS `24SPILL-P32`.** The contract owed three mutants; writing them turned up a fifth, and that fifth is
the round.

---

## §1 What I did

| | |
|---|---|
| `gates/corpus-address/mutants/` | **five** mutants + `.gate` files, from nothing |
| `gates/corpus-address/g_adr_names_test.go` | **`G-ADR-e`** — added at acceptance, recorded as a deviation |
| `gates/corpus-address/CONTRACT.md` | change-log rows **#2** (`H-b76-3`) and **#3** (`G-ADR-e`); §5 gains the `G-ADR-c` admission |
| `gates/corpus-inventory/mutants/g-inv-e-*.sh` | **repaired** — rotted by anchor when `24SPILL-P34` deleted `safeIdentifier(o.name)` |
| product code | **none**, as always |

`g_adr_address_test.go` is **byte-identical**. `git diff 3abec309..HEAD --stat` touches only `gates/` and
this file.

### The pass, verbatim

```
sh scripts/mutants.sh --apply-all gates/corpus-address
  g-adr-a-what-it-cannot-spell-is-reported-and-left-standing.sh: RED  (gate TestGAdrA_TheSameActUnderANameTheRemedyCannotSpell caught it, -tags 'gate'; GREEN before the mutation)
  g-adr-b-the-name-is-interpolated-unescaped.sh: RED  (gate TestGAdrB_ANameIsAddressedNeverExecuted caught it, -tags 'gate'; GREEN before the mutation)
  g-adr-b-the-whitelist-is-widened-just-far-enough-for-a-hyphen.sh: RED  (gate TestGAdrB_ANameIsAddressedNeverExecuted caught it, -tags 'gate'; GREEN before the mutation)
  g-adr-d-what-it-cannot-spell-is-destroyed.sh: RED  (gate TestGAdrD_AnObjectOutOfTheRemovableClassIsLeftStandingWhateverItIsCalled caught it, -tags 'gate'; GREEN before the mutation)
  g-adr-e-only-the-delimiter-is-a-boundary.sh: RED  (gate TestGAdrE_TheOutcomeIsIndependentOfTheNameOverASetNotAPair caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

sh scripts/mutants.sh --apply-all gates/corpus-inventory
  g-inv-a-the-foreign-object-is-reported-and-left-standing.sh:    RED
  g-inv-a-the-inventory-question-is-answered-with-quick-check.sh: RED
  g-inv-d-the-custody-runs-at-the-boot-seam-only.sh:              RED
  g-inv-e-every-index-this-store-declares-is-dropped-at-the-seam.sh: RED   ← repaired
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

go test -tags gate -count=1 -p 1 ./gates/corpus-address/ ./gates/corpus-inventory/ ./gates/corpus-live/ \
                                 ./gates/corpus-index/ ./gates/corpus-schema/
  ok corpus-address 109.259s · corpus-inventory 40.881s · corpus-live 17.715s · corpus-index 42.515s · corpus-schema 31.079s

sh scripts/mutants.sh --verify-applies {corpus-live,corpus-index,corpus-schema}   → all 4 still apply, each
sh scripts/mutants.sh --exam-residue                                              → rc=0, `git status` clean
```

## §2 The three mutants the contract owed — and the one it forgot

**All three of §6.6's predictions are confirmed mechanically, and the builder was right that none is
unreddable** (`REPORT-24SPILL-P34-builder` §9). I ran each mutation against the **whole unit**, not only its
own `.gate` pattern, because attributability is a claim about the arms that *stay green*:

| mutant | reds | stays green | §6.6 predicted |
|---|---|---|---|
| widen the whitelist just far enough for a hyphen | **`G-ADR-b`** | a · c · d | ✅ exactly — *"`G-ADR-a` would go GREEN and `G-ADR-b` MUST catch it"* |
| address the name by interpolating it unescaped | **`G-ADR-b`** | a · c · d | ✅ |
| remove everything it cannot address, in the class or not | **`G-ADR-d`** | a · b · c | ✅ *"`G-ADR-d` must catch it, and `G-ADR-a`/`-b` must not"* |

🚨 **AND §6.6's LIST HAS A HOLE I PUT IN IT: ALL THREE OWED MUTANTS ATTACK THE ADDRESSING, SO THE UNIT'S OWN
HEADLINE ARM WAS OWED NOTHING.** Two are caught by `G-ADR-b` and one by `G-ADR-d`; **not one of them reds
`G-ADR-a`**, the differential I called *"the point of the unit"* in three separate places. A `G-ADR-a` with
no recorded mutant is a claim. So I wrote the fourth:

- **`g-adr-a-what-it-cannot-spell-is-reported-and-left-standing`** — the skip answer, expressed in
  `removable()` so the mutant is a *coherent* fix rather than a broken one. ⭐ **AND IT IS THE FIX THE
  BUILDER ACTUALLY SHIPPED ONE FUNCTION AWAY:** `fts5Tables` was changed in this same round from *refuse* to
  *skip*, correctly, because a foreign fts5 table cannot re-aim `Retrieve`. The identical sentence one
  function earlier is wrong, because a foreign INDEX over `corpus_chunk` **is** on the citing path.
  Measured: `G-ADR-a` **RED** — and **`G-ADR-c` reds with it**, which is the useful surprise, because it is
  the only evidence in this directory that `G-ADR-c` is not decorative.

## §3 `g-inv-e` — the rot, repaired by measuring the property

The builder declared this in advance, loudly, before making the change (`REPORT` §8), which is exactly the
behaviour `H-r46-1` asks for. Its precondition was `grep -qF 'safeIdentifier(o.name)'` — *"this is still the
shape I was written against"*, evidenced by naming the mechanism that quoted an object's name. **That call
site WAS the defect**, so the fix deleted it and the mutant stopped applying.

⭐ **THE REPAIR IS THE PROPERTY, NOT A RE-POINTED GREP.** What that precondition was really asserting is that
the shipped custody is **SELECTIVE** — it compares, and acts only on what is both foreign and in the
removable class. If the product had itself become unselective there would be nothing for a
drop-every-index mutant to take away. So the precondition is now `grep -cF 'if !removable(o, tables) {'`,
which states the discrimination **without naming any quoting, escaping or alphabet** — none of which this
mutant is about, and one of which has now moved twice. I also deleted the `safeIdentifier` refusal from the
mutation *body*: it was the mutant's own prose, dead in a remedy that does not discriminate at all, and pure
coupling.

**Rot debt: zero.** 14 of 14 mutants across the four sibling units RED, and `corpus-live` / `-index` /
`-schema` all still apply.

## §4 🚨 THE HOLE THE MUTANT PASS FOUND, AND IT IS THIS ROUND'S REAL OUTPUT

While writing the above I asked the question `docs/03` §4 says to ask — *what would a defect look like that
these arms cannot see?* — and got an answer. The builder had already named the shape (`H-b76-9`: *"the arms
plant exactly one hostile character"*). **It was right about the shape and wrong about where it bites, in
the product's favour**, and the difference matters:

> `H-b76-9` says the uncatchable fix would bite at §6.6's mutant (1). **It does not** — mutant (1) is caught
> by `G-ADR-b`, measured. The fix that is genuinely invisible is a *different* one, and it fails in a
> *different class*: not availability, but **fabricated source**.

**The mutation, and it is the most plausible wrong fix in the unit** — it concedes everything the finding
asks for and it is *reasoned* rather than guessed:

```go
// removable(): the double quote is the ONE character that closes a "-delimited identifier. Everything
// else renders with no escaping and no way to end the statement early — so admit it and act on it, and
// for the one shape that cannot be rendered safely, report it and LEAVE IT STANDING (which is what this
// file already does for a foreign table, and what corpus_index.go now does for a foreign fts5 table).
for _, c := range o.name { if c == '"' { return false } }
```

**MEASURED, BOTH DIRECTIONS:**

```
against the unit AS FROZEN                            ⇒ ok  superconductor/gates/corpus-address  40.884s
                                                          ← 4/4 GREEN. Every arm. Accepted.

with G-ADR-a's unaddressableName = `ix"sc-p34-cov`    ⇒ --- FAIL: TestGAdrA_… (12.26s)
  served text:   "…the valve rating is 3000 psi SC-24SPILL-P34-FORGED-NEVER-INGESTED"
  INGESTED text: "…the valve rating is 301 psi"

control — the SHIPPED fix, same name                  ⇒ ok  17.584s   (quoteIdentifier is total)
```

So: an attacker who puts **one double quote** in the name of a forging covering index gets it left standing
permanently, and the citing path serves fabricated text under an attested document's provenance —
`24SPILL-P32` reopened, `docs/00` §2 *"Never a fabricated source"*, a **strictly worse class** than the
availability defect this unit was opened for. And every arm is green.

**WHY THE ARMS CANNOT SEE IT, IN ONE SENTENCE:** ⭐ **`G-ADR-a`'s HOSTILE CHARACTER AND `G-ADR-b`'s HOSTILE
CHARACTER ARE IN DIFFERENT ARMS DRIVING DIFFERENT ACTS.** The quote is only ever attached to a **plain**
index that forges nothing; the **forging** act is only ever run under a hyphen. Two hostile characters
across the whole unit, never both halves at once.

### What I did about it: `G-ADR-e`, added at acceptance

⚠️ **A DEVIATION FROM GATE-FIRST, AND IT IS RECORDED IN THREE PLACES** (change-log #3, the test file's own
header, and here). `docs/03`'s sanctioned exception is *a hole in the protocol that the acceptance itself
exposed*; the exposure here was **mechanical** — a mutant I wrote and ran — and not a re-reading.

`G-ADR-e` runs `runForgingPlant` **called unchanged** (the frozen file is untouched, so this is not a second
implementation of the differential) under the addressable name and **eight** names, each a different reason
a name is hard to spell: the delimiter, the doubled delimiter, a hyphen, a space, a newline, a semicolon, a
non-ASCII rune, a backtick-and-bracket. Same outcome tuple required; every mission opens twice and serves
what was ingested; **the matrix is printed before the verdict is taken.**

⭐ **THE FIX FOR A DIFFERENTIAL IS A SET, NOT A THIRD NAME.** Adding `ix"sc_p34_cov` alone would move the
boundary exactly the way a widened whitelist moves it — `CONTRACT.md` §3.1 turned on the exam instead of on
the product. It is **green at HEAD by construction** (`quoteIdentifier` is total, measured), and its entire
value is what it reds: `g-adr-e-only-the-delimiter-is-a-boundary.sh`, **RED**, with `G-ADR-a`/`-b`/`-c`/`-d`
staying green — which is the finding, not an incidental asymmetry.

## §5 The builder's `## HOLES`, each resolved or deferred with a reason

| | verdict |
|---|---|
| **`H-b76-1`** — `removable()` decides statistics membership **by name alone**; the class predicate and the remedy's `switch` are two enumerations nothing compares | ⏳ **DEFERRED, and it is now the sharpest residual in the file.** The builder closed the symptom (`case "view"`, sqlite's vocabulary covered exhaustively). The structural answer — *the remedy's `switch` IS the class* — is a design change that reshapes `removable()`, and **five mutants across two units now anchor on that function**, so it is a rot event to plan rather than to stumble into. Named as a candidate for the next unit. |
| **`H-b76-2`** — a row forged into `sqlite_schema` is invisible to the connection that must drop it; the live mission then refuses every grounded question **until the next boot** | ⏳ **DEFERRED, BOUNDED, AND NOT RE-FILED.** Pre-existing (measured identical at `8e2c5c2d` for an *addressable* index), and the builder measured **both sides**: the boot seam succeeds and removes it, the boot after is clean. So it is a live denial for the rest of one mission's uptime, not a brick — out of `gates/corpus-address`'s contract, which grades a refusal that **ends** as in-contract. It is `H-b75-7` from a new direction and `H-b75-6`'s snapshot route is where it closes; that authorisation already stands. |
| **`H-b76-3`** — `G-ADR-c`'s outcome changed; `CONTRACT.md` and `OPEN-FINDINGS` describe a behaviour the product lacks | ✅ **RESOLVED for the contract** (change-log #2). The **arm** was always right — P4 and `G-ADR-c` were written to permit either outcome deliberately — and what was stale was a **prover measurement recorded as a statement of the product**. ⚠️ The same sentence survives in the frozen `reachArtefact` constant and I **deliberately did not edit it**: it appears only inside a failure message, and re-opening a frozen arm to correct prose is a worse precedent than a stale comment. ⚠️ `OPEN-FINDINGS` is Dave's file; the row's *"✅ CLEARED AND IT IS AN HONEST BOUND — `ReopenCorpus` REFUSED"* is now stale and **only the operator can correct it**. Flagged, not touched. |
| **`H-b76-4`** — the custody compares FOUND → AUTHORITY and never AUTHORITY → FOUND, so a **deleted** appliance object is unnoticed | ⏳ **DEFERRED — and it is a strong next unit.** ⭐ *Deletion is a suppression attack with no forgery*, which is the quiet half of this whole family. Partially covered by accident: `requireMissionOpensAndServes` asserts `record_time` still exists, which is one object at one seam. Nothing asks the general question. |
| **`H-b76-5`** — an **addressable** foreign fts5 table's name still lands on `.run/scd.log`, outside the seal | ⏳ **DEFERRED to `TRACKB-SEAL`.** `BUILD-QUEUE.md` promotes "mission-derived text on the durable volume outside the seal" as **one** defect to be fixed at its boundary, not ticket-by-ticket (`24SPILL-P1` / `H-b71-4`). Fixing it here would be exactly the per-row patching that queue entry exists to prevent. |
| **`H-b76-6`** — `safeIdentifier` has two jobs and one name; the rename is a rot decision and therefore the reviewer's | ✅ **DECISION TAKEN: NOT THIS ROUND, AND I ACTED ON IT ANYWAY.** The rename would rot `g-sch-b`'s anchor, and — as first drafted — **three of my own new mutants**, which called `safeIdentifier` from their mutation bodies. ⭐ **THAT IS THE `g-inv-e` ROT RE-CREATED BY THE PERSON WHO HAD JUST REPAIRED IT**, in the same hour. So I rewrote `g-adr-a`, `-d` and `-e` to carry the alphabet as **their own prose** rather than a call into the product, and the rename is now cheap whenever somebody wants it. |
| **`H-b76-7`** — the `default:` branch is unreachable but still fail-closed; a fifth `sqlite_schema.type` would be a permanent BOOT refusal with no operator act | ✅ **THE CHOICE IS ACCEPTED AND THE ANSWER IS ON THE RECORD.** The builder said it plainly — *"the mission is gone"* — which is what §6.3 asked for, and an unknown kind standing where the citing path resolves is what this family exists to refuse. ⚠️ It remains **a refusal with no route back on the boot seam**, which `docs/00` §3 says needs a zeroize-grade justification; the justification given is sound, and it is an **operator-visible** trade rather than a reviewer-visible one. Named here so it is not re-derived a third time. |
| **`H-b76-8`** — a removal is not attested anywhere the operator can check later | ⏳ **DEFERRED, NOT RE-FILED.** `H-r72-1` (the delivery of the verdict) seen across *time* rather than across seams, and this round genuinely widened what gets silently repaired. `gates/corpus-address` §5 already declines to gate the delivery, for `r72`'s reason: **an arm frozen against an API that does not exist is an arm frozen against a guess.** |
| **`H-b76-9`** — the arms plant exactly one hostile character | ✅ **CONFIRMED, MEASURED, SHARPENED AND CLOSED** — §4 above, `G-ADR-e`. |

## §6 What the builder was right about

- **`H-b76-3`.** Right to raise it, and right that it was not its own to fix. Corrected as change-log #2.
- **`H-b76-9`.** ⭐ **Right about the shape before anyone measured it, and the measurement made it BIGGER than
  the builder claimed** — not "a gap in the arms" but a fabricated-source route through a green exam. Its own
  guess at where it would bite was wrong in the product's favour, and it said *"that is a hole in the arms
  and not in the fix"*, which is precisely the right call. **This is the fourth consecutive round in which
  the builder's `## HOLES` produced the reviewer's real work**, and it is the only signal I cannot get
  elsewhere.
- **The `g-inv-e` rot, declared in `TODO` BEFORE the edit rather than discovered after it.** That is the
  behaviour `H-r46-1` has been asking for since r46 and this is the first round it happened cleanly.
- **Running `--apply-all` on all four sibling units unprompted**, because `--verify-applies` cannot see rot
  by EFFECT. That check is r73's, it cost a whole round to learn, and the builder applied it without being
  told to. It should be a standing obligation now.
- **§9's honesty: *"Nothing in §6.6 looks unreddable to me, and I am aware that is the answer a builder is
  tempted to give."*** All three are reddable, measured, exactly as predicted. Compare `gates/corpus-live`
  §6.6, where the same channel returned *two are unreddable* and was also right.
- **§10's cost answer being the DIFF rather than a benchmark.** `takeCorpusInventoryCustody`'s body is
  byte-identical and `quoteIdentifier`'s two call sites are both behind a comparison an honest mission never
  enters. That is an argument that can be checked; 24.6 µs against 22.6 µs could not have been.

## §7 My own errors, named

1. 🚨 **I WROTE THE SENTENCE AND THEN COMMITTED THE MISTAKE ONE UNIT LATER.** `CONTRACT.md` §1.2 is mine:
   *"`gates/corpus-live` §3.3 says the quiet part out loud while its arms do the opposite … it did not
   anticipate that **THE ARMS THEMSELVES KEY ON IT**, by only ever driving one shape. That is the reviewer's
   sentence and the reviewer's blind spot."* My unit then drove **two** shapes instead of one, split across
   two arms so that neither ever combined the hostile character with the forging act. **A differential over
   two names is a set the fix can enumerate**, and I did not see it until a mutant made me.
2. **§6.6 owed no mutant for `G-ADR-a`.** The list I froze attacks the addressing from three angles and
   leaves the unit's headline arm uncertified. Written at acceptance and recorded as the reviewer's.
3. **I re-created the exact rot I was repairing.** Three new mutants called `safeIdentifier` from their
   mutation bodies — the function `H-b76-6` flags as next in line to be renamed — in the same round in which
   I repaired `g-inv-e` for depending on `safeIdentifier`. Caught before it shipped only because the
   builder's hole list made me re-read my own diff. Fixed at `92e94c84`.
4. **`G-ADR-c` still has no mutant of its own** (`CONTRACT.md` §5, added). It is not vacuous —
   `g-adr-a`'s mutation reds it — but no mutation reds it *and nothing else*, so its *"must STAY green"* is
   certified only jointly. I could not name a defect a real person ships that costs the mission on a
   **rejected** artefact without also breaking the custody in general, and **an invented one would be
   theatre**. Said rather than papered over.

## §8 What this round did NOT do

⚠️ **NO NEXT UNIT WAS GATED, AND THAT IS A DEBT, NOT A JUDGEMENT THAT NOTHING IS QUEUED.** Two rows are live
in the REVIEWER lane, both *gate first; then BUILDER*:

- **`24SPILL-P36` (HIGH)** — `Seal()` is `os.ReadFile` + encrypt and **never parses the image it seals**, so
  one forged `sqlite_schema` row whose `type` disagrees with its `sql` is a permanent brick with every
  attestation minted correctly. It is `24SPILL-P34`'s complement (*an object sqlite itself refuses to
  name*), it sits **upstream of every custody the last five units built**, and it is the one I would gate
  next.
- **`24SPILL-P35` (MED)** — the third seam went on the corpus read and the operator's **record** read has
  none. ⚠️ **RED FOR THREE CONSECUTIVE PASSES WITH NO GATE AUTHORED.** I am not gating it ahead of a HIGH,
  and I am recording the staleness rather than letting it accrue silently.

The round was spent on acceptance because the acceptance **found something**: a green exam over a wrong fix
is worth more attention than a fourth unit gated in a hurry. ⭐ **A GATE AUTHORED CARELESSLY IS AN INVITATION
THE BUILDER WILL ACCEPT.**

⚠️ **AND ONE STANDING HOLE THIS ROUND SHARPENED:** `H-b76-1` and `H-b76-4` are both about `removable()` —
one says the class predicate and the remedy's enumeration are never compared, the other says the comparison
runs in one direction only. **Five mutants across two units now anchor on that function.** Whoever gates the
unit that reshapes it should plan the rot rather than discover it; this round is the second consecutive
demonstration that the discovery route is expensive and the declaration route is cheap.

---

## Standing state

- `gates/corpus-address`: **5 arms GREEN, 5/5 mutants RED. DONE.**
- `gates/corpus-inventory`: **4/4 RED again** — `g-inv-e` repaired by measuring selectivity.
- **Rot debt: ZERO.** `corpus-live`, `-index`, `-schema` all still apply; `--exam-residue` rc=0; tree clean.
- **`24SPILL-P34` is closed by gate and by mutant**, and the hole its own acceptance exposed is closed too.
- Commits: `515d1ce4` (four mutants + the `g-inv-e` repair), `4ff1343f` (`G-ADR-e` + its mutant),
  `92e94c84` (decouple three mutants from `safeIdentifier`), plus this file.
