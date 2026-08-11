# REPORT — `24REC-P11`, `gates/record-fault-truth` `G-RFT-d`

**Builder pass b88. Unit: `gates/record-fault-truth`, the `d` arms.** `a`/`b`/`c1`/`c2` are `24REC-P10`,
accepted at `r87` with 5/5 mutants RED; they are frozen, untouched, and still green.

**Commit: `41e024a0`.** Two product files: `services/knowledge/record_chain.go`,
`services/knowledge/store.go`. **`cmd/scd` is not touched. `gates/` is not touched.**

| | |
|---|---|
| orientation | `./scripts/mutants.sh --exam-residue` rc=0, no output; `git status` clean |
| the red I was given | `G-RFT-d1` 4 cells at 2 detectors · `G-RFT-d2` 20 of 20 driven leaf pages |
| now | **`d1` 10/10 cells `PUB ✓` at BOTH detectors · `d2` 20/20 pages `PUB ✓`** |
| the whole unit | `go test -tags gate ./gates/record-fault-truth/` — **ok** |
| adjacent gates | **16 units green**, `-p 1` (`H-b87-4`) |
| whole tree | `./gates/...` red **only** at `gates/antipattern` `A03` (the committed ledger, =14) |
| `go test ./...` | failure set **identical to HEAD's** — the two `H-b82-4` staleness probes, nothing else |
| rot sweep BY EFFECT | **18 units, `--apply-all`, 0 rotted, 0 vacuous** |

---

## §1 THE PROPERTY, AND WHY THE SHAPE IS AN INVERSION RATHER THAN A LIST

> **NO ACT AVAILABLE TO A TAMPERER MAY MOVE A RECORD FROM THE PUBLISHED BIN TO THE SILENT ONE.**

`CONTRACT.md` §8.3 names four cheapest greens and refuses each. What is left is the shape `b87` already
argued and deferred (`H-b87-1`): **a THIRD state — attested / tampered / CANNOT BE ATTESTED — carried on the
ONE frozen discriminator.**

Every one of the four refused greens is a **positive list** of failures that count — *the integer cell*, *the
malformed image*. A positive list is wrong the day the storage layer learns a new sentence, and `intCell`'s
own doc records that exact mistake being made **twice, in the same direction**. So the rule is stated by its
SAFE side, which is this package's own law where it already faces the question (`attestedPrefix`: *"EVERY
OTHER OUTCOME FALLS THE SAFE WAY"*):

> **A FAILURE TO ATTEST IS A STATEMENT THAT THE RECORD CANNOT BE ATTESTED, UNLESS THE APPLIANCE CAN NAME THE
> ACT — ITS OWN, OR ITS CALLER'S — THAT STOPPED IT ASKING.**

Exactly two such acts, and **neither is a property of what came back**, which is the whole point: a bin
selected by the failure the tamperer induces is a bin the tamperer picks.

| the act | how it is known | why not the obvious way |
|---|---|---|
| the caller withdrew the question | `ctx.Err() != nil`, **and** `errors.Is` against `context.Canceled`/`DeadlineExceeded` | `pinWriteConn`'s own comment is the measurement: a cancellation arriving mid-statement reaches the caller as the driver's `interrupted (9)` and `errors.Is` stops holding. The ambient test is the load-bearing half |
| this process closed the door | `Store.closed`, set by `Store.Close` | `database/sql`'s `errDBClosed` is **unexported** — `errors.Is` cannot reach it, and matching its prose is the message match `ErrRecordUnattested`'s own doc rejects **by name** and §8.3 refuses as a cheapest green |

Everything else is the third state, **including shapes nobody has enumerated**.

## §2 WHERE IT LIVES, AND THE ERROR I MADE FIRST — MEASURED, NOT ARGUED

**The first draft classified the whole ATTESTATION PHASE** — a top-level defer on `anchorAgreementTx` and on
`chainAgreementTx`. It read well and it was wrong in **two** directions, and I found the second one by running
it rather than by thinking about it:

1. **It lied in the sentence.** Those functions' refusals are comparisons the appliance made *having read the
   record successfully*. Attaching *"the record could not be READ"* to an anchor-MAC verdict is false.
