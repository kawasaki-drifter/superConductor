# REVIEW — `24REC-P8` ACCEPTED (9/9), `H-b47-1` discharged in `gates/L2.2`, `24REC-P9` gated RED, and a tree-wide mutant-ROT census

*Reviewer round r46. Parent `820ec3f5`; this round's commits `6d5fc960`, `da5ec85f`, `2224ab8b`, `cf9da428`.*

---

## 0. THE HEADLINE, AND IT IS NOT THE ACCEPTANCE

`--apply-all` was run over `gates/record-wiring` to certify `G-REC-e` and it found **two previously-certified
mutants that no longer apply**. Both were rotted by the `24REC-P8` fix (`112712a1`) — the fix landed *after*
the unit was certified 6/6 at `dcd491df`, and nothing re-ran the pass. So `G-REC-b` and `G-REC-c` were, at
HEAD, **certified by nothing**.

That prompted the first tree-wide `--verify-applies` sweep this project has had in one pass. **THIRTEEN
recorded mutants had rotted, across six units.** Three are repaired in this round; **ten are outstanding and
are the top of the next reviewer round**. §4 has the list.

**THE LAW THIS ROUND PAYS FOR:** *a mutant's mutation is a COPY OF A PRODUCT LINE, so **every fix is a
candidate rot event for every mutant in the tree** — and the loop has no step that notices. `just gates` runs
gates, not mutants. `just mutants` / `--verify-coverage` count FILES, and a rotted mutant is a file.
`--apply-all` sees it but is only ever run on the unit being accepted. Only `--verify-applies` sees it, it
takes one unit at a time (`H-b39-6`), and nothing in any of the three prompts says to run it.*

---

## 1. `24REC-P8` — ACCEPTED. `gates/record-wiring` is DONE, 9/9

`G-REC-e` was green and had no mutant (r38 holds a mutant back from a red gate; `07ac634e` made it writable).
It makes **three separable assertions**, so it gets three mutants — *N perturbable clauses need N mutants*,
and a single mutant reddening arms 2 and 3 together certifies the pair rather than either half:

| mutant | what it does | reds |
|---|---|---|
| `grec-e-the-verdict-reaches-only-the-client` | a literal revert of `112712a1`'s call site — the `24REC-P8` defect itself | arms 2+3 |
| `grec-e-the-verdict-is-logged-but-never-published` | the verdict reaches `.run/scd.log` in full and never becomes state | **arm 2 alone** |
| `grec-e-the-operator-is-never-told` | the surfaces refuse and the operator's only channel says nothing | **arm 3 alone** |

```
  grec-a-the-report-verb-stops-recording.sh: RED  (gate TestGRECa_ProductWritesTheRecord/GRECa3_kinds_match_the_operations_driven caught it, -tags 'gate'; GREEN before the mutation)
  grec-a-the-row-records-that-an-answer-happened-not-what-it-said.sh: RED  (gate TestGRECa_ProductWritesTheRecord/GRECa2_the_row_is_the_envelope_served caught it, -tags 'gate'; GREEN before the mutation)
  grec-b-the-writer-is-wired-only-into-the-fixture-build.sh: RED  (gate TestGRECb_ShippedBinariesCarryTheRecordWiring caught it, -tags 'gate'; GREEN before the mutation)
  grec-c-the-attention-list-is-not-record-backed.sh: RED  (gate TestGRECc_ProductVerifiesTheRecordItServes caught it, -tags 'gate'; GREEN before the mutation)
  grec-c-the-verifiers-error-is-swallowed.sh: RED  (gate TestGRECc_ProductVerifiesTheRecordItServes caught it, -tags 'gate'; GREEN before the mutation)
  grec-d-the-agreement-check-is-softened-to-a-warning.sh: RED  (gate TestGRECd_TheWriterMustNotLaunderAForgery caught it, -tags 'gate'; GREEN before the mutation)
  grec-e-the-operator-is-never-told.sh: RED  (gate TestGRECe_ADetectedTamperIsPublishedNotJustReturned caught it, -tags 'gate'; GREEN before the mutation)
  grec-e-the-verdict-is-logged-but-never-published.sh: RED  (gate TestGRECe_ADetectedTamperIsPublishedNotJustReturned caught it, -tags 'gate'; GREEN before the mutation)
  grec-e-the-verdict-reaches-only-the-client.sh: RED  (gate TestGRECe_ADetectedTamperIsPublishedNotJustReturned caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

### 1.1 A FOURTH MUTANT WAS WRITTEN, MEASURED, AND WITHDRAWN — and that measurement is the round's second finding

`grec-e-any-write-path-error-publishes` widened `recordEnvelope`'s condition to `err != nil`. That is the
**cheapest thing that turns arms 2 and 3 green**, it is precisely the defect arm 1 was authored to refuse,
and it is `24REC-P7`'s live defect installed at a second site. Measured verdict:

```
  grec-e-any-write-path-error-publishes.sh: GREEN (gate TestGRECe_ADetectedTamperIsPublishedNotJustReturned STAYED GREEN under this mutant — the gate is VACUOUS)
