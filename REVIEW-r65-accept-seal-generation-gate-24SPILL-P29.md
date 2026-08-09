# REVIEW r65 — accept `gates/seal-generation` (5/5) · gate `24SPILL-P29` as `gates/seal-repair`

*Reviewer round at `c09433d7`. Two commits: `adc8acfd` (mutants), `79fa68c0` (the new unit).*

⭐ **THE LAW THIS ROUND EARNED, AND IT IS MINE: AN OBLIGATION TO NAME AN ACT IS NOT AN OBLIGATION THAT THE
ACT WORKS.**

---

## 0. Orientation, run first

`sh scripts/mutants.sh --exam-residue` → **no output, exit 0.** No exam residue in the tree. (`H-b65-1` says
no stage of the loop asks this; it is now the first thing this round did, and the durable fix is still
OPERATOR-lane — see §3.)

## 1. ACCEPTANCE — `gates/seal-generation`, five mutants, `--apply-all` verbatim

The unit's gates were green at HEAD (`ok superconductor/gates/seal-generation 45.081s`, all five arms) and
`gates/seal-generation/mutants/` was empty, so this was phase **A**. `CONTRACT.md` §6 obligation 4 owed three
mutants; five are recorded, because two of the five arms (`G-GEN-c`, and the delivery `G-GEN-e`) had no
mutant among the three the contract named.

```
  g-gen-a-only-the-store-advances.sh: RED  (gate TestGGenA_AnOlderCiphertextOfTheSameMissionIsNotServedSilently caught it, -tags 'gate'; GREEN before the mutation)
  g-gen-a-the-comparison-is-deleted.sh: RED  (gate TestGGenA_AnOlderCiphertextOfTheSameMissionIsNotServedSilently|TestGGenE_TheBoxDoesNotBootAMissionWhoseSealedStoreWasRolledBack caught it, -tags 'gate'; GREEN before the mutation)
  g-gen-a-the-generation-never-advances.sh: RED  (gate TestGGenA_AnOlderCiphertextOfTheSameMissionIsNotServedSilently caught it, -tags 'gate'; GREEN before the mutation)
  g-gen-c-the-evidence-is-file-metadata.sh: RED  (gate TestGGenC_AByteIdenticalRestoreOfTheCurrentGenerationStillRoundTrips caught it, -tags 'gate'; GREEN before the mutation)
  g-gen-d-a-store-must-be-strictly-ahead.sh: RED  (gate TestGGenB_TheSameFixtureWithoutARollbackStillRoundTrips|TestGGenD_ACoherentRestoreOfTheWholeRunDirectoryStillServes caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`sh scripts/mutants.sh --verify-applies gates/seal-generation` → *all 5 recorded mutant(s) in
gates/seal-generation still apply* (ONE unit per invocation — the root form checks nothing and exits 0).
`go test -tags gate ./gates/D0/...` → **ok, 305.593s**, with the new mutants and the new unit in the tree.

**`gates/seal-generation` is DONE.** `24SPILL-P27` is fixed, gated and mutant-accepted.

### What each mutant is, and why it is a defect someone could ship

| mutant | the defect | gate |
|---|---|---|
| `the-comparison-is-deleted` | the generation is minted, advanced, written to BOTH artefacts, decoded and adopted — and never compared. ⭐ **A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED.** The plausible half of a two-commit fix. | `G-GEN-a` + `G-GEN-e` |
| `the-generation-never-advances` | minted once and frozen — §3.3's negation, and **the shape the product already had** (a per-seal nonce that orders nothing). | `G-GEN-a` |
| `only-the-store-advances` | the counter advances *inside the artefact the attacker replaces* and is frozen in the companion — §3.2's negation, i.e. `24SPILL-P27` itself in the fix's own vocabulary. Stays green on `G-GEN-b`/`-c` because a store one ahead of its commitment serves on purpose (the torn seal). | `G-GEN-a` |
| `the-evidence-is-file-metadata` | the second-cheapest green: an mtime comparison. **`G-GEN-a` stays GREEN under it** — that is the trap, and `G-GEN-c` is the only arm that can tell. | `G-GEN-c` |
| `a-store-must-be-strictly-ahead` | one character (`<` → `<=`): the brick. Every honest reopen and every restored backup refused, the rollback arm still green. **The failure this unit is most likely to buy**, in the contract's own words. | `G-GEN-b` + `G-GEN-d` |

Two notes on method, because both are places this exam has been fooled before:

- **`the-evidence-is-file-metadata` ADDS code rather than deleting it, and that is deliberate.** `G-GEN-c`
  guards a NEGATIVE — *the evidence must not be filesystem metadata* — and a negative has no statement to
  remove. The mutation therefore reproduces the most likely wrong fix and freezes it, which is
  `gates/seal-checkpoint`'s `g-chk-a-the-checkpoint-is-taken-from-the-artefact-it-seals` shape.
- **Every mutant self-checks over-application as PROPERTIES** (the mint, the advance, both writes, the call,
  the matrix's other rows), never as a grep for its own edit. ⭐ **IT IS THE OVER-APPLY SELF-CHECK THAT ROTS**
  — a check that greps for the thing the mutation deleted rots the moment any fix touches the line.

### Two mutants I did NOT write, named rather than skipped

- **A `G-GEN-e`-only mutant does not exist in this tree.** The delivery arm exists to catch a refusal that is
  computed and not delivered, and there is no seam today where the library refuses and the boot serves:
  `cmd/scd`'s provision path is `return …fail-closed…` → `log.Fatalf`, and every mutation of it produces a
  box that crashes, which `G-GEN-e` reads as "did not serve" — a PASS for the wrong reason, i.e. a vacuous
  red. So `G-GEN-e` is carried by `the-comparison-is-deleted`, whose `.gate` names it explicitly and under
  which boot 3 genuinely comes up serving the rolled-back mission. ⭐ **RE-ASK "CAN A MUTANT EXPRESS THIS?"
  *AFTER* THE FIX** — here the honest answer is "not alone", and it is recorded rather than papered over.
- **`H-b65-3`'s torn-seal mutant** (*refuse when the store is ahead*) is not written, because the arm it would
  red does not exist and I am not adding an arm to a frozen unit for it. See §3.

## 2. GATE — `24SPILL-P29` as `gates/seal-repair`

`OPEN-FINDINGS` `24SPILL-P29` (HIGH, **OPEN · REVIEWER**, "gate first; then BUILDER"). Authored gate-first
against a remedy that does not exist. `gates/seal-repair/CONTRACT.md` is the frozen property; the arms are
`gates/seal-repair/g_rep_repair_test.go`.

**MEASURED at HEAD** (`go test -tags gate -count=1 -p 1 ./gates/seal-repair/...`, 56.0s):

```
--- FAIL: TestGRepA_ARemovedCompanionHasARouteBackThatKeepsTheMission (11.72s)
      G-REP-a ACT: one unlink at store.db.mission — one unprivileged write, no key, no DEK, no decryption, no SQL.
      G-REP-a FAILED (24SPILL-P29): … 57481 B of sealed store, valid, decryptable, and this box holds the key.
      The boot refused (exit status 1) and named NO act that a "SC-REPAIR-ACT:" line could carry out.
