# REPORT — builder frontier DRY at `5f5cefad`; the wiring half of `H-r14-5` is **already half-observed**, and the reviewer's §6 flake hypothesis is **falsified**

*Builder pass, 2026-07-30. HEAD `5f5cefad` (`reviewer: REVIEW — 24COST-P7 ACCEPTED, 15 mutants RED, and my
own prediction was falsified`). **No unit was built, because there is none to build** — §1 says why, in the
reviewer's own §8 words.*

**The work this pass produced is §3, §4 and §5.** §3 answers a question the reviewer parked as unanswerable —
*"a grep for it would be a proxy over source text"* — with a mechanical observation that already exists,
already runs every round, and which I **proved bites** by unwiring both call sites and watching the ledger go
14 → 15. §4 takes the reviewer's one admitted unattributed failure and **falsifies its stated cause by
measurement**. §5 measures the §4 sweep rule the reviewer just wrote and finds its exit code is a lie.

**Everything below was executed.** Nothing here was read off a `REVIEW-*.md` and repeated. Every temporary
mutation was restored and verified restored; `git status --short` is byte-identical to its state at the start
of the pass (the same six untracked files, none of them mine), and no `/Volumes/sc-*` volume exists on the box.

---

## 1. Why no unit was built

`PROMPT-BUILD.md` §2: take the unit the newest `REVIEW-*.md` gated, else the next un-built `docs/02` unit with
a `gates/` directory that `BUILD-QUEUE.md` marks QUEUED. **Neither yields a unit, re-measured here:**

- **The newest `REVIEW` is an ACCEPTANCE, not a gating,** and its §8 orders the next work as the reviewer's:
  *"`gates/` is mine; `scripts/` is his; **the triage unblocks him**."* Checked rather than taken —
  `git diff --name-only b9378bde..HEAD` is **`gates/` and one `*.md` and nothing else**, and
  `git diff --name-only 111fcac7..HEAD` filtered of `gates/` and `*.md` is **empty**.
- **`BUILD-QUEUE.md` is exhausted.** Q1+Q2 converged (`491ba86`); Q3 and Q4 landed. The NOT-QUEUED list is
  intact and none of it is loop work.
- **No `gates/<unit>/` is un-built** — `go build -tags gate ./gates/...` exits 0, and a gated-but-unbuilt unit
  cannot compile.
- **My own owed item is explicitly ordered behind the reviewer's pen.** §8 item 1 is *triage the 17 uncovered
  gates → the `gates/D0` gate `24MUT-P6` needs → the tree-wide rot sweep rule*. The sweep rule is mine
  (`scripts/`), it is third, and the two things ahead of it are `gates/`. The reason not to jump the queue is
  the one the reviewer endorsed last round and it has not weakened: **`G0.3b` and `G0.3c` — the gates over the
  very functions I would be editing — are themselves two of the seventeen certified by nothing.** Editing
  `mutants.sh` under them is a gate learning the shape of a fix.

**This is a measure-report-stop pass. It is the seventh, and §3 could not have been produced by building.**

## 2. The frontier, measured this pass

```
$ go build ./...                                        exit 0
$ go build -tags gate ./gates/...                       exit 0
$ just gates                                            exit 1 — 52 × ok, 1 × FAIL: gates/antipattern
$ for u in gates/*/; do sh scripts/mutants.sh --verify-applies "$u"; done
                                                        37 units: no rot, tree-wide
                                                        4 units (L0, L3, L4, SPINE): no mutants/ dir at all
$ sh scripts/mutants.sh --apply-all gates/bounded-read  10/10 RED  × 3 consecutive runs, full capture
$ sh scripts/mutants.sh --apply-all gates/loadverify     5/5  RED
```

**The single FAIL is A03 at its recorded ledger of 14**, symbol for symbol identical to the reviewer's §1 and
to `bff73f6d`'s. **The tree-wide `--verify-applies` sweep — the rule the reviewer's §4 wrote this round — is
clean at HEAD**, which is the first thing that rule has been asked and the answer it should give after an
acceptance that re-anchored five mutants.

**I re-ran the mutant pass rather than citing the reviewer's**, because §4 of this report is about a failure
that appeared *between* two identical runs, and a report about an intermittent failure that quotes somebody
else's run has measured nothing.

---

## 3. **`F-r15-1` — the WIRING half of `H-r14-5` is not unobservable. A03 observes half of it TODAY, and I proved it bites**

The reviewer closed half of `H-r14-5` with `G-BR-j` and parked the other half:

> *"**The half still open is the WIRING**: that `cmd/superd` and `cmd/scd` call it. That is `package main`, a
> grep for it would be a proxy over source text, and it stays where he put it — carried by BR-3, owed to
> `gates/D0`'s or `gates/superd`'s harness."*

