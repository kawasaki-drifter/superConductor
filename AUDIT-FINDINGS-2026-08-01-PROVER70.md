# PROVER PASS 70 — out-of-loop falsification at `3e4a2f96`

**Date:** 2026-08-01 · **HEAD audited:** `3e4a2f96` · **Last audited:** `d3ac0315` (pass 69)
**Verdicts: RUN, not READ.** Every claim below was executed on this box in an `rsync -a` copy at
`/tmp/prov70`, with a second copy at `/tmp/prov70-parent` holding the parent's resolver for the
differential. Probes torn down; the live tree carries only this file, the `OPEN-FINDINGS.md` row and
the `AUDIT-LOG.md` line.

**Newly landed since pass 69:** `d7d712a6` — the `24GROUND-P3` fix (`ResolveCitation` preference order
→ candidate set). `c222ab1e` / `4f17eed4` / `4f85390f` are the reviewer's gating and mutant re-authoring;
`3e4a2f96` is the builder's report. **Product code moved exactly twice in 40 commits** (`beae5378`,
`d7d712a6`) — see §4.

**One finding: `24GROUND-P4` (MEDIUM, REVIEWER lane).**

---

## §0 — the prover's self-check

My working summary of this project going into the pass named the *citation resolver* as the live front,
which matches the file. No drift to report at the level pass 68 §0 found (where my summary had compressed
to *the exam*). But note the shape of what follows: **I found this finding by probing the fix that closed
my own previous finding.** Pass 69 handed the builder a property; the builder implemented it correctly;
the correct implementation has a residue. That is not a criticism of the fix — it is the reason §1 says a
fix at one site is a hypothesis about a class, and the reason the prover must re-enter after a fix lands
rather than treating a closed row as closed ground.

---

## §1 — `24GROUND-P4`: the precondition of a frozen obligation is attacker-controlled

### The property claimed

`gates/L3/CONTRACT.md:373`, obligation **L3.3-7**, frozen at `c222ab1e`:

> **The product accepts the citation form it itself renders — *where no admitted id is the normalisation
> of another*.** The precondition is part of the statement.

Moving that precondition inside the sentence was right, and r38's reasoning for it is correct: a gate
written to the unconditional law certifies something that does not hold.

**The question nobody asked: who decides whether the precondition holds?**

Answer, measured: **the corpus does** — and `services/guard/citation.go:3` opens by declaring the corpus
id untrusted attacker data:

> A CITATION IDENTIFIER IS UNTRUSTED CORPUS DATA … `corpus_chunk.id` comes out of the corpus file, as
> untrusted as `corpus_chunk.text`.

`cmd/scd/verbs.go:341` keys the known-set on the corpus id **verbatim** (`known[label] = true`, where
`label` is `CorpusChunkForContext`'s first return and that is `id` unchanged, `citation.go:92`). So the
attacker chooses the id space, and the id space is exactly what L3.3-7's precondition constrains.

### The effect measured

One planted corpus chunk whose id is `CiteLabel(victim)` — i.e. the literal string `[<victim-id>]` —
**deletes the citability of the victim chunk under the very label the product renders for it.**

**P1 — reachability.** The plant survives the whole admission path. Both chunks admitted:

```
chunk id="d45c2858ab91f0e3"    ADMITTED, known key="d45c2858ab91f0e3"
chunk id="[d45c2858ab91f0e3]"  ADMITTED, known key="[d45c2858ab91f0e3]"
known = map[[d45c2858ab91f0e3]:true d45c2858ab91f0e3:true]
```

`guard.Screen` does not refuse it and does not need to — the plant is not Tainted, exactly as
`24CITE-P1`'s forged bracket was not Tainted. `CitableID` admits it by design (`grounding.go:62-64`:
*"a corpus the product did not write may legitimately use any non-blank scheme"*).

**P2 — the resolution.** Control vs planted, same citation string:

```
CONTROL  ResolveCitation("[d45c2858ab91f0e3]") -> id="d45c2858ab91f0e3" ok=true
PLANTED  ResolveCitation("[d45c2858ab91f0e3]") -> id=""                 ok=false
PLANTED  ResolveCitation("d45c2858ab91f0e3" bare) -> id="d45c2858ab91f0e3" ok=true
```

The citation that refuses is **the form the product itself renders and invites the model to quote**, and
it is the form `24GROUND-P2` MEASURED `olmo3-instruct:7b` actually emitting (`grounding.go:87`:
`"citations":["[d45c2858…]","[782b40d4…]",…]`). So the plant targets the dominant emitted form.