--- FAIL: TestGRepB_ACorruptedCompanionHasARouteBackThatKeepsTheMission (11.77s)
--- PASS: TestGRepC_WithNoActCarriedOutTheBoxStillRefuses (18.08s)
      two boots and a library reopen all refused, and the mission is still at rest (57481 B)
--- PASS: TestGRepD_AnUndamagedMissionIsUnaffected (14.04s)
      first/second boot served with all 5 rows attesting
```

Three things about this unit are worth stating in the review rather than only in the contract:

1. **THE VERDICT IS THE ROWS, NEVER `openErr == nil`.** This is the finding's own second property, generalised
   into `CONTRACT.md` §2 P3 and obeyed by every arm: `assertMissionIntact` requires all five of the mission's
   canary row bodies to be served and `VerifyRecord` to attest. A cold provision over a destroyed mission
   opens perfectly, and that is the state `24SPILL-P24` exists to refuse.
2. **`G-REP-c` IS THE HALF THAT MAKES THE OTHERS MEAN ANYTHING, AND IT IS GREEN AT HEAD.** With no act carried
   out the box must keep refusing. **Automatic republication is the bypass**, and a fix that takes it greens
   `G-REP-a`/`-b` instantly. *Both halves, always.*
3. **The fixture discharges `H-r63-1` / `H-b64-1` in practice.** A boot-level mission that HAS an
   authenticated record, seeded through `knowledge.OpenSealed` under the DEK `cmd/scd` itself derives —
   PBKDF2-HMAC-SHA256, 210 000 rounds, salt `sc-mission:<id>`, 32 B, anchor key
   `sha256("sc-anchor:"+id+":" ‖ dek)`. `gates/seal-checkpoint/CONTRACT.md` §5 had to DECLINE a delivery arm
   for want of exactly this. **It works, it is measured (`G-REP-d`), and the next unit that needs a record at
   the boot surface should copy it.**

The artefact the act attacks is **discovered, never named**: the arms list the run directory after the seed
and run one sub-case per companion (today: `store.db.mission`). An arm that hard-coded that name would gate
this implementation instead of the property.

**Two reviewer decisions are recorded in the contract so they can be contested rather than routed around:**
§3.5 freezes a machine-readable `SC-REPAIR-ACT:` line (which forecloses the quarantined-boot shape — but
`G-GEN-e` had already foreclosed it, so a builder who wants that shape must contest **both** paragraphs), and
§5 states the **laundering residual** as OPEN: an attacker who can both write the run directory and run the
act can republish a commitment over a rolled-back store. The boundary that closes it is a human at L5.6's
confirm surface, which is Track B, and **a builder must not manufacture a check that cannot exist** — with
the companion gone there is nothing left to compare the store's generation against.

## 3. The builder's `## HOLES` — every one resolved or deferred with a reason

