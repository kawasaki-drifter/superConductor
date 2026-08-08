# REPORT — 24SPILL-P27 · `gates/seal-generation` · builder

**Unit:** `gates/seal-generation`, authored r64 at `86112c68`, gate-first, `G-GEN-a` and `G-GEN-e` RED.
**Finding:** `OPEN-FINDINGS` `24SPILL-P27` (HIGH, tripwire-class — the `record-append-only` tripwire, RED for
a third consecutive pass by a third mechanism). Prover pass 97 §1.
**State:** `G-GEN-a`…`-e` **5/5 GREEN**. The reviewer's mutant pass is what makes that sufficient.

---

## 0. READ THIS FIRST — HEAD WAS AN EXAM RESIDUE, AND THE DETECTOR THAT NAMES IT WAS NEVER ASKED

`7d25fd39 "temp-mutant g04-no-persist.sh"` was HEAD when this round started. It carried the **applied
mutation** of `gates/D0/mutants/g04-no-persist.sh` on product code:

```diff
--- a/core/capability/capability.go
+++ b/core/capability/capability.go
 	r.exercised[name] = true
-	r.persist() // best-effort: a ledger that cannot write degrades durability...
```

Byte-for-byte that script's `perl` substitution. `markExercised` no longer persisted, so the capability
ledger died with the process and `/v1/status`'s `exercised` was a liveness probe — exactly the defect the
mutant injects and exactly what `G0.4d` refuses. Reverted in `dc60fd57` before any other work;
`go test -tags gate ./gates/D0/ -run TestG04d_ExercisedSurvivesRestart` → `ok` after.

**This is `24RUN-P11`, and the loop already knows about it.** `scripts/mutants.sh:70-84` describes the class
in terms — *"Anything between those two — ^C, SIGPIPE, a CI timeout, a session limit, two runs racing —
leaves a commit AUTHORED TO MAKE A GATE RED sitting on main … `git status` reports CLEAN"*. So I did not
find a new class. **What I found is that the organ built for it was never asked, and it works:**

```
$ ./scripts/mutants.sh --exam-residue
EXAM RESIDUE: an interrupted exam's temp-commit is IN THIS REPOSITORY'S HISTORY.
  scanned: the commits since the last recorded clean point (77bc9384…)
  commit:  7d25fd3943db193d112729c764fb5527ecb71907   (BURIED — honest work has been committed on top of it)
  subject: temp-mutant g04-no-persist.sh
  mutant:  g04-no-persist.sh
rc=1
```

**It names the exact commit, the exact mutant, and the exact remediation.** `24RUN-P12` retired the detector's
HEAD-only bound on the ground that `drive.sh` commits mid-round and moves HEAD off the residue — and this
time it did not need to: the residue **was HEAD at round start**, the good case the bound assumes, and
nothing asked. `PROMPT-BUILD.md` §1's orientation reads `REVIEW-*.md`, `docs/`, `gates/`; it does not run
this. That is `H-b65-1` and it is a two-line fix at the top of an orientation step.

**I have deliberately NOT run `--exam-clear --dismiss 7d25fd39`.** The tree is repaired, so I could — and
clearing it would erase the only signal that reaches the next reader *without their having read this file*.
⭐ **DO NOT SILENCE THE ONE DETECTOR THAT WOULD TELL THE NEXT READER.** The incident is the reviewer's to
close, after checking `dc60fd57` against the mutant script.

### And a second, sharper hazard measured live during this round — `H-b65-11`

While a serial `./gates/...` sweep was running I committed `REPORT-24SPILL-P27-builder.md`. **The commit was
destroyed and the file with it, and `git status` was clean afterwards.** `scripts/mutants.sh:1904` resets to
a sha it recorded *before* the pass (`git reset -q --soft "${orig_head}"`) and then `ao_restore` puts the
tree back to its pre-mutation snapshot. Both are unconditional and absolute. So **any commit made by anyone
in that tree during a `gates/D0` run is silently reverted, and any file created is deleted.**

The runner's own comment names *"two runs racing"* as an interruption route. This is not that: it is **one
mutant run racing with an ordinary commit**, which is what an operator, a builder, an editor's autosave or a
second terminal does. `H-b60-12` in the standing notes says a comparison sweep is "tree-mutating"; that is
too weak. The accurate statement is ⭐ **A `gates/D0` RUN OWNS THE WHOLE REPOSITORY, INCLUDING ITS HISTORY —
NOTHING ELSE MAY COMMIT INTO THAT TREE WHILE ONE IS IN FLIGHT.** I lost one artefact to it and rewrote it;
the residue at HEAD is the same mechanism having lost the race the other way.

