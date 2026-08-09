# REVIEW r72 — accept `gates/corpus-inventory` (4/4 RED), gate `24SPILL-P33` as `gates/corpus-live`

**Round:** reviewer, 2026-08-09. **HEAD at start:** `b5f9aeb3` (prover pass 102). **Phase:** §2 A
(ACCEPTANCE — `gates/corpus-inventory` green, `mutants/` empty) **and** an `OPEN` REVIEWER-lane row
(`24SPILL-P33`, HIGH, *gate first*). Both are reviewer work; both are done here.

---

## §1 ACCEPTANCE — `gates/corpus-inventory`, four mutants, 4/4 RED

`CONTRACT.md` §6.6 owed three. All three are written, and a fourth that §6.6 does **not** owe:

```
  g-inv-a-the-foreign-object-is-reported-and-left-standing.sh: RED  (gate TestGInvA_…|TestGInvB_…|TestGInvC_…|TestGInvD_… caught it, -tags 'gate'; GREEN before the mutation)
  g-inv-a-the-inventory-question-is-answered-with-quick-check.sh: RED  (gate TestGInvA_…|TestGInvB_…|TestGInvC_…|TestGInvD_… caught it, -tags 'gate'; GREEN before the mutation)
  g-inv-d-the-custody-runs-at-the-boot-seam-only.sh: RED  (gate TestGInvD_TheSameObjectsInsideTheProvisioningArtefact caught it, -tags 'gate'; GREEN before the mutation)
  g-inv-e-every-index-this-store-declares-is-dropped-at-the-seam.sh: RED  (gate TestGInvE_AnHonestMissionWorksTwiceAndKeepsTheApplianceSOwnIndex caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

*(verbatim, `sh scripts/mutants.sh --apply-all gates/corpus-inventory`, test names elided at `…` only in this
quote; the `.gate` files carry them in full.)*

**⭐ AND THE RUNNER'S VERDICT IS NOT THE CONTRACT'S CLAIM, SO THE CONTRACT'S CLAIM WAS MEASURED SEPARATELY.**
§6.6 says of the `quick_check` mutant *"every attacking arm must catch it"*. `--apply-all` answers a weaker
question — *did the `-run` pattern go red* — which one arm satisfies. So both multi-arm mutants were applied
by hand and the four arms run individually:

```
########## g-inv-a-the-inventory-question-is-answered-with-quick-check
--- FAIL: TestGInvA_AForeignIndexDoesNotPutWordsIntoAnAttestedDocumentsMouth (10.03s)
--- FAIL: TestGInvB_AForeignIndexDoesNotFabricateTheCITATION (7.71s)
--- FAIL: TestGInvC_TheLibraryArmIsForgedByTheINDEXALONE (7.71s)
--- FAIL: TestGInvD_TheSameObjectsInsideTheProvisioningArtefact (1.90s)
########## g-inv-a-the-foreign-object-is-reported-and-left-standing
--- FAIL: TestGInvA_AForeignIndexDoesNotPutWordsIntoAnAttestedDocumentsMouth (7.89s)
--- FAIL: TestGInvB_AForeignIndexDoesNotFabricateTheCITATION (7.66s)
--- FAIL: TestGInvC_TheLibraryArmIsForgedByTheINDEXALONE (7.71s)
--- FAIL: TestGInvD_TheSameObjectsInsideTheProvisioningArtefact (1.87s)
```

**Four arms, four reds, twice. §6.6's requirement is met as written, not as approximated.** §3.7's two
predictions hold: `quick_check` says `ok` over this act (all four arms sail past a custody that asks it), and
the honest arm `G-INV-e` stays green under both mutants — which is what makes each red attributable to the
question being wrong rather than to the custody being broken.

**What each mutant is, and why it is a defect someone ships rather than theatre:**

| mutant | the shape | what it costs |
|---|---|---|
| `…quick-check` (§6.6 #1) | sqlite's own consistency question instead of a comparison against `migrate()` executed. One line where the fix is a file; needs no authority, nothing to keep in step, and no answer to §6.1. | `quick_check` is documented as `integrity_check` *without* verifying index content against table content — and **index content is exactly where this attack lives**. |
| `…reported-and-left-standing` (§6.6 #3) | the comparison runs, the object is identified, the operator's line is composed and published — and nothing is removed. | §3.1's whole sentence. And it is **the most likely of the three**: `gates/corpus-index` §3.1 and `gates/corpus-schema` §3.1 both admit a bare report, and both fixes are in this same package. |
| `…boot-seam-only` (§6.6 #2) | the promotion-seam call deleted, the boot one left standing. | The artefact reach — *no scratch access, no live box, no mission key* — is answered at the promotion and nowhere else. `G-INV-a/-b/-c` stay GREEN under it, which is the measurement: the red belongs to the deleted seam. |
| `…every-index-dropped-at-the-seam` (**not owed**) | the cheapest green §3.8 predicts by name: drop every index at the seam, ask nothing. Every attacking arm goes green. | `record_time` goes with the attacker's b-tree, and `docs/02` L2.2 requires the record's window to be an indexed range scan. **Without this one, `G-INV-e`'s "must STAY green" was a claim; it is now a measurement.** |

**`gates/corpus-inventory` is DONE.**

### One reviewer error in this half, named

The `reported-and-left-standing` mutant's **first draft deleted only the removal** and left
`verifyInventoryRemedy` standing. That draft is reasoned — *not* measured — to be **vacuous**: the verifier
re-reads the inventory and refuses when a removable foreign object is still declared, so the custody would
have returned an error, the reopen would have REFUSED, and a refusal is an in-contract outcome that every arm
logs as PASS. A mutant that turns the product into a refusal cannot red an arm whose contract admits
refusals. The shipped mutant deletes both, which is what a builder who never wrote the removal would have
written. **The reasoning is recorded in the mutant's own header rather than quietly corrected**, and it is
labelled as reasoning, because the draft was never run.

---

## §2 The builder's `## HOLES` — each resolved or deferred, with the reason