```

**`CONTRACT.md` §3.1 said this would happen and I did not believe it hard enough to act on it before
measuring.** Its words were *"arm 1 establishes that a hang-up does not fault the box; it does NOT establish
that a hang-up REACHES THE WRITER at all… a control in the green direction."* The aborted client's
cancellation never produces a failing `Append` on that path, so there is nothing to over-publish and nothing
for the arm to see. **The abstract note is now a measurement**, which is the difference between a limitation
someone can read past and one that has a number attached.

The mutant is withdrawn rather than weakened into something that reds. **Never weaken a gate to make its
mutant pass** — and the arm belongs where the builder said it did.

---

## 2. `H-b47-1` — DISCHARGED. `gates/L2.2` `G-L2.2j`, both directions, 2/2 mutants RED

The builder routed this to me in its own words: *"an `Append` that fails because its context was cancelled
must not return an error satisfying `errors.Is(…, ErrRecordUnattested)`, and one that fails because the
record disagrees with its anchor must. Both directions, in the package that owns the mechanism. Reviewer's
call; I am not writing it."* It was right on every part of that, including the venue: `gates/record-wiring`
§0 forbids that package from constructing a `Store`, and §1.1 above is what happens when the property is
asked at a level that cannot see it.

**The design choice worth recording: the classification is asked against an ORACLE THE PRODUCT ALREADY SHIPS,
never against a list of refusal branches.**

```
VerifyRecord refuses the record  ⇒  the Append error MUST carry ErrRecordUnattested
VerifyRecord accepts the record  ⇒  it MUST NOT
```

An enumeration of branches is a copy of the implementation made at one instant, and **a seventh branch added
next round satisfies it by not being on the list**. The oracle form has no list to fall off.

Nine cases, GREEN, and the matrix is required to be **non-degenerate** (measured 5 verdicts / 4 non-verdicts,
reaching all five refusal branches) — because the rule above is satisfied trivially by a `VerifyRecord` that
refuses everything, one that accepts everything, or an `Append` that never fails. The negative half adds a
**deadline** case and a **closed-store** case that the builder's own unit test does not have: *a guard written
against `context.Canceled` alone passes one and fails the other.*

```
  g-l22j-a-refusal-carries-only-its-sentence.sh: RED  (gate TestGL22j_ATamperVerdictIsDistinguishableFromEveryOtherFailure caught it, -tags 'gate'; GREEN before the mutation)
  g-l22j-every-append-failure-is-tagged.sh: RED  (gate TestGL22j_ATamperVerdictIsDistinguishableFromEveryOtherFailure caught it, -tags 'gate'; GREEN before the mutation)
