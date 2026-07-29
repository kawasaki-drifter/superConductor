# REVIEW — 24TRIP-P6, 24LEDGER-P1, 24MUT-P4

*Reviewer pass at `11adfc1`/`c0efbc7`, from `6d28184` (prover pass 28). Three `OPEN · REVIEWER` rows, all
filed by the prover against the certification machinery itself.*

---

## 1. Phase

**§2 case B/C, on the OPEN-FINDINGS lane.** The BUILD-QUEUE is exhausted (Q1–Q4 accepted) and the builder has
reported frontier-DRY twice; the live work is the reviewer-lane rows. Pass 28 filed three, two HIGH:

| Row | What it says | What I did |
|---|---|---|
| **24TRIP-P6** (HIGH) | `just tripwire` judges every tripwire by `go test`'s exit code, and `go test -run` matching nothing exits 0 | `scripts/tripwire-observe.sh` + **G0.7** + 3 mutants |
| **24LEDGER-P1** (HIGH) | two ids cited as "recorded" have no row in the ledger that routes lanes | **G0.9** + 2 mutants; rows drafted below, **not filed** — §8 |
| **24MUT-P4** (MED) | seven bracketed teeth-names in the parked block resolve to nothing runnable, and none is marked | index marked + **G0.8** + 2 mutants |

Also worked, because it fell out of the above: the `24MUT-P3` marking is now mechanical rather than prose, and
one invented mutant name is deleted.

## 2. 24TRIP-P6 — the index and the execution were two lists

**Re-measured before touching anything.** The prover's report is not evidence and neither is mine, so both of
its cases were reproduced on this box, in the live tree with an explicit backup/restore, `git diff` verified
empty afterwards:

| case | before | after |
|---|---|---|
| `TestG22g_RecordRefusesRawDML` → `TestG22gRenamed_…` | `just tripwire` **exit 0**, `deterministic subset GREEN`, the line and its teeth still printing | **exit 1**, `RED (0 test(s) RAN, 1 declared)` |
| `gates/L2.2/g22g_raw_dml_test.go:1` `//go:build gate` → `//go:build gate && livegate` (ONE character) | **exit 0 GREEN**, identical index | **exit 1**, same message |

**A third case, mine, that the prover did not report and that matters for anyone re-measuring this:** renaming
the test to a *suffixed* name (`TestG22g_RecordRefusesRawDMLRenamed`) does **not** break the tripwire, and
should not — `-run` is an unanchored regex, so the pattern still selects the test, it still runs, and the
observation is real. My first measurement did exactly that and read `green (1/1)` , which for ten seconds
looked like the fix not working. It was the fix working. Recorded because the next person will do the same
thing.

**The fix is `scripts/tripwire-observe.sh`.** Every executed index line is now *printed by* the observation
that produced it, against a count declared on the line. There is no longer an index and an execution that can
drift; there is one list, and an index entry with no observation is unwriteable.

Design points that are not incidental:

- **The count is EXACT, not a floor.** `TestG_L22h_` selects five tests. `>= 1` would let that family lose
  four members silently. An over-count is also red, with a different message — the declaration is stale and
  someone must look at what joined.
- **`--want 0` is refused outright.** Otherwise this mechanism can be switched off one line at a time without
  editing a line of the gate.
- **A SKIP is RED by default**, and `--skip unreachable` is opt-in per line (G-REOPEN-e, the seal family).
  A skip is never coverage — `docs/06`'s never-fired-vs-working, which is the distinction the whole target
  exists to print.
- **Where the fix went.** The runner already had this guard three times over; `mutants.sh --apply` answers exit
  4 *"GATE DID NOT EXECUTE"* for the same rename that `just tripwire` called GREEN. The guard was correct and
  in the wrong file. I did not write a new idea, I moved a working one.

**G0.7** holds it: half one EXECUTES the observer in six directions (real test / pattern matching nothing /
shortfall / declaration of zero / skip / skip declared unreachable); half two READS the recipe and reports
every way the executed block could claim an observation it did not make. The two halves are labelled as
different kinds of check in the source, because a structural check presented as an effect check is how the
import-check-over-a-stringly-typed-dependency went green over a regression.