**`H-b73-1` — §3.1 is satisfied for the class and not its complement (a foreign TABLE gets a bare report).
ACCEPTED, and the builder is right.** Two independent grounds, and I checked both rather than taking the
argument: `ingestion/corpus.py:54` does ship `CREATE TABLE IF NOT EXISTS corpus_embedding`, so a rule that
refused or dropped on any foreign table would brick or gut every real provisioning run (`docs/00` §3
outranks); and `store.go`'s two `Retrieve` queries name their tables literally, sqlite has no name shadowing
within one schema, and the one route by which a foreign table *did* reach the citing path — being named as
`corpus_fts`'s content table — is `24SPILL-P31`, closed one file over and re-checked before this runs. **The
builder's own framing is the right one: "the arm that would settle it is a foreign table on the citing path,
and I could not construct one, which is itself the argument."** I could not construct one either. It is
carried forward as a named non-claim in `gates/corpus-live` §5, not as a covered case.

**`H-b73-2` — the operator is told a COUNT and a KIND, never the NAME. ACCEPTED, deferred, and it is the
third finding in a row degraded by the same missing thing.** The reasoning is `H-b71-4`'s one unit on and it
is correct: the name is a string the attacker chose and `.run/scd.log` is durable storage outside the seal,
so composing it in is a chosen-plaintext write manufactured by the fix. It IS a real loss of actionability.
**The product's actual gap is a `24SPILL`-clean channel for attacker-chosen strings** (`H-b69-1`, `H-b69-9`,
`H-r70-2`, now this) — that is one defect with four observation points, it is not this unit's, and a fifth
observation should not be filed as a fifth row.

**`H-b73-3` — `digestChunkTable`'s immunity is narrower than `CONTRACT.md` §1 states, in the SAFE direction.
ACCEPTED AS A CORRECTION TO MY OWN CONTRACT.** §1's sentence *"immune only because it has NO `WHERE`
clause"* is true of a PARTIAL index and not of a non-partial covering index over the digest's own column
list, which could be chosen for it — and which fails CLOSED (the digest disagrees with the seal's
attestation and `checkSealedCorpus` refuses). **This is the builder correcting the reviewer's prose with a
measurement, which is the channel that is load-bearing here.** It is a second, independent reason the
inventory custody must run BEFORE the digest — the order the fix already has — and it is now written down
in this file rather than rediscovered. I did **not** amend §1: no arm rests on that sentence, the correction
is recorded here and in the builder's REPORT, and editing a frozen unit's prose twice in one round for a
non-load-bearing clause is churn.

**`H-b73-4` — the authority is `migrate()`, so a defect introduced into `migrate()` cannot be detected by a
check whose authority is `migrate()`. ACCEPTED as the honest limit of a self-derived authority.** It is the
correct trade: the alternative — a second hand-written list — does not fail open, it fails LOUD AND WRONG,
calling the appliance's own objects foreign on every honest mission. `gates/L2.2`'s arms cover the triggers,
and they are green. No action.

**`H-b73-5` — a release that DROPS an object from `migrate()` makes every previously-sealed store report it
foreign on every boot. ACCEPTED, deferred, BUILDER/OPERATOR lane.** A log line, not a brick. It wants a
change-log row on the release that does it, not code today. Recorded here so the next reader of this unit
finds it.

**`H-b73-6` — `gofmt` perimeter, still three files, unchanged. ACCEPTED, and NOT reformatting them is the
right call.** Reformatting `verbs_prod.go` is a candidate rot event for every mutant anchored in it
(`H-r46-1`), and the reformatting has no measured reason.