2. **It made a reviewer's mutant VACUOUS.** Hand-applied and driven:

```
$ sh gates/L2.2/mutants/g-l22j-a-refusal-carries-only-its-sentence.sh
mutant applied: the anchor-MAC refusal keeps its sentence and no longer carries the sentinel
$ go test -tags gate ./gates/L2.2/ -count=1
ok      superconductor/gates/L2.2            ← GREEN UNDER ITS OWN MUTATION
```

The fail-safe re-added the sentinel the mutation removed, so the defect cost nothing and the mutant certified
nothing.

> ⭐⭐ **A FAIL-SAFE WIDE ENOUGH TO COVER A CLASSIFICATION MAKES THAT CLASSIFICATION UNOBSERVABLE.** This is
> `gates/destroyed-warning` §4(f)'s law — `r87` measured it about a whole-value seam destroying the exam's
> defence in depth — arriving a second time, **inside the fix rather than inside the exam**, and by a
> different mechanism: not a replacement of a value, but a guarantee that subsumes a guard. The two share a
> shape worth naming: *a blanket applied ABOVE a classification erases the exam's ability to see the
> classification, whichever direction the blanket runs.*

**After the narrowing, the same hand-applied mutant REDs `gates/L2.2` again.** Measured, both directions.

**What it is now — the domain is THE READS, which is what `24REC-P11` quantifies over:**

| | |
|---|---|
| `readFailed(err)` | marks *a read of the record's own stored bytes that did not deliver*. Called on the **plumbing** returns of every reader of the record's tables — `walkChainFrom` ×3 (`query`/`scan`/`iterate`), `readAnchorFrom`, `keyedMarkerPresentFrom`, `lastHash`, `lastHashTx`, the extent count — and **never on a verdict** (it tests `*recordVerdict` and returns it untouched) |
| `recordReadFailure` | a **provenance mark, not a decision**. `Error()` is its cause's, so nothing renders differently and no gate that reads an operator sentence moves |
| `attestationOutcome(ctx, err)` | the decision, at `Store.VerifyRecord`'s and `Store.Append`'s exits. Requires the mark, then applies the two exemptions, then composes the third state |

**Why the decision is at the exits and not where the read failed:** it must run **OUTSIDE
`withheldEngineWords`**. Inside, the third state's sentence is replaced by the `24SPILL-P38` paragraph on
exactly the failures that most need it. Outside, it composes **around** it — and no engine sentence is
reachable through either, because `engineWordsWithheld.Error()` is the paragraph alone. `gates/seal-readback`
`G-RBK-d` and `gates/engine-words-seam` are green over that, which is the field-real evidence rather than my
reading of the code.

**Why the whole of `Append` is safe to defer on:** only because `attestationOutcome` **asks for the mark**.
`Append`'s error space is much wider than an attestation — an invalid envelope, a failed marshal, a
connection that would not open, an INSERT that would not commit. A defer that classified everything would
publish a record fault over a malformed envelope. That is not a comment, it is why the mark exists.

## §3 WHAT I DID NOT DO, AND WHY EACH REFUSAL IS THE CONTRACT'S AND NOT A CONVENIENCE

- **`cmd/scd` is untouched.** The publication guard stays the single `errors.Is(err,
  knowledge.ErrRecordUnattested)` both detectors have asked since `24REC-P8`. **No second discriminator joins
  the publication site** — §2, §8.3 and `gates/L2.2` `G-L2.2j`. What is added is a MEMBER of the published
  set, not a second way to ask about it.
