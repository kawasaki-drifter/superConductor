# `gates/opaque` — A MISSION-DERIVED VALUE THAT CANNOT BE PRINTED MUST NOT BE PRINTABLE FROM ANYWHERE: the frozen contract

*Written by the reviewer against `OPEN-FINDINGS.md` `24SPILL-P5` (MED, **OPEN · REVIEWER**, prover pass 81)
and `REPORT-24SPILL-P1-P3-builder.md` `H-b50-6`. The finding's own text is the specification; nothing here
restates `docs/`.*

---

## 0. THE DISCIPLINE BREACH IN THIS CONTRACT, DECLARED FIRST BECAUSE IT IS THE THING MOST LIKELY TO BE WRONG

`docs/03` §4 and `gates/README.md` both say the reviewer authors a gate **before the code and without
reading it**, and that is the only property that has reliably worked here. **`core/opaque` already exists.**
It shipped in builder round b50 as `24SPILL-P1`'s mechanism, un-gated and un-contracted, and `H-b50-6` is
the builder saying so in its own report. So this contract is authored **after** the implementation, which is
the disease this loop was built to prevent, and it is authored anyway because the alternative is that a HIGH
row's entire mechanism stays observed by nothing.

**What that costs, stated so it can be checked rather than trusted:** a gate written after the code tends to
enumerate the cases the code handles. The specific mitigation here is that **this gate's case list is not
derived from `core/opaque` at all** — it is derived from `24SPILL-P5`'s fix shape, which is a MATRIX over
two axes (`{route} × {container}`) crossed with a third the implementation cannot influence (**field
visibility**), and every cell carries its own control. The reviewer has read `core/opaque/opaque.go` (it was
necessary at `gates/operator-log`'s §3 acceptance, which is legitimate — that unit's gates were frozen), and
that reading is exactly why this declaration is here rather than in a footnote. **`REVIEW-r48-*.md` records
it as the reviewer's own breach, not as a procedural note.**

## 1. The property, in the finding's own words

> **THE COMPILER-CARRIED WALL IS BYPASSED BY FIELD VISIBILITY — A PROPERTY OF THE CONTAINER, NOT OF `Ref`.**
> […] **FIX SHAPE: *no rendering of a mission-derived `Ref` discloses its value, at ANY nesting depth and
> under ANY field visibility of the container that holds it*** — and the gate `H-b50-6` already asks for
> must enumerate the `{verb} × {container} × {exported, UNEXPORTED}` MATRIX with a raw-string control
> proving the detector bites in every cell. **A gate that re-runs the builder's nine verbs would be green on
> the defect.**

The mechanism, which this contract adopts rather than re-derives: `fmt.printValue` consults `Formatter` only
when `value.CanInterface()`, and that is **false for a field reached through an unexported name**. `fmt`
then falls to reflection, and `reflect.Value.String()` reads an unexported string field perfectly well.

Two clauses, and they fail independently, so they are two gates:

| | |
|---|---|
| **`G-OPQ-a`** | **THE MATRIX.** No route renders a `Ref`'s value, at any nesting depth, under any field visibility of the container holding it. |
| **`G-OPQ-b`** | **THE HANDLE IS NOT AN ORACLE.** The correlation token published in place of the value must not be computable by anyone who can guess the value. |

**`b` is not a second-order nicety and it is not the implementation's choice being ratified.** The whole of
`24SPILL-P1`'s resolution (B) is *"the operator gets a count and an opaque handle"* — the handle is the thing
that goes on the durable channel **instead of** the identity. A handle that is a bare digest of the value is
a **confirmation oracle** over a space (document filenames) small enough to enumerate, so the identity is
still readable from the file by anyone with a wordlist, and `24SPILL-P1` is un-fixed with a hash in front of
it. `a` without `b` is a wall with a keyhole.

## 2. Why this is a unit and not a clause bolted onto `gates/operator-log`

`gates/operator-log` `G-OPLOG-c` observes the **effect** — a document identity in a file on disk — through
the real `superd` supervising the real `scd`, and it is the right shape for what it asserts. It is the wrong
shape for this:

- **It reaches ONE call site by ONE route.** `24SPILL-P4` (prover pass 81) is the same class arriving through
  an **error string** two frames deeper, and `G-OPLOG-c` cannot see it. A gate over the type reaches every
  future caller by construction; a gate over a route reaches the callers that route has today.
- **It cannot vary field visibility, because it does not construct the containers — `cmd/scd` does.** The
  axis the defect lives on is not available to it at any price.
- **`24SPILL-P5` has ZERO LIVE REACH TODAY** (the prover checked rather than assumed: `Ref` appears in
  exactly two non-test places and both pass it straight into `log.Printf`). An effect gate over a defect with
  no live reach would be **green**, and green for the right reason, which is precisely why the row is graded
  on the named step that walks into it — `H-b50-7`, the builder's own stated durable fix, where
  `DroppedChunk.ID` becomes an `opaque.Ref` **at its source type** and starts being held in containers.

So: `gates/operator-log` keeps the effect and is not reopened (no `docs/06` §3 change-log row is owed on it).
This unit holds the type.

## 3. The frozen surface

The gate imports `superconductor/core/opaque` and uses **only** this. A signature drift means the gate does
not compile, and a gate that does not compile is red — that is the signature check.

```go
package opaque

func Wrap(v string) Ref     // the sole constructor; declares v mission-derived
type Ref struct{ ... }      // no exported fields, at any time, ever
func (r Ref) Handle() string
func (r Ref) Reveal() string
```

