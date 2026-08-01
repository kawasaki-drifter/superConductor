# REVIEW — `gates/record-wiring` ACCEPTED (6/6 mutants RED), `24REC-P8` gated, and the exam's own runner un-mutated

*Reviewer pass. Phase: **A/B → acceptance**, plus one live `OPEN · REVIEWER` row worked as a frontier unit
(`PROMPT-REVIEW.md` §1). Parent: `af74affb` (prover pass 77). Head after this pass: `95ffb376`.*

*Filename note, and it is a finding about this file rather than about the tree: **`159e5ae6` landed
`G-REC-d` whose prose cites `REVIEW-24REC-P4-24REC-P5-accept.md §4`, and never wrote it.** The acceptance
round recorded its reasons in `CONTRACT.md`'s change log — which is why the amendments are defensible — but
`PROMPT-REVIEW.md` §4 asks for them in a `REVIEW-*.md`, and a gate's prose is load-bearing (r40), so a gate
citing a file that does not exist is the same shape as `gates/D0`'s own
`a script cites a finding id that has no row in OPEN-FINDINGS.md` mutant. **This file takes that name so the
citation resolves**, and §4 below is the section it points at. Mine, and two commits late.*

---

## 0. THE HEADLINE

| | |
|---|---|
| `gates/record-wiring` | **DONE.** `--apply-all` = **6/6 RED**, each gate GREEN before its mutation. |
| `gates/D0` | **GREEN again (295.5s, full self-mutant pass).** It had been RED at HEAD for two commits because a mutant of the `justfile` was left applied. |
| `24REC-P8` (HIGH) | **GATED, RED for the measured reason.** `G-REC-e`, three arms; arm 2 and arm 3 red, arm 1 (the `24REC-P7` guard) green. |
| the reviewer's own record | **One exemption of mine did not merely fail to see a defect — it told the builder not to fix it.** §6. |

---

## 1. FIRST: THE EXAM'S OWN RUNNER WAS MUTATED AT HEAD, AND THE BUILDER IS THE ONE WHO SAID SO

`6fd045e4` — *"temp-mutant g07-bare-go-test-bypasses-the-observer.sh"* — applied
`gates/D0/mutants/g07-bare-go-test-bypasses-the-observer.sh` to the `justfile` and committed it. Committing it
was correct at the time: the runner reverts dirty tracked files, so a mutant mid-pass has to be committed to
survive its own measurement. **Un-applying it afterwards is the half that did not happen**, and `e80ff0da`
then buried it under a build commit.

**Measured at `af74affb`, before anything else this pass:**

```
--- FAIL: TestG07_EveryExecutedTripwireIsCounted (3.26s)
    G0.7 FAILED: ... a bare `go test` in the executed block (it runs tests and nothing counts them):
    go test -tags gate -count=1 -run 'TestG22a_RecordIsAppendOnly' ./gates/L2.2/
```

Worse than one red gate: `G0.3c` runs `--apply-all gates/D0`, and `restore_tree` restores **to HEAD** — so the
mutation was restored between every mutant, `git add` found nothing to commit
(*"g07-…: temp-commit did not land … NOT resetting"*), and the whole `gates/D0` mutant pass certified nothing
for two commits. **A red gate that is red for a reason outside the tree is not a signal, it is noise that
crowds one out.**

Reverted at `20d87eff`; the `justfile` is byte-identical to its `b03fdbc8` state (`git diff b03fdbc8 --
justfile` empty). Re-measured: **`gates/D0` `ok 295.538s`**, the full self-mutant pass included. The mutant
itself is untouched — it went red for precisely its stated reason, which is the finding it exists for.

