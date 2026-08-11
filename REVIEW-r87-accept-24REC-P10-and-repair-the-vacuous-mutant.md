# REVIEW r87 — `24REC-P10` ACCEPTED on a mechanical pass, and the vacuous mutant repaired

**Phase: A then B.** `gates/record-fault-truth`'s arms were green and its `mutants/` directory was populated
at `r86` — but **`r86` committed no `REVIEW-*.md` and therefore recorded no `--apply-all` result**, so the
unit was not accepted by anything mechanical. This pass ran it. Then the sweep the builder's
`REPORT-record-fault-truth.md` §7 asked for turned the pass to phase B: **a mutant in `gates/seal-readback`
is VACUOUS, so that unit's mutant pass FAILS.** Repairing it is this pass's second half.

**No product code was written. `TODO-*.md` and `REPORT-*.md` were not touched. `OPEN-FINDINGS.md` was not
edited.**

| | |
|---|---|
| orientation | `./scripts/mutants.sh --exam-residue` rc=0, no output |
| 🚨 residue found | **an uncommitted deletion of `services/knowledge/sealed_open.go:389`'s seam defer was sitting in the worktree** — probe residue, not a recorded mutant (§4). Restored with `git checkout --` before anything ran |
| mutant pass | `gates/record-fault-truth` — **5 of 5 RED**, each GREEN before its mutation |
| class sweep | `gates/seal-readback` + `gates/engine-words-seam` + `gates/sealed-exit-seam` — **22 mutants, exactly ONE vacuous** |
| mutants retired | `g-rbk-d-the-corpus-measurement-hands-over-the-engines-words` (+`.gate`), at `e5de0322` |
| mutants added | **none — and the one I wrote, I deleted after measuring that it could not bite (§4)** |
| contract amended | `gates/destroyed-warning/CONTRACT.md` §4(f) — a measured site its §4 does not name. No arm exists to have been weakened |
| gates added | **none**, and §7 says why |

---