- **No prose is matched anywhere.** The classification travels in the unwrap tree. ⭐ *A classification that
  travels in the PROSE cannot ride a sentence owed to somebody else* (`b87`'s law, obeyed).
- **`recordBacked`'s five surfaces are neither widened nor narrowed.** `24REC-Q1` is the operator's.
- **No arm asserts that a detector must fail on every tamper class.** Nothing in the fix touches that.

## §4 THE COMMANDS I RAN, AND WHAT THEY SAID

```
$ go test -tags gate ./gates/record-fault-truth/ -count=1
ok      superconductor/gates/record-fault-truth   4.6s        (a, b, c1, c2, d1, d2)

$ go test -tags gate -p 1 -count=1 ./gates/L2.2/ ./gates/record-wiring/ ./gates/record-custody/ \
    ./gates/engine-words-seam/ ./gates/seal-readback/ ./gates/sealed-exit-seam/ \
    ./gates/record-fault-truth/ ./gates/seal-image/ ./gates/seal-corpus/ ./gates/seal-checkpoint/ \
    ./gates/provision-reopen/ ./gates/knowledge-spill/ ./gates/scan-destination/ \
    ./gates/corpus-index/ ./gates/corpus-schema/ ./gates/seal-space/
ok × 16

$ go test -tags gate -p 1 -count=1 ./gates/...
FAIL only: gates/antipattern (A03, the committed ledger) — and gates/D0, see §6.

$ go test -tags gate -count=1 ./gates/D0/          # on a CLEAN tree, after the commit
ok      superconductor/gates/D0   306.6s

$ go test -p 1 -count=1 ./...
FAIL: TestP43Class_TheSealedSurfaceOverTheWholeDamageClass, TestP43_TheSealedSurfaceIsNotCensusedByTheGate
      — IDENTICAL to HEAD's set, driven at HEAD in a stashed worktree to establish it (H-b82-4 staleness).
```

**The rot sweep, BY EFFECT (`--apply-all`), over every unit whose mutants touch either changed file:**

```
gates/L1.3            PARTIAL — 1 RED, 8 livegate DEFERRED (needs Ollama; structural, not this fix)
gates/L2.1            every recorded mutant RED
gates/L2.2            every recorded mutant RED
gates/L2.4            PARTIAL — 5 RED, 12 livegate DEFERRED
gates/corpus-inventory  every recorded mutant RED       gates/corpus-live     every recorded mutant RED
gates/corpus-schema     every recorded mutant RED       gates/engine-words-seam every recorded mutant RED
gates/knowledge-spill   every recorded mutant RED       gates/provision-reopen PARTIAL — 5 RED, 2 livegate
gates/record-custody    every recorded mutant RED       gates/record-fault-truth every recorded mutant RED
gates/record-wiring     every recorded mutant RED       gates/scan-destination every recorded mutant RED
gates/seal-checkpoint   every recorded mutant RED       gates/seal-image      every recorded mutant RED
gates/seal-readback     every recorded mutant RED       gates/sealed-exit-seam every recorded mutant RED
gates/D0                green as a gate (§6)
```

**0 rotted, 0 vacuous.** The three PARTIALs are livegate deferrals — the mutation applies, only the RED
verdict needs hardware.

## §5 I PROVED EVERY PIECE BITES BEFORE TRUSTING ITS GREEN (`docs/04` #5 — my own rule)

A green over a fix whose parts are never individually falsified is a green about nothing. Each piece was
removed, driven, and restored:

| piece removed | result |
|---|---|
| the **closed-store** exemption (`s.closed.Load()`) | `G-RFT-a` **RED** |
| the **withdrawn-question** exemption (`ctx.Err()` / `errors.Is`) | `G-RFT-a` **RED** |
| `readFailed` at **`readAnchorFrom`** alone | `G-RFT-d1` **RED**, `record_anchor.count` `not-pub ✗` at **both** detectors |
| the **mark requirement** in `attestationOutcome` (the first draft) | `gates/L2.2` `g-l22j` **VACUOUS** — §2 |

`git status --porcelain` clean after each. Nothing here is reasoning about what the code would do.

## §6 A LOOP FACT THAT COST AN HOUR AND IS NOT IN THE STANDING RULES IN THIS FORM

**`gates/D0` `G03b`/`G03c` go RED over ANY uncommitted product change, and the red is not about the
product.** They drive `scripts/mutants.sh`, whose `restore_tree` restores from HEAD; a working-tree
difference it did not create reads as *"THE TREE IS NOT WHAT IT WAS … LOST SOURCE"*, it aborts the pass, and
the tree-wide `./gates/...` run reports two reds that look like this unit's. Nothing was lost (`git status`
and the index were checked immediately, both clean), and **`D0` is green on a clean tree after the commit** —
306s, verbatim in §4.

