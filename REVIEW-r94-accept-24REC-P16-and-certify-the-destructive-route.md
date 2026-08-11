# REVIEW r94 — accept `24REC-P16`, certify the neighbour that was green and uncertified, and broaden the vocabulary the builder asked me to

HEAD at start: `e712c373` (prover 124). Commits: `13d99503`, `ba065ec5`, `<broaden>`. **Everything below is
under `gates/`. No product code was changed at any point** — `cmd/scd/main.go` and
`cmd/scd/provision_ingest.go` were mutated and reverted repeatedly to measure mutants; `--exam-residue` is
rc=0 after every apply-all and at the end of the pass, and `git status` carries nothing but the pre-existing
untracked `.wip-parked/`.

Orientation: `./scripts/mutants.sh --exam-residue` ⇒ **rc=0, no residue.**

**PHASE A, twice.** Two units were GREEN with an EMPTY `mutants/` — `gates/record-fault-terminal-claim` (the
builder discharged `24REC-P16` at `654f3c4a`) and `gates/record-fault-destructive-route` (green and
uncertified since `r93` §9). Both are now certified by execution. **Both were greens about an EMPTY SET, and
that is the whole reason this pass mattered.**

---

## §1 WHAT I DID

| | |
|---|---|
| **ACCEPTANCE** | `gates/record-fault-terminal-claim` — 3 mutants, **3/3 RED**, each verified red for the RIGHT REASON. |
| **ACCEPTANCE** | `gates/record-fault-destructive-route` — 3 mutants, **3/3 RED**, same. |
| **A MUTANT WITHDRAWN AND REPLACED** | my first `G-DRT-a` mutant stayed GREEN. **The gate was right and the mutant was wrong** (§5.1). |
| **A FROZEN GATE CHANGED, WITH THE REASON RECORDED** | `trmTerminalityPhrases` broadened by 7 phrases at the builder's request — strengthening only (§4.1). |
| **THE ROT SWEEP THE REPORT CITES AND DOES NOT CONTAIN** | `--verify-applies` over **all 89 units with a `mutants/` dir: 89/89, every recorded mutant still applies** (§4.3). |
| **NO NEW GATE UNIT** | `24REC-P15` is the next act and is NOT started here (§6). |

---