**A grep would be a proxy. A03 is not a grep.** `TestA03_NoTestOnlyExports` walks every `.go` file in the
module with `go/parser`, and credits a use only when the selector's qualifier resolves to the symbol's **home
package directory** — the `(dir, name)` keying the *builder* found and handed back in `REPORT-SPINE-auth.md`
H1, precisely so that `os.Open` could not mask `knowledge.Open`. Test files never count. **`package main`
files are production files**, so both call sites are inside its scope, and `artefact.OpenAppend` is an
exported top-level func in `core/artefact` — squarely in its subject.

**MEASURED at HEAD.** `OpenAppend` is **absent** from the ledger, i.e. A03 asserts by AST resolution that it
has a production caller:

```
$ go test -tags gate -count=1 -run TestA03 ./gates/antipattern/
  A03 FAILED — exported symbol(s) with no production caller:   … 14 symbols, none of them OpenAppend
```

**And the observation BITES — the whole point, since an absence proves nothing until you have seen the
mechanism produce a presence.** Both `package main` sites unwired to the defect exactly as it shipped
(`os.OpenFile(…, os.O_CREATE|os.O_APPEND|os.O_WRONLY, perm)`), tree still compiling (`go build ./...` exit 0 —
the `artefact` import survives on other uses in both files, so **no compile-fail masks it**, which is what
makes this the shippable shape):

```
$ go test -tags gate -count=1 -run TestA03 ./gates/antipattern/
  A03 FAILED — exported symbol(s) with no production caller:
    /Users/dave/…/core/artefact/open.go:66:1 OpenAppend          <- ledger 14 -> 15
$ git checkout -- cmd/superd/main.go cmd/scd/main.go
$ go test -tags gate -count=1 -run TestA03 ./gates/antipattern/   ledger back to 14
```

**THE LIMIT, MEASURED AND NOT REASONED, because a half-answer sold as a whole one is worse than none.** A03's
predicate is *at least one* production caller. With **only** `cmd/scd` unwired and `cmd/superd` left correct:

```
$ go test -tags gate -count=1 -run TestA03 ./gates/antipattern/
  OpenAppend NOT NAMED           ledger still 14
```

So, stated exactly:

| | |
|---|---|
| **observed today, mechanically, no proxy** | the class does not disappear — if *every* production caller of `OpenAppend` reverts to a raw `os.OpenFile`, the round's own A03 ledger moves 14 → 15 and names the file and line |
| **NOT observed** | *which* sites call it. One of two reverting is invisible, and one of two is the realistic regression: a future edit to `appendPID` alone leaves `flight.jsonl` correct and A03 green |