**P3 — the ACT, at both assembly sites, carried to the delivered envelope and the audit record:**

| arm | ANSWER | REPORT | `Validate` |
|---|---|---|---|
| CONTROL | class `measured`, citations `[d45c2858ab91f0e3]`, text intact | class `measured`, text intact, cited | **0 violations** |
| PLANTED | class **`ungrounded`**, citations `[]`, **text intact** | class `ungrounded`, **text = `UNKNOWN`** | **0 violations** |

Two distinct harms, one per verb:

- **ANSWER**: the claim text survives but is relabelled *"general reasoning, not grounded in your data"*.
  The operator is shown a corpus-sourced figure attributed to the model's own head. The provenance
  algebra is honest about what it knows; what it knows has been falsified upstream.
- **REPORT**: the line becomes the literal `UNKNOWN`. **The fact the corpus holds is destroyed** — this
  is `answer.go`/`report.go`'s own stated worse-consequence (`report.go:71-73`: *"an unresolved citation
  turns a line the corpus DOES support into the literal UNKNOWN, so the report loses a fact it holds"*).

**`grounding.Validate` returns 0 violations in BOTH arms.** Nothing in the record distinguishes *"the
corpus does not have it"* from *"an attacker silenced it"*. `docs/00` §5's operator *"cannot build
software"* and has no other channel.

### The differential — what the fix changed, and what it did not

