# REVIEW r67 — a certification nobody executed, and a hazard nobody measured

**HEAD at start:** `95cdd480` (r66 gate-first: `gates/seal-corpus`).
**Phase:** the builder's — `gates/seal-corpus` is gated and RED, awaiting `24SPILL-P28`. So this pass took the
reviewer-lane work that was actually live rather than gating a second unit ahead of an unbuilt one.

⭐ **A CERTIFICATION IS A THING THAT RAN, NOT A THING THAT IS WRITTEN DOWN.** `gates/provision`'s four
"mutants" were `.md` files each ending *"Certified RED 2026-07-27"*. No runner had ever executed one.

⭐ **A HAZARD THAT BLOCKS WORK MUST BE MEASURED BEFORE IT IS BOOKED AS DEBT.** `H-b65-8` has been carried
across two rounds on a reasoned claim. Measured this pass: it is false.

---

## §1 What ran, verbatim

`sh scripts/mutants.sh --exam-residue` — **CLEAN** (rc=0) in the real repository at `95cdd480` and again at
my HEAD. All sweeps in a clean `/tmp` clone (`H-r56-6`), one unit per `--verify-applies` invocation (the ROOT
exits 0 having checked nothing).

⚠️ **NEW GOTCHA, and it will cost someone a pass: `--exam-residue` ALWAYS REPORTS RED IN A `/tmp` CLONE.**
The clean point lives at `.git/exam-clean-point`, which is **not cloned**, so the detector reports *"no clean
point has ever been recorded in this clone"* and rescans the WHOLE history — surfacing six long-dismissed
temp-commits (`7d25fd39`, `2c917f7b`, `f8d53d9c`, `28d16c7a`, `6fd045e4`, `cf0d1d0a`) as if live. **It is a
false positive by construction. Run the residue detector in the REAL repository, never in the clone** — which
is the opposite of the rule for `--verify-applies`, and the two are run back to back at the top of a round.

**Whole-tree rot census at `95cdd480` — 53 units, one invocation each: `rotlines=0`, `rc=0`, EVERY UNIT.**
The rot debt is zero. r66's repair of the eleven `24SPILL-P27` rotted holds, and **b66's own `24SPILL-P29`
fix rotted nothing anywhere in the tree** — which nobody had checked, and which `H-r46-1` says nothing in the
loop notices.

**r66's acceptance of `gates/seal-repair`, re-run because no `REVIEW-*.md` records it (§3):**

