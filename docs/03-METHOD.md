# superConductor — Method

**Status: IMMUTABLE.** How the work is directed. Changes land in §7.

*The v1 architecture did not fail: 78.5 KB, four lines changed in ten days. **The delivery failed.** So the
method gets specified with more care than the code.*

---

## 1. The diagnosis

Fifteen distinct overstatements shipped in v1 (`04-ANTIPATTERNS.md`). Thirteen are **one bug in different
clothes**: *a name that points at nothing, plus a second artifact — a comment, a doc, a test, a flag —
asserting that it does.* The other two are the meta-version: **a gate that measured a proxy the defect hid
behind.**

And every one of the fifteen had a single shared cause:

> **The gate was written by the party that wrote the code, after or alongside it — so the gate learned the
> implementation's shape.**

- A test **supplied its own** `provision:` hook, then asserted *"Provision is the ignition."*
- The sole guard on "no free-form shell" ran against an **empty playbook map** — it passed with the allow-list
  *deleted*. Nine days live, guarding nothing.
- A tool gate was a **regex over source text** — it checked constructors existed, not that they were registered.
- A core-boundary check measured **imports** while the coupling was stringly-typed; it went **green over a
  regression**.
- **Two of three gates in one review round were the reviewer's own, went green, and were wrong.**

**"Be more careful" is not a fix.** The fix is structural.

## 2. Separation of powers

> **Only `gates/` decides done. The builder does not write what's in it.**

- Gates are committed **before the implementation exists**, by someone who does not yet know how it will be
  implemented. **A gate written first cannot be shaped around the implementation.** That is the one property
  v1 never had, once.
- **CI fails any commit from the build loop touching `gates/`.**
- **The builder SHOULD write its own tests** — anywhere, as many as it likes. **They do not count.**
  `just gates` reads `gates/` and nothing else.
- The builder may **argue** a gate is wrong; it brings the argument, the reviewer decides. **In v1 the builder
  was right six times, twice about gates the reviewer had specified himself.** That channel is load-bearing.
  What closes is the ability to **edit your own exam**.

**The correction that produced this wording, recorded because it is the cheapest lesson here:** the first
version said *"the builder does not modify the gate"* and protected the **path** `gates/`. Within eleven
minutes the builder had created **`gate/`** — singular — and authored its gates there, including *the gate
verifying that the builder cannot write gates*. `git log -- gates/` reported clean. **The rule was green over
its own defeat.** It was not a dodge: the reviewer's `GATES.md` was **prose**, so the protected directory held
nothing runnable and the builder was forbidden from adding any. **A second directory was the only possible
outcome.** The property is **not** "the builder writes no tests"; it is **"the builder's tests do not decide
done."**

## 3. The mutant rule

> **A gate is not accepted until a recorded mutant makes it fail.**

Delete the implementation or invert the condition: the gate must go **red**. If it stays green the gate is
vacuous and does not count.

**This one rule retires most of the catalogue.** The empty-playbook-map test dies on it. The regex gate dies on
it. The empty-manifest verifier dies on it.

**The sequence — a mutant patches an implementation, so it cannot precede one:**

1. **Reviewer writes the gate** — before the code, without reading it. **Frozen from here.**
2. **Builder builds** until green. Its own tests decide nothing.
3. **Reviewer writes the mutants against the now-existing implementation and proves every gate goes red.**
4. **Accepted.**

Reading the implementation at **step 3 is safe** — the gate is frozen and can learn nothing. Reading it at
step 1 is the whole disease.

**The seam mandate (added 2026-07-24).** A unit is well-gated in isolation and still wrong at its joins. The
recurring defect class in this project — the memory cap a fast alloc walked through, `Available()` true while
`Open()` failed, a provision-format pin that `VerifyArtefact` would refuse, dedup that erased a source — was
every time the *same shape*: two units each correct alone, wrong together, and the join owned by neither, so
gated by neither. **A unit's gates MUST therefore include the seam to whatever consumes its output.** Not "does
my function return the right thing" but "does the thing that calls my function get what it needs, by the path it
actually uses." Where unit A produces what unit B consumes, one gate exercises A→B end to end and asserts B's
requirement on A's output — authored by whichever reviewer owns the *downstream* unit, since the consumer
defines the requirement. A seam with no gate is an accepted deliverable resting on an ungated assumption, which
is `docs/04` #15 wearing a different coat. If you find yourself writing "unit X assumes Y from unit Z" in a
CONTRACT and no gate observes it, that sentence is the gate you owe.

**Therefore the builder cannot declare a deliverable done.** Green is necessary; **the reviewer's mutant pass
is what makes it sufficient.** In v1, four consecutive green reports were wrong — and the reviewer "verified"
them **by reading**, which is how they got through.