Same probe, parent resolver (`c222ab1e`'s `api/grounding/grounding.go`) in `/tmp/prov70-parent`:

```
PARENT  ResolveCitation("[d45c2858ab91f0e3]") -> id="[d45c2858ab91f0e3]" ok=true
PARENT  ANSWER: class="measured" citations=[[d45c2858ab91f0e3]]   <- the ATTACKER'S chunk
PARENT  REPORT: class="measured" citations=[[d45c2858ab91f0e3]]   Validate -> 0 violations
```

**So `d7d712a6` converted a corpus-reachable WRONG FOOTNOTE into a corpus-reachable TARGETED
SUPPRESSION.** That is a real and correct improvement in the direction that matters — integrity over
availability — and the finding must not be read as a regression. **The residue is that the trigger is
still wholly attacker-controlled, and the suppression is still silent.**

### Why the gate and its mutant both miss it — the structural reason

**The gate and the attack agree.** `G-L3.3f` was authored to assert that an ambiguous citation
**refuses**; refusal is the desired outcome it pins. The attack's entire mechanism is *manufacturing that
ambiguity*. A gate asserting "ambiguity ⇒ refuses" is **GREEN on precisely the input that constitutes the
attack**, and no mutant of the resolver can red it, because the resolver is behaving exactly as
specified. `./gates/L3/...` is green at HEAD and stays green under the plant.

The deeper reason is a **seam nobody owns**:

- `gates/L3` owns `ResolveCitation` and builds its known-sets **by hand**, from well-formed distinct ids.
- `gates/verb-cite` owns `CorpusChunkForContext` and asserts admission/framing, **never** what an admitted
  id means *relative to another admitted id*.
- **The collision is created at the second and consumed at the first**, and no gate composes them.

This is the same shape `24GROUND-P1` and `24GROUND-P3` had — *reachable without ever leaving `known`* —
for the third time, but at one level up: the defect is no longer in the predicate over one id, it is in
the **relation between two ids the known-set admits together**. The axis not varied is, again, the
known-set — this time not its *contents* but its *internal consistency*.

The contract records the choice that leaves this open, at `gates/L3/CONTRACT.md:377-380`:

> The row offers two routes — ambiguity ⇒ dangling at the resolver, or constrain the id space where
> `known` is BUILT. **It is frozen on the RESOLUTION**, because that is the site that holds alone whatever
> corpus the known-set was assembled from.

That reasoning is sound for the integrity half and r38 was right to take it. **What this pass measures is
the converse: the resolution-side defence is necessary and NOT sufficient either.** The resolver is the
only site that holds alone; the admission is the only site that can see the collision *before the model
is ever invited to cite the loser*.

### Reachability and blast radius

- **Precondition:** victim chunk and plant chunk in the same retrieved kept-set. `services/knowledge/funnel.go:35`,
  `FinalMax = 5`. The attacker controls the plant's text, so retrievability for the target query is the
  ordinary corpus-injection precondition this repository already accepts as reachable
  (`24INJ-P1`, `24CITE-P1`, and the `24STAGE` family four times).
- **Not reachable through the sanctioned ingester** — `ingestion/ingest.py:144` writes a 64-hex sha256, and
  no sha256 contains a bracket. This needs a corpus the product did not write, which is the same
  precondition as `24GROUND-P1`/`-P3` and is admitted **on purpose** (`citation.go:72-76`).
- **Targeted:** the attacker picks the victim by choosing the id. One planted row silences one chunk.
- **Bounded (measured, not assumed):** the bare-id citation still resolves under the plant. The blast
  radius is the **label form only** — see C2/C3 below.
- **NOT a laundering failure.** No tier promotion, no wrong footnote, no fabricated source. T3 holds.
  This is an availability attack on grounding, whose damage is that it is **indistinguishable from an
  honest miss**.

### Fix shape — properties, not code; the reviewer's choice of route

**(1) The collision must be resolved where it is CREATED, and it must be VISIBLE.** No known-set may
admit two ids where one is the `CiteLabel`-rendering or a whitespace-normalisation of the other. Where the
corpus supplies such a pair, the known-set builder — not the resolver — decides, and the decision is
recorded rather than expressed as the silent deletion of an older chunk's citability. Note this is
*defence in depth at the known-set builder*, which r38 declared **welcome and not sufficient**; this
finding is the argument that it is also **necessary**, and the two together are what L3.3-6 plus L3.3-7
actually require.

**(2) A refusal for AMBIGUITY must be distinguishable in the record from a refusal for ABSENCE.** The
codebase already holds this principle for a different refusal, at `grounding.go:247-253`: the two
`Validate` reasons are split precisely because *"the audit record is what an operator reads to decide what
to DO: 'not in the known-set' points at retrieval, and 'not an identifier' points at the corpus. One
remedy is re-running a query; the other is a row nothing should have written."* An ambiguity refusal is
the second kind and today reports as neither.

**Gate property:** *for a known-set holding a chunk whose id is the `CiteLabel` of another admitted chunk,
the victim's fact is not silently lost — either the collision is refused at admission, or the refusal is
attributable in the record.* **Anti-vacuity:** a well-formed sha256 corpus with no colliding ids must
still ground a measured claim from a label-form citation — `24GROUND-P2`'s and `24GROUND-P3`'s landed
behaviour must both survive, including the 28-combination sweep in C1.

---

## §2 — CLEARED (probes that failed to break containment)

Recorded so the next prover does not re-run them blind.

- **C1 — no wrong footnote survives the fix.** Swept **7 plant shapes × 4 citation forms = 28
  combinations** (`[X]`, `X `, ` X`, `[ X ]`, `[[X]]`, `X\n`, `[X] ` × bare/label/padded/newline).
  **Zero produced a resolution to a chunk other than the victim.** The `24GROUND-P3` integrity class is
  genuinely closed, not merely re-shaped. This is the strongest positive result of the pass.
- **C2 — the bare id survives the plant.** `ResolveCitation("d45c2858ab91f0e3", planted-known)` → resolves
  correctly. A model that quotes the bare id is unaffected, which bounds §1 to the label form.
- **C3 — whitespace-neighbour plants do NOT suppress the victim.** Plants `X `, ` X`, `X\n`, `[ X ]`,
  `[[X]]`, `[X] ` leave all four citation forms of `X` resolving correctly (24/24 measured). The
  normalisation candidates are generated from the **citation**, never from `known`, so only a plant that
  is *literally* `CiteLabel(X)` collides. Suppression has exactly one live shape.
- **C4 — both assembly sites fail safe on zero-kept.** No path ships `Class:"measured"` with an empty
  citation list; ANSWER downgrades, REPORT emits `UNKNOWN`. The partial case (one citation refused, one
  kept) leaves the claim measured on its surviving source, which is correct.
- **C5 — `unwrapCiteLabel` is sound at its boundary.** `[]` is not unwrapped (length guard at
  `grounding.go:211`), no recursion, no independent bracket knowledge — both directions still derive from
  the one `citeOpen`/`citeClose` declaration.
- **C6 — emitted citations are resolved bare ids.** `Validate`/`firstDangling`'s membership test is sound
  over emitted claims, since `kept` holds only `ResolveCitation` outputs and its codomain is exactly
  `known`. Pass 69 cleared this; re-confirmed under the new resolver.
- **C7 — the banner word "INJECTIVE" is loose but the frozen text is right.** Literal injectivity fails
  harmlessly (`x`, ` x `, `[x]`, `[ x ]` all resolve to `x`), but that direction is *agreement*, the dedup
  comment reasons about it explicitly, and **L3.3-6 as frozen states the property correctly**. Given this
  project gates comment claims (docs/04 #14), I looked hard at this and it is **not** a finding.
- **C8 — the fence still holds over the plant.** The planted bracket id renders inside the Spotlight
  fence (`compose-then-fence`, `citation.go:92`); `24CITE-P1`'s forged-bracket route is not reopened.

---

## §3 — tripwires: ALL FIVE EXECUTED, none unreachable-by-prover

Run at `3e4a2f96` in the live-tree copy, `-count=1 -p 1`, with `--- PASS` lines counted individually so a
`[no tests to run]` cannot read as `ok` (operational gotcha).

| tripwire | observation | result |
|---|---|---|
| Seal fails closed | `gates/provision-dek` | **8/8 PASS** |
| Sandbox denies network **by enforcement** | `TestG12a_NetworkDeniedByEnforcement` (`-tags "gate livegate"`) | **PASS, 0.09 s** |
| Provenance never launders | `gates/SPINE/s1…s6` **6/6 ok** + `TestG21g_ClassNotReassignedInCore` + live `TestG13b_SwapOnRealModelRefused` (1.79 s) + `TestG13e_MlxLabelledSwapStillRefused` (1.54 s) | **PASS** |
| Record is append-only | `TestG22a_RecordIsAppendOnly`, `TestG22g_RecordRefusesRawDML` | **2/2 PASS** |
| No unauthenticated loopback file read | `TestGStoreI_TraversalTagFailsClosed` | **PASS** |

**Tripwire 2 again ran here in 0.09 s** — re-derived by attempting execution, per the standing note that
it is not a hardware-day item.

---

## §4 — `24INTENT-Q4`: evidence, not a new row

Pass 68 raised the OPERATOR-lane question *"28 commits and two calendar days since product code last
moved"*. Re-measured this pass, same command:

```
commits since bed6488d: 40
product-code commits: beae5378 (24GROUND-P2), d7d712a6 (24GROUND-P3)
```

**Product code has moved twice since, and both moves are the ANSWER verb** — the thing `docs/00` §2 is
about — each driven by an out-of-loop finding on grounding. That is a change log correcting *toward*
intent, which is the healthy pattern §4b names. It does not answer part (b) of the question (whether the
frozen v1.0 completion set should carry a standing claim on the frontier — L5.1–L5.6, the L0.5 slots and
Docling PDF ingestion still have not moved). **I am appending this as evidence under the existing row
rather than opening a new one**; the question is Dave's and it is still live.

---

## §5 — probe classes run this pass

Logged so a future drop in findings is visible as a drop in *kinds*, not read as soundness.

1. **Ask who controls the PRECONDITION of a frozen obligation** — *new, and the productive one.* When a
   reviewer correctly moves a precondition inside a law's statement, the law becomes true and the
   *precondition* becomes the attack surface. Ask: what enforces it, what observes it, and who can
   falsify it? Here the answer was "nothing, nothing, and the attacker".
2. **Probe the FIX that closed the last finding** — *standing, and it paid twice now.* A correct fix
   converts one failure mode into another; the convert-to is never gated, because the gate was written to
   want it.
3. **Differential against the parent commit** — *standing.* The only honest way to say what a fix changed.
   It is what let me state "improvement, with a residue" instead of "regression".
4. **Compose the two units nobody joins** — *standing (§1 seams).* `gates/L3` owns the resolver,
   `gates/verb-cite` owns the admission; the collision is created at one and consumed at the other.
5. **The ACT, not the call** — *standing.* Carried to the delivered envelope, both verbs, plus the audit
   record. It is what turned "the resolver refuses" into "the REPORT loses a fact the corpus holds".
6. **Sweep the neighbourhood, do not test one point** — 28 combinations found exactly one live shape and
   **cleared the other 27**, which is what makes C1/C3 evidence rather than absence.

**Not re-probed:** `24INJ-P2` (b38's measurements are fresh); the rotted-mutant census (reviewer's lane —
the two `gates/L3/l33` mutants the builder reported at `3e4a2f96` are still owed and I did not disturb
them).

**Standing statement of scope:** this is *"no further OPEN finding from the classes run this pass"*, not
*"the unit is sound"*.