**`Format`, `String` and every other rendering method are DELIBERATELY ABSENT from this list, and that is a
clause, not an omission.** `24SPILL-P5`'s whole lesson is that the wall was one method wide and the exam
believed the method. The gate must not name the mechanism — it renders values and reads what came out, so a
builder is free to replace `fmt.Formatter` with a closure, an interface, a different type entirely, or the
prover's measured alternative (a `Ref` holding its value in a **closure** instead of a reflectable field,
which the prover verified is clean on all the same routes — *offered as proof the demand is satisfiable, and
the mechanism is the builder's to choose*). **A gate that asserted `Format` exists would have been green on
this defect and would also forbid the fix.**

`Reveal` is in the list because **`24SPILL-P1`'s design is that disclosure is a thing you have to write
down**: the gate needs one legitimate route to the value in order to prove the detector bites (§4), and the
name is the audit.

## 4. `G-OPQ-a` — THE MATRIX, and the three clauses that stop it being agreed with

**The cell.** `render(container-holding-the-value)`, for every `route × container` pair. `container` is
generic over its element type, **instantiated twice from one function** — once with a `Ref` and once with a
plain carrier struct holding the same canary — so the two matrices are **structurally identical by
construction** rather than by the reviewer keeping two lists in step. (r43: *a gate green on a fixture that
cannot expose its bias has not been tested, it has been agreed with*.)

**Clause 1 — THE CONTROL IS PER CELL, NOT PER GATE.** A cell counts only if the raw-carrier rendering
**discloses**. `json.Marshal` of a struct with an unexported field is `{}` for the carrier too; that cell
proves nothing about `Ref` and is reported **UNINFORMATIVE**, never as a pass. A gate that counted it would
be buying green from a route that cannot carry a string at all.

**Clause 2 — THE DETECTOR IS NOT LITERAL-ONLY.** `%x` of a struct hex-encodes its strings. Hex is
disclosure — it is reversible by anyone, including the person who captured the box — so the detector
searches for the canary **and its lower/upper hex encodings**. Without this, `%x` cells are uninformative in
both columns and the gate silently loses a route.

**Clause 3 — ANTI-VACUITY, ON THE AXIS THE DEFECT LIVES ON.** The gate FAILS if no cell in the
**UNEXPORTED-field family** was informative. This is the clause that stops the exact regression `24SPILL-P5`
is: a matrix that varies verbs and containers while holding field visibility fixed at EXPORTED is a matrix
that is green on the defect, and the builder's own control — which was a good control — did precisely that.
"No leaks found" over a family that was never exercised is `docs/04` #3, a scan that misses reporting
success.

**The matrix is PRINTED, pass or fail** (r37: *vary two axes and print the MATRIX*). A count is not a
matrix; the next reader needs to see which cells were informative.

**What this gate does NOT assert:** how many routes exist, that any particular route is covered, or that the
enumeration is complete. It cannot be complete — `fmt` grows verbs and Go grows containers — and a gate
claiming completeness would be `docs/04` #3 again in the other direction. It asserts that **every cell it
did exercise, whose control bit, was clean.**

## 5. `G-OPQ-b` — THE HANDLE IS NOT AN ORACLE

Three assertions, all effect-observed, none naming a construction:

| | |
|---|---|
| **b1** | **CORRELATION HOLDS.** Within one process, the same value yields the same handle. Without this the operator cannot match a withheld log line to their UI message, and resolution (B) delivers nothing. |
| **b2** | **DISTINCTION HOLDS.** Different values yield different handles. |
| **b3** | **THE ORACLE IS CLOSED.** Two *separate processes* of the same binary, given the same value, yield **different** handles. |

**b3 is the load-bearing one and it is a NECESSARY condition, not a sufficient one** — that is written down
here rather than discovered later. A handle that is any pure function of the value alone (`sha256(v)`,
`crc32(v)`, `v` truncated, a build-time-keyed MAC) fails b3; a handle keyed by per-process randomness passes
it. It does not prove the handle is unguessable in general, and this contract does not claim it does.

**b3 must FAIL, never SKIP, if the second process produced no answer.** A subprocess that did not run is not
evidence of anything, and *"a SKIP reads ok"* is one of the six routes to a green verdict that never ran.

## 6. What is NOT in this unit

- **Where a `Ref` is legitimately revealed.** `Reveal()`'s callers are `24SPILL-P1`'s perimeter question and
  are observed by `gates/operator-log` `G-OPLOG-c` at the effect. Duplicating it here would give two gates
  one property and neither the whole of it (pass 79's law).
- **`24SPILL-P4`.** Same class, different location: an error string composed in `services/knowledge` before
  any `opaque` type is in scope. It is `gates/knowledge-spill`'s, authored this round, and the two must not
  be merged — this unit asserts a value cannot be printed, that one asserts a value is never composed into
  an error in the first place.
- **Whether `DroppedChunk.ID` and friends BECOME `Ref`s** (`H-b50-7`). That is a reshaping of a struct frozen
  by `gates/known-set` §4 and is an operator/queue decision, not a gate's.

## 7. Change log (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-01 | created, `G-OPQ-a` + `G-OPQ-b` | `24SPILL-P5` (**OPEN · REVIEWER**) + `H-b50-6`. Authored after the implementation existed; §0 records that breach and its mitigation. |