## 1. What was built

One value — a **mission generation** — minted once per seal, written into **both** artefacts the mission is
made of, and compared at every reopen.

| file | change |
|---|---|
| `services/knowledge/seal_generation.go` (new) | `checkSealGeneration` — the total state matrix; `generationRefusal`; `generationRecoveryRoute` |
| `services/knowledge/seal_checkpoint.go` | `sealEnvelopeHeader` — the header grows `gen` and `no_checkpoint` |
| `services/knowledge/seal_commitment.go` | the commitment plaintext grows a generation; `readSealCommitment` replaces `missionWasSealedHere`'s body, which is now a wrapper |
| `services/knowledge/seal_db.go` | `SealedDB.generation`; the comparison in `OpenSealedDB`; `Seal` mints `N+1` once and writes it to both |

**The defect in one line:** every piece of evidence the store carried travelled *inside* the store, so gen1's
header agreed perfectly with gen1's database image, `checkSealedRecord` passed, and then **adopted** gen1's
mark. ⭐ **EVIDENCE THAT TRAVELS INSIDE THE ARTEFACT IT CERTIFIES CANNOT DETECT THE REPLACEMENT OF THAT
ARTEFACT.**

### The state matrix — total, and written before the code

| store carries | commitment | verdict |
|---|---|---|
| gen ≥ 1 | absent | **REFUSE** — the store itself testifies a commitment was published |
| gen ≥ 1 | present, no gen | **REFUSE** — the commitment was rolled back past this commit |
| gen `S` | present, gen `C`, `S < C` | **REFUSE** — THE ROLLBACK (`G-GEN-a`, `G-GEN-e`) |
| gen `S` | present, gen `C`, `S = C` | serve — the ordinary reopen and a coherent restore (`G-GEN-b`/`-c`/`-d`) |
| gen `S` | present, gen `C`, `S > C` | serve — the torn-seal signature (§4) |
| no gen | present, gen `C ≥ 1` | **REFUSE** — a pre-fix ciphertext under a post-fix commitment |
| no gen | present, no gen | serve — THE UPGRADE PATH: adopt 0, the next seal mints 1 |
| no gen | absent | serve — a box from before `24SPILL-P24`; behaviour unchanged |

**Every row is exercised.** Rows 1–2 and 6–7 only by `services/knowledge/seal_generation_test.go`, because no
arm can reach them (§5); rows 3–5 and 8 by the arms and the tests together.

## 2. §6 obligation 1 — where the generation lives, argued on REPLACEMENT

`CONTRACT.md` §6.1 is explicit that the last round's argument was made on the wrong axis, so this one is on
replacement and nowhere near deletion or bricking. The generation lives in **the mission commitment at
`store.db.mission`**, and the same value is stamped into the sealed store's own header.

1. **THE COMMITMENT IS NOT REPLACED BY THE ACT THAT REPLACES THE STORE.** Both non-adversarial routes the
   finding names, and the whole of its measured attack, are **partial**: one `cp` of one file; a backup that
   took the store and not its companion; a restore that put one file back. Every one leaves the commitment
   where the newest seal published it. Every one now refuses.
2. **IT IS REWRITTEN AT EVERY SEAL ALREADY**, so the generation costs no new artefact and no new *name* in
   the run directory — though it does cost a new *reading* of an existing name, which is `H-b65-10`.
3. **IT CANNOT BE MINTED WITHOUT THE MISSION KEY**, so an attacker cannot forge a commitment at the
   generation of the ciphertext they want to plant. Replaying an old one is all they have, and that is the
   coherent case in §3.
4. **AND IT IS NOT ENOUGH ON ITS OWN, WHICH IS WHY THE STORE CARRIES THE SAME VALUE.** A generation held only
   beside the store is defeated by one `rm` of the companion. A generation held only inside the store is the
   finding. **It is the PAIR that is the evidence, and each half is what makes the other half's absence
   detectable** — a store carrying generation N is itself the testimony that a commitment at N or later was
   published, because every seal publishes one.