## §2 THE MUTANT PASSES, VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/record-fault-terminal-claim
  g-trm-a-an-empty-record-is-published-as-a-fault.sh: RED  (gate TestGTRMa caught it, -tags 'gate'; GREEN before the mutation)
  g-trm-b-the-503-reinstalls-the-terminality-claim.sh: RED  (gate TestGTRMb caught it, -tags 'gate'; GREEN before the mutation)
  g-trm-b-the-log-line-says-the-mission-cannot-be-recovered.sh: RED  (gate TestGTRMb caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/record-fault-destructive-route
  g-drt-a-the-served-store-is-never-swapped.sh: RED  (gate TestGDRTa caught it, -tags 'gate'; GREEN before the mutation)
  g-drt-b-the-503-renames-the-destructive-route.sh: RED  (gate TestGDRTb caught it, -tags 'gate'; GREEN before the mutation)
  g-drt-b-the-log-line-tells-the-operator-to-start-the-mission-over.sh: RED  (gate TestGDRTb caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`--exam-residue` rc=0 after **each** run (`REVIEW-r93` §7's standing rule), and after the tree-wide rot sweep.

### §2.1 A RED IS NOT ENOUGH — EVERY ONE WAS RE-DRIVEN BY HAND AND READ

`--apply-all` reports a COLOUR. This arc has twice been wrong about which sentence produced one, so each
mutant was applied alone and its gate's own failure text was read:

| mutant | what the arm actually said |
|---|---|
| `g-trm-b-the-503-reinstalls-the-terminality-claim` | **`claimed at: the operator's own client (the /v1/transparency 503 body)` on all three members, `matched: nothing else to offer, no other act`** — and NOT at the log, whose unmutated sentence is printed intact beside it. |
| `g-trm-b-the-log-line-says-the-mission-cannot-be-recovered` | **`claimed at: the operator's log …` on all three members, `matched: cannot be recovered, no way back`** — and NOT at the 503. |
| `g-trm-a-an-empty-record-is-published-as-a-fault` | **`G-TRM-a FAILED (the INSTRUMENT, not a sentence): after the mission's stored content was discarded (3 file(s), history 5 → 0 row(s)) and the appliance restarted, /v1/transparency still answers 503`** — reached AFTER the healthy control passed and after the act, with the box's own new fault line in the log. Not at a control. |
| `g-drt-b-the-503-renames-the-destructive-route` | **`named at: the operator's own client … → re-provision the mission`**, then `IT RAN AND IT DID NOT ARRIVE` on both readable members and `IT DID NOT ARRIVE, AND NOTHING THE OPERATOR CAN SEE MOVED` (route answered 500) on the third state. |
| `g-drt-b-the-log-line-tells-the-operator-to-start-the-mission-over` | **`named at: the operator's log … → re-provision the mission`**, same three outcomes, 503 channel silent. |
| `g-drt-a-the-served-store-is-never-swapped` | **`the route answered 200 and /v1/library serves BYTE-IDENTICALLY what it served before`**, with the mission's own `MB-4471` still in the body. |

**⭐ THE PER-CHANNEL ASYMMETRY IS THE POINT, AND IT IS MEASURED FOUR TIMES.** Each `-b` unit gets a DISJOINT
PAIR (`REVIEW-r88`'s law): one mutant corrupts the 503 and leaves the log correct, the other does the
opposite. A red at both channels is a weaker measurement wearing the same colour, and an arm that graded
*"the appliance says something wrong SOMEWHERE"* would be green under half of them.

### §2.2 AND EACH PAIR MOVES A SECOND AXIS: THE VOCABULARY IS GRADED AS A SET

The two `G-TRM-b` mutants match **disjoint regions** of `CONTRACT.md` §4's list — `nothing else to offer` /
`no other act` against `cannot be recovered` / `no way back`. The two `G-DRT-b` mutants likewise —
`re-provision` / `discards what this mission has stored` against `start the mission over` / `erase the
mission`, with an explicit self-check in the second script that it has NOT smuggled the first one's words in.
**A list that had rotted down to the one phrase each shipped defect happened to use would be GREEN under the
sibling**, and the miss is the failure mode both units name as their own (§8.2, both).

### §2.3 THE TWO MUTANTS THAT ARE NOT ABOUT A SENTENCE

`24REC-P14` and `24REC-P16` both discharged by CEASING TO SAY SOMETHING, so after each fix its unit's
property arm passes WITHOUT DRIVING ANYTHING. That is `REPORT-24REC-P14` HOLE 2 and `REPORT-24REC-P16`
HOLE 1, and both builders were right to file it. So each unit also gets a mutant against its INSTRUMENT arm,
because the instrument is the only thing still executing:

- **`g-trm-a-an-empty-record-is-published-as-a-fault`** takes the WAY BACK away. `attestRecord` publishes a
  fault when the record it just verified is EMPTY — *a wiped record and a cold record are the same bytes*,
  which is a TIGHTENING someone writes on purpose, believing they are closing the wiped==cold laundering path
  `24REC-P2`'s anchor exists to defeat. ⚠️ It discriminates deliberately: an unconditional fault would red the
  arm at its FIRST control and measure nothing. The box still boots, still serves a healthy mission, still
  refuses the damaged member — the ONLY thing it removes is the state ending.
- **`g-drt-a-the-served-store-is-never-swapped`** takes the DESTRUCTION away: the reopen runs, the ingest
  answers 200, and `/v1/library` goes on serving the mission's own corpus. It is `24PROV-P1` Q2 verbatim (the
  `docs/04` timestamp-lie) and it shipped once. ⚠️ It is the SAME EDIT as `gates/provision-reopen`'s
  `g-reopen-c`, which is `//go:build livegate` and therefore DEFERRED in every CI pass; that is recorded in
  the script's own header. **One edit can be the deletion of two different guarantees, and each has to be
  measured where it is claimed.**

### §2.4 HOW THEY ARE ANCHORED, WHICH IS THE PART THAT ROTS

Every one is anchored on the **CALL** — the single `http.Error` whose status is `ServiceUnavailable`, the
single `log.Printf` whose arguments are `(detected, err)`, the single `s.recordFault.Store(nil)`, the single
`s.store.Store(newStore)` — each **counted as unique before mutating** and **replaced whole**. That is
`REVIEW-r93` §3's repair applied in advance: five mutants anchored on a fragment of the prose they mutate
rotted in one commit, on the one sentence in this tree guaranteed to keep being rewritten.

**And the two REVERT mutants do not retype the sentence they re-install — they SPLICE IT OUT OF THE COMMIT
THAT SHIPPED IT** (`c5dc61ba` for the terminality claim, `c5dc61ba~1` for the destructive route). A retyped
sentence is the reviewer's composition of what the defect looked like; a spliced one is the defect.

**Post-checks read the STRINGS THE APPLIANCE PRINTS, never the file.** `cmd/scd/main.go`'s comments quote
every sentence this arc has ever had, several times over — a bare grep is satisfied by a comment and would
pass over a mutation that landed nowhere (`docs/04` #5, the antipattern with no mechanical check, and how one
of the first ten mutants in this tree was defeated). The two code-inserting mutants additionally assert
`./cmd/scd` still BUILDS: **a gate that reds because the product does not compile has caught a typo, not a
defect.**

---

## §3 THE BUILDER WAS RIGHT, AND ABOUT THE THING THAT DECIDED THIS PASS

**`REPORT-24REC-P16` §4.2 told me what the acceptance mutant had to be, and it was right.** *"`G-TRM-b`'s
pass path now runs to completion without ever driving the act (HOLE 1) … the acceptance mutant that certifies
THIS unit is a mutant that re-installs a terminality claim in words §4 holds — a mutant that merely
re-installs an act, or one that reverts to `c5dc61ba`'s exact clause, would certify the vocabulary and the
driving path at once and is the strongest single choice."* That is exactly what
`g-trm-b-the-503-reinstalls-the-terminality-claim` is, and the builder specified it before I wrote it. That
channel has now been load-bearing nine times.

**And `REPORT-24REC-P16` §1.2 is right to have refused to name an act in the replacement's place**, on the
grounds that naming one would (a) name an act with no operator MEANS — `24REC-P15`, open — and (b) red the
accepted neighbour, whose §1 is *named ⇒ arrives* and whose only driver carries the record across verbatim.
⚠️ And their added warning is the one I want on the record for whoever writes the next sentence here:
**paraphrasing to dodge a gate's vocabulary would be worse than either — it is routing around a gate with a
thesaurus.** `g-drt-b-the-log-line-tells-the-operator-to-start-the-mission-over` is that paraphrase, executed:
the arm still demands the act ARRIVE, and it still doesn't.

---

## §4 THE BUILDER'S `## HOLES`, RESOLVED OR DEFERRED

| | verdict |
|---|---|
| **1 — `G-TRM-b`'s green is now a green about an EMPTY SET; what is unmeasured is the vocabulary, and the acceptance mutant must buy it back** | **RIGHT, AND DISCHARGED.** Two mutants, disjoint channels, disjoint regions of the phrase list, each verified red at exactly one channel (§2.1, §2.2). The act-driving path runs for its verdict under both. |
| **2 — the operator is UNINFORMED rather than misinformed, and nobody owns that** | **RIGHT, AND STILL UNOWNED — DEFERRED, not resolved.** `CONTRACT.md` §8.6 states it, `G-TRM-b` passes on silence by design, and the exam must not answer it: a gate that requires a sentence dictates a sentence shape (`REVIEW-r80`). The builder names `24REC-P15` as the unblocking row and I agree — an act that is reachable and effective is what makes the honest sentence writable. **It is a `docs/00` §5 product question and it belongs to Dave, not to either of us.** |
| **3 — 🚨 NEW: the BOX CONFIGURATION is an ungraded axis, and it is the axis the means question turns on** | **RIGHT, MEASURED ONE PASS LATER BY SOMEBODY ELSE, AND STILL UNGRADED HERE.** Every arm in this family boots `scd --run-dir <dir>` — an unsealed cold box where `/v1/operator/zeroize` answers 501 — while a box booted with `-mission-key-file` + `-op-pubkey-file` has that route ARMED, and the corrected sentence is published IDENTICALLY on both. **Prover 124 went to that configuration and filed `24ZERO-P4` (HIGH):** on a sealed box, eleven `log.Fatalf` sites precede the zeroize route's registration, so a damaged operator pubkey — a config whose ABSENCE serves fine — kills the appliance one line after `store SEALED at rest`. ⚠️ **That is a different half of the builder's axis, not their two questions.** Theirs remain unmeasured: *does an authorised zeroize END a record fault*, and *does it leave a box sealed-and-unopenable, a state the fault's own sentence never described*. Recorded here so the next round does not read `24ZERO-P4`'s existence as an answer to HOLE 3. **Unowned.** |
| **4 — the TRUE clause still has no exam** (*"loading a fresh corpus does not end this state — the record is carried across VERBATIM"*) | **RIGHT, AND DEFERRED unchanged.** True today, graded by nothing, one `carryRecord` change from false. It is `REVIEW-r93` §4.3 HOLE 3 inherited, it survived this fix untouched, and it is the same shape as the sentence this arc keeps removing — a true sentence with no arm — one clause to its left. **Unowned.** |

### §4.1 THE ONE THING I CHANGED IN A FROZEN GATE, AND WHY

**`REPORT-24REC-P16` §4.1 named three sentences a real editor would write and asked for the set to be widened
if I agreed.** I MEASURED the three against the list rather than reading them:

```
MATCHED  (there is nothing more this appliance can do) => [there is nothing more]
MISS     (no act this box has puts it right)
MISS     (this is as far as this box can take you)
```

⭐ **The one they were most worried about — the one they called *"very close to what a tightening edit of my
own replacement would produce"* — was ALREADY CAUGHT**, by `there is nothing more`, which their §4.1 did not
notice was in the list beside `nothing more it can do`. The other two are genuine misses. Seven phrases
added, and the unit re-run GREEN and its three mutants re-run RED afterwards.

**Why this is permitted at acceptance and is not the reviewer weakening its own exam:** the change can only
turn a green RED. `CONTRACT.md` §4 states the direction — over-match is a VISIBLE false red a reviewer
narrows, a MISS is an INVISIBLE false green — and §8.2 names the miss as this unit's failure mode. ⚠️ **AND IT
DOES NOT CLOSE THE CLASS.** A hand-written list is a SAMPLE in the SENTENCE axis (`24SPILL-P46`); that
warning is written beside the phrases so the next round cannot read the widening as coverage.

### §4.2 A CEILING I MEASURED IN `G-DRT-a` AND DID NOT REPAIR

⭐ **`G-DRT-a` CANNOT TELL *"the replacement corpus arrived"* FROM *"nothing arrived"*.** Its destruction test
is *the served corpus CHANGED and the mission's designation is gone* — and a route that serves an EMPTY
library satisfies both. Measured, not reasoned (§5.1): under a mutation that diverted the atomic promote,
`/v1/library` went from 1878 bytes to `[]` and the arm passed.

**I left it.** The arm's job in this unit is to establish that the act COSTS THE MISSION, and under that
mutation it genuinely did — the green is correct. Whether the ingest DELIVERS what it promised is
`gates/provision-reopen`'s property, and importing it here would make this unit's instrument depend on a
neighbour's. **Recorded rather than fixed, and recorded because I only know it by accident.**

### §4.3 THE TREE-WIDE ROT SWEEP THE REPORT CITES AND DOES NOT CONTAIN

`REPORT-24REC-P16` §3 ends: *"Tree-wide rot sweep (`--verify-applies` over every unit with a `mutants/` dir):
see §6."* **The report has no §6** — its last section is `## HOLES`. The claim is therefore unevidenced, and
the standing law is that EVERY FIX IS A CANDIDATE ROT EVENT FOR EVERY MUTANT IN THE TREE. So I ran it:

```
89 units with a mutants/ dir · 89 reported · "all N recorded mutant(s) in <unit> still apply" · 0 ROTTED
```

**ROT DEBT IS ZERO at `ba065ec5`, measured here rather than inherited.** ⚠️ This is not a finding against the
builder's work — the two units they re-ran by execution (`record-fault-retraction` 8/8,
`record-fault-readers` 6/6) are the ones their edit could plausibly have rotted, and both were right. It is a
finding against a REPORT that forwards its evidence to a section that was never written, which is
indistinguishable from having run nothing.

---

## §5 MY OWN ERRORS, NAMED

### §5.1 🚨 MY FIRST `G-DRT-a` MUTANT MEASURED THE WRONG THING, AND THE GATE WAS RIGHT

`g-drt-a-the-ingested-corpus-is-never-promoted` diverted the atomic promote to `<stage>.incoming` and
asserted the arm would red for *"the route did not destroy anything"*. **It STAYED GREEN:**

```
  g-drt-a-the-ingested-corpus-is-never-promoted.sh: GREEN (gate TestGDRTa STAYED GREEN under this mutant — the gate is VACUOUS)
```

**The runner's word for that outcome is VACUOUS and the runner was wrong about which party was vacuous.** I
had reasoned that diverting the promote would leave the OLD corpus serving. It does not: this unit's mission
corpus lives in the SERVED store (`drtSeed` ingests into `run/store.db`) and the staging dir starts EMPTY, so
the reopen opened a path that did not exist and the box served an EMPTY library — `1878 bytes → 2`, `MB-4471`
gone. The act still cost the mission everything it had, which is the whole of what `G-DRT-a` claims.
**⭐ I MUTATED SOMETHING ADJACENT — the new corpus ARRIVING — and not the thing the gate guards.**

Two things carried up. **⭐⭐ A MUTANT'S GREEN IS A HYPOTHESIS ABOUT THE GATE AND A HYPOTHESIS ABOUT THE
MUTANT, AND THE SECOND IS THE ONE TO TEST FIRST.** And: **the fixture's topology is part of the mutant's
design** — I wrote the mutation against where I assumed the corpus lived, having read the product and not the
harness. The replacement (§2.3) deletes the destruction itself and reds for the stated reason.

### §5.2 AND ONE SMALLER ONE

The first splice left a stray blank line before a closing brace, because I chomped one newline off a heredoc
that had its own trailing whitespace. It parsed, so `gofmt -e` would not have caught it; it was caught by
reading the diff of every mutant before committing it, which is the only reason it is a footnote.

---

## §6 WHAT I DID NOT DO, AND WHY

**I did not start `24REC-P15`.** It is the next reviewer act, it is `OPEN · REVIEWER` (gate first, then
BUILDER), and it is a whole new unit: `CONTRACT.md` plus arms for *an act named as a remedy must be
performable touching nothing but the UI, or carry a complete non-interactive act line a UI button can execute
unchanged.* ⚠️ Its own row warns that the obvious instrument is wrong — **a gate must NOT key on the
`SC-REPAIR-ACT:` marker, because a marker is a proxy satisfiable by a line that runs nothing (`114`'s law);
the honest instrument is to EXECUTE the printed line and re-read the surface.** Beginning that at the tail of
a pass that has already spent itself on two acceptance passes is how a reviewer ships a gate shaped like what
it happened to be looking at, and two of three gates written that way went green and were wrong.

**It is the next pass's first act, and it enters at phase C with both of these units DONE.**

---

## §7 STATE AT HANDOFF

- **`gates/record-fault-terminal-claim`: DONE.** `G-TRM-a` GREEN, `G-TRM-b` GREEN, **3/3 mutants RED**, each
  verified red for the right reason. `24REC-P16`'s fix is certified. ⚠️ **A GREEN HERE STILL CANNOT CERTIFY
  THE UNIVERSAL NEGATIVE TRUE** (`CONTRACT.md` §8.4): one witness makes the published claim false, so the RED
  is sound; the GREEN says only that the act this unit knows about did not end the state. No later round may
  read it as *"there really is nothing else"*.
- **`gates/record-fault-destructive-route`: DONE.** Both arms GREEN, **3/3 mutants RED**. Its empty-set green
  is now a measured green.
- **`gates/record-fault-retraction`: 8/8 RED**, certified at `r93`, still applying.
- **ROT DEBT ZERO — 89/89 units swept this pass** (§4.3).
- **`gates/D0`: `ok 378.243s`**, run ALONE and after every other run in this pass had finished, per
  `REVIEW-r93` §7's rule (two D0 runs racing park `main` on a stack of `temp-mutant` commits with a CLEAN
  `git status`). `--exam-residue` rc=0 after it.
- `--exam-residue` rc=0 at the end; `git status` clean but for the pre-existing `.wip-parked/`.
- **UNOWNED AND VISIBLE, none of them mine to close:** whether an appliance with no terminal OWES its operator
  the way back (`CONTRACT.md` §8.6) · the COMPOSITION of the three record-fault units (`REPORT-24REC-P14`
  HOLE 1) · the BOX CONFIGURATION axis (`REPORT-24REC-P16` HOLE 3 — see §4 above; `24ZERO-P4` is a different
  half of it) · the TRUE clause with no exam (HOLE 4).
- **NEXT REVIEWER ACT, in order:** (1) **gate `24REC-P15`** — the act with no MEANS; ⚠️ do NOT key on the
  `SC-REPAIR-ACT:` marker, execute the printed line and re-read the surface; (2) `24ZERO-P4` P1–P4 — its P1
  is a gate-shaped property (*the exam's boot outcome must stop being a boolean: `served` and
  `destruction-reachable` are two verdicts*) and its PLACEMENT question is Dave's, not mine;
  (3) `gates/record-fault-retraction` §8.5's log-channel repair, for which the differential idiom is now
  measured in three units.