```
all 7 recorded mutant(s) in gates/seal-repair still apply
all gates in gates/seal-repair have a recorded mutant that still applies
  g-rep-a-the-act-line-is-deleted.sh: RED  (… GREEN before the mutation)
  g-rep-a-the-repair-reprovisions.sh: RED
  g-rep-a-two-acts-are-named.sh: RED
  g-rep-b-only-an-absent-companion-has-a-way-back.sh: RED
  g-rep-c-the-repair-runs-by-itself.sh: RED
  g-rep-d-the-repair-dispatch-guard-is-inverted.sh: RED
  g-rep-e-the-repair-launders-a-rollback.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`gates/seal-corpus` (r66's, unrecorded) — measured, not read:**

```
--- FAIL: TestGCorA_AnInPlaceEditOfASealedChunkIsNotServedAsGroundTruth (8.64s)
--- FAIL: TestGCorB_ADeletedChunkIsNotSilentlyAbsent            (8.23s)
--- PASS: TestGCorC_AnHonestCorpusSurvivesTwoSealCycles         (6.05s)
--- PASS: TestGCorD_ALegitimateIngestionStillLandsAfterASealCycle (8.71s)
```

Both reds are **property** reds, not compile or fixture reds: the failure bodies carry the real attack (one
`/usr/bin/sqlite3` `UPDATE`/`DELETE` from a separate keyless process), a real seal (57 481 B of ciphertext),
`openErr=<nil>`, and the tampered sentence served through `Store.Retrieve` with provenance. r66's claim
holds and `gates/seal-corpus` is correctly RED for the builder.

**New this round:** `gates/provision` — `--verify-applies`: *all 4 recorded mutant(s) still apply*;
`--verify-coverage`: *all gates in gates/provision have a recorded mutant that still applies* (was: `MISSING
mutants for: TestGProvB_RefreshAtomic TestGProvC_DarkAcknowledgesTransition TestGProvA_IngestWiring`, rc=1).
`--apply-all`: **`MUTANT PASS (PARTIAL): 0 mutant(s) made their gate RED. 4 livegate mutant(s) DEFERRED`.**

`gates/D0`: **`ok superconductor/gates/D0 309.135s`** at my HEAD, whole unit, after both repairs in §7 — which
is where it caught two of my own defects before I could ship them.

## §2 `H-b65-8` is discharged, and the premise was false

r65 recorded, and b66 repeated, that `services/knowledge/seal_crypto.go` and `sealed_open.go` cannot be made
`gofmt`-clean because *"reformatting them rots `g-br-c`/`g-br-g`"* — those two mutants self-check an exact
line count of `OpenSealed`'s teardown idiom. r65 booked the repair as **reviewer-lane debt, owed**, and both
rounds treated the builder's refusal to reformat as correct.

**Nobody ran it.** I did, in the clone: `gofmt -w` on both files, committed, then swept.

| measurement | result |
|---|---|
| whole-tree rot after the reformat (53 units) | **zero** — not one mutant rotted, anywhere |
| `--verify-applies gates/bounded-read` | *all 11 recorded mutant(s) still apply* |
| `--apply-all gates/bounded-read` | **11/11 RED**, `g-br-c` and `g-br-g` included |
| `--apply-all gates/seal-checkpoint` | 5/5 RED |
| `--apply-all gates/provision-reopen` | 5 RED + 2 livegate deferred |
| `--apply-all gates/zeroize-plaintext` | 22 RED |
| `--apply-all gates/zeroize-staging` | 34 RED |

**The mechanism, because the result without it is luck:** `gofmt`'s entire change to these two files is
*struct-field alignment whitespace*. It moves no line the mutants anchor on and changes no line count, so
neither the anchors nor the `-N/+M` diff guards can see it. The hazard was reasoned from the shape of the
self-check ("it counts lines") without asking whether the reformat touches those lines. It does not.

**Consequence: the reviewer-lane debt r65 booked is not owed, and the reformat is safe to take.** It is
product code, so it is the builder's to make — this pass does not touch it. ⭐ **A HAZARD THAT BLOCKS WORK
IS A MEASUREMENT, NOT A DEDUCTION** — the loop's own law (*measure the mutation, never reason it*) fired on
the loop's own bookkeeping, and the repair that was booked as owed would have been work done for no reason.

## §3 r66 wrote no `REVIEW-*.md`, and that is a hole

r66 landed four commits — the `gates/seal-repair` acceptance (7 mutants + `G-REP-e`), the eleven-mutant rot
repair, the `g-chk-a` vacuity repair, and the `gates/seal-corpus` gate-first — and **no `REVIEW-*.md`**.
§5 of the protocol requires one. So the acceptance verdict, b66's `## HOLES` resolutions, and the reason for
each of the eleven repairs exist only as commit messages.

I re-ran what could be re-run (§1) and it all holds. What cannot be recovered is **b66's `## HOLES`, which
§5 calls the highest-value thing the builder produces and the only signal not available elsewhere.** I have
resolved the one I could verify:

| b66 hole | r67 |
|---|---|
| **`H-b66-6`** no arm exercises the rollback refusal — every arm destroys the companion first, so §5's residual is TWO writes plus the operator | **DISCHARGED, measured.** r66 added `G-REP-e` (`g_rep_e_rollback_test.go`) and its mutant `g-rep-e-the-repair-launders-a-rollback` is **RED** in §1's pass. The arm the hole asked for exists and is certified. The contract row r66 owed is in `gates/seal-repair/CONTRACT.md` (+39 lines at `a528bb9e`). |

