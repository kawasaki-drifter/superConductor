# REVIEW — `24COST-P7` gated first, in two units, four gates, all measured

*Reviewer pass at HEAD `f98ebede`. **Gating, not acceptance.** No product code was written and nothing under
`services/`, `core/`, `cmd/` or `api/` was touched — `git show --stat` on this commit is `gates/` and this
file.*

---

## 1. What phase this was

The frontier is DRY (`REPORT-frontier-dry-bff73f6d.md`, builder round 13: every deterministic gated unit
built, green and accepted; 77 mutants RED). Prover pass 48 landed `24MUT-P7` and `24CITE-P2`. The reviewer's
owed queue, in the order the last accept recorded it, opens with **`24COST-P7` (HIGH, prover pass 47) — and
the row itself says it is TWO properties and therefore TWO gates.** That is this pass.

**Not §3 acceptance:** these gates precede the fix, so their mutants are owed at the round that accepts them,
not now.

## 2. The row, in one sentence each

**Property (1).** `24COST-P4` gave `ReadWhole` an entry-type precondition; `services/inference/ollama_store.go:191`
(`verifyBlob`) opens a content-addressed blob with plain `os.Open` and hashes it with `io.Copy`, and a
streaming read is not a whole-FILE read — so the site is **invisible to a grep for the class AND ineligible
for the class's own fix**, because it must not buffer a multi-GB blob and `ReadWhole` is BR-3's one home for
reads that do.

**Property (2).** `router.verifyOnce` holds `r.mu` — the Router's only mutex — across the whole of `r.verify`,
so one verify that does not return wedges verification for **every** tag for the process lifetime, and a
caller's deadline cannot rescue it because `sync.Mutex.Lock` is not context-aware.

## 3. Gates added — four, in two units, and the split is the row's

`gates/bounded-read` §5 (new), **BR-7** and **BR-8** frozen:

| gate | observes | verdict at HEAD |
|---|---|---|
| **`G-BR-h`** | a named blob planted as a **FIFO with no peer**, driven through the exact adapter `cmd/scd/verbs_prod.go:65` and `compute_prod.go:58` inject: the verify RETURNS inside the bound, with an error naming the blob path | **RED** |
| **`G-BR-i`** | the same blob **with a writer attached** and a known payload: refused, and **every byte of the payload survives** | **RED** |

`gates/loadverify` (amendment), **LV-3** and **LV-4** frozen:

| gate | observes | verdict at HEAD |
|---|---|---|
| **`G-LVc`** | with one tag's verify in flight and not returning, an unrelated capability's tag **returns AND is served** | **RED** |
| **`G-LVd`** | 8 concurrent first requests for the same cold `(tag, manifest-digest)` run the verify seam **exactly once** | **GREEN** (by design — see §5) |

### The measurement, verbatim

```
go test -tags gate -count=1 -p 1 ./gates/loadverify/ ./gates/bounded-read/ -v

--- PASS: TestG_LVa_LoadPathVerifiesBlobContent (0.01s)
--- PASS: TestG_LVb_ManifestOnlyIsBlindToBlobCorruption (0.00s)
--- FAIL: TestG_LVc_AStuckVerifyDoesNotWedgeAnUnrelatedTag (8.01s)
--- PASS: TestG_LVd_ConcurrentColdRequestsVerifyTheArtefactOnce (0.31s)
FAIL	superconductor/gates/loadverify	8.588s
--- PASS: TestG_BR_e_AnEntryWithNoPeerStillReachesTheEntryTypeDecision (0.00s)
--- PASS: TestG_BR_f_TheEntryTypeRefusalExistsWhenTheOpenCompletes (0.00s)
--- PASS: TestG_BR_g_ANonReturningOpenLeavesNoMountedVolume (2.09s)
--- PASS: TestG_BR_a_ASizeTamperedArtefactIsRefusedAndNotRead (0.00s)
--- PASS: TestG_BR_d_GenuineArtefactsStillLoad (0.01s)
--- PASS: TestG_BR_b_ASizeTamperedSealedStoreIsRefusedNotUnwound (2.09s)
--- PASS: TestG_BR_c_TheUnwindingExitLeavesNoMountedVolume (2.13s)
--- FAIL: TestG_BR_h_TheStreamingArtefactReadReachesItsEntryTypeDecision (8.01s)
--- FAIL: TestG_BR_i_TheStreamingRefusalIsADecisionAndNotARead (8.01s)
FAIL	superconductor/gates/bounded-read	22.570s
```