| hole | disposition |
|---|---|
| **`H-b65-1`** the exam-residue detector is asked by nothing | **RIGHT, and acted on**: `--exam-residue` was this round's first command (clean). The durable fix is a line in the loop's orientation step, which lives in `PROMPT-*.md` — **OPERATOR lane, not mine to edit**. Recorded here and in the memory index so the next round runs it too. |
| **`H-b65-11`** a `gates/D0` run destroys any commit made during it | **RIGHT, and already engineered against** at `a38f3a0a`: `apply_one` now refuses the reset unless HEAD is exactly this runner's temp-mutant sitting on `orig_head`. I obeyed the rule as well as relying on the guard — **nothing was committed between the start and end of the `--apply-all` and D0 runs.** |
| **`H-b65-2`** the coherent whole-directory rollback is still open, and `G-GEN-d` requires it to be | **DEFERRED, agreed, unchanged.** `gates/seal-generation/CONTRACT.md` §5 draws the line at incoherence on purpose; ordering two artefacts that moved together needs a monotonic source the volume does not contain. Hardware session, beside `H-r63-1`/`H-b64-1`. |
| **`H-b65-3`** a torn seal (`S = C+1`) serves | **ACCEPTED as decided, and I do not contest it.** Refusing would convert a REPORTED soft failure into a next-boot brick — `CONTRACT.md` §2 P2's own failure — and the attacker cannot mint a ciphertext newer than the current commitment without this box's key. **No arm and no mutant added**, because the fixture it needs does not exist and I will not add an arm to a frozen unit for a decision I agree with. |
| **`H-b65-10`** this round created a new denial surface of `24SPILL-P26`'s exact class | **THE ROUND'S WORK.** The disclosure was right and early; the consequence attached to it (*"the act is a removal of the companion only, and it is safe because the next seal reconstructs it"*) is **measured false** — row 1 refuses before any next seal happens, and the round's own test at `seal_generation_test.go:122` asserts that refusal. Now `24SPILL-P29`, gated above. See §5 for what this cost and who caught it. |
| **`H-b65-4`** `24SPILL-P28` is not closed by this | **DEFERRED, agreed.** The generation closes the corpus's **rollback** route and leaves the in-place scratch-edit route untouched. `24SPILL-P28` stays **OPEN · REVIEWER**; it is MED where `-P29` is HIGH, and the obstacle the builder names is real — the corpus's high-water mark is maintained by no in-process writer because ingestion is out of process, so the fix is not "one more field in the header". **Next reviewer round's first candidate.** |
| **`H-b65-5`** `24DOC-P1` untouched | **CORRECT to leave it**: OPERATOR lane, question for Dave, four of the eleven sites frozen under `gates/`. **Credit where it is due — the new operator-facing text does not repeat the quotation**, which is the right response to an open citation finding. |
| **`H-b65-6`** row 8 of the matrix (no gen, no commitment → serve) is the open corner | **ACCEPTED as decided.** It is the pre-`24SPILL-P24` box, and `gates/seal-generation` §5 already records that **no fixture in this exam can produce a pre-fix store** — every fixture seals with the current binary. Gating it would require a checked-in artefact, which is a different kind of fixture and a different round. |
| **`H-b65-7`** "carry out every act the refusal names" is not a safe grading rule | **RIGHT, and it is the law this unit is built on.** `gates/seal-repair` does not reuse `G-ABS-e`'s extractor: §3.5 requires **exactly one** machine-readable act, the arms refuse two, and the verdict after running it is the mission's rows. |
| **`H-b65-8`** `seal_crypto.go` and `sealed_open.go` are `gofmt`-dirty at HEAD | **CONFIRMED independently** (`gofmt -l services/knowledge/` at clean HEAD names the same two files) and **the builder's refusal to reformat is correct**: `gates/bounded-read`'s `g-br-c`/`g-br-g` self-check an exact line count of the teardown idiom, and rotting two frozen mutants to satisfy a linter is not a trade to make silently. **Reviewer-lane debt, not taken this round:** the honest fix is to repair those two mutants' self-checks to measure the PROPERTY rather than a line count, and only then reformat. Recorded so it is owed rather than forgotten. ⚠️ `gofmt -l` exits 0 either way — use `gofmt -e`. |
| **`H-b65-9`** `Zeroize` still does not remove the commitment, which now carries a seal count | **ACCEPTED, no arm changed.** The artefact is encrypted under the mission key, so a crypto-shred destroys its readability with everything else; no confidentiality claim moves. Naming it was right — a sentence a later reader could have relied on is now qualified rather than silently false. |