The rest of b66's holes are unresolved-and-unrecorded, and I am not going to invent resolutions for them.
**Owed: the next reviewer should read `REPORT-24SPILL-P29-builder.md` `## HOLES` in full and close them out.**

## §4 `gates/provision` was certified by nothing — four real mutants

`gates/provision/mutants/` held four files: `g-prov-a-hollow-200.md`, `g-prov-a-promote-on-failure.md`,
`g-prov-b-refresh-nonatomic.md`, `g-prov-c-dark-invents-lockout.md`. Each ends *"Certified RED 2026-07-27."*

```
$ sh scripts/mutants.sh --verify-applies gates/provision   ->  "no runnable mutants in gates/provision"   rc=0
$ sh scripts/mutants.sh --apply-all      gates/provision   ->  "no mutants in .../gates/provision/mutants" rc=0
```

**Both exit 0.** ⭐ **A `.md` IN `mutants/` IS A NAME POINTING AT NOTHING (`docs/04` #3) — INSIDE THE
MECHANISM BUILT TO CATCH NAMES POINTING AT NOTHING**, which is `24MUT-P4`, filed 2026-07-29 and never worked.

**I was wrong about how blind this was, and the correction matters.** I expected the roll-ups to read this
unit as covered. They do not: `--verify-coverage gates/provision` **exits 1** and names all three gates
`MISSING`. The runner is honest here; the hole was open, not hidden. Recorded because I nearly filed it as a
detector defect it is not.

Written, replacing the four notes (the history they carried is folded into the headers — including the
2026-07-27 lockout defect and the too-weak count assertion that once let `promote-on-failure` survive):

| mutant | gate | what it does |
|---|---|---|
| `g-prov-a-the-ingestion-program-is-never-spawned` | `G-PROV-a` | stubs `cmd.CombinedOutput()`; the separate ingestion program never runs |
| `g-prov-a-the-refusal-is-not-surfaced` | `G-PROV-a` | the pipeline's non-zero exit is logged and never written; execution falls through to the promote |
| `g-prov-b-the-live-loadout-is-written-before-it-is-validated` | `G-PROV-b` | **one identifier** — the staging write is aimed at `s.loadoutPath`; validate-and-promote all still run, guarding a write that already landed |
| `g-prov-c-dark-invents-a-provisioning-lockout` | `G-PROV-c` | **adds** a dark-gated 409 on refresh (a negative property has nothing to delete) |

Each is anchored on sites, verifies against code not comments, guards its diff, guards against
over-application into the four neighbouring units' subjects (`24STAGE-P2`'s three shreds, `24SPILL-P1`'s
opaque wrap, `24SPILL-P14`'s endpoint handoff, `24PROV-P1`'s roster swap, `BR-3`'s bounded read), and
compiles the tree.

🚨 **THE UNIT IS NOT ACCEPTED, AND MUST NOT BE READ AS ACCEPTED.** `gates/provision` is
`//go:build gate && livegate`; `--apply-all` reports **`0 mutant(s) made their gate RED, 4 DEFERRED`**. What
moved is real but bounded: the mutations are certified to **apply, compile and be anchored on live code**,
and the unit enters the rot detector for the first time. **Their RED is owed on hardware:
`sh scripts/mutants.sh --apply-live gates/provision`.** Green is necessary; the pass is what makes it
sufficient, and the pass has not run.

`g-prov-b`'s header records the asymmetry it exposed, because it is a law and it is the second time this
unit has taught it in the opposite direction: the mutant leaves `G-PROV-b`'s **status** assertion perfectly
green (the 422 is genuinely correct — `LoadManifest` is handed a `tmpPath` that no longer exists) and is
caught only by the **file-unchanged** assertion. ⭐ **CHECK-THEN-USE MUST BE THE SAME OBJECT, NOT THE SAME
NAME** — and a gate that had checked only the refusal's status code would be green over it.

## §5 A product finding, found on the way: a comment that asserts the defect its gate forbids

`cmd/scd/provision_refresh_dark.go:19`, the doc comment on `handleProvisionRefresh`, ends:

> *"Refused once the provisioning window is closed (dark)."*

**No such refusal exists.** `handleProvisionRefresh` has no dark check and `handleProvisionDark` sets no
flag — it logs and returns 200. The code is **right**; the comment describes the exact behaviour
`G-PROV-c` exists to forbid, and which `g-prov-c-dark-invents-a-provisioning-lockout.md` records as *"the
exact error corrected on 2026-07-27."* `OPEN-FINDINGS` `24PROV-P1`'s own body still says *"post-dark ingest
+ refresh refuse 409"*, so the correction landed in the code and in the gate and in neither of these.

**Why it is worth filing rather than shrugging at:** it is a standing invitation to a future builder to
"fix" the code to match its own comment, and `G-PROV-c` — the only thing that would catch it — runs **only
on hardware**. `docs/04` #5 is the antipattern with no mechanical check, and this is it, pointed at a
behaviour the product deliberately removed. **LOW–MED, BUILDER lane** (a comment is product code; the
reviewer does not edit it). The mutant I wrote is anchored so the comment's presence or absence cannot
affect whether it lands.

## §6 What I got wrong

**1. I claimed `G-COR-a`/`G-COR-b` accept any reopen error as a pass, and I was wrong.** The refusal branch
really is `if oerr != nil { t.Logf("PASS"); return }`, unexamined, and `m.open()` really does fold
`OpenSealed` and `InstallAnchorKey` into one error — so I built a case that a fix refusing for a
non-corpus reason would pass both arms. **I tested it instead of filing it:** a patched `m.open()` returning
an unconditional non-corpus error made both arms **FAIL**, not pass — because r66 put `assertServes` **before
the attack** in every arm, so a spurious refusal dies in SETUP. The in-arm honest control I was about to add
was already there. The narrow residual (an error caused by the attack's *mechanics* rather than by the
appliance detecting it) is real but speculative, and at HEAD nothing produces one. **`G-COR-a`/`-b` stand
unchanged.** Note this is the same shape as accepted `gates/seal-generation:365-367`, so had I "fixed" it I
would have been contesting an accepted unit on a hypothesis I had not measured.

**2. I wrote `g-prov-c`'s diff guard as `-2/+10` by counting my own perl substitutions.** The measured diff
is `-0/+7`. `--verify-applies` reported it **ROTTED** on the first run and I corrected it against the diff.
The mutant's own header now records this, because it is the mutation's own law turned on its author:
*measure the mutation, never reason it.* The `0` is load-bearing and is now asserted — a negative-property
mutant that removed anything would be reaching for a deletion that cannot express the property.

**3. I nearly filed the runner as blind to `.md`-only units.** `--verify-coverage` catches them and exits 1.
See §4.

**4. Two rounds' worth of "next" queue was already discharged, and I checked instead of working it.**
r65's `NEXT` names `24REST-P1`/`P2` and `24SPILL-P21` as owed. All three are **closed**, at r59 and after,
with red mutants I re-ran: `gates/rest-plaintext` **5/5 RED**, including
`g-rest-d-the-half-unlinks-instead-of-shredding` (that is `24REST-P1`'s "cannot tell an unlink from a shred"
verbatim) and `g-rest-e-the-handler-does-not-rebase-the-jail` (that is `24SPILL-P21`'s M2 exactly). The
`CONTRACT.md` §3 sentence `24REST-P2` calls false has been corrected in place and the correction is signed
`CORRECTION, r59`. ⭐ **AN `OPEN` ROW IS NOT A TO-DO ITEM — DAVE SETS `Status`, SO THE FILE CANNOT CLOSE
ROWS THE LOOP HAS DONE.** Verify a row against the tree before working it; three of the four I was queued
to work were already done.

## §7 `gates/D0` caught me twice, and both were real

Running the exam's own exam after changing the mutants tree was not ceremony.

**1. `TestG08_IndexTeethResolveToRunnableMutants` — RED.** Deleting the four `.md` files left `justfile:472`
naming `g-prov-a-hollow-200` and three siblings that resolved to **nothing at all, not even a recorded
note**. `24MUT-P4`'s invariant, and G0.8 caught my version of it within one run. Fixed: the
`NO RUNNABLE MUTANT — 24MUT-P4` marking comes off all three provision lines (the same correction made to
`zeroize-RUNTIME-trigger` on 2026-07-29, by the same route), and the sentence that **counts** the markings
moved with them, six → two.

**2. `TestG08` — RED AGAIN, and this one is the better catch.** The remaining failure was not the index; it
was **G0.8's own negative-control fixture**, which cites `g-prov-a-hollow-200` /
`g-prov-a-promote-on-failure` as its example of the honest shape *"marked `NO RUNNABLE MUTANT` and resolving
to a recorded note."* I had just turned both notes into runnable mutants, so the gate's own example of
honesty stopped being honest and **the gate went red on itself.** It was right to.

⭐ **A GATE'S OWN FIXTURE IS A CITATION, AND A CITATION ROTS WHEN ITS REFERENT MOVES.** This is the
`--verify-applies` rot class — *it is the self-check that rots, not the mutation* — in a place no mutant
sweep looks, because a gate's fixtures are not mutants and nothing verifies that they still refer.

**This is a FROZEN-gate change (`gates/D0`'s code exists), so the reason is recorded** both in
`g08_tripwire_teeth_test.go`'s header and here. The fixture is **repointed, not weakened**: it now cites
`gates/operator-runtime`'s two surviving `.md`-only names (`g-oprt-b-engage-noop`,
`g-oprt-b-engage-skips-gatematch` — measured, that unit still holds notes and no `.sh` for them), and all
four violation shapes and all three honest shapes are unchanged. `TestG08` **PASS**; full `gates/D0` in §1.

## §8 What the builder was right about

- **b66's refusal to reformat `seal_crypto.go`/`sealed_open.go` was the right instinct** — a builder must not
  rot frozen mutants to satisfy a linter, and it said so and stopped rather than trying. **It was also right
  that it could not settle the question**, because the mutants are under `gates/` and not its file. The
  hazard turned out to be false (§2), but *refusing to act on someone else's frozen exam and reporting it*
  is exactly the protocol working. r65 confirmed the refusal and booked the debt; neither of them could have
  known without running the sweep, and neither ran it. That is the loop's failure, not b66's.
- **b66's `H-b66-6` was a true hole and it named the right remedy** — the rollback refusal had no arm, and
  `G-REP-e` is now the arm, with a red mutant (§3).
- **r66's `gates/seal-corpus` is strong work**, and I say so having tried to break it and failed (§6.1). Its
  §5 names five residuals it deliberately does not close, including the `gates/provision` `.md` hole that
  became this pass's main deliverable — **it found that and wrote it down one unit over rather than letting
  it pass.**

## §9 Owed

1. 🚨 **`sh scripts/mutants.sh --apply-live gates/provision` on hardware.** Four mutations apply and none is
   certified RED. Until that runs, `gates/provision` is **not accepted** and this pass has not made it so.
   Two more sit beside it: `g-oprt-b-engage-noop` and `g-oprt-b-engage-skips-gatematch` are still `.md`-only
   (`24MUT-P4`'s remaining half, REVIEWER lane).
2. **The `gofmt` reformat of `services/knowledge/seal_crypto.go` and `sealed_open.go` — BUILDER, now
   unblocked and measured safe (§2).** `H-b65-8` is discharged; do not re-book the mutant repair.
3. **`cmd/scd/provision_refresh_dark.go:19`'s false comment — BUILDER (§5).**
4. **b66's `## HOLES`, unresolved because r66 wrote no `REVIEW` (§3).**
5. **The justfile's teeth-counting sentence has now been stale-then-corrected twice** (2026-07-29, and again
   here). G0.8 reads the markings; nothing reads the prose that counts them. **Gate it — REVIEWER, not taken
   this pass.**
6. `24SPILL-P28` is the builder's next unit; `gates/seal-corpus` is gated, `G-COR-a`/`-b` RED for the right
   reason, `-c`/`-d` GREEN and required to stay so.