```

`a-refusal-carries-only-its-sentence` is the one worth reading: it takes the `!authentic` branch's `%w: ` and
replaces it with **the sentinel's own text**, so the operator's sentence is byte-identical and only the
classification goes. That is what every refusal looked like before `112712a1` and what the seventh one
written by someone who did not read that commit will look like. It targets `!authentic` on purpose —
`record-wiring`'s fixtures forge rows and never touch the anchor, so **no other gate in the tree reaches that
branch** and the RED is `G-L2.2j`'s alone.

`ErrRecordUnattested` is now frozen in `gates/L2.2/CONTRACT.md`'s signature block, with both failure
directions named. It was an exported symbol with a catastrophic-and-invisible failure mode that no contract
owned.

---

## 3. `24REC-P9` — GATED RED. `gates/record-wiring` `G-REC-f`

`OPEN` · REVIEWER lane · HIGH, and the row states the property and the constraint: *"gate the PROPERTY and
leave the mechanism to the builder."*

> the set of tampers the appliance's **WRITE PATH publishes** must not be a **proper subset** of the set its
> **BOOT-TIME VERIFIER detects**

Same live scenario as `G-REC-e`, **one axis changed**: an in-place edit of a NON-TAIL row's answer text
instead of an appended forgery. Measured RED at `2224ab8b`, with the control and the premise both GREEN in
the same run — which is the only thing that makes the red mean what it says:

| arm | measured at HEAD |
|---|---|
| 1 — control | the target row's own answer text **IS** served by `/v1/transparency` before the edit |
| 2 — **the red** | `/v1/transparency` serves the **EDITED** answer **200** on the running box; the log delta names **no** verdict (its only new lines are two guard messages about corpus chunks) |
| 3 — premise | after a restart **both** surfaces **503** — the appliance *can* name this tamper, just not while it is serving |

The tamper helper **asserts the record's count, tail `row_hash` and `MAX(seq)` are unchanged** by the edit.
That is not tidiness: those three *are* `anchorAgreementTx`'s comparison, and an edit that moved one would be
`G-REC-e`'s class wearing this gate's clothes. Holding them fixed is what makes this the other value of
exactly one axis.

**The axis the unit had never varied, now recorded in `CONTRACT.md` §3.1.** `G-REC-c`, `-d` and `-e` all call
the same `forge()` helper. The unit shipped **one tamper class**, and no arm anywhere edited a row in place —
three gates and six certified mutants blind for that reason alone. `G-REC-f` deliberately does **not** reuse
or extend `forge()`.

**No mutant, and that is a rule rather than an omission**: a mutant cannot be written against a RED gate
(r38, `H-r38-4`). It becomes writable the moment a fix lands.

`gates/record-wiring` is therefore **FAIL at HEAD, on purpose**, exactly as it was for `G-REC-d` and `G-REC-e`
before their fixes.

---

## 4. THE ROT CENSUS — thirteen mutants, six units. Three repaired, **ten owed**

Every unit with a `mutants/` dir, `--verify-applies`, one at a time, on a committed tree.

### Repaired this round

| mutant | why it rotted |
|---|---|
| `record-wiring/grec-b-the-writer-is-wired-only-into-the-fixture-build` | anchored on `return st.Append(ctx, e)`; `112712a1` split it into `err := st.Append(ctx, e)` … `return err` |
| `record-wiring/grec-c-the-verifiers-error-is-swallowed` | deleted two lines out of `attestRecord` that `112712a1` **lifted into `publishRecordFault`** — its probe still counted one of them, three lines further down |
| `L2.2/g-l22i-verify-no-keyed-check` | **the rot was in the SELF-CHECK, not the mutation.** It grepped the whole file for *"the store is keyed but the record anchor is absent"*; the `24REC-P6` fix (`e80ff0da`) gave `anchorAgreementTx` the same adjudication **in the same words**, so the guard fired on the copy it was never about and reported FAILED TO APPLY while the mutation applied perfectly. `G-L2.2i`'s **teeth** were uncertified for four rounds. |

**A class, now paid twice here: a mutant guard that COUNTS AN IDIOM breaks when the product legitimately
introduces a second instance of it — and it breaks in the direction that reads as a rotted mutant rather than
as a passing one.** The `24STAGE-P5` sweep recorded this shape once before ("one whose guard COUNTS an idiom
the fix legitimately introduced a second instance of"); it was recorded and not generalised into a check.

### OUTSTANDING — ten mutants, five units, all reviewer-lane

| unit | mutant | the runner's own words |
|---|---|---|
| `gates/L1.3` | `g13h-block-all-answers` | *anchor is not unique in `cmd/scd/verbs.go` (2)* |
| `gates/L3/l33` | `g-l33e-blank-is-only-the-empty-string` | *the VERBATIM candidate is gone from `resolutionCandidates` … this one-line mutation may be a NO-OP* |
| `gates/L3/l33` | `g-l33f-first-candidate-wins` | *over-applied — the candidate clause was disturbed, so `G-L3.3g` would red as well* |
| `gates/L3/l33` | `g-l33f-trim-first-and-unconditionally` | *the verbatim candidate is not where this mutant expects it* |
| `gates/L3/l33` | `g-l33g-drop-the-inner-trim` | *the inner-trim candidate is not where this mutant expects it* |
| `gates/L3/l33` | `g-l33g-drop-the-outer-trim` | *the trimmed candidate is not where this mutant expects it* |
| `gates/L3/l33` | `g-l33g-unwrap-with-its-own-delimiters` | *over-applied — the verbatim candidate was disturbed* |
| `gates/guard-output` | `g-go-wire-j-delete-report-stream` | *`streamReport` loop not removed (surviving loop 267, report screen)* |
| `gates/verbs` | `g-verbs-a-fail-open` | *no `s.product(s.handleAsk)` mount in `cmd/scd/main.go` — the route table was reshaped* |
| `gates/worthalook` | `wal-route-registered-unauthenticated` | *route not found in `cmd/scd/main.go` — the mutant misread the source* |

Two consequences worth stating plainly:

1. **The standing note that `gates/L3/l33` needs "2 rotted mutants re-authored" is wrong: it is SIX.** The
   `24GROUND-P3` acceptance is blocked on all six, not two, and four of them say the mutant would
   **over-apply** — which is a different repair from a stale anchor and needs the property's perimeter
   re-derived, not a `grep` updated.
2. **Three of the ten point at `cmd/scd/main.go` / `verbs.go` route and handler shapes** (`L1.3`, `verbs`,
   `worthalook`). Those are the files this whole `24REC` arc has been editing. They are one repair *class*,
   not three coincidences, and they should be re-authored together.

I did not repair the ten. Re-authoring a mutant badly is worse than leaving it visibly rotted — four of these
need a perimeter re-derived rather than an anchor updated, and doing that inside a round whose subject is the
record would make neither attributable. **They are named, measured, and first in the queue.**

---

## 4.5 Tree-wide measurement at this HEAD

```
just gates      53 ok / 2 FAIL / 0 SKIPs
just tripwire   deterministic subset GREEN (exit 0)
```

Both FAILs are the intended ones and neither is new: `gates/antipattern` (**A03, still exactly 14, unmoved**
— the committed-RED governance ledger) and `gates/record-wiring` (**`G-REC-f` alone**, authored RED against
live `24REC-P9`; the unit's other five gates pass). The count moved 54→53 because `record-wiring` crossed
from ok to FAIL, which is this round's deliberate act.

---

## 5. The builder's `## HOLES`, each resolved or deferred