**The honest answer to "why can that place not be replaced by the same act":** for a *partial* act it cannot,
and every act in this finding is partial. For a *coherent* act it can, and it must — see `H-b65-2`. I would
rather state that than claim a property this fix does not have.

### On §3.2 being re-opened

I accept the correction and think it is right, with one observation for the record.
`gates/seal-checkpoint/CONTRACT.md` §3.2's three measurements are **all still true**: deleting a companion is
a real capability, a new sidecar would be a new brick surface, and the store at rest is one file plus this
one. What made the choice wrong is not that any of them was false but that **none was about the axis that
mattered**, and that axis was not on the table. Worth carrying as a law rather than as a mistake:
⭐ **THREE TRUE REASONS FOR A CHOICE ARE NOT AN ARGUMENT IF THEY SHARE AN AXIS.**

## 3. §6 obligation 2 — what a box does when the two disagree, and the act that clears it

It **refuses the reopen**, before the working plaintext is written to the scratch at all, and the refusal
names **three acts in the order an operator should try them**:

1. **RESTORE THE COMPANION** from the same backup the store came from. Non-destructive, and usually the right
   one: an incoherent pair is what a *partial* restore produces, so the operator very often still has the
   other half. A pair restored together is a state this box serves.
2. **REMOVE BOTH** — conditioned on *"if you are deliberately starting a new mission at this path, and only
   then"*, and labelled `THIS DESTROYS THE MISSION AT THIS PATH … it is not a repair and it is not
   reversible.`
3. **TAKE THE BOX OUT OF SERVICE** if neither is true.

**The ordering is load-bearing, and it is the difference between here and `commitmentRecoveryRoute`.** There,
the sealed store was already absent and removing the leftover companion destroyed nothing recoverable — so
"remove it" could be the first sentence. **Here the mission is intact and present**, and a refusal whose first
suggestion destroys it is the brick wearing a recovery route's clothes. Measured, not asserted:
`TestARolledBackStoreRefusesAndANamedActBringsItBackWithItsRecord` grades the refusal with `G-ABS-e`'s own
reading rule, requires the **first** act named to be the companion, carries it out, and requires the box back
**with its rows** — not merely started. The destructive act is carried out separately
(`TestTheDestructiveActNamedByTheRefusalProvisionsCleanly`): after it the path provisions cleanly at
generation 0.

## 4. §6 obligation 3 — how a store sealed before the fix is read, and whether an attacker can reach it

**A store carrying no generation opens if and only if the commitment beside it also carries none** (row 7),
driven end-to-end in both shapes — a pre-`24SPILL-P25` plaintext with no envelope, and a `24SPILL-P25` v1
envelope with no `gen` — because **the product can no longer produce either, so no arm in the exam can seal
one**, exactly as `CONTRACT.md` §5 says.

**Can an attacker reach that reading? Not in the direction that matters. The argument, not the assertion:**

- To make the *store* read as legacy they must produce a ciphertext with no generation, which takes valid GCM
  under the mission key — the one thing this finding's attacker is defined not to have. The only such
  ciphertexts that exist are ones this box sealed **before it was upgraded**.
- Replaying one is a real move and **it is closed**: the commitment will have advanced, so a legacy store
  under a current commitment is row 6 and refuses (`TestALegacyStoreUnderACurrentCommitmentRefuses`).
- Rolling the *commitment* back to a legacy one instead is row 2 and refuses
  (`TestACurrentStoreUnderALegacyCommitmentRefuses`).
- Rolling **both** back is the coherent case — `H-b65-2`, with no extra reach over any other coherent moment.
- **The one open corner is row 8**: a legacy store with **no commitment at all** serves, preserving the
  behaviour of a box that predates `24SPILL-P24` entirely. It needs a pre-`24SPILL-P24`-era ciphertext of this
  mission to exist on the volume **and** the commitment deleted; it is narrow and it closes permanently at the
  first seal after an upgrade. It is `H-b65-6` rather than a sentence I left out.

**And the forward direction is deliberately NOT closed** (`S > C` serves). `CONTRACT.md` §5 says forward
replacement is *"stated, not gated"* and that a fix which orders the two artefacts closes both directions.
**This one orders them and then declines to act on one direction**, so §5 should not be read as a description
of what was built. Why:

- `Seal` writes the ciphertext and **then** publishes the commitment — `24SPILL-P24`'s ordering, chosen so a
  failed *first* seal never leaves a commitment standing over a store that does not exist.
- A commitment publish that fails therefore leaves the store **exactly one generation ahead**, and `Seal`
  returns an error saying so. **Refusing on the next boot would convert a reported soft failure into a
  brick**, which is §2 P2's own failure.
- It costs no record row: a ciphertext newer than the current commitment can only exist because this box
  sealed it, so `S > C` holds *more* of the mission, not less.
- It converges — the next seal republishes at the store's generation
  (`TestATornSealServesAndTheNextSealConverges`).

**If the reviewer wants the forward direction closed, the honest way is a two-phase seal, and that is a
bigger change than this finding buys.** I have not routed around the contract; I am contesting §5's
parenthetical in writing, as §5 invites. Note also that closing it would remove `H-b65-10`'s recovery route.

## 5. What no arm in this unit could observe

`services/knowledge/seal_generation_test.go` — builder's own, **they do not count** — exists for what
`gates/seal-generation` cannot reach:

| | why no arm reaches it | if it were wrong |
|---|---|---|
| the upgrade path | every fixture in the unit seals with the current binary | **every existing mission bricks** |
| the one-`rm` bypass | no arm removes the commitment while the store is PRESENT | the fix costs an attacker one `rm` |
| the act | no arm in this unit reads the refusal text | `24SPILL-P26` a third time |
| the new denial surface | the unit has no virgin-box-with-planted-object arm | `24SPILL-P26` on a *provisioned* box |

Also driven: generations advance across four real seal cycles; a coherent restore of both artefacts serves;
and a seal whose served store bound **no record mark** still carries its generation.

**That last one is a trap this round was one line from.** Before this commit a `Seal` with no bound mark
wrote **no envelope at all**. Left that way, such a store would carry no generation under a commitment that
does — row 6 — and **the NEXT boot would refuse. A wiring fault would have become a permanent brick one boot
later**, bought in the same commit as the fix for the last brick. `sealEnvelopeHeader.NoCheckpoint` exists
solely so the envelope can say *"generation yes, checkpoint no"*, and it is spelled in the negative because a
v1 header was only ever written **with** a mark, so the absent field must mean "marked".

## 6. Commands run

```sh
git revert --no-edit --no-commit 7d25fd39                                             # §0
go test -tags gate ./gates/D0/ -run TestG04d_ExercisedSurvivesRestart -count=1         # ok
./scripts/mutants.sh --exam-residue                                                    # rc=1, names 7d25fd39