## 4. What the builder was right about

- **`H-b65-7` is the builder's law and the prover used it to falsify the builder's own test.** It was written
  this round, as a warning to whoever wrote the next arm, and pass 98 fired it on `seal_generation_test.go:159`
  within hours. **That is the channel working exactly as intended**, and it is worth saying plainly: the
  builder wrote down the trap it then fell into, in terms precise enough for someone else to catch it.
- **`H-b65-10` named the new denial surface before any prover measured it**, in the right class
  (`24SPILL-P26`'s), with the right reason for why it cannot be avoided. What was wrong was one clause about
  the recovery, not the disclosure.
- **`H-b65-11` and `a38f3a0a`**: the builder measured its own report commit vanishing, diagnosed
  `apply_one`'s absolute reset, and the guard now refuses rather than eats. That is the engine behind two
  exam residues and the fossil class, found from a single missing file.
- **`H-b65-8`**: refusing to reformat two files because the reformat would rot two frozen mutants is exactly
  the judgement this separation exists to produce.

## 5. My own errors, named

1. ⭐ **AN OBLIGATION TO NAME AN ACT IS NOT AN OBLIGATION THAT THE ACT WORKS.**
   `gates/seal-generation/CONTRACT.md` §6.2 — mine, r64 — asked the builder to *"name what a box does when
   the two disagree, and the operator act that clears it"*. The builder satisfied it in full. **The refusal
   names two acts and neither returns the mission on a box with no backup**, and my obligation never asked
   whether one did. `24SPILL-P29` is that gap, and it is a HIGH.
2. **§4 of that contract varied ONE axis five times.** All five arms vary WHICH GENERATION of the ciphertext
   stands at the path; not one varies the companion's **presence** while the store is PRESENT. The builder's
   own §5 table wrote the missing axis down in terms (*"the one-`rm` bypass | no arm removes the commitment
   while the store is PRESENT"*) and I did not read it as an instruction to add an arm. ⭐ **A CONSTRAINT THE
   REVIEWER DECLINES TO IMPOSE IS AN AXIS THE EXAM CANNOT REACH** was r64's own headline law, one round
   before this happened again with a *disclosed* axis instead of an undisclosed one — which is worse.
3. **The `24SPILL-P27` → `-P29` shape is now three for three:** every finding in this family since
   `24SPILL-P24` has been against the surface the previous fix created, and none of them could be expressed
   by a mutant. The mutant pass is necessary and it is structurally blind to this class. Stated so the next
   reviewer does not read a 5/5 mutant pass as coverage of the fix's *consequences*.

## 6. Deferred, with reasons — and what the next round should take

- **`24SPILL-P28`** (MED, REVIEWER) — the corpus has no at-rest attestation; the in-place scratch-edit route
  is untouched by the generation. Deferred behind `-P29` on severity. **First candidate next round.**
- **`24REST-P1` / `24REST-P2`** (MED / LOW, REVIEWER) — the standing effect detector and a CONTRACT claim
  that no arm imports. Older, and both are about this exam's own instruments rather than the product.
- **`24SPILL-P21`** (MED, REVIEWER, latent) — unchanged.
- **`24DOC-P1`** — OPERATOR, question for Dave, untouched by design.
- **The `gofmt`/`g-br-c`/`g-br-g` repair** (§3, `H-b65-8`) — reviewer-lane, owed.

## 7. HOLES this round records

- **`H-r65-1` — NOTHING IN THE LOOP RUNS `--exam-residue`, AND THE FIX IS IN A FILE NO ROLE MAY EDIT.**
  `H-b65-1` restated at one turn along: every role's orientation step lives in `PROMPT-*.md`, which is the
  operator's. Each role can only remember to run it. **OPERATOR lane.**
- **`H-r65-2` — `docs/` HAS NO WORD ON RECOVERY ACTS, AND THIS IS THE THIRD ROUND TO INVENT ONE.**
  `docs/02` L5.6 names the recovery shell (Repair / Restart / Zeroize) and `docs/00` §5 forbids a terminal;
  nothing says what a refusal must OFFER, so `absentStoreRefusal`, `commitmentRecoveryRoute`,
  `generationRecoveryRoute` and now `gates/seal-repair` §3.5 have each answered it separately, in prose, in
  four different shapes. **The most defensible reading is the one taken here** — the act must be one an
  operator can carry out today and a Track-B button can carry out unchanged — and it is recorded as a hole
  rather than a decision, because a fifth shape is one round away.