This is the *"COMMIT THEN SWEEP"* rule, but the rule as written is about running the mutant runner. The
version that bit here is: **a tree-wide `./gates/...` run IS a mutant-runner run, because `D0` drives it.**
So the order is: green the unit → **commit** → then `./gates/...`. `OPEN-FINDINGS` is not mine; recorded here
as `H-b88-5` and it belongs to the OPERATOR lane, beside `24RUN-P4`.

## §7 THE CONTRACT AND THE GATE — NOTHING I THINK IS WRONG

I looked for something to contest and did not find it. Three things `r86` got right that were load-bearing
and are worth naming, because the next reader will otherwise re-derive them:

1. **§8.2's two manufactures are genuinely two branches.** `d1`'s cells reach the `intCell` scan; `d2`'s
   pages reach the engine's `query`/`iterate`. A fix that classified only the first greens `d1` and leaves
   every page of `d2` silent — I did not have to be told, because I wrote `readFailed` at
   `readAnchorFrom` first and `d2` stayed red.
2. **§8.1's answer to the labelling problem is correct and it is what made the arm buildable.** Both axes are
   about what the gate DID; the read is healthy by construction; *"this stored cell is not an integer"* is a
   statement about the record. A gate that labelled by OUTCOME would let the tamperer choose its quadrant.
3. **`G-RFT-d`'s anti-vacuity clauses run in the RIGHT direction** (§8.5 — a dead `publishable()` FAILS `d`,
   where it would pass `a`). Clause 2 — *at least one footprint table carries an append-only trigger* — is
   the one that would have caught me if I had greened this by weakening the record's write surface.

---

## HOLES

**`H-b88-1` — THE PUBLISHED LOG SENTENCE IS FALSE IN ITS PARTICULARS FOR THE NEW MEMBER OF THE CLASS, AND
REPAIRING IT ROTS THREE MUTANTS IN ANOTHER UNIT. REVIEWER'S, AND IT IS THE ONE I MOST WANT READ.**
`attestRecord` publishes with a per-call-site constant: *"the BOOT-TIME verifier **walked** the append-only
record's hash chain and its out-of-table anchor at a store-install seam and **they do not verify**
(24REC-P5)"*. For the third state the verifier did **not** walk the chain — it could not read it — and *"they
do not verify"* invites the destructive remedy `24REC-P10` was filed about. The honest clause is something
like *"…put the record's hash chain and its out-of-table anchor to the question at a store-install seam, and
they did not come back attested (24REC-P5) — the sentence below says whether they DISAGREED or COULD NOT BE
READ"*.

**I did not write it, and both reasons are measurements rather than preferences:**
(a) `CONTRACT.md` §6 puts *where the discrimination lives* outside this unit and no arm requires it;
(b) that exact literal is the **apply-anchor** of `grec-c-the-verifiers-error-is-swallowed`,
`grec-e-the-operator-is-never-told` and `grec-e-the-verdict-reaches-only-the-client` — checked by reading the
three scripts, two of which match it as a multi-line `perl` regex — so rewording it rots three of the
reviewer's mutants in `gates/record-wiring`, and **a builder repairing a reviewer's mutant is the separation
failing.**

**Mitigated, not hidden.** The third state's own sentence, which the same log line prints verbatim after the
colon, opens by saying the record could **NOT BE READ** and that the appliance is **NOT** saying it was
tampered with. The operator gets the correction in the same line as the claim. That is worse than one true
sentence and better than one false one, and it is the reviewer's call which to have.

**`H-b88-2` — THE MARKER'S DOMAIN IS WIDER THAN THE CLASSIFIER'S, ON PURPOSE, AND THE GAP IS UNGATED.**
`readFailed` marks every reader of the record's tables; `attestationOutcome` is called at exactly two exits
(`VerifyRecord`, `Append`). A THIRD detector wired to `publishRecordFault` would inherit the marks and
**not** the decision — the same shape `G-RFT-b` exists for on the publisher axis, one level down. `G-RFT-b`
would catch the new publisher; nothing catches a new publisher that forgets to classify. **I did not write
that arm** (it is `gates/`), and I did not invent a registry to make it structural, because the honest
alternative — a census over the callers of `attestationOutcome` — is a gate.