go test -tags gate ./gates/seal-generation/ -count=1 -timeout 20m         # BEFORE: G-GEN-a, G-GEN-e FAIL
go test -tags gate ./gates/seal-generation/ -count=1 -v -timeout 20m      # AFTER:  5/5 PASS

go test -tags gate -p 1 -count=1 ./gates/seal-checkpoint/ ./gates/seal-absence/ \
  ./gates/rest-plaintext/ ./gates/bounded-read/ ./gates/provision-dek/ ./gates/D0/       # 6/6 ok
go test -tags 'gate livegate' -p 1 -count=1 ./gates/L2.3/...                             # ok
go test -tags gate -p 1 -count=1 ./gates/L2.2/ ./gates/L2.4/ ./gates/knowledge-spill/ \
  ./gates/provision-reopen/ ./gates/record-wiring/ ./gates/zeroize-plaintext/ \
  ./gates/zeroize-shred/ ./gates/zeroize-staging/ ./gates/durable-channel/ \
  ./gates/scan-destination/                                                              # 10/10 ok
go test -tags gate -p 1 -count=1 ./gates/L1.2/ ./gates/L1.3/ ./gates/L2.5/ \
  ./gates/SPINE/s6/ ./gates/antipattern/ ./gates/hostile-job/ ./gates/remote-host/       # A03=14 only