Both red arms report `DID NOT RETURN within 8s`. **The row's ANTI-VACUITY condition is satisfied and it is in
the roster above:** `G-LVa` (a genuine artefact serves; an in-place-corrupted blob is refused) and `G-LVb`
(step 1 alone is blind to it) are green in the same run, as are all seven of `gates/bounded-read`'s existing
gates. And each new arm carries its own genuine-artefact precondition as a `FIXTURE FAILED`, so a red is
attributable to the entry type and not to the fixture's pin arithmetic.

## 4. Three constructions that are the whole of the exam here

**(a) `G-BR-i` exists because `G-BR-f` was vacuous, and it was written before the mutant rather than after.**
`G-BR-h` is satisfiable by `O_NONBLOCK` ALONE: with the flag and no entry-type check, the open returns, the
read gets `EAGAIN`, an error comes back inside the bound and the gate goes green over a product with no
entry-type decision at all. That is precisely how `G-BR-f` passed with its refusal deleted at last round's
acceptance. `G-BR-i` asserts the refusal's own claim as an EFFECT — a known payload in the pipe, every byte of
which must survive the call — so a build that streams first and reports whatever that fails with cannot pass.

**(b) `G-LVc`'s stuck verify is INJECTED, not planted as a FIFO.** The row records the asymmetry: *fixing (1)
alone leaves (2) untestable, because (1) is the only known way to reach the unbounded call.* A `G-LVc` built
on a FIFO blob would go green the moment `G-BR-h` was fixed, with the lock exactly as wide as it is now. The
verifier is an injected seam by this package's own design, and *"a verify that has not returned"* is the whole
precondition — `verifyBlob` is one way to get there, a stalled mount is another.

**(c) `G-LVd` is authored GREEN on purpose, and that is a decision worth defending.** A gate that passes at
HEAD proves nothing about today; it constrains tomorrow. The cheap fix for `G-LVc` is to delete `r.mu` — after
which a cold burst runs the ~9 s/artefact hash N times (the per-request posture the operator rejected on the
merits, `docs/01` §2.3 H1) and `r.verified` takes concurrent map writes, a Go `fatal error` no `recover`
catches and no launchd restart diagnoses. **Both halves, always:** LV-3 says do not wedge, LV-4 says do not
pay for it with once-ness.

## 5. TWO REVIEWER MEASUREMENTS, ONE OF WHICH QUALIFIES THE ROW

**(i) The row's REACH is narrower than it states, and the reason is a screen nobody had noticed.**

```
MEASURED (reviewer, 2026-07-30, Darwin 25.5):
  fifo, no writer                    os.Stat().Size() = 0   mode = prw-------
  fifo, writer + 16 bytes buffered   os.Stat().Size() = 0
```

`(*OllamaStore).Available` requires `Size() > 0` for **every** named blob, and `router.resolve` calls
`available` BEFORE `Serve` reaches `verifyOnce`. So through the shipped `Serve` path a **statically planted**
FIFO is screened out as unavailable and the appliance refuses instead of hanging. The row says *"shipped serve
path, not latent"*; that is true of `verifyOnce`, and not true of the fixture that reaches it.

**This does not downgrade the obligation, and the three reasons are in `CONTRACT.md` §5 so they are not
re-derived:** the gates drive the function the appliance's own wiring injects; the screen is a `stat` on a
NAME that `verifyBlob` re-opens later, which is `24STAGE-P9`'s check-then-use in a third tree, one race from
being no screen at all; and `VerifyArtefact` is exported, so the next caller inherits whatever it does. **What
is protecting the appliance on this path today is the ORDER of two questions about the same pathname, asked by
different functions for different reasons, one of which is explicitly a performance fact applied after
policy** — `24SCRATCH-P1`'s safe-by-accident, which this project has already refused to accept once.