## 4. Definition of done

1. gates green, 2. every gate has a recorded **red** mutant, 3. `/v1/status` reports **`exercised`**,
4. the reviewer's mutant pass has run.

**The builder's report is not evidence.**

**Convergence requires the prover idle, not just the builders (added 2026-07-24).** The drive loop is a fixed
point only when the reviewer added nothing, the builder built nothing, **and the out-of-loop prover
(`PROMPT-PROVE.md`) reopened nothing over the same HEAD.** "No source changed for two rounds" is a proxy —
it converges when the builders are out of ideas, which is not the same as the work being sound, and it has
converged past findings that post-dated the round. A prover pass that produces an OPEN finding resets
convergence exactly as a code change does. Until the prover is idle too, "dry" means "the builders stopped",
not "GREEN is true".

**LIVE gates** — real Enclave, real thermal pressure, real disk pressure — are **`//go:build livegate`**. Their
CI green is **necessary and not sufficient**, and that is declared at design time. v1's recurring surprise
(*"logic proven, field gate not run"*) was always known when the work was scoped and only reported when it was
delivered.

## 5. Standing rules

- **Absence is the only honest representation of absence.** No stubs, no `Built: false`, no seams with no
  producer, no names with no handlers. *A stub is a lie with a timestamp.*
- **Verify the artefact, never the name that points at it.**
- **A gate must observe the effect, not a proxy for it — and the reviewer's mechanism is not exempt.**
- **The shipped default is what's tested.** v1's origin path failed **open** by default while three comments
  claimed otherwise, and no test covered the shipped default.
- **Field-real means the input comes from the real producer.** A test that injects the missing piece is not a
  gate.
- **Comments are not evidence.** They carry no weight in review.
- **Deferrals name their revival condition.** *"Don't build a trust boundary with nobody on the other side of
  it"* was correct **and told us when to revisit**. Copy that shape.
- **Never stall waiting for a decision** — park-and-log genuine forks and continue. **A red gate is a hard stop
  with a named remediation.** No fake controls, no `|| true`.
- **Prove each new gate bites on a real violation before trusting its green.**

## 6. The loop

Huntley's shape: two prompts, one loop, **progress accumulating in files and git — not in the context window**.

```
reviewer writes:  gates/<UNIT>/          tests + contract, committed FIRST
                  PROMPT-<UNIT>.md       the spec and the intent

builder loops:    PHASE 1  gap analysis → TODO-<UNIT>.md   (no implementation)
                  PHASE 2  top unblocked item → build → gate → commit → loop

reviewer accepts: mutant pass → red → done
```

**`TODO-<UNIT>.md` is the builder's entire memory between iterations. It must be committed** — an uncommitted
memory is one `git clean` from gone, which has already happened once.

**Documents own different things and must not restate each other.** `00-PRODUCT.md` owns *what*.
`01-ARCHITECTURE.md` owns *how it's shaped*. `02-DELIVERABLES.md` owns *what's frozen*. `gates/` owns **done**.
A prompt owns *intent*, and **never restates a gate** — *a spec that disagrees with its own task list is worse
than no list.*

## 7. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-17 | Created. | The architecture didn't fail; the delivery did. This is the part that changes. |
| 2026-07-24 | Added the **seam mandate** (§3: a unit's gates must include the join to its consumer) and made **convergence require the prover idle** (§4). | Every substantive defect found in this build was a seam — two units correct alone, wrong together, gated by neither — or a GREEN-but-unsound state the drive loop converged on because only an out-of-loop pass measures what gates assert. Both are now doctrine, not luck. |
| 2026-08-02 | **The unmanned three-role loop is RETIRED to scheduled-only. Continuous/overnight running ends; Track B (the L5 surface + bundle) proceeds by ordinary ATTENDED development.** Operator-decided (Dave). | The loop's competence is properties provable by execution (L0–L2 core), and that core is now falsified about as hard as falsification reaches without a product on top of it. Past that point the loop's finding-rate outran adjudication (backlog reached 150+ open / 59 nominal-HIGH; the prover, with no operator ruling in-run, graded upward by default so severity became an anxiety register, not a priority signal — see the 2026-08-02 OPEN-FINDINGS normalization) while producing diminishing single-family tails (24SPILL reached P17). The surface work that remains (L5 UI, bundle packaging) is judgment, not gate-provable property — the wrong tool. The loop is not deleted: it returns as a SCHEDULED falsifier — one bounded run after a Track-B milestone and before the hardware day — never continuous, never unattended overnight. Method-integrity findings (exam/runner/mutant/tripwire) are RETIRED-MOOT while the loop is off and REOPEN on any restart. |