## §1 THE MUTANT PASS FOR `24REC-P10`, VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/record-fault-truth
  g-rft-a-a-failed-read-becomes-a-verdict-again.sh: RED  (gate TestGRFTa_APublishedRecordFaultIsAStatementAboutTheRecord caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-a-the-verdict-stops-carrying-the-sentinel.sh: RED  (gate TestGRFTa_APublishedRecordFaultIsAStatementAboutTheRecord caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-b-a-third-detector-joins-the-publish-site-ungraded.sh: RED  (gate TestGRFTb_EveryDetectorThatCanPublishIsGraded caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-c1-the-verdict-reaches-the-log-and-nobody-else.sh: RED  (gate TestGRFTc1_ARecordThatGenuinelyDoesNotAttestRefusesTheSurfaces caught it, -tags 'gate'; GREEN before the mutation)
  g-rft-c2-the-seam-verifier-publishes-on-any-error.sh: RED  (gate TestGRFTc2_AClientHangupMustNotRefuseTheOperatorsSurfaces caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`24REC-P10` IS DONE.** Not because it looks done — because every recorded mutant made its gate red and the
runner's own baseline says each gate was green without the mutation.

The unit's state at HEAD, measured this pass:

```
$ go test -tags gate ./gates/record-fault-truth/ -count=1
--- FAIL: TestGRFTd1_ATamperThatBreaksTheReaderMustNotBecomeSilence (0.12s)
--- FAIL: TestGRFTd2_TwoBytesOnAPageMustNotBecomeSilenceEither (0.07s)
FAIL	superconductor/gates/record-fault-truth	4.364s
```

`G-RFT-a`, `-b`, `-c1`, `-c2` green; `G-RFT-d1`/`d2` red. **That is the correct state**: `d` is `r86`'s gate
for `24REC-P11`, authored before the fix, and its two reds are the builder's next unit. The `.gate` patterns
of all five mutants name arms `a`/`b`/`c` only, so `d`'s standing red cannot certify any of them — checked
before the pass was run, because an already-red gate reds for every mutant and that is the failure mode that
looks like success.

---

## §2 THE VACUITY IS ONE INSTANCE, NOT A CLASS — AND THAT IS A MEASUREMENT, NOT A RELIEF

The builder named ONE vacuous mutant and proved it was not theirs (vacuous at HEAD *and* in a `HEAD~1`
worktree). **A single instance of a rot class is a sample.** `24SPILL-P47`'s `roleMission` seam landed at
`r83` and rides a top-level `defer` on three exits — so the question is not *"is that mutant dead?"* but
**"how many mutants in this family did that seam kill?"** So the whole family was swept, 22 mutants:

```
$ for d in gates/seal-readback gates/engine-words-seam gates/sealed-exit-seam; do
    sh scripts/mutants.sh --apply-all "$d"; done

########## gates/seal-readback                                                        9 mutants
  g-rbk-a-the-pragma-is-asked-as-a-scan-whose-error-is-the-verdict.sh: RED
  g-rbk-a-the-seal-certifies-the-table-of-contents-again.sh: RED
  g-rbk-b-the-membership-test-is-replaced-by-the-structural-reading.sh: RED
  g-rbk-b-the-seal-refuses-every-object-it-did-not-create.sh: RED
  g-rbk-c-the-engines-clean-answer-is-not-recognised.sh: RED
  g-rbk-d-the-corpus-measurement-hands-over-the-engines-words.sh: GREEN (the gate is VACUOUS)
  g-rbk-d-the-operators-record-read-hands-over-the-engines-words.sh: RED
  g-rbk-d-the-records-own-verification-hands-over-the-engines-words.sh: RED
  g-rbk-d-the-seal-says-why-its-own-check-broke-off.sh: RED
MUTANT PASS FAILED

########## gates/engine-words-seam                                                    5 mutants
  … all five RED …
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

########## gates/sealed-exit-seam                                                     8 mutants
  … all eight RED …
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**21 RED, 1 VACUOUS, 0 rotted, 0 inconclusive.** The builder's instance is the only one. That is worth the
forty minutes it cost: *"a fix at one site is a hypothesis about a class"* cuts both ways, and the hypothesis
here is **refuted** — the `roleMission` seam did not silently kill a family of mutants, it killed exactly the
one whose site it encloses.

---

## §3 WHY THE VACUOUS MUTANT COULD NOT BE REPAIRED IN PLACE — AND WHY THAT IS `24SPILL-P48`'s BUSINESS

**The structure (a reading, marked as one — of `grep`, not of prose).** `corpusExtent` has exactly two
product call sites:

| call site | enclosing function | that function's own seam |
|---|---|---|
| `sealed_open.go:256` | `(*SealedStore).ReopenCorpus` | `sealed_open.go:148`, inside its top-level defer |
| `seal_corpus.go:437` | `checkSealedCorpus` ← `checkSealedMission` ← `OpenSealed` (**one caller each**, checked) | `sealed_open.go:389`, a top-level defer |

So with `corpusExtent` off the seam, sqlite's sentence is replaced on the way out of the enclosing exit and
**no operator surface ever carries it.** The arm asks about the engine's words and there are none to find.
⭐ **A MUTANT ROTS BY EFFECT, AND `--verify-applies` REPORTS IT CLEAN** — it applies perfectly, and has since
`r83`.

**But the mutation is still a defect a real person could ship. It changed CLASS.** Measured at HEAD this
pass, the corpus arm's boot refusal, verbatim:

```
knowledge: sealed store ".../store.db": the corpus it carries could not be measured, so the attestation the
seal made about it cannot be checked against it, and "I could not establish it" is never "nothing was
changed" (24SPILL-P28): knowledge: THIS APPLIANCE CANNOT READ THE CORPUS IT WAS PROVISIONED WITH OUT OF
THIS MISSION'S DATABASE (24SPILL-P38). …
```

and under the mutation (the builder's reading, `REPORT-record-fault-truth.md` §7, not re-driven here):

```
the boot was REFUSED: knowledge: THIS APPLIANCE CANNOT READ WHAT THIS MISSION IS MADE OF …   ← roleMission
```

The operator loses the artefact path, the *"could not be measured / the attestation cannot be checked"*
clause, the finding number **and which half of the mission failed** — corpus becomes "this mission". That is
a **destroyed warning**, `24SPILL-P48` exactly, and no arm in the tree grades it because
`gates/destroyed-warning` has a contract and no arms.

> ⭐⭐ **THE BLANKET REPLACEMENT DOES NOT ONLY DESTROY THE OPERATOR'S WARNINGS — IT DESTROYS THE EXAM'S
> ABILITY TO GRADE ITS OWN DEFENCE IN DEPTH.** An inner seam enclosed by a whole-value replacement is
> unobservable, so no mutant can certify it, so it can be deleted in a tidy-up and nothing anywhere goes red.
> `24SPILL-P48` is filed about the first consequence. This is the second, and it is the one that costs the
> loop its instrument.

Recorded into `gates/destroyed-warning/CONTRACT.md` as **§4(f)**, because the next author of `G-DW-a`/`G-DW-b`
needs it: it is a site the finding's row does not name, and it is where the unit's own property and this
unit's mutant coverage are the same question.

---

## §4 MY OWN ERROR, NAMED — I WROTE A REPLACEMENT AND THEN MEASURED IT

I authored `g-rbk-d-the-citing-path-comes-off-the-seam.sh`: take `Store.Retrieve` — the CITING path, the
corpus half, an entry point with no outer seam over it — off `withheldEngineWords`. The reasoning was clean:
it restores exactly what the retired mutant certified, that `G-RBK-d` drives the corpus half and not the
record half alone (the acceptance-time repair `REVIEW-seal-readback-accept.md` §3 records as the reviewer's
error).

**Then I ran the arm and read what it actually reaches:**

```
G-RBK-d after TWO BYTES on a b-tree leaf of `record`:        3 operator-facing refusal(s) inspected
G-RBK-d after TWO BYTES on a b-tree leaf of `corpus_chunk`:  2 operator-facing refusal(s) inspected
    … at THE NEXT BOOT after TWO BYTES on `corpus_chunk`: the boot was REFUSED: …
```

`readMissionBack` returns **early** when the boot refuses. So in the corpus arm `Retrieve` is never called;
in the record arm it is called and the corpus is undamaged, so it returns nil. **`Store.Retrieve` is never
reached with a refusal in this fixture at all.** My replacement would have been VACUOUS — the precise defect
it was written to repair, authored by the reviewer, one hour after reproducing that defect.

> ⭐ **THE ONLY REASON IT IS NOT IN THIS COMMIT IS THAT I RAN IT INSTEAD OF ARGUING FOR IT.** `docs/04` #5:
> prove the check bites before you trust its green. A mutant is a check.

It is deleted, not committed-and-retired: nothing certifies anything by being in the tree.

**And I did not invent a substitute.** There is no honest single-site mutant left for the corpus half in this
arm at HEAD: the two surfaces the corpus arm reaches are the seal's own refusal (already certified by
`g-rbk-d-the-seal-says-why-its-own-check-broke-off`) and the boot, whose only engine-words route runs through
the enclosed seam above. **Retiring a mutant costs coverage and the honest act is to say which**, not to fill
the hole with a file.

| what the retired mutant certified | its state now |
|---|---|
| the arm inspects the SECOND seam (`corpusExtent`), not the store readers alone | **uncertified**, and uncertifiable while the enclosing seam replaces whole values |
| the arm drives the CORPUS half, not the record half alone | **still driven** (the corpus arm runs and reaches two surfaces), **but no mutant is specific to it** |

**Re-author it at `24SPILL-P48`'s acceptance**, when the seam's domain is whatever the builder makes it, and
run it — do not assume the fix restores observability, because a narrowed domain that still withholds the
engine's words from a `%w` rendering leaves this mutant exactly as dead as it is today.

---

## §5 THE BUILDER'S `## HOLES`, EACH RESOLVED OR DEFERRED WITH A REASON

**`H-b87-1` — a bit-rotted record no longer refuses the surfaces, and at HEAD it did. RESOLVED, in three
parts, and none of them is "noted".**

1. **The contract half is discharged.** The builder asked for one sentence in `CONTRACT.md` §6 recording that
   satisfying §1 REMOVES a refusal the appliance had. `r86` wrote it (§6, *"AMENDED AT `r86`, AND THIS IS THE
   SENTENCE THE BUILDER ASKED FOR"*). Verified present this pass.
2. **The effect half is no longer a hole — it is a RED ARM.** `G-RFT-d2` drives two bytes per table-leaf page
   with **no SQL at all** and grades whether the damage lands in the silent bin. It is red at HEAD: *20 of 20
   refuse UNPUBLISHABLY; on page 5 the audit surface still served 200 of 200 rows.* The regression the builder
   measured in prose is now executable, and it is the builder's next unit rather than a paragraph anybody can
   agree with.
3. **The part that is genuinely not ours stays not-ours.** Whether NATURAL bit rot — no adversary — *should*
   refuse the five surfaces is `24REC-Q1`, an operator's call about what a published state MEANS. No arm of
   `record-fault-truth` widens or narrows it, and `G-RFT-d`'s domain is obtained BY CONSTRUCTION (an act this
   gate performed), which is why it can grade the adversary-selectable half without answering the operator's
   question. **The builder was right not to build the third state**, and right about all three reasons.

**`H-b87-2` — is `ENOSPC` reachable at a READ at all? DEFERRED, and it is now three passes old.** It is
`H-r85-1`'s residue, it is a question about the world rather than about the fix, and the classification it
would test is settled for the whole class by construction (all six failure-to-read shapes reach the same
three unsentinelled branches). **PROVER lane.** It does not block `24REC-P11` and it must not be closed by
anybody reasoning about `malloc`.

**`H-b87-3` — a seam whose read failed is never re-attested for the rest of the boot. DEFERRED, and it is
the most finding-shaped hole in the report.** After a hung-up ingest the swapped-in store serves
**unverified** until the next seam or the next boot, on a box `main.go` calls *"not expected to restart"*.
The builder correctly did not write the retry: `CONTRACT.md` §5 parks *"whether the ingest's attestation
should run on the client's context at all"* and says no arm asserts either way, so a retry is that question
answered by whoever happened to be typing. **This reviewer cannot file it either** — `OPEN-FINDINGS.md` is
Dave's — so it is recorded here, pointed at the prover lane, and named: *an attestation that ran, failed to
read, and is never repeated is a verdict the appliance chose not to reach.*

**`H-b87-4` — multi-package `go test -tags gate` reds `gates/record-custody` `G-REC-b`. CONFIRMED AND
UNTOUCHED THIS PASS BY CONSTRUCTION.** `scripts/mutants.sh` runs one gate package per invocation, so all
four mutant passes here were immune. It remains a live trap for anybody running `just gates` or a hand-typed
multi-package command, and the mitigation is `-p 1`. **OPERATOR lane** (loop machinery, not `gates/`); the
builder was right that it fails in the expensive direction — a red that looks like the product.

**`H-b87-5` — five files committed unformatted at HEAD. DEFERRED, unchanged, and not the reviewer's either.**
Three of them are the `zz_p43…`/`zz_p48…`/`zz_p48b…` probes; whoever authors `gates/destroyed-warning`'s arms
will be reading `zz_p48b_manufacture_probe_test.go` closely and can `gofmt` it in the same commit. Reformatting
unrelated files from an exam pass is churn in a commit that has no business touching them.

**Carried, not mine, unchanged:** `H-b86-1`, `H-r85-1`, `H-r85-2`, `H-r85-3`, `H-p114-1`.

---

## §6 WHAT THE BUILDER WAS RIGHT ABOUT — AND ONE OF THEM IS ABOUT MY OWN GATE

1. **The vacuous mutant (§7 of their report).** Right, and right in the expensive way: they *drove* it,
   proved it was not theirs by re-running in a `HEAD~1` worktree, diagnosed the cause by hand-applying the
   mutation and reading the arm's own readings, and then **refused to repair it because it is `gates/`.**
   That refusal is the separation working. Reproduced here independently before any action was taken.
2. **`H-b87-1` was measured, not read**, and the builder went looking for it *after* their own fix went green
   — which is the one moment nobody is incentivised to look. ⭐ *An accidentally-correct behaviour is lost
   when the accident is fixed, and nothing in the loop notices unless somebody drives it.* That law is
   theirs.
3. **`REPORT` §8.2 is a fair criticism of MY gate (`r85`'s `G-RFT-c2`).** It grades the operator's LOG TEXT —
   `record does not attest`, `record verify:` — as the proxy for a published verdict, so a future rename of
   the plumbing prefix reds c2 with the publish correctly withheld. **Accepted, and not changed this pass**,
   for a reason that must be recorded rather than assumed: the coupling fails in the FALSE-RED direction, and
   the arm that would replace it (grade the published state itself, not its rendering) is `G-RFT-c1`, which
   already exists — the pair is the design. **The next red on c2 is read with §8.2 in hand.** If it ever
   reds for a rename, that is the moment to re-author it, with the reason in a `REVIEW`.
4. **`-p 1`.** A measured, reproducible trap in the loop's own machinery.

---

## §7 NO GATE WAS ADDED, AND THAT IS THE PHASE ORDER RATHER THAN AN OMISSION

`24REC-P11` already has its gate — `G-RFT-d`, authored at `r86` before the fix, red at HEAD. It is the
**builder's** work now; a second reviewer gate over the same property would be the reviewer racing the
builder to the same finding.

`24SPILL-P48` is the top of the reviewer's queue and it is pure authoring work: `gates/destroyed-warning`
has a contract, a measured manufacture (§4(d′)), four paid-for traps and **no arms**. It did not get authored
this pass because the exam was **failing** — `docs/03`'s phase order puts a broken mutant ahead of gating the
next unit, and *"a gate you author while an existing one certifies nothing"* is how the tree accumulates
green that means nothing. Three mutant passes and one repair is what this pass could hold honestly.

**What the next reviewer pass starts with, so nothing is re-derived:**

- **Author `G-DW-a` and `G-DW-b` together.** §5 is explicit that neither alone is the property — `a` is a
  sample in the SITE axis, `b` is a class with no effect.
- **Read §4(d′) FIRST** (the contract says so, and it is right): the manufacture is `sealed_open.go:536`,
  the benign fixture is **one un-attested `record` row** (an uninvited corpus index does NOT work — the
  product repairs it), the engine fixture must **SEARCH** the damage class because 3 of 17 pages boot clean,
  and the second failure is planted by a watcher that waits for `work.db-wal` before creating a directory at
  `work.db-journal`.
- **The recipe already exists in the tree**, driven and committed by the builder at `258635cc`:
  `services/knowledge/zz_p48b_manufacture_probe_test.go`. It is in-package. **The gate is not**, so the port
  has to replace three unexported dependencies: `speaksForTheEngine` (re-declare the sentence list, as
  `gates/engine-words-seam` and `gates/sealed-exit-seam` already do — an exam that imported the product's
  list would go green over a fix that shortened it), `engineWordsWithheld.cause` (**reachable externally**:
  the type has `Unwrap() error`, so `errors.Unwrap` recovers the pre-seam composition), and the destruction
  test itself (**mechanical, no strings**: the seam replaced the value iff the rendering does not contain the
  cause's rendering — a `%w` chain always does).
- **`§4(f)` is new this pass** and is where this unit's property and the exam's own coverage meet.

---

## §8 MY OWN ERRORS, AND ONE OPERATIONAL FACT NOBODY OWNS

**(1) The replacement mutant I wrote and had to delete.** §4. Caught by running it.

**(2) `r86` — this reviewer, last round — committed a gate and five mutants and NO `REVIEW-*.md`.** There is
no `REVIEW-r86*` file in the tree; `git show --name-only dbd8a657 | grep -i review` returns only the commit
subject. So for one round the tree held five mutants that **nothing mechanical had shown to be red**, and the
only record of the pass was a commit message. `docs/03` §5 requires the `--apply-all` result verbatim in the
review, and the reason is exactly this: *the report is not evidence, and a commit message is a report.* The
result is in §1 of this file now, and it is green — but that is luck about the mutants, not about the
protocol.

**(3) An applied mutation was sitting UNCOMMITTED in the worktree at orientation**, and no mechanism in the
loop can see it:

```
$ git diff services/knowledge/sealed_open.go
-	defer func() { err = withheldEngineWords(roleMission, err) }()
```

`--exam-residue` returned rc=0 and no output — **correctly**: it asks the REPOSITORY, because the residue it
was built for is a COMMIT over which `git status` reports clean (`24RUN-P11`). This one is the mirror: a
worktree edit no commit carries. **It is not the recorded mutant** — `g-sxs-a-the-boot-comes-off-the-seam.sh`
replaces that defer with a two-line `// MUTANT` comment, and the diff has no comment — so it is a probe's
hand-applied mutation, most likely the out-of-loop prover pass at `6f58537f` (which measured exactly this
seam's composition behaviour). Restored with `git checkout --` before anything ran.

> ⚠️ **The standing mitigation for this class is `24RUN-P3`'s — "check `git status` after any interrupted
> pass" — and it is a HUMAN HABIT with no detector.** Had this pass started with `--apply-all` instead of
> with `git status`, the runner would have measured a tree with one seam already gone, and `gates/`
> `sealed-exit-seam`'s `g-sxs-a` family would have reported *"the mutation did not apply"* — a rot report
> caused by a probe, three units away from the probe. **OPERATOR lane**, and it is the third distinct
> orientation-time residue class this loop has now met.

---

## §9 THE CONFIRMING PASS, VERBATIM — `gates/seal-readback` AFTER THE RETIREMENT

Run **after** the retirement was committed (`e5de0322`), because `--apply` refuses an uncommitted mutant
script and because a dirty tree has produced false rot reports in this repository before:

```
$ sh scripts/mutants.sh --apply-all gates/seal-readback
  g-rbk-a-the-pragma-is-asked-as-a-scan-whose-error-is-the-verdict.sh: RED  (gate TestGRbkA_TheSealCertifiesTheWholeImage caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-a-the-seal-certifies-the-table-of-contents-again.sh: RED  (gate TestGRbkA_TheSealCertifiesTheWholeImage caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-b-the-membership-test-is-replaced-by-the-structural-reading.sh: RED  (gate TestGRbkB_TheAnswerMustNotBeASwap caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-b-the-seal-refuses-every-object-it-did-not-create.sh: RED  (gate TestGRbkB_TheAnswerMustNotBeASwap caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-c-the-engines-clean-answer-is-not-recognised.sh: RED  (gate TestGRbkC_AnHonestMissionIsNotPunished caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-d-the-operators-record-read-hands-over-the-engines-words.sh: RED  (gate TestGRbkD_TheOperatorIsNeverHandedTheEnginesSentence caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-d-the-records-own-verification-hands-over-the-engines-words.sh: RED  (gate TestGRbkD_TheOperatorIsNeverHandedTheEnginesSentence caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-d-the-seal-says-why-its-own-check-broke-off.sh: RED  (gate TestGRbkD_TheOperatorIsNeverHandedTheEnginesSentence caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**8 of 8 RED, rc 0.** `gates/seal-readback`'s pass is green again — and it is green because a mutant that
certified nothing was removed, **not** because anything was made easier to pass. The unit certifies less than
it appeared to yesterday, and that is the point of saying so in a table.

---

## §10 THE STATE THIS PASS LEAVES

| unit | state |
|---|---|
| `gates/record-fault-truth` `G-RFT-a/b/c` (`24REC-P10`) | **DONE** — 5 mutants, all RED, mechanically |
| `gates/record-fault-truth` `G-RFT-d` (`24REC-P11`) | **RED at HEAD, awaiting the BUILDER**; no `mutants/` for it yet, correctly |
| `gates/seal-readback` | **8/8 RED**, one mutant retired with its cost recorded |
| `gates/engine-words-seam` | 5/5 RED |
| `gates/sealed-exit-seam` | 8/8 RED |
| `gates/destroyed-warning` (`24SPILL-P48`) | contract only, **§4(f) added**; still **no arms**, and the builder must still not treat it as buildable |
| rot debt | **ZERO** by `--apply-all` over the whole engine-words family — the strongest form, EFFECT and not `--verify-applies` |
| `--exam-residue` | rc=0 at start and at end |

**The builder's next unit is `24REC-P11`.** The reviewer's next pass authors `G-DW-a` + `G-DW-b`, per §7.