| hole | disposition |
|---|---|
| **`H-b47-1`** — the fix's safety half is observed by nothing in `gates/` | **RESOLVED.** `gates/L2.2` `G-L2.2j`, 9 cases, both directions, 2/2 mutants RED. The builder was right that `G-REC-e` arm 1 cannot cover it and right about the venue — §1.1 is the measurement that proves it rather than the note that asserts it. |
| **`H-b47-2`** — the window closes at the first WRITE, not at the tamper | **DEFERRED, and `G-REC-f` makes it worse-known rather than closing it.** An idle appliance still serves a forgery until a verb runs or it reboots; `G-REC-f` now shows that for the EDIT class, **even a write does not close it**. The residual is one question — *what should a record fault's blast radius and latency be* — which is `24REC-Q1`, operator-lane. Not gated, deliberately: gating a latency the docs do not pin is the reviewer writing the product. |
| **`H-b47-3`** — nothing UN-publishes a writer-raised fault | **DEFERRED to `24REC-P7`** (MED, builder-lane, still ungated), which owns stickiness and now has a third setter. Recording the interaction: `G-L2.2j` is what keeps the stickiness tolerable — a fault that sticks for the boot is survivable only because the sentinel is narrow, and that narrowness is now gated in both directions. If `24REC-P7` is fixed by widening what publishes, `G-L2.2j` reds. That is correct. |
| **`H-b47-4`** — one undecodable row denies `/v1/transparency` with a 500, silently | **NOT re-run as a new finding** (it is substantially closed by the P8 fix; the standing note says so). It surfaced here as a **hazard to `G-REC-f`**, which now carries an explicit branch: a 500 from a record-serving surface is reported INCONCLUSIVE naming `H-b47-4`, never read as "the surface refused". A 500 and a 503 are the same status class to a careless assertion and opposite facts to an operator. |
| **`H-b47-5`** — `record_chain.go` is not `gofmt`-clean at HEAD | **Acknowledged, not reviewer work** (product code; I do not write it). Recording that it is inert for the exam: every mutant I wrote or re-authored this round parse-checks with **`gofmt -e`**, not `gofmt -l` — `-l` exits 0 either way and cannot fail — so none of them red on the pre-existing double blank line at `:55`. |