**`H-b88-3` — `carryRecord`'s READS ARE NOT MARKED, AND THAT IS A SCOPE CALL I MADE.** `carryRecord` reads the
record's tables at `ReopenUnsealed` and `ReopenCorpus` (measured leaking at both, `24SPILL-P43`'s census).
Its errors do not reach either detector, so marking them changes nothing today; leaving them unmarked means
the mark is not a property of *"reads the record"* but of *"reads the record on a path an attestation runs
on"*. **The narrower claim is the one the code supports and it is the one I wrote.** If `24REC-Q1` or a
future finding puts an attestation on the reopen path, that is where to look first.

**`H-b88-4` — A SEAM WHOSE QUESTION WAS WITHDRAWN IS STILL NEVER RE-ATTESTED.** The withdrawn-question
exemption is the same window `H-b87-3` (PROVER lane, `REVIEW-r87` §5) names: a client that hangs up leaves
that seam unverified until the next seam or the next boot, on a box `main.go` calls *"not expected to
restart"*. This fix neither widens it (the exemption set is exactly `24REC-P10`'s *established nothing* set)
nor closes it. `CONTRACT.md` §5 parks *"whether the ingest's attestation should run on the client's context
at all"*, so closing it here would be answering that with a retry nobody asked for.

**`H-b88-5` — `gates/D0` REDS OVER AN UNCOMMITTED PRODUCT CHANGE, AND THE RED NAMES LOST SOURCE.** §6.
OPERATOR lane, beside `24RUN-P4`. It fails in the expensive direction: it looks like the unit under
construction broke the loop's own machinery.

**`H-b88-6` — `ctx.Err() != nil` IS AMBIENT STATE, AND THE STRICTER TEST IS MEASURABLY UNAVAILABLE.** I
wanted *the error itself carries `context.Canceled`*; `pinWriteConn`'s own comment is the measurement that
refuses it (a mid-statement cancellation arrives as the driver's `interrupted (9)`). Both are asked and the
ambient one is load-bearing — removing it reds `G-RFT-a`, §5. The cost: a caller whose context happened to
end also silences a genuine unreadable-record finding **on that reading**, which is `CONTRACT.md` §3.1's
indeterminate quadrant (tampered × broken read), the one this unit refuses to grade in either direction.

**`H-b88-7` — THREE FILES ARE STILL COMMITTED UNFORMATTED** (`zz_p43_entrypoint_census_probe_test.go`,
`zz_p48_destroyed_message_probe_test.go`, `zz_p48b_manufacture_probe_test.go`). `H-b87-5`, unchanged, not
mine to churn — and the second and third are the files `24SPILL-P48`'s author will be reading anyway.

**Carried, not mine, unchanged:** `H-b86-1`, `H-r85-1`, `H-r85-2`, `H-r85-3`, `H-p114-1`, `H-b87-2`,
`H-b87-3`, `H-b87-4`.

---

## §8 WHAT THE REVIEWER'S PASS NEEDS, SO NOTHING IS RE-DERIVED

`G-RFT-d` has **no `mutants/`** — correctly, a mutant patches an implementation and could not precede one.
Four places a mutant would bite hardest, each of which I have already driven (§5) so the reviewer can check
my measurement rather than repeat it:

1. **Remove either exemption** ⇒ `G-RFT-a` red. Both are single `if` blocks in `attestationOutcome`.
2. **Remove one `readFailed` call** ⇒ `G-RFT-d1` or `d2` red, depending which. `readAnchorFrom`'s reds `d1`
   only; `walkChainFrom`'s `query`/`iterate` red `d2`.
3. **Move `attestationOutcome` INSIDE `withheldEngineWords`** ⇒ everything stays green and the operator
   silently loses the third state's sentence on every malformed-image page. **`24SPILL-P48` at a fresh site,
   and no arm in the tree sees it** — this is the mutant I would most want written and I cannot write it.
4. **Widen `attestationOutcome` to drop the mark requirement** ⇒ `gates/record-fault-truth` stays green and
   `gates/L2.2` `g-l22j` goes VACUOUS. A mutant whose red lands in **another unit's mutant pass** rather than
   in a gate — §2's law, and it is the sharpest thing this pass found.

**I cannot declare this unit done.** Green + a reviewer mutant pass is what makes green sufficient.
