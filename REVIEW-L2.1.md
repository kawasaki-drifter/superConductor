# REVIEW — L2.1 · The Envelope · PHASE A: acceptance (the mutant pass) · 2026-07-17

**Reviewed at:** `bedeebb`. **Toolchain:** Go 1.26.4 — everything below was run, not read.
**Phase:** A. `api/envelope/envelope.go` exists, `gates/L2.1/` is frozen and green (7/7,
`go test -tags gate ./gates/L2.1/` → `ok`), and `gates/L2.1/mutants/` was empty. So this is the
mutant pass. Per `docs/03` §3 I read the implementation **only now** — the gates were frozen and
green first, so they cannot have learned anything from it.

## VERDICT — NOT ACCEPTED. Blocked on a builder defect in the mutant runner.

The eight mutants below are written and **each is independently proven to make its gate RED**, for
the right reason (the gate's own assertion, not a compile break). But the *sanctioned* mechanical
pass — `sh scripts/mutants.sh --apply-all gates/L2.1` — **cannot certify L2.1**, because
`apply_one` hardcodes the gate target as `./gates/D0/` (`scripts/mutants.sh:140`). It runs D0's
gates with an L2.1 `-run` pattern, matches zero tests, and a non-matching `go test` **exits 0**:

```
$ go test -tags gate ./gates/D0/ -run 'TestG21d_ClassIsMandatory'
ok  	superconductor/gates/D0	0.349s [no tests to run]     # exit 0
```

So the runner reads "green" and reports every L2.1 mutant as VACUOUS — verbatim:

```
$ sh scripts/mutants.sh --apply-all gates/L2.1
  g21a-core-reads-domain.sh: GREEN (gate TestG21a_CoreNeverReadsDomain STAYED GREEN … VACUOUS)
  g21b-domain-field.sh:      GREEN ( … VACUOUS)
  g21c-confidence-field.sh:  GREEN ( … VACUOUS)
  g21d-class-optional.sh:    GREEN ( … VACUOUS)
  g21e-open-class.sh:        GREEN ( … VACUOUS)
  g21e-open-kind.sh:         GREEN ( … VACUOUS)
  g21f-domain-dropped.sh:    GREEN ( … VACUOUS)
  g21g-class-setter.sh:      GREEN ( … VACUOUS)
MUTANT PASS FAILED: a gate stayed green under its mutant (vacuous), or a mutant failed to apply.
runner-exit=1
```

**This is a builder defect (D0.3), not a broken mutant, and not a vacuous gate.** The proof they
are not vacuous is directly below — the same mutants, run against their *own* package, all go red.
The fix is a one-liner the builder owns: `apply_one` must derive the gate package from the mutant's
unit directory (e.g. `gates/${unit}/`) instead of the literal `./gates/D0/`. It was invisible until
now because D0 was the only unit ever mutant-passed, and D0 is the one directory the hardcode names.

**The misattribution is the dangerous part.** The runner's message asserts *"the gate is VACUOUS"*
— it accuses the gate of the exact defect (`docs/04` #3 family) that this whole apparatus exists to
catch. A reviewer who trusted that line would weaken or rewrite eight sound gates: *"do not widen
the check" becoming armour over the blind spot*, in the mechanism built to prevent it. I did not
trust it; I ran each mutant against its own package. **`--verify-coverage gates/L2.1` passes**
(that path takes the dir arg and is generic); only `apply_one`'s run-target is hardcoded.

I did not touch `scripts/mutants.sh` — it is the builder's (`§6`: never write product code). L2.1
becomes acceptable the moment the runner is fixed and `--apply-all gates/L2.1` is green; the mutants
are staged and waiting.

## What I did — mutants written (8), each PROVEN to bite

`gates/L2.1/mutants/` — one mutant per gate (G2.1a–g), plus a second for G2.1e because that gate
guards **two** closed sets (Kind and Class) and one mutant exercises only one half. Each is a real,
compiling, *shippable* defect reproducing a named `docs/04` / `docs/00` lesson — not theatre.

Verified mechanically: apply the mutant → run **its** gate against `./gates/L2.1/` → require RED →
`git checkout` restore. Baseline confirmed GREEN before each, so the RED is caused by the mutant.

| Mutant | Gate | The real defect it ships | pre→post | Red is the gate's own assertion |
|---|---|---|---|---|
| `g21a-core-reads-domain` | G2.1a | a core pkg reads inside `Domain` via a local Domain-shaped struct, **no import** — `docs/04` #10 exactly | GREEN→RED | `G2.1a FAILED — L0–L3 reads inside Domain` |
| `g21b-domain-field` | G2.1b | `Position []float64` on the Envelope — a TAK core with the serials filed off (`docs/00` §4) | GREEN→RED | `G2.1b FAILED — domain vocabulary … Position []float64` |
| `g21c-confidence-field` | G2.1c | `Confidence float64` beside the Class — the 0300 laundering float | GREEN→RED | `G2.1c FAILED — a confidence score exists` |
| `g21d-class-optional` | G2.1d | delete the class check in `Validate` → `New` accepts an empty Class (`docs/00` §3) | GREEN→RED | `G2.1d FAILED: New accepted an empty Class` |
| `g21e-open-kind` | G2.1e | `Kind.known()` → `return true`; unknown Kind accepted | GREEN→RED | `G2.1e FAILED: an unknown Kind was accepted` |
| `g21e-open-class` | G2.1e | `Class.known()` → `return true`; unknown Class accepted | GREEN→RED | `G2.1e FAILED: an unknown Class was accepted` |
| `g21f-domain-dropped` | G2.1f | Domain JSON tag → `-`; the block silently vanishes on the wire | GREEN→RED | `G2.1f FAILED: the pack's Domain block did not survive` |
| `g21g-class-setter` | G2.1g | `func (e *Envelope) SetClass(Class)` — measured→inferred→measured, trail never notices | GREEN→RED | `G2.1g FAILED — a Class/Kind setter exists` |

I spot-checked (transcript) that the RED carries the gate's own `FAILED` message and that
`go build ./api/envelope/` still **compiles** under the mutation — so each is a shippable bug, not a
build break masquerading as a caught defect (the `docs/04` #3/#5 trap). The tree restored clean and
HEAD is unchanged after every run, including the runner's own git temp-commit/reset.

## The builder's `## HOLES` — each resolved

1. **`gates/D0` RED on arrival: stale empty `.git/index.lock`, no live git process. Should
   `mutants.sh` distinguish a stale lock from a live one?** — **Builder is right, and it lands on the
   same file as my finding.** `mutants.sh`'s `--apply-all` refuses under `.git/index.lock` (correct:
   its reset is load-bearing and must never fire against a busy repo). But the refusal is blunt — an
   *empty* lock with no owning pid is an interrupted-op artifact, and the next such artifact re-reds
   an accepted unit for reasons unrelated to any code. **Not an L2.1 blocker** (I confirmed no lock
   exists now; L2.1 is green). Recorded as a builder-owned `mutants.sh` maintenance item, to be
   fixed *in the same pass* as the `./gates/D0/` hardcode above — both are runner robustness.
2. **`exercised` does not map onto a type-only unit.** — **Correct; resolved as the builder read it.**
   `docs/02` §0 #3's `/v1/status exercised` presumes a unit registers a capability. L2.1 is a pure
   data contract; it registers nothing, so there is nothing on `/v1/status` for *this* unit to
   report. It is exercised transitively when a producer constructs/validates envelopes (L2.2's store
   write-path, then L3). L2.1's "done" is the other three criteria + a green sanctioned mutant pass;
   `exercised` is **N/A**, not unmet. This is a real `docs/02` hole (the criterion assumes every unit
   is a capability) — recorded, does not block. Matches `REVIEW-SPINE.md` hole #3.
3. **`Producer.PromptVersion` carried but not required.** — **Correct; consistent with the frozen
   contract and with `REVIEW-SPINE.md` #3.** The CONTRACT's refusal list is explicit and does not
   include an empty `Producer`, so `New(Producer{})` is accepted by design. The envelope is the
   *carrier*; the "prompt version logged in every answer" law (S.6) is enforced at the ANSWER/REPORT
   production site (L3), gated when L3 lands. No gate change.
4. **`Body` and `Links` unconstrained.** — **Correct.** The refusal list is silent on them and no rule
   ties `Links` non-emptiness to a cited Kind — that is a grounding concern (S.2, *per-claim*), not
   the envelope's. Deferred to S.2. No gate change.
5. **Kind and Class are independent (no cross-rule).** — **Correct as implemented.** The CONTRACT
   defines them orthogonal and lists no legality table, so `New` enforces none (e.g. a `question`
   marked `computed` is accepted). If a Kind×Class table is intended it belongs in the CONTRACT with
   a recorded reason, not invented in the loop. Recorded as a possible future contract refinement,
   **not** a defect.

The builder's "anything in CONTRACT.md I think is wrong: nothing" stands — the contract is precise
and G2.1a observes the read, not the import, which is the `docs/04` #10 lesson landed correctly.

## Anything the builder was right about

- **The whole L2.1 REPORT is disciplined in exactly the way this system demands.** It proves its
  green is non-vacuous by neutering `Validate()` and watching G2.1d/e go red; it states plainly
  *"this report is not evidence"*; and it **refuses to declare done** without the reviewer's mutant
  pass. That is the posture the four-consecutive-wrong-green-reports history exists to enforce.
- **HOLE 1 (stale lock) surfaced a real bug class in `mutants.sh`** — the same file whose *other*
  weakness (the `./gates/D0/` hardcode) blocked this very acceptance. The builder was looking at the
  right file for the right reason. That channel is load-bearing; honoured.

## My own errors, named

- **None found in the mutants this round, but I expect to be the one who is wrong here.** The
  historical record is that reviewer mutants break (three of the first ten under D0, one that
  *mutated nothing and reported success* — the #3 defect, inside the mechanism built to catch it).
  So I did not trust my own authorship: every mutant was run against its own gate and shown to fire
  the gate's own `FAILED` line, and shown to still compile. If one is theatre, that is where the
  builder should push back and I will hear it.
- **I did not author L2.1's gates or contract** — those were frozen in a prior reviewer round
  (`9062e51`/`dccbe50`); I added no gate and changed none, so no frozen-gate reason is recorded.

## Next

**Builder:** fix `apply_one` in `scripts/mutants.sh` so the gate target is derived from the mutant's
unit directory, not the literal `./gates/D0/` (and, in the same pass, consider the stale-lock
distinction from REPORT HOLE 1). **Reviewer (next phase-A round):** re-run
`sh scripts/mutants.sh --apply-all gates/L2.1` — it must print `MUTANT PASS` with all eight RED — and
only then is L2.1 DONE. The mutants are staged and proven; nothing else about L2.1 is outstanding.