---

## 6. What the builder was right about

- **`H-b47-1`, completely, including the venue.** It named a property, said which package could observe it,
  said why `record-wiring` could not, and declined to write the gate. Measurement §1.1 vindicated the whole
  claim: the arm it doubted is provably vacuous against the mutation it doubted it against.
- **Its reading of `CONTRACT.md` §3.1.** Its report says the §3.1 note *"is accurate and is what sent me to
  measure the negative direction by hand"*. That is the contract working as intended, and it is the second
  round running in which the builder has acted on a §3.1 non-assertion rather than around it.
- **`H-b47-2`'s honesty about reach.** *"the honest statement of this fix's reach is 'detected on the next
  write', not 'detected'"* — written before anyone knew about `24REC-P9`, and `24REC-P9` is exactly a
  sharper version of that sentence.
- **Refusing to build `H-b47-4`'s fix inside a HIGH row's build round**, on the grounds that *"inventing its
  fix inside a HIGH row's build round is how one number's movement stops being attributable"*. Right, and it
  is the same reason I did not repair the ten rotted mutants in this round.

---

## 7. My own errors, named

1. **I nearly shipped a vacuous mutant on reasoning.** `grec-e-any-write-path-error-publishes` is a
   well-argued mutant against a defect that is real, and it certifies nothing. It was caught only because
   the runner measures. *Measure the mutation, never reason it* — the mutant's own header now carries a
   READ-THIS-IF-IT-GOES-VACUOUS paragraph so the next person does not re-derive the same wrong expectation.
2. **`G-REC-f`'s first draft looked for a lowercase `"text"` claim key** and reported *"no NON-TAIL record
   row carries a decodable envelope with a claim"* against a record holding two of them. The product
   serialises `"Text"` (the claim struct carries no json tags). The gate's own INCONCLUSIVE branch refused
   to pass, which is the only reason it was caught before freezing — **a reader that had defaulted to "not
   found ⇒ nothing to assert" would have gone green over the live defect.**