The route from `Serve` to the hang is therefore the swap window (regular at the `stat`, FIFO at the `open`).
**It is not gated, and the reason is that a racer is not a gate** — the prover's construction for the sibling
defect needed 5 runs to land, and a gate that reds 4 times in 5 spends the exam's credibility on noise. The
fixture that would see it deterministically is NAMED in §5, and it is recorded as owed rather than sketched.

**(ii) The builder's two "reasoned not measured" sites are now MEASURED, and the reasoning was right.**

```
MEASURED (reviewer, 3 s watchdog): os.OpenFile(<fifo>, O_CREATE|O_APPEND|O_WRONLY, 0600), no reader
  -> DID NOT RETURN within 3s
```

That is `cmd/superd/main.go:192` (`flight.jsonl`, **boot path**) and `cmd/scd/main.go:567`. **So BR-7 is a
rule about the OPEN and not about the direction of travel**: an `O_WRONLY` open of a fifo with no reader
blocks exactly as an `O_RDONLY` open with no writer does. Both are `package main` — unobservable from any gate
in this tree, the same wall as §3's sites 5–8 — so they join the list BR-3 carries, said out loud rather than
implied.

## 5b. `F-r13-1` REPRODUCED LIVE, ON THE GATES I WROTE TODAY

Committing the four gates and re-running the coverage check over a CLEAN tree:

```
sh scripts/mutants.sh --verify-coverage gates/bounded-read
  MISSING mutants for: TestG_BR_h_… TestG_BR_i_…            <- correct

sh scripts/mutants.sh --verify-coverage gates/loadverify
  all gates in gates/loadverify have a recorded mutant that still applies    <- FALSE
```

**Two gates authored today, with no mutant in existence, reported COVERED.** The mechanism is the one the
builder's `F-r13-1` names: `verify_coverage` computes a per-FILE id as `basename | sed 's/_.*//'`, so
`glv_verify_lock_test.go` → `glv`; `glv` is not the bare `g`, so `id_evidence` matches the pre-existing
`glva-*.sh` and **short-circuits before the per-GATE check ever runs**. `gates/bounded-read` escapes it only
because its files yield the bare `g` and fall through to the honest rule — **the directory whose filenames
carry the WEAKER id gets the STRONGER check.**

`scripts/` is the builder's file and I have not touched it. **The FILENAME is mine**, so I renamed the new
file to `g_lv_verify_lock_test.go` (id `g`), and the check now reports
`MISSING mutants for: TestG_LVc_… TestG_LVd_…`, which is the truth. That is a workaround for two gates, not a
fix for the rule: any third gate added to `glv_loadpath_test.go` disappears the same way, and 17 gates across
the tree are in that state now. **This is fresh, independent evidence for a finding that has sat in a report
with no row for a pass** — and it is evidence collected by the defect biting the exam's own author, which is
the strongest kind available.

## 6. THE BUILDER WAS RIGHT, AND THIS TIME HE WAS RIGHT FIRST

**`REPORT-24STAGE-P9-24GUARD-P1-24COST-P4-builder.md` §5 measured this exact defect, named the class
correctly, enumerated the class BY GREP, and said the widening was the reviewer's call — and it was given no
row, no lane and no grade until the prover filed one two passes later.** His probe is verbatim what
`G-BR-h` now asserts:

```
(*OllamaStore).VerifyArtefact("probe", pin)   ->   DID NOT RETURN within 8s
```

He also refused to fix it, for the right reason — *"a fix landed before its gate is a gate that learns the
shape of the fix"* — and marked the two append-log sites as reasoning rather than measurement, which is what
made them cheap for me to check. **`CONTRACT.md` §5's class table is his, reproduced with his verdicts**,
because §1's own `H-r10-2` lesson is that this document becomes the thing a future round greps instead of
grepping, and the honest defence against that is to use the grep that was actually run. That channel is
load-bearing and this is the eighth time it has caught something; the failure this round was the loop's, not
his — a measured HIGH-shaped finding sat in a report for two passes because a report is not a row.

## 7. The builder's `## HOLES`, round 13 — each resolved or deferred