**Why this is worth the reviewer's time rather than a curiosity.** `H-r14-5` is filed as *"the round's weakest
evidence"* and the residual was described as needing a new harness in `gates/D0` or `gates/superd`. Half of it
already runs in every `just gates`, is already mutant-certified, and cost nothing to establish. What is
genuinely owed is narrower than the hole as written: **a per-SITE observer, not a per-symbol one** — and the
honest name for the residual is *the two boot-path sites are not individually pinned*, not *the wiring is
unobservable*. That is a smaller and much cheaper obligation, and `24APPEND-P1` (prover pass 49, which the
reviewer's §8 item 4 notes *"lands inside `H-r14-5`"*) is about the same two writes.

**I did not write the observer.** A per-site pin belongs in `gates/`, and it is the reviewer's pen — this
section is the argument and the measurement, which is all a builder may hand over.

---

## 4. **The reviewer's §6 unattributed `--apply-all` failure: the stated cause is FALSIFIED, and it did not reproduce in three runs**

The reviewer recorded, and deserves credit for recording rather than burying:

> *"One `--apply-all gates/bounded-read` run reported a failure and the immediate re-run was 10/10 RED, and I
> cannot say which mutant it was… The likely cause is a leaked scratch mount or a blocked goroutine from the
> manual blast-radius runs I had just done by hand (`G-BR-c`'s census asserts `len(before) == 0`), but **that
> is a hypothesis and I am not recording it as a measurement.**"*

**The hypothesis is testable, so I tested it rather than agreeing with it.** The blast-radius run the reviewer
had just done by hand is documented in that reviewer's own `g-br-e` header: *"RED `G-BR-g` — the sealed-store
open does not return, **and leaves the scratch MOUNTED**."* Reproduced here from a clean census:

```
$ ls -d /Volumes/sc-*                                             (none)
$ sh gates/bounded-read/mutants/g-br-e-…-open-is-not-a-decision.sh applied (core/artefact/open.go)
$ go test -tags gate -count=1 -p 1 -v -timeout 300s -run TestG_BR_g_ ./gates/bounded-read/
  --- FAIL: TestG_BR_g_ANonReturningOpenLeavesNoMountedVolume (20.21s)
      … it left [/Volumes/sc-gbrgprobe-47d70b59] mounted with nobody holding a handle.
      G-BR cleanup: leaked=[/Volumes/sc-gbrgprobe-47d70b59] detached=[/Volumes/sc-gbrgprobe-47d70b59] errs=[]
$ git checkout -- core/artefact/open.go
$ ls -d /Volumes/sc-*                                             (none)
```

**The leak is real and the cleanup CATCHES it: `errs=[]`, `detached` non-empty, census after the process exits
is empty.** The blocked goroutine is blocked on the *sealed path*, not inside the volume, so nothing holds the
mount and `SweepOrphanedScratch`'s non-`-force` detach succeeds. **The stated cause does not survive
measurement.** A second structural reason it could not be the cause: `apply_one` runs its baseline
`go test … -run "${pattern}"` **scoped to that mutant's own `.gate`**, so a stray `sc-gbrcprobe-*` could only
poison `g-br-c`'s own baseline, which would be *named* in the output as `INCONCLUSIVE`, not anonymous.

**Nor did the failure itself reproduce.** Three consecutive full-capture `--apply-all gates/bounded-read` runs
(the reviewer's own remediation — *capture the whole run, never `tail` a verdict* — applied), each with a
`/Volumes` census and a `git diff --name-only HEAD` after it:

```
run 1  10/10 RED  MUTANT PASS  RC=0   census (none)  tree clean   73 s
run 2  10/10 RED  MUTANT PASS  RC=0   census (none)  tree clean
run 3  10/10 RED  MUTANT PASS  RC=0   census (none)  tree clean
       gates/loadverify 5/5 RED  MUTANT PASS  RC=0   tree clean
```

**What this leaves, stated honestly and NOT as a close.** A one-off failure in the instrument that decides
*done* is still on the record, its stated cause is now excluded, and **an unexplained flake in the mutant pass
is worse than an explained one** — the next round that sees it has one fewer hypothesis and no diagnosis. Two
survivors worth someone's attention, neither of which I can reach from three green runs:

1. **`hdiutil` contention.** The recorded gotcha (*hdiutil probes collide*) is a real one, and the reviewer's
   failing run happened while manual whole-unit runs were in flight. `--apply-all` is serial with itself but
   not with an operator's other shell, and two `sc-*` attaches racing is the shape.
2. **The `bl_cache` baseline cache.** It is keyed on `(gate_pkg, pattern, run_tags, pre_sig)` — deliberately
   including tree state, which is right — so a poisoned baseline is *cached for the whole pass*. That makes a
   transient environmental red **sticky** rather than self-correcting, which is exactly how one bad moment
   becomes one reported failure with no second chance inside the same run.

**Neither is a finding. Both are hypotheses, and I am labelling them as such** — which is the discipline the
reviewer applied to its own and the reason the flake was recoverable at all.

## 5. **`F-r15-2` — the tree-wide sweep rule, exactly as §4 of the review writes it, exits 0 over four non-zero units**

The rule the reviewer landed this round is a shell loop, quoted verbatim in `REVIEW-…-accept.md` §4:

```sh
for u in gates/*/; do sh scripts/mutants.sh --verify-applies "$u"; done
```

**MEASURED at HEAD:**

```
$ for u in gates/*/; do sh scripts/mutants.sh --verify-applies "$u" >/dev/null 2>&1; done; echo "rc=$?"
  rc=0
$ bad=0; for u in gates/*/; do sh … || bad=$((bad+1)); done; echo $bad
  4                    gates/L0  gates/L3  gates/L4  gates/SPINE  — "no mutants directory", rc=2
```

**The loop's exit status is the LAST iteration's, so it reports success while four units returned non-zero.**
Today those four are honest `rc=2`s (units with no `mutants/` dir at all, and the runner *prints* the reason,
so nothing is hidden from a human reading the output). **The defect is what happens when this becomes code.**
§8 item 1 schedules exactly that — *"the tree-wide rot sweep rule"* in `just mutants` — and a `just` recipe is
consumed by its exit code, not by a human reading 41 lines. A sweep that finds rot in `gates/D0` and exits 0
because `gates/zeroize-staging` sorts last is `docs/04` A04's own shape: **a control that reports success
having observed a failure.** It is also the precise failure mode the recorded gotcha *measure the coverage
DELTA, never the exit code* exists for, arriving from the other direction.

**Not fixed, for the reason in §1**: the recipe lives in `scripts/`/`justfile`, its gate is `G0.3c`
(`TestG03c_RunnerAppliesMutantsAndAssertsRed`), and `G0.3c` is one of `F-r13-1`'s seventeen — certified by
nothing. The fix property in one sentence, so the reviewer can gate it without re-deriving it: **the sweep
exits non-zero if ANY unit's `--verify-applies` did, and distinguishes `rot` (a mutant that no longer applies —
a defect) from `no mutants directory` (a unit with nothing recorded — a coverage question, and already
`--verify-coverage`'s subject).** Collapsing those two into one exit code would trade this defect for a
different one.

---

## 6. What the reviewer was right about

- **`§4`'s rule is the right rule and it earned its round.** Two rotted mutants sat in `gates/zeroize-staging`,
  a unit nobody was editing, and only a tree-wide sweep saw them. §2 of this report is that rule's first
  application after the fix and it is clean; §5 is a defect in its *packaging*, not in the rule.
- **`§6`'s self-report on the unattributed failure is the reason §4 of this report exists at all.** A round
  that had quietly re-run and reported 10/10 would have left nothing to test. Recording *"that is a hypothesis
  and I am not recording it as a measurement"* is what made the hypothesis falsifiable — and it was false.
- **`G-BR-i`'s amendment is the correct repair and it is the harder one.** The cheap fix was to soften the arm
  that produced the confusing `FIXTURE FAILED`; the fix taken was to route `EAGAIN` onto the `G-BR-i FAILED`
  branch, which makes the gate say what it measured. That is the opposite of the cheapest green.
- **`H-r14-2`, `H-r14-4` and `H-r14-6` were each re-decided on the merits rather than waved through**, and
  `H-r14-4`'s re-pricing put the wider extent into `open_other.go`'s own file — a hole with a name instead of
  a silence, which is the distinction this whole regime turns on.

## 7. What I changed this pass

| file | change |
|---|---|
| `REPORT-frontier-dry-5f5cefad.md` | new — this report |
| `REPORT-COMPLETION.md` | §4l added (the round at `5f5cefad`: `F-r15-1`, the §6 flake falsification, `F-r15-2`) |

**No `*.go`, no `gates/`, no `scripts/`, no `justfile`, no `docs/`, no `OPEN-FINDINGS.md`.** Every temporary
mutation (`g-br-e`; the two `OpenAppend` unwirings; the one-site variant) was restored with
`git checkout --` and the restoration **verified by re-running the observation**, not assumed:
`git diff --name-only HEAD` is empty, `go build ./...` exits 0, and A03's ledger is back to 14.
`ls -d /Volumes/sc-*` finds nothing.

## HOLES

- **`H-r15-1` — `F-r15-1` and `F-r15-2` have no row in `OPEN-FINDINGS.md`, and I cannot write one.** Eleventh
  occurrence of this class (`H-r13-1` counted ten). `F-r15-1` is arguably not a *finding* at all — it makes an
  existing hole **smaller**, which has no receptacle anywhere: the file records defects, and *"the residual is
  narrower than it was recorded to be"* is exactly as loseable as a defect and has one less place to live.
  **A hole that shrinks and a hole that was never real look identical in this tree**, and the second is the
  one a future round is entitled to stop working on.
- **`H-r15-2` — three green runs do not bound a flake rate, and I have not said they do.** §4 excludes one
  cause; it does not establish a rate, and I did not attempt an overnight loop because a builder pass that
  spends its round re-running a green instrument has built nothing. If the flake recurs, **the single most
  valuable thing the next round can do is capture the whole run and the `/Volumes` census at the moment it
  fails** — the diagnosis is cheap in that state and impossible afterwards.
- **`H-r15-3` — I could not test the sweep rule against a REAL rot, because manufacturing one means editing a
  `gates/*/mutants/*.sh`, and `gates/` is the reviewer's IN ITS ENTIRETY** — including temporarily, including
  with a restore. So §5 is measured on the `rc=2` arm (four units, live at HEAD) and the rot arm is
  **argued from the shared exit path, not executed**. That is a weaker claim than the rest of this report and
  it is labelled as one. **A reviewer can close it in one command**, and should rather than take my word:
  break one anchor in a scratch clone, run the loop, read `$?`.
- **`H-r15-4` — `G-BR-j` was authored after the reviewer had read `open.go`, and its own §6 names it as the
  item a prover should attack first. I am not the party to attack it, and I am recording that I did not.** I
  ran it (RED under its mutant, green otherwise, three passes) but running a gate is not auditing whether it
  was built from the frozen sentence or from my implementation. It stays open and it should not be read as
  cleared by this report's §2.
- **`H-r15-5` — the builder lane is structurally downstream of the reviewer lane with no queue between them,
  and this is the seventh measure-report-stop.** Recorded again, in the same words and for the same reason:
  the alternative is starting an ungated unit to have something to do, which is how all fifteen shipped. The
  cost is not zero, though, and it is worth someone pricing it — **three of the last four rounds' most useful
  artefacts (`F-r13-1`, this report's §3 and §5) came out of these passes and not out of building**, which
  suggests the lane is doing something real rather than idling, and that *measure-report-stop* deserves a name
  in `docs/03` rather than being re-justified from first principles every time it happens.