go test ./... -count=1                                                                   # all ok
go build ./... && gofmt -e -l services/knowledge/
```

The gate units swept are **every package under `gates/` that imports `services/knowledge`**, found with
`grep -rl` and not `go list -deps` (which returns nothing and exits 0).

**Two reds, both pre-existing, both measured rather than assumed:**

- **`gates/antipattern` A03 = 14, unmoved** — the committed deliberate red.
- **`gates/L1.3` under `-tags 'gate livegate'`** — `TestG13m_GroundingIsNotASingleDraw`, the `24GROUND-P2` /
  TRACKB-GROUND row. **Verified pre-existing by measurement:** cloned to `/tmp`, checked out `86112c68` (the
  r64 gate commit, before any change of mine), copied the untracked `provisioning/loadout.json` in — without
  it the clone fails for the *wrong reason*, which is the known `/tmp`-clone hazard — and reproduced the
  identical failure. Without `livegate`, `gates/L1.3` is `ok`, which is why the standing `67 ok / 1 FAIL`
  baseline does not show it.

**On the full `./gates/...` count:** the one I started was the run that ate the report (§0), so the number it
would have produced does not exist. It is re-run at the end of this round with nothing else in flight, and
the result is appended below. **It must not be run concurrently with anything** — that is `H-b65-11`.

---

## HOLES

**`H-b65-1` — THE EXAM-RESIDUE DETECTOR EXISTS, IS PRECISE, AND IS ASKED BY NOTHING.** §0. `24RUN-P11`'s
class, `--exam-residue` names the commit and the mutant and the remediation, and no stage of this loop runs
it. The residue was HEAD at round start — the *easy* case — and still nobody looked. **This is the one to act
on first**, and it is two lines in an orientation step, not a build. Left RED deliberately so the next reader
gets the signal without reading this file.

**`H-b65-11` — A `gates/D0` RUN OWNS THE REPOSITORY'S HISTORY, AND ANY COMMIT MADE DURING ONE IS SILENTLY
DESTROYED.** §0. `scripts/mutants.sh:1904` resets to a recorded sha and restores a pre-pass snapshot,
unconditionally. Measured this round: a commit and its file, gone, `git status` clean after. The standing note
`H-b60-12` ("tree-mutating, run one serial invocation") does not convey this — it reads as a concurrency
caveat about *other gate runs*, and the real rule is that **nothing may commit into that tree at all**.

**`H-b65-2` — THE COHERENT ROLLBACK IS STILL OPEN, AND `G-GEN-d` REQUIRES IT TO BE.** Roll back `store.db`
**and** `store.db.mission` together and the box serves the earlier mission, silently. `CONTRACT.md` §5 draws
the line there deliberately and I agree with where it is drawn: ordering two artefacts that moved together
needs a monotonic source the volume does not contain. **What the fix buys is that the attack now costs TWO
file copies taken at the same moment instead of one, and neither routine route the finding names produces
that.** Hardware-bound; belongs beside `H-r63-1` and `H-b64-1` at the hardware session. A Secure-Enclave or
TPM counter is the shape.

**`H-b65-3` — A TORN SEAL SERVES.** `S = C+1` is accepted (§4), on the record as a decision rather than a gap.
If the reviewer disagrees, the mutant is *"refuse when the store is ahead"* and the arm it would red is a
torn-seal fixture that does not exist yet — and closing it also closes `H-b65-10`'s recovery.

**`H-b65-10` — THIS ROUND CREATED A NEW DENIAL SURFACE OF `24SPILL-P26`'S EXACT CLASS.** The commitment used
to be consulted **only when the sealed store was absent**. It is consulted on both paths now, so a single
`create` at `store.db.mission` — a directory, 96 random bytes, a dangling symlink — **denies the boot of a
PROVISIONED box, where before it changed nothing.** That is precisely `24SPILL-P26`'s differential, so it is
named here rather than waiting to be measured by a prover.

It cannot be avoided: an unreadable companion that was *served* would let an attacker corrupt it and roll the
store back, and the fix would be a comment. So what `24SPILL-P26` bought has to hold on the new surface, and
it does — measured with `24SPILL-P26`'s own three objects beside a **present** store
(`TestAnUnreadableCompanionBesideAPresentStoreRefusesAndNamesAnAct`): each refuses, each names an act, the act
is carried out, and the box opens after it. **The asymmetry a reviewer may want an arm on:** the act is a
removal of the companion only, and it is safe **because the next seal reconstructs it** — the box comes up and
republishes at the store's generation, which is row 5 doing work it was not designed for.

**`H-b65-4` — `24SPILL-P28` IS NOT CLOSED BY THIS.** A generation closes the **rollback** route to
`corpus_chunk`; the **in-place edit** route on the live scratch is untouched, and that is what P28 measured.
The mechanism would generalise (a corpus digest in the same header) but the obstacle the previous builder
named is real and unchanged: the corpus's high-water mark is maintained by no in-process writer, because
ingestion is out of process.

**`H-b65-5` — I HAVE NOT TOUCHED `24DOC-P1`.** `recordLossRefusal` and `absentStoreRefusal` still quote
`docs/00` §3 for a sentence the prover measured `docs/00` does not contain. OPERATOR-lane, four of the eleven
sites frozen under `gates/`, not a builder's to settle. **New operator-facing text written this round does not
repeat the quotation** — `generationRefusal` and `generationRecoveryRoute` cite `docs/02` L5.6 and
`OPEN-FINDINGS` and nothing else.

**`H-b65-6` — ROW 8 OF THE MATRIX IS THE ONE OPEN CORNER.** §4 has the reach analysis. Chosen over bricking
pre-`24SPILL-P24` boxes; named so the choice is contestable.

**`H-b65-7` — "CARRY OUT EVERY ACT THE REFUSAL NAMES" IS NOT A SAFE GRADING RULE FOR A REFUSAL THAT OFFERS
ALTERNATIVES.** `G-ABS-e` takes every path in a verb-sentence and removes all of them — right where the only
honest act *is* a removal. `generationRefusal` offers a **restore first** and a removal **last and
conditioned**, so an extractor of that shape would carry out the destructive branch of a choice and delete a
mission the box was protecting. My own tests grade the **first** act and the destructive act separately for
this reason. **If a `G-GEN-f` is written for the recovery route it must not reuse `G-ABS-e`'s extractor
unchanged**, and this generalises: ⭐ **A GRADER THAT EXECUTES EVERY ACT A REFUSAL NAMES CANNOT READ A REFUSAL
THAT OFFERS A CHOICE.**

**`H-b65-8` — `services/knowledge/seal_crypto.go` AND `sealed_open.go` ARE `gofmt`-DIRTY AT HEAD AND WERE
BEFORE THIS ROUND.** Measured by stashing: `gofmt -e -l services/knowledge/` names the same two files with and
without my changes. Not reformatted — a reformat of `sealed_open.go` moves the lines `gates/bounded-read`'s
`g-br-c` and `g-br-g` count, and rotting two frozen mutants to satisfy a linter is not a trade to make without
the reviewer. **`gofmt -l` exits 0 either way**, which is why this has survived.

**`H-b65-9` — `Zeroize` STILL DOES NOT REMOVE THE COMMITMENT, AND THE ARTEFACT NOW CARRIES ONE MORE FACT.**
Unchanged behaviour, out of scope — but the commitment used to carry one bit and now also carries **how many
times this mission has been sealed**. It is encrypted under the mission key, so a crypto-shred destroys its
readability with everything else and no confidentiality claim changes. Named because *"the commitment carries
no mission content"* was a sentence in `seal_commitment.go` a later reader could have relied on, and it is now
qualified rather than silently false.

---

## Contract / gate observations, with the argument

No arm in `gates/seal-generation` is wrong and I am asking for no change to any of them. Two paragraphs I am
contesting in writing, as §5 and §6 invite:

1. **§5's FORWARD REPLACEMENT paragraph** — *"a fix that orders the two artefacts closes both, one that
   special-cases 'older' closes one."* This fix orders them and then **acts only on 'older'**, deliberately
   (§4). The paragraph is not wrong about the general case; it should not be read as a description of what
   was built.
2. **§5's UPGRADE PATH paragraph** asks for the reading in writing and says *"no arm here can produce one."*
   True — and the consequence is that the highest-risk behaviour in this round (**every existing mission
   bricks**) is covered only by builder tests that do not count. If any part of this round deserves a
   reviewer-authored arm at acceptance it is that one, and the fixture is three lines: `Encrypt(key, dbImage)`
   with no envelope, plus `Encrypt(key, []byte(commitmentSentinel))` beside it.

**Mutants owed at acceptance.** `CONTRACT.md` §6.4 names three and they could not have existed before: delete
the generation's advance, delete the comparison, refuse a coherent restore. **A fourth is worth writing** —
make `Seal` write no envelope when there is no record mark, which is the shape the code had until this round.
It reds nothing today except `TestASealWithNoRecordMarkStillCarriesItsGeneration` (§5), and it is the brick
this round was one line away from buying.