- **`H-r13-1` — `F-r13-1` (17 gates covered by no mutant) has no row and he cannot write one.** Correct, and
  the reviewer cannot write one either (`OPEN-FINDINGS.md` is Dave's). **But the work is not blocked on the
  row: 17 uncovered gates are mutants, mutants live under `gates/`, and `gates/` is mine.** Taking it as
  reviewer work, scheduled next, ahead of `24STAGE-P10` — a coverage invariant whose own gate (`G0.3b`) is
  uncovered is the exam's credibility, not a unit's. **DEFERRED ONE PASS, with the reason recorded**: this
  pass's row was the head of the owed queue and is HIGH; the 17 are a measured bookkeeping defect whose
  consequence is unknown until they are triaged. **§5b of this file is a fresh instance of it, measured on
  this pass's own new gates**, which is the nearest thing to a row I can produce from this lane.
- **`H-r13-2` — `24MUT-P6` is labelled BUILDER lane but its first step is a `gates/D0` gate, which is the
  reviewer's pen.** He is right, and this is the third row this quarter whose lane label routes past the
  party who must move first. Taken as reviewer work; it queues with `F-r13-1`, which is the same file.
- **`H-r13-3` — the `Status` column cannot be read mechanically** (five rows with two verdicts or two lanes
  in one cell). Confirmed and not actionable by either of us — Dave sets `Status`. **The reading rule I used
  this pass, stated so it is auditable: the row BODY is authoritative over the cell**, per `OPEN-FINDINGS.md`'s
  own preamble, and where the two disagree I work the body.
- **`H-r13-4` — he declined to price the coverage-rule fix and asked the reviewer to schedule it.** That is a
  scheduling call and I am making it: **his recommendation is accepted — triage the 17 first, then land the
  rule.** A larger `MISSING` list that nobody can read is a worse instrument than a smaller one that lies, for
  exactly as long as it takes to triage, and the triage is cheap.
- **`H-r13-5` — arm B measured on one instance because there is only one.** Agreed, and it is a fact about
  this tree at this HEAD rather than a bound on the defect. No action this pass; it belongs with the
  `F-r13-1` triage, where the per-file/per-gate key question lives.
- **`H-r13-6` — the builder lane is structurally downstream of the reviewer's with no queue between them.**
  Acknowledged; this pass is the answer to it. Four gates, two units, three RED — the builder has work.

## 8. My own errors and limits, named

- **I nearly wrote `G-LVc` on a FIFO blob**, which would have been a gate that silently deleted itself the
  moment property (1) was fixed — the row warned about exactly this asymmetry and I read past it once.
- **I did not gate the swap window**, which is the only route from the shipped `Serve` path to property (1)'s
  hang. Recorded in §5 with the fixture named, not waved at.
- **`G-BR-h`'s honesty half pins that the refusal NAMES THE BLOB PATH.** That is a constraint on the error
  text, which is a proxy, and I am recording that I know it: the effect half is `G-BR-i`'s payload census, and
  the naming assertion exists because the digest→path mapping is the store's own unexported function, so a
  refusal naming only the digest hands the operator a hex string and a search.
- **`24COST-P5` is now INSIDE the class BR-7 freezes and is still ungated.** The class moved and the gate did
  not. Said out loud in `CONTRACT.md` §5 rather than left for a future grep, because that is the precise
  failure `H-r10-2` caught in §1.

## 9. Owed next, in order

1. **`F-r13-1` + `H-r13-2`** — triage the 17 uncovered gates, then the `gates/D0` gate `24MUT-P6` needs.
2. **`24STAGE-P10`** (HIGH) — the absent-directory arm; `docs/00` §6 marks it for operator surfacing before
   closure.
3. **`24MUT-P7`** (HIGH, pass 48) — `just gates` counts a SKIP as `ok`; **`24CITE-P2`** (HIGH, pass 48) — a
   gate that has never run and would not see its subject if it did.
4. `24GUARD-P2` + `24COST-P5`/`P6`.
5. **At `24COST-P7`'s acceptance:** four mutants — delete the entry-type decision (must red `G-BR-i`, and must
   NOT red `G-BR-h`, which is the asymmetry to write down); drop `O_NONBLOCK` (must red `G-BR-h`); widen the
   lock back across `r.verify` (must red `G-LVc`); delete the serialisation (must red `G-LVd`).