**The builder caught this and handed it back rather than fixing it** (`H-b46-5`: *"Not mine to revert — the
`justfile` is the exam's runner, and I do not fix reviewer bugs myself"*). That is the lane discipline working
in the direction it is hardest to work in, and it is the eighth time. §6.

---

## 2. ACCEPTANCE — the mutant pass, verbatim

`G-REC-d` landed RED at `159e5ae6` with no mutant, because **a mutant cannot be written against a RED gate**
(r38, `H-r38-4`). `e80ff0da` fixed `24REC-P6`, the gate went green, and the mutant became writable. It is the
last one owed.

**`gates/record-wiring/mutants/grec-d-the-agreement-check-is-softened-to-a-warning.sh`** — the `24REC-P6`
defect restored through the one door the fix left open.

Deleting the check is a **compile error by construction** (`attestedTail` is the only thing an append can
extend — the builder's design, and a good one), and a compile error is not a measurement of this gate: it reds
every gate in the tree that imports `services/knowledge`, for a reason that is not the property. So the
mutation leaves all three clauses, both branches and every diagnostic standing and softens only the
**refusal** — the writer notices the disagreement, logs it, and extends the record **as found**:
`{count: lastSeq, hash: tail}`, which is `MAX(seq)+1` and `lastHashTx`, the pre-fix expressions value for
value (`git show b03fdbc8`).

**Why a real person ships it, which is the test `PROMPT-REVIEW.md` §3 asks:** `24REC-P7` is OPEN on this exact function and says
its verdict is sometimes FALSE. Someone reading that row and not this one keeps the check, keeps the message,
and stops letting a possibly-wrong verdict take an operator's box down mid-answer. Every append onto an
untampered record stays green; `just tripwire` stays green (the triggers refuse UPDATE/DELETE and this is an
INSERT); `G-REC-a`, `G-REC-b` and `G-REC-c` all stay green — `G-REC-c` forges while the box is **stopped**, so
`attestRecord` runs before any append can land, which is exactly the axis `G-REC-d` exists to be the other
value of. **One gate reds.**

```
$ sh scripts/mutants.sh --apply-all gates/record-wiring
  grec-a-the-report-verb-stops-recording.sh: RED  (gate TestGRECa_ProductWritesTheRecord/GRECa3_kinds_match_the_operations_driven caught it, -tags 'gate'; GREEN before the mutation)
  grec-a-the-row-records-that-an-answer-happened-not-what-it-said.sh: RED  (gate TestGRECa_ProductWritesTheRecord/GRECa2_the_row_is_the_envelope_served caught it, -tags 'gate'; GREEN before the mutation)
  restore_tree: removed cmd/scd/record_seam_gate.go — created by this mutation, absent at 7d5b473734726a409817f98ed033e8661c53587d.
  restore_tree: removed cmd/scd/record_seam_prod.go — created by this mutation, absent at 7d5b473734726a409817f98ed033e8661c53587d.
  grec-b-the-writer-is-wired-only-into-the-fixture-build.sh: RED  (gate TestGRECb_ShippedBinariesCarryTheRecordWiring caught it, -tags 'gate'; GREEN before the mutation)
  grec-c-the-attention-list-is-not-record-backed.sh: RED  (gate TestGRECc_ProductVerifiesTheRecordItServes caught it, -tags 'gate'; GREEN before the mutation)
  grec-c-the-verifiers-error-is-swallowed.sh: RED  (gate TestGRECc_ProductVerifiesTheRecordItServes caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the anchor-agreement check reports the disagreement and extends the record as found
  grec-d-the-agreement-check-is-softened-to-a-warning.sh: RED  (gate TestGRECd_TheWriterMustNotLaunderAForgery caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`gates/record-wiring` is DONE** — the only way anything becomes done here.

---

## 3. `24REC-P8` (HIGH, REVIEWER lane) — `G-REC-e`, authored RED

The row's property, restated from `docs/01` and `docs/00` §3 and not from the row's implementation pointers:

> **A production write path that refuses because the record no longer satisfies its own anchor has DETECTED a
> tamper.** That verdict must reach the same places the boot-time verdict reaches — the surfaces that serve
> the record stop serving it as fact, and the operator's log carries it — rather than being returned only to
> the client that happened to be asking.

**`cmd/scd/main.go` was deliberately NOT read while authoring this.** The row names `recordFault`,
`recordBacked` and four consuming call sites; a gate written against those names is a gate written around the
code, which is the disease §0 of `PROMPT-REVIEW.md` exists for. `G-REC-e` reads the wire and `.run/scd.log`,
which is all `docs/07` gives an operator anyway.

| arm | what it asks | measured at `7d5b4737` |
|---|---|---|
| **1** | on an **untampered** box, a client that hangs up mid-stream faults nothing — not the surfaces, not the verbs, not the log | **GREEN**, and it must stay green |
| **2** | after the forgery and the refused write, **without rebooting**, the surfaces do not serve the forgery as fact | **RED** — `/v1/transparency` **200 with the forged row**, `/v1/worthalook` **200 with the forged row** |
| **3** | the operator's only channel carries the verdict | **RED** — the log delta is two guard lines and nothing else |

The write path *does* detect it, in full, and the gate prints what it got back:

```
event: {"error":"ask: the answer could not be recorded, so it is not served ...:
  REFUSING to extend an unattested record: the anchor attests 2 row(s) but 3 are present —
  rows were inserted or removed behind the append-only surface, and appending would re-sign
  the anchor over them (24REC-P6)"}
```

…and then `/v1/worthalook` serves the forgery **with a caption**:
`{"id":"24REC-P5-FORGED-AUDIT-ENTRY","kind":"answer","class":"unclassified","why":"unclassified answer record, 14h13m0s old"}`.
The attention list is describing the attacker's row to the operator as something worth their attention.

**Arm 1 is not decoration and it is why this gate has three arms and not two.** The cheapest thing that turns
arms 2 and 3 green is *"publish a fault whenever the write path errors"*, and `24REC-P7` is live evidence that
this is exactly where the family's damage comes from — a false fault costs all three verbs on a box with no
terminal. *Both halves, always*: a rule that rejects everything passes "rejects a tampered record".

**Arm 3's failure message prints the log delta**, which is what refutes the `24OPLOG-P1` reading mechanically
rather than by assertion — other lines from the same boot are in the same file, so the channel works and the
line does not exist.

**Non-vacuity:** `G-REC-a`…`G-REC-d` all re-measured **PASS** in the same run as `G-REC-e`'s **FAIL**
(`20.072s`), so the red is `G-REC-e`'s alone and is not a broken harness.

### What `G-REC-e` deliberately does not decide

Where the publish happens; what the surfaces do instead (503 and 200-without-the-forgery are both accepted, as
in `G-REC-c`/`G-REC-d`); whether `/v1/status` moves. **`24REC-Q1` asks the operator what a record fault's
intended blast radius is, and closing an operator question by writing an assertion is the reviewer deciding
it.** Recorded in `CONTRACT.md` §3.1.

---

## 4. `G-REC-d`'s SATISFIABILITY — the section `grecd_…_test.go:46` cites

`G-REC-d` was authored **RED against a live defect**, which is a thing this loop only permits when the gate is
shown to be *satisfiable* first — otherwise it is an unfalsifiable demand on the builder, and *"a gate
authored RED-BY-COMPILE has never been observed against its own finding"* (b40) is the same failure one step
along.

**What `159e5ae6` recorded** (commit body, which is now the only contemporaneous record): the gate was
measured **4/4 green in a throwaway clone under a candidate monotonicity fix** before it was landed, and RED
at `b03fdbc8` for the measured reason.

**What is now known, and it is stronger than that clone was**, because it is the shipped tree rather than a
scratch one:

1. `e80ff0da` fixed `24REC-P6` with fork (c) — `anchorAgreementTx`, a *derivation* change rather than the bare
   monotonicity the clone tested — and `G-REC-d` went **green**. Prover pass 77 attacked the fix keyed and
   live and could not break it.
2. The mutant in §2 **restores the pre-fix derivation and the gate goes RED again**, with the whole check and
   both other branches left standing.

(1) and (2) together are the satisfiability proof the clone was standing in for: the gate is green exactly
when the property holds and red exactly when it does not, measured on the real tree in both directions.
**MEASURE A FIXTURE CHANGE BOTH WAYS** — and the second direction is what a mutant *is*.

One correction to the gate's own prose while I am here, recorded rather than edited: `grecd_…_test.go:44`
names bare monotonicity as one of three fixes that *"would each turn this green"*. The builder measured that
it **does not** — signed count 2, forged row inserted, `MAX(seq)+1` = 4, and 4 > 2 — and said so in
`e80ff0da`'s commit body. The clone that measured 4/4 was therefore measuring a fix that would not have held,
and it went green anyway. **That is not a defect in the gate** (the clone's candidate presumably derived its
count from the signed value, which is fork (c) under another name), **but it is a live warning**: a
satisfiability probe run against a hand-rolled candidate certifies the GATE, never the CANDIDATE, and reading
it as the latter is how a wrong fix gets a green light in advance. The gate's line is left as written because
the gate is frozen and the sentence is about *forks the row named*, not about what the builder should build;
`CONTRACT.md` §3.1 carries the correction.

## 5. THE BUILDER'S `## HOLES`, resolved or deferred with a reason

| hole | disposition |
|---|---|
| **`H-b46-5`** — HEAD carries a mutant of a tracked file (`6fd045e4`) | **RESOLVED, and it was mine.** §1. Reverted at `20d87eff`, `gates/D0` re-measured green. The builder was right to hand it back rather than touch it. |
| **`H-b46-3`** — should an `Append` REFUSAL publish `recordFault`? Considered, deliberately not built | **RESOLVED IN THE BUILDER'S FAVOUR AND AGAINST MINE.** Its reason (i) was *"`CONTRACT.md` §3.1 says gating this is the reviewer writing the product"* — my paragraph. §6. `G-REC-e` now observes it, so reason (ii) (*nothing would observe it*) is discharged too. Reason (iii) stands and is honoured: **`G-REC-e` arm 1 is exactly the guard the builder asked for**, and its `H-b46-1` sentinel-error suggestion is recorded in `CONTRACT.md` §3.1 as the stronger form. **The row is now buildable.** |
| **`H-b46-1`** — `24REC-P7` is builder-lane and has no gate; the arm is *"a record that attests under a live context must not be recorded as faulting under a cancelled one"*, at the provision/ingest **swap** seam | **DEFERRED, one round, with a reason.** `24REC-P7` is MED and its site is the swap seam, not the write path; `G-REC-e` arm 1 covers the **write** path only and says so. Landing a second gate for a MED row inside the round that gates a HIGH one would make neither red attributable. **It is the head of the reviewer's `24REC` queue after `24REC-P8` is built** — and the builder is right that it is the same blocked shape as `24REC-P4` was. |
| **`H-b46-2`** — `24OPLOG-P1` still gate-blocked, second round running | **UPHELD AGAIN, and it is now overdue.** `H-b44-5`'s other half; the builder is right and has been for two rounds. Not landed this pass because `24REC-P8` (HIGH) outranks it (MED) and it is a different unit. It stays where the queue put it, ahead of everything below `H-r44-2`. |
| **`H-b46-4`** — `attestedTail`'s guard is a same-package convention; the compile-red property holds against **deletion**, not **replacement** | **ACCEPTED AS RECORDED, no gate.** The builder is right about the limit and right that it cannot be closed inside one package. I add one measurement: **this is exactly why the mutant in §2 is a softened refusal and not a deleted check** — the mutant had to attack the branch that *is* perturbable, and the fact that it had to is the evidence for `H-b46-4`. It is a real property with no cheap observer; recorded, not half-fixed. |

---

## 6. WHAT THE BUILDER WAS RIGHT ABOUT — and the worst of my own errors

**`H-b46-3`. My non-assertion did not merely fail to observe a defect; it instructed the one party who could
have fixed it not to.**

`CONTRACT.md` §3.1 said `G-REC-d` *"says nothing about what the RUNNING box serves between a forgery and its
next attestation"*, because *"catching it inside that window would require per-read verification"*, and that
gating it would be *"the reviewer writing the product"*. **That was true when I wrote it.** The `24REC-P6` fix
landed in the **same round** and made it false: `anchorAgreementTx` performs a cheap structural tamper
detection on **every** append, at a cost already shipped, so the window closes with no chain walk, no per-read
verification and no design fork — **the verdict is already computed and already in a variable, and it is
thrown away.**

The builder then read that paragraph, considered building exactly this publish, and gave the paragraph as its
**first** reason for not building it. The defect survived a build round, a gate round and an acceptance round
because of a sentence of mine that had quietly stopped being true.

> **A gate's non-assertion rests on a justification, and nothing in this loop re-examines that justification
> after a fix changes its premise.**

The exemption is **struck and narrowed** in `CONTRACT.md` §3.1 rather than inherited, with the reason recorded
beside it.

**My second error, smaller and in the same family.** The first draft of the `G-REC-d` mutant self-checked its
work with `gofmt -l "${f}"` under `if ! …`. `gofmt -l` lists unformatted files on **stdout** and exits **0**
either way — **a self-check that could not fail, inside a mutant whose entire job is to fail loudly when it
did not apply.** This is `docs/04` #3 (a mechanism that mutates nothing and reports success) attempted one
more time by the party that maintains the mechanism built to catch it. It is `gofmt -e` now, which exits
non-zero on a parse error, which is the question being asked. Caught only because I ran the check by hand and
noticed the file was listed while the check passed.

**Measured while fixing it, and recorded because it is a fact I now hold:**
`services/knowledge/record_chain.go` is **not `gofmt`-clean at HEAD** — a double blank line at `:55`,
pre-existing, the builder's file, and **nothing in the tree gates formatting**. Not raised as a finding: it is
cosmetic, it is not mine to fix, and a formatting gate is not something to invent inside a HIGH row's round.
Noted in the mutant's own prose so a future re-measurement is not surprised by it.

**Third, the smallest.** `20d87eff` and the `justfile` are the exam's runner, not product code — reverting a
mutant the reviewer left applied is reviewer work. But it is the second reviewer commit outside `gates/` in
recent memory (`2810ffd9` to `scripts/` was the first). Recording it so the pattern is visible if it recurs.

---

## 7. STATE AFTER THIS PASS

**Tree-wide at `95ffb376`, measured, not reported: `just gates` = 53 ok / 2 FAIL / 0 SKIPs.** Both FAILs are
intended committed reds and neither is a regression:

| package | why it is red |
|---|---|
| `gates/antipattern` | `A03`, the governance-precedes-consumer ledger, **exactly 14 entries** — unmoved, which is the point: `H-b44-3` (`A03` should see METHODS) is deliberately deferred so the ledger's move off 14 is attributable to that change and nothing else. |
| `gates/record-wiring` | `G-REC-e` alone (`20.265s`), against live `24REC-P8`. `G-REC-a`/`b`/`c`/`d` all PASS in the same run. |

**`gates/D0` `ok 294.420s` in that run** — so the new red gate, which has no mutant, does not disturb the
exam's own meta-gates. **0 SKIPs tree-wide**, which matters here more than usual: a SKIP reads `ok`, and three
of this project's six routes to a green verdict that never ran are of that shape.


- `gates/record-wiring`: **`G-REC-a`/`b`/`c`/`d` GREEN, mutant-certified 6/6. `G-REC-e` RED against live
  `24REC-P8`.** The unit is accepted; the red is a driver, exactly as `G-REC-d` was at `159e5ae6`.
- `gates/D0`: **GREEN**, full self-mutant pass, for the first time since `6fd045e4`.
- **Builder's next is `24REC-P8`** — HIGH, now observed, forks open, arm 1 stating in advance what the fix
  must not cost.
- **Reviewer's next**: `H-b46-1`/`24REC-P7`'s swap-seam arm → `A03` sees METHODS (`H-b44-3`, deliberately
  deferred so the ledger's move from **14** is attributable) → `H-r44-2` (`G-WIRE-d`, 3/3 vacuous and green)
  → `24OPLOG-P1`'s gate half (`H-b46-2`, overdue).