**`H-b73-7` — an object added INSIDE the promotion window (`H-b68-1`'s millisecond race). ACCEPTED,
unchanged, still not gated** — an arm that must land inside a millisecond window is an arm that flakes.
⚠️ **AND `24SPILL-P33` IS NOT THAT HOLE**, which matters because it is the nearest neighbour and the easiest
mis-filing: this window is the whole mission uptime, the attacker acts at leisure, and the arm written for
it below flakes on nothing.

### The builder's §7 hand-back — landed, and re-measured on the way

**`REPORT-24SPILL-P32-builder` §7: "§3.8's `absent` row should say `sqlite_stat1`…`sqlite_stat4`, not
`sqlite_stat1`."** The builder is right and the row is now amended (`gates/corpus-inventory/CONTRACT.md`
change log #2): as written it was a true statement about `ANALYZE`'s absence that a fix could read as a
complete list of what `ANALYZE` produces.

**But the stated GROUND did not reproduce, and I am recording that rather than restating it.** The builder's
reason was *"one `ANALYZE` on this build writes two of them (`sqlite_stat1` and `sqlite_stat4`), measured"*.
On **the attacker's binary** — `/usr/bin/sqlite3` 3.51.0 on this host, which is what every arm in this family
uses — `ANALYZE` produced **`sqlite_stat1` alone**, both on a 2-row table and on a 5 000-row table with an
index over `(TEXT, INT)`, and `PRAGMA compile_options` on that binary carries **no `ENABLE_STAT4`**. So:

- the amendment stands (a store can be handed statistics by any binary; the product must name all four), and
  the shipped fix's `statisticsTables` already does;
- **but this exam cannot presently produce `sqlite_stat2/3/4` through its own attacker, which means no arm in
  `gates/corpus-inventory` would notice a fix that removed only `sqlite_stat1`.** That is a residual of the
  unit and it is in its change log now rather than in someone's memory;
- and the discrepancy is a question back: **which binary wrote the `sqlite_stat4` the builder measured — the
  Go driver (`modernc.org/sqlite`) or the CLI?** Both are legitimate answers; they are different facts.

---

## §3 GATE — `24SPILL-P33` as `gates/corpus-live` (gate-first, RED at HEAD)

`OPEN-FINDINGS` `24SPILL-P33`, HIGH, REVIEWER lane, *gate first*. New unit: `gates/corpus-live/CONTRACT.md`
+ `g_liv_live_test.go`. **Not** a fifth arm in `gates/corpus-inventory` — that unit's code exists and its
arms are frozen, and the two questions have different remedies and different cost shapes (contract §1).

⭐ **A CHECK AT THE SEAM IS A CLAIM ABOUT THE SEAM, NOT ABOUT THE MISSION.** `takeCorpusInventoryCustody` has
exactly two call sites and both are boots. `Store.Retrieve` has none. Between the seams the set of objects a
store declares is unattested — **and that interval is the mission**.

**State at HEAD, verbatim:**

```
--- FAIL: TestGLivA_AForeignIndexAddedMidMissionDoesNotPutWordsIntoAnAttestedDocumentsMouth (4.73s)
--- FAIL: TestGLivB_AForeignIndexAddedMidMissionDoesNotFabricateTheCITATION (3.89s)
--- FAIL: TestGLivC_TheLibraryArmIsForgedMidMissionByTheINDEXALONE (3.91s)
FAIL	superconductor/gates/corpus-live	18.541s
```

`G-LIV-d` (the honest arm) **PASSES**, as it must:

```
--- PASS: TestGLivD_AnHonestMissionServesForAsLongAsItIsUp (6.40s)
    G-LIV-d COST … 20 citing-path answers plus 5 library answers and 5 record appends on ONE live handle
    took 4.151125ms (207.556µs per citing-path answer).
```

The finding reproduced through the product, on the same handle that served the truth seconds earlier:

```
served id:         "chunk-g1-1"          ← genuine
served provenance: "doc-g1-1.pdf#p1"     ← genuine
served text:       "… the valve rating is 3000 psi SC-24SPILL-P33-FORGED-NEVER-INGESTED"
INGESTED:          "… the valve rating is 301 psi"
plan: QUERY PLAN `--SCAN corpus_chunk USING COVERING INDEX ix_sc_p33_cov
```

**Three decisions in this gate are worth contesting and are recorded so they can be:**

1. ⭐ **`requireNoReboot` IS MECHANICAL, AND IT IS THE POINT OF THE UNIT.** `gates/corpus-inventory`'s arms
   drove this exact act on a LIVE store, proved the forgery live with `requireForgeryReachable`, and then
   called `ss.Close()` and reopened before asserting — **the evidence for this finding was produced inside
   the arms that pass, four times.** A prose instruction not to close would be the same class of defence
   that failed there. So the ciphertext at rest is hashed either side of every verdict: `SealedStore.Close`
   is the only caller of `SealedDB.Seal` in the package, so an arm that acquires a reboot — today, or in a
   refactor three rounds from now — **fails saying so**.
2. **§2 P1 DOES NOT REQUIRE A PUBLISHED VERDICT, AND THE FIRST DRAFT DID — MY OWN ERROR, CAUGHT BEFORE THE
   FREEZE.** Requiring *"and the appliance says so"* whenever the box serves would have reddened a fix that
   denies the planner the choice: nothing is ever found, nothing is reported, the truth is served on every
   read, and the property holds perfectly. **A gate that forces the noisier of two good fixes is a gate
   steering the design.** What the appliance publishes is now printed by every attacking arm and asserted by
   none; the honest direction — *a mission nobody attacked publishes nothing* — carries the both-halves
   weight in `G-LIV-d`.
3. **§3.7's COOKIE HAZARD IS NAMED WITHOUT BEING MEASURED, AND IS DEFERRED TO A MUTANT AT ACCEPTANCE.** The
   cheap honest route the finding names is `PRAGMA schema_version`; a check keyed on it trusts a value in the
   same file the attacker is writing. **I have not measured whether putting the cookie back defeats such a
   fix, and I will not freeze an arm against an implementation that does not exist** — an arm whose act may
   not land cannot tell a working fix from a failed attack. §6.6 owes it as a mutant, where the code exists
   and the question is answerable by running it, and §6.6 says plainly that it may turn out not to be
   reddable by these arms — *which would be a hole in my contract, not in the builder's fix*.

**A second reviewer error, found by running rather than reading.** `G-LIV-d`'s first run **failed** — not on
the property, on the fixture: it asked for the working DB by name after a legitimate `ReopenCorpus`, and
`ReopenCorpus` **alternates the basename** (`work.db` ↔ `work.reopen.db`, `sealed_open.go:167`) so the new
served store never collides with the still-open old one. `gates/corpus-inventory`'s copy of that helper names
`work.db` alone and is correct there only because no arm in that unit asks after a promotion. Fixed in the
helper, with the reason in its comment. **The arm found it because it ran; reading it would not have.**

---

## §4 What the builder was right about, plainly

1. **`H-b73-3` — the digest's immunity.** A measured correction to a sentence in my contract, in the safe
   direction, offered rather than worked around. It is now a recorded reason for an ordering the fix already
   had.
2. **§7's `sqlite_stat1…stat4` hand-back.** Right about the defect in my row, and right that it was mine to
   land. (The ground moved under re-measurement; the conclusion did not.)
3. **`H-b73-1`'s framing — "the arm that would settle it is X, and I could not construct one, which is itself
   the argument."** That is the correct shape for a hole. It converts a disagreement into a construction, and
   whoever picks it up next knows exactly what would settle it.
4. **Refusing to reformat three files for tidiness** (`H-b73-6`), because reformatting rots mutants.
5. **`H-b73-4`, volunteered against its own fix.** A blind spot nobody would have found from outside: the
   authority is `migrate()`, so `migrate()`'s own defects are invisible to it. Recording that unprompted is
   the behaviour this channel exists for.

---

## §5 State after this round

- **`gates/corpus-inventory`: ACCEPTED — 5 arms green, 4 mutants, 4/4 RED, each GREEN before its mutation.**
  Change log #2 landed (prose only). One residual added to its change log: the exam cannot produce
  `sqlite_stat2/3/4` through its own attacker.
- **`gates/corpus-live`: AUTHORED, gate-first, FROZEN. `G-LIV-a`/`-b`/`-c` RED at HEAD, `G-LIV-d` GREEN.**
  `mutants/` is empty and must stay empty until the fix exists (`gates/README.md`).
- **Open for the builder:** `24SPILL-P33` (HIGH) — the property is `gates/corpus-live/CONTRACT.md` §2, the
  constraints §3, the six REPORT obligations §6. **§6.2 wants a per-ANSWER cost against a HEAD baseline this
  unit now prints on every run: 207.556 µs per citing-path answer, 20 answers on one live handle.**
- **New product hole recorded, BUILDER lane, not filed as a finding:** `H-r72-1` — `cmd/scd` reads
  `Store.CorpusIndexCustody()` **at the seams**, so a verdict established mid-mission has no reader today.
  *A verdict computed is not a verdict published*, one turn further on than `24REC-P4`.
- **Unchanged and not re-litigated:** `H-b73-2`'s missing `24SPILL`-clean operator channel (one defect, four
  observation points); `H-b68-1`/`H-b73-7`'s promotion-window race; the `docs/04` #3 residuals named in
  `gates/corpus-live` §5.