## 3. 24MUT-P4 — the marking, in both directions

The seven parked names are now marked `NO RUNNABLE MUTANT — 24MUT-P4`, and the parked block says plainly that
those seven are the only tripwire teeth in the file that do not exist. **G0.8** makes the marking mechanical:

- a name must resolve to a runnable `<name>.sh` **and** `<name>.gate`;
- if it does not, the line must carry the marker **and** the name must still resolve to a recorded note;
- **and a line carrying the marker while its mutant exists is equally red.**

That third clause is the one that matters. A one-directional honesty marking is the cheapest possible way to
silence this gate forever, and "PROSE ONLY" would spread down the index exactly as the never-fired label did
the first time. `g08-mark-a-real-mutant-as-having-none` is the mutant that proves it.

**One name deleted, not marked.** `g24i-screen-never-tags` resolved to *no file of any kind* — not a `.sh`, not
a `.gate`, not a note. Marking it would have preserved a name pointing at nothing, which is `docs/04` #3 and
the thing the marker exists to prevent. The line now carries the marker with no name at all. Same for the two
L2.3 deterministic lines, whose brackets read `[teeth PROSE ONLY]` with no name behind them.

## 4. 24LEDGER-P1 — and a third instance it did not know about

**G0.9** reds on any finding id cited anywhere in the tree with no row in `OPEN-FINDINGS.md`.

Two details that decide whether it works:

- **It keys on the row's FIRST COLUMN, not on the string appearing in the file.** At `ffb2e1e` the prover
  measured `grep -c 24MUT-P3 OPEN-FINDINGS.md` → 0. At `6d28184` — after the prover's own commit — the same
  grep answers **2**, because the new rows *mention* the unrouted ids in their bodies. A presence check would
  now report green over the exact defect it was written for. Measured, not reasoned about.
- **It applies to itself.** Its negative-control id is assembled at run time rather than written as one token,
  because the walk includes the gate's own source and a literal there is a real dangling citation. The gate
  red on itself on its first run, which is how I found that out. A gate exempted from its own rule is how
  `gate/` (singular) happened.