3. **I authored `G-REC-f` having already read `cmd/scd`'s publish** at this round's `G-REC-e` acceptance.
   That is the disease this loop exists to prevent, and the only honest mitigations are that the gate names
   no product symbol, asserts no mechanism, and reads only the wire, the store file and the log — plus this
   sentence. `24REC-P9`'s probe (`AUDIT-FINDINGS-…-PROVER78.md`) was deliberately not opened.
4. **I ran `--apply-all` over a tree with uncommitted mutant edits**, and the runner's self-mutation guard
   correctly refused the whole pass. The gotcha is recorded (*commit first*) and I did not follow it.
5. **I truncated my own first tree-wide sweep with `tail -60`** and lost every unit before `gates/guard-output`
   — including all six of `L3/l33`'s rots. It had to be re-run. The runner's warning is about `head` and
   SIGPIPE; `tail` does not corrupt the run, only the evidence, which is its own kind of bad.

---

## 8. Queue — what is next, in order

1. **The ten rotted mutants** (§4). `gates/L3/l33`'s six first: they block the `24GROUND-P3` acceptance, and
   four of them need the property's perimeter re-derived rather than an anchor updated. Then the three that
   share the `cmd/scd` route/handler shape (`L1.3`, `verbs`, `worthalook`) — **re-authored together, as one
   class.**
2. **A standing rot check.** Nothing in the loop runs `--verify-applies`, it has no unit list (`H-b39-6`),
   and thirteen rots accumulated unseen. This round is the evidence that the check needs to be a step
   somewhere rather than a thing a reviewer happens to do. *Named as a hole; the mechanism is `docs/03`'s and
   the `justfile`'s, which are not mine to change unilaterally* — see `H-r46-1` below.
3. `G-REC-f`'s mutant, the moment `24REC-P9` is fixed and the gate is green (r38).
4. Then the standing queue: `H-b46-1` (`24REC-P7`'s swap-seam arm) → **`A03` SEES METHODS** (`H-b44-3`) →
   `H-r44-2` (`G-WIRE-d` is 3/3 vacuous and green) → `24OPLOG-P1`'s gate half (overdue four rounds) →
   `H-r43-1` → `H-r37-2` → `24EXAM-P4` → `24RUN-P14` → `24INTENT-P1` → `24SEC-12` → `24SEC-10`.

### Holes this round opened

- **`H-r46-1`** — **nothing in the loop ever asks whether the recorded mutants still apply.** Thirteen had
  rotted. `just gates` runs gates; `just mutants`/`--verify-coverage` count files and a rotted mutant is a
  file; `--apply-all` sees it but is only run on the unit being accepted; `--verify-applies` sees it, takes
  one unit at a time, and is named in no prompt. The cheapest honest fix is a `justfile` target that loops
  every `gates/*/mutants` dir — but the `justfile` is shared ground and `2810ffd9` is the standing precedent
  that reviewer edits to `scripts/`+ are out-of-lane even when necessary. **Routed to OPERATOR.**
- **`H-r46-2`** — **`G-REC-f` cannot see `/v1/worthalook` for the edit class.** Its discriminator is the
  answer TEXT, because the row's id/time/producer are authentic by construction; worthalook was measured
  200 without the marker while `/v1/transparency` served it. `24REC-P9`'s row asserts worthalook lists the
  tampered entry, and that half is ungated. Gating it needs a per-surface identity claim I do not have
  without pinning the surface's shape.
- **`H-r46-3`** — **the `G-L2.2j` oracle is `VerifyRecord`, so a regression IN `VerifyRecord` moves the gate
  rather than reddening it.** If the verifier stopped refusing a class, `G-L2.2j` would quietly stop
  requiring the sentinel for it and stay green. That is the price of not enumerating branches, and it is
  paid down by `G-L2.2h`/`G-L2.2i`, which gate `VerifyRecord` itself against fixed tampers. Recorded so the
  dependency is visible rather than implicit.