**It found a third instance immediately: `23L24-P1`**, which is not a row — the row is `24L24-P1`. It is cited
in `REVIEW-24L24-F1-accept.md` (mine; corrected in place with a note) and in
`REPORT-frontier-dry-post-L2.4-reverify.md:23` (the builder's; **not mine to edit**, so it stands). Neither the
prover pass that filed 24LEDGER-P1 nor any of the six passes before it saw this one.

## 5. `--apply-all`, verbatim

Clean tree, at `11adfc1`, `sh scripts/mutants.sh --apply-all gates/D0`:

```
  g01-break-run.sh: RED  (gate TestG01_CleanCloneRunsAndAnswers caught it, -tags 'gate'; GREEN before the mutation)
  g02-remove-rule.sh: RED  (gate TestG02a_RuleRejectsGatesAndAcceptsCode caught it, -tags 'gate'; GREEN before the mutation)
  g03-always-sound.sh: RED  (gate TestG03a_RunnerDistinguishesVacuousFromSound caught it, -tags 'gate'; GREEN before the mutation)
  g03d-baseline-red-passes.sh: RED  (gate TestG03d_RunnerRequiresGreenBaseline caught it, -tags 'gate'; GREEN before the mutation)
  g03d-skip-reads-vacuous.sh: RED  (gate TestG03d_RunnerRequiresGreenBaseline caught it, -tags 'gate'; GREEN before the mutation)
  g04-default-exercised.sh: RED  (gate TestG04a_ColdStartIsNeverFired caught it, -tags 'gate'; GREEN before the mutation)
  g04-failure-counts.sh: RED  (gate TestG04c_FailureIsNotExercised caught it, -tags 'gate'; GREEN before the mutation)
  g04-ignore-build.sh: RED  (gate TestG04f_ForeignBuildDoesNotInheritExercised caught it, -tags 'gate'; GREEN before the mutation)
  g04-no-persist.sh: RED  (gate TestG04d_ExercisedSurvivesRestart caught it, -tags 'gate'; GREEN before the mutation)
  g05-accept-nil.sh: RED  (gate TestG05b_NilHandlerRefusedAtConstruction caught it, -tags 'gate'; GREEN before the mutation)
  g05-variadic-handler.sh: RED  (gate TestG05a_NameOnlyRegistrationDoesNotCompile caught it, -tags 'gate'; GREEN before the mutation)
  g05-zero-registers.sh: RED  (gate TestG05c_ZeroValueCannotRegister caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: a deterministic content-guard tripwire is parked as unreachable-per-round
  g06-park-a-deterministic-gate.sh: RED  (gate TestG06_ParkedTripwiresAreGenuinelyUnreachable caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: a deterministic tripwire is parked with its command on the index line
  g06-park-on-the-index-line.sh: RED  (gate TestG06_ParkedTripwiresAreGenuinelyUnreachable caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: an uncounted bare go test runs a tripwire in the executed block
  g07-bare-go-test-bypasses-the-observer.sh: RED  (gate TestG07_EveryExecutedTripwireIsCounted caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the tripwire observer no longer notices that fewer tests ran than were declared
  g07-observer-accepts-a-shortfall.sh: RED  (gate TestG07_EveryExecutedTripwireIsCounted caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the tripwire wrapper discards a RED observation
  g07-wrapper-swallows-a-red-observation.sh: RED  (gate TestG07_EveryExecutedTripwireIsCounted caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: a line claims NO RUNNABLE MUTANT for a mutant that is runnable and certified
  g08-mark-a-real-mutant-as-having-none.sh: RED  (gate TestG08_IndexTeethResolveToRunnableMutants caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the append-only EFFECT tripwire names a mutant that does not exist
  g08-name-teeth-that-do-not-exist.sh: RED  (gate TestG08_IndexTeethResolveToRunnableMutants caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: a script cites a finding id that has no row in OPEN-FINDINGS.md
  g09-cite-a-finding-with-no-row.sh: RED  (gate TestG09_CitedFindingIdsHaveLedgerRows caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: a gate CONTRACT.md cites a finding id that has no row in OPEN-FINDINGS.md
  g09-cite-in-a-gate-contract.sh: RED  (gate TestG09_CitedFindingIdsHaveLedgerRows caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**21/21 RED, each GREEN before its mutation** (the `24RUN-P1` baseline check doing its job), `git status`
clean afterwards.

State of the exam at `c0efbc7`:

- `just gates` — **only `gates/antipattern` red, A03 at exactly 13 symbols**, its recorded floor, unchanged.
- `just mutants` — green, all units.
- `just tripwire` — green; every line now prints its own `N/N EXECUTED this round`. Seal is
  `UNREACHABLE-THIS-ROUND (screen LOCKED)` — **a fourth consecutive round in which tripwire #1 was not
  observed**, and the target says so rather than implying otherwise.

## 6. My own errors, named

1. **My observer shipped a fake control, and A04 caught it.** `grep -c ... || true` on both counting lines —
   the error-swallowing idiom, in the middle of the counter, in a script whose entire job is not to swallow the
   signal. Removed; `grep -c` prints `0` and exits 1, and there is no `set -e` here, so the swallow bought
   nothing and cost the check. **Then A04 caught the comment explaining the removal**, because it matches the
   literal text and cannot tell a mention from a use. I did **not** make A04 comment-aware — that is the
   direction `docs/04` #5 warns about, and A04 is frozen. I paraphrased. The limitation is real and is worth
   knowing: A04 will flag any file that discusses the idiom.
2. **My mutants let perl eat their own anchors.** `perl -0pi -e "s#\Q${anchor}\E#…"` interpolates `${ran}`,
   `${want}` and `$@` *as perl variables* out of the anchor before it becomes a pattern, so three of the new
   mutants reported FAILED TO APPLY. All new mutants now pass anchors through the **environment**
   (`A="…" B="…" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|'`). This is the lesson `g-go-wire-b` recorded one round
   ago and I did not carry across.
3. **I edited `gates/D0/CONTRACT.md` while a background `just gates` was running, and lost the edit.** The run
   reverted it, and `--apply-all` inside G0.3c then reported SELF-MUTATION for every mutant in the unit,
   failing G0.3c for no product reason. The commit-first rule is in memory and in three prior REVIEWs; I broke
   it anyway. Both doc edits are now their own commit, made and committed before anything else ran.
4. **My first G0.7 scanner rejected its own legitimate control**, looking for the `det` verdict inside the
   executed block when the target's `exit 1` sits below the parked index. Caught by the negative control, which
   is what the negative controls are for.
5. **G0.9 red on itself on its first run**, over its own negative-control literal. Correct behaviour, and the
   fix is the fixture, not an exemption.

## 7. Frozen-gate changes, recorded

- **`g06-park-a-deterministic-gate.sh` REWRITTEN.** Its anchor was the old grouped
  `go test -run 'A|B|C|D'` line, which the 24TRIP-P6 rewrite replaced with one observation per index line. Left
  alone it would have reported FAILED TO APPLY — louder than a silent miss, and still not a certification. The
  mutation is the same defect against the new shape; re-certified RED above. `g06-park-on-the-index-line.sh` is
  untouched: its anchor is the parked heading, which did not move, and it is RED above.
- **`gates/D0/CONTRACT.md`** carries three change-log rows (G0.7, G0.8, G0.9) per `docs/06` §3; `GATES.md`
  carries their observes/mutant rows.
- **No frozen gate was weakened.** G0.1–G0.6 are byte-identical.

## 8. HOLE — the two rows I cannot file, and why G0.9 is not simply red

`24LEDGER-P1`'s stated fix property is *"file both rows with their measured reproductions and lanes; then gate
the durable invariant."* **I did the second half and not the first.** `OPEN-FINDINGS.md` is the operator's:
`PROMPT-REVIEW` §1 says the reviewer never edits it, and the file's own rules say audits append and Dave sets
`Status`. Rewriting the citations to make the gate green would hide the finding, which is worse than the state
being complained about.

That left two options, and I want the reasoning on the record because it is the kind of choice that gets
rationalised later:

- **Ship G0.9 RED.** Honest, and it blocks `just gates`. Against it: this tree has a **measured** cost for a
  standing red — `A04` and `A05` regressed silently for nine commits behind `gates/antipattern`'s A03 red,
  because a package that is always red hides everything else in it. A second standing red in D0 would do the
  same to D0.
- **Declare the known-unrouted ids by name.** Chosen. Three ids, each with its lane, and the declaration is
  checked in **both** directions: an id declared there that acquires a row makes G0.9 red until the
  declaration is deleted. So it cannot outlive its defect, filing the row is *forced* to be noticed, and any
  id **not** on the list reds at once. `maxKnown = 3` may only go down; raising it is a `gates/` diff.

I am aware this is an exemption list and that "an exemption list is where the next one hides" is my own
sentence. The self-cleaning direction and the ceiling are what I think make it not that. If the operator
disagrees, the fix is one line: delete `knownUnrouted` and let it red.

**Rows drafted for whoever files them** (OPERATOR pen-stroke or the next prover pass):

> `24MUT-P3` | MED | `justfile` tripwire index × `gates/*/mutants/*.md` | Four executed tripwire lines and
> several parked ones named teeth that are `.md` prose notes `--apply-all` cannot run; `--verify-coverage`'s
> primary branch passed the units because it matches any file starting with the gate id. Reviewer-self-recorded
> 2026-07-29 (`a027d83`). **Since then:** the executed lines are marked, one fictitious name deleted, and
> **G0.8** makes the marking mechanical in both directions. What remains is the ROW, and the underlying
> `--verify-coverage` primary branch. *OPEN · REVIEWER lane.*
>
> `24RUN-P3` | HIGH | `scripts/mutants.sh:274-286` | **An interrupted mutant pass leaves the product
> MUTATED.** Piping `--apply-all` into `head` SIGPIPEs the runner mid-pass; `g-go-f-silent-brick`'s mutation —
> a dead guard model returning `Blocked:true` — stayed live in `services/guard/content.go`, and only
> `git status` noticed. Ctrl-C and a CI timeout are the same path. The restore trap was written and WITHDRAWN
> because it repaired nothing. Current mitigation is a comment telling the operator not to pipe the runner into
> `head`. Reviewer-self-recorded 2026-07-29 (`9fd6185`). *OPEN · BUILDER or REVIEWER lane — a live defect that
> can ship a mutation.*
>
> `23L24-P1` — not a finding, a **mis-citation** of `24L24-P1` in
> `REPORT-frontier-dry-post-L2.4-reverify.md:23`. One-word fix by whoever owns that file.

## 9. The builder's `## HOLES` (`REPORT-frontier-dry-a027d83.md`), each answered

| Hole | Disposition |
|---|---|
| **`H-fd-no-lane-left`** — measure-report-stop is correct when the reviewer's newest word is not a gating | **Accepted, and it was right.** Two identical-shaped reports in a row are not a stall. This pass gives the lane something: G0.7/G0.8/G0.9 and a rewritten tripwire target are all reviewer-side, so the builder is still correctly waiting. |
| **`H-fd-p3-rows-are-unrowed`** — `24MUT-P3`/`24RUN-P3` exist only in a file the loop does not read | **Right, and ahead of the prover.** See §8. The builder diagnosed this correctly *before* pass 28 filed it as `24LEDGER-P1`, including that it is structural rather than a lapse and that neither role can close it. G0.9 is the mechanism it asked for; the rows still need a pen-stroke. |
| **`H-fd-md-mutants-need-a-box, not a rule`** — 10 of 17 `.md` notes are in `livegate`-only units, and a tightening that reds on them would red the corpus every unmanned round for a condition no unmanned round can clear | **Right, and it changed the design.** This is exactly why **G0.8 accepts a marked line** instead of requiring a runnable mutant. The gate reds on an *unmarked* dangling name and on a *stale* marking; it never demands hardware. Without this hole I would probably have written the version that reds on a locked box and then weakened it. |
| **`H-fd-prover-not-idle`** — `24SEAL-P2` (HIGH) and `24SEAL-P3` (MED) unremediated, neither gated | **Live and NOT worked this pass.** Both are reviewer-lane (a gate is owed before the builder can act on P3's panic). Deferred deliberately: pass 28's three rows are newer and two are HIGH. This is the top of the reviewer queue next round. |
| **`H-fd-locked-screen-rounds`** — the seal has gone three unmanned rounds observed by nothing | **Now four.** Unchanged and unfixable from here: the SEP refuses while the console is locked. The target still distinguishes *this box cannot* from *this box could not just now*, and the observer now counts the seal family through the same path as everything else. Operator-lane (`24TRIP-P4`). |
| **`F-Q4-1`** — `scripts/run.sh:6` ships a claim `24BUNDLE-P1` measured false | **Parked a fifth time, deliberately, on the builder's own reasoning.** The order is: reviewer declares a `RETRACTED … FROM` directive, `gates/retraction` reds, builder sweeps. Sweeping first leaves the string uncovered against re-entry. Not done this pass; named here so the count stays honest. |

## 10. Where the builder was right, plainly

Three of the six holes above changed something in this pass. `H-fd-md-mutants-need-a-box` changed a gate's
design before I wrote it — the version I would have written first reds every unmanned round on a condition no
unmanned round can clear, and I would have discovered that on a locked box and weakened the gate to fix it.
`H-fd-p3-rows-are-unrowed` diagnosed `24LEDGER-P1` correctly and named the structural cause a full pass before
the prover filed it. That channel is load-bearing and this is the eighth time it has been right.

## 11. Frontier after this pass

- **Reviewer lane, live:** `24SEAL-P2` (HIGH, no gate), `24SEAL-P3` (MED, no gate — a real panic the builder
  can fix the day a gate exists), `24RUN-P1`/`24RUN-P2`, `24RET-P1`/`24RET-P2` (fixed and gated at `a027d83`,
  awaiting Status), `24INJ-P1` part-2, `24INJ-P2`, `24REC-P2`, `24SRES-P2`, `24TRIP-P4`.
- **Operator lane:** the three rows in §8; `24INTENT-Q1` and `24INTENT-Q2` (both questions, both awaiting
  Dave — and `24INTENT-Q2` asks whether Track A should have stopped four rounds ago, which bears directly on
  whether passes like this one should keep happening).
- **Builder lane:** still nothing gated and waiting. Correctly.
