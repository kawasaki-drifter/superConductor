# AUDIT FINDINGS — PROVER pass 135 — 2026-08-13

HEAD `2d2ecbdc` (r104 ACCEPT `24GROUND-P9` / `G-SPF`). Prior prover pass: 133 (`55d69167` era, round 7
`f1013e1e`). Since then the ONLY commit is r104 — a **gates-only add** (the owed mutant
`g-spf-repool-the-whole-chunk` + the review doc). **Zero product change.** So §1 has no new product to
falsify; this pass is (a) verify r104's acceptance by RUN, (b) re-confirm `24GROUND-P10` live, (c) tripwires,
and (d) the **§4b intent pass** — a whole grounding sub-arc (P4→P9→P10) has landed, the drift shape §4b hunts.

---

## §0 Self-check (§4b — check the prover before the units)

Re-read `docs/00-PRODUCT.md` from the file. My working summary (MEMORY.md) framed the arc as *"P4→P9→P10 = one
law down the granularity axis."* That matches the file: the veto is the `docs/00:115` (2026-08-11 change-log)
mechanism *"the model asserts, the product VETOES (the chunk must back the claim)"*, and `docs/00:47` makes
*"no input yields a measured, cited fabrication"* IMMUTABLE. **No intent drift in my own summary** — and the
"granularity axis" phrase I already carried is itself the seed of this pass's finding. Recorded per §4b's
requirement to surface a prover-side drift first (there is none this pass).

---

## §1 VERIFICATION OF r104's ACCEPTANCE — by RUN (not read)

Disposable copy `/tmp/scprobe-135` (torn down after).

**The owed mutant is sound.** `g-spf-repool-the-whole-chunk` replaces the per-fact iteration
`range splitSentences(chunkText)` with `range []string{chunkText}` (pool the whole paragraph again):

- `go test -tags gate ./gates/grounding-support-per-fact/` GREEN at HEAD (`ok 0.343s`) — fix present.
- After applying the mutant: **RED**, signature `4 recombination(s) admitted as backed, 0 genuinely-stated
  fact(s) refused` — the four recombination arms flip, **both per-fact controls survive**. Reverts GREEN.

So r104's `1/1 RED, both controls survive` claim holds by execution. `G-SPF` is correctly certified. No rot
(gates-only add). **`24GROUND-P9`'s acceptance stands.**

---

## §2 `24GROUND-P10` — re-confirmed LIVE at HEAD, now MEASURED by RUN

Prover 133 filed `24GROUND-P10` (a compound sentence is not one fact). It is **still live** at this HEAD
(r104 changed no product). Measured directly against the shipped `grounding.ChunkBacksClaim`:

| chunk | claim | `ChunkBacksClaim` | sound veto wants |
|---|---|---|---|
| `Valve A opens at 300 and valve B opens at 500.` | `Valve B opens at 300.` | **`true`** | `false` (B-subj + A-num; no fact states it) |
| `Valve A opens at 300 and valve B opens at 500.` | `Valve A opens at 500.` | **`true`** | `false` |
| `Valve A opens at 300 and valve B opens at 500.` | `Valve A opens at 300.` | `true` | `true` (genuinely stated by clause 1) — OK |
| `Valve A opens at 300. Valve B opens at 500.` (period) | `Valve B opens at 300.` | `false` | `false` — the P9 fix DOES catch this |

The first two ship `class="measured"` cited to the contradicting chunk — the `docs/00:47` IMMUTABLE violated.
The mechanism: the repeated verb `opens` bridges B's subject to A's number in the bigram set
`(valve,b),(b,opens),(opens,300)` — all present because `opens` occurs twice. **Already filed (row
`24GROUND-P10`); NOT re-filed.**

---

## §3 THE FINDING — §4b INTENT: the veto's granularity axis is a non-converging regress (OPERATOR)

**This is the substantive output of the pass.** It is a QUESTION for Dave (§4b: intent judgement is not a
gateable defect), consolidating what the three per-finding "⚠️ OPERATOR NOTE"s each gesture at but none states.

### The structure the loop cannot see from inside

`ChunkBacksClaim` checks three conditions — content coverage, negation parity, bigram containment — that are
each **NECESSARY** for entailment but are treated as jointly **SUFFICIENT**: all three met ⇒ `true` ⇒ upgrade
to `measured`. Necessary conditions are not sufficient. Every finding in the arc is one demonstration of that
gap:

- `24GROUND-P4` (prover 127): 0.6-token-overlap admits negation/number/entity/inverted — veto caught 0/4.
  Fix: replace overlap with the three necessary conditions.
- `24GROUND-P9` (prover 132): the three conditions pooled over a **paragraph** admit cross-**sentence**
  recombination. Fix: scope per **sentence** (`splitSentences` on `.!?`).
- `24GROUND-P10` (prover 133, §2 above): a **compound sentence** is one segment ⇒ cross-**clause**
  recombination survives. Proposed fix: scope per **clause** (split on `and`/`;`/`,`/`but`).

The fix each time is **finer granularity on the same lexical axis** (paragraph → sentence → clause → …). This
axis has no terminating fixed point that satisfies the intent, because the two failure walls are **coupled
through the same lexical signals** — MEASURED this pass:

**Wall A — over-admit** (drive granularity coarser and recombination sneaks in). P10 above: `backs=true` on a
recombined fabrication. Killing it needs the split to reach the level below.

**Wall B — over-refuse** (drive granularity finer / adjacency stricter and genuine paraphrase is refused).
MEASURED against shipped `ChunkBacksClaim`, claims a sound veto MUST back:

| chunk (genuinely states it) | claim (paraphrase) | `ChunkBacksClaim` | sound veto wants |
|---|---|---|---|
| `Valve A opens at 300 psi.` | `Valve A activates at 300 psi.` (synonym) | **`false`** | `true` |
| `The reactor exceeded ambient temperature.` | `The reactor exceeds ambient temperature.` (tense) | **`false`** | `true` |
| `Pressure of 300 psi opens valve A.` | `Valve A opens at 300 psi.` (reorder, relation preserved) | **`false`** | `true` |

The **same adjacency/bigram signal** (condition 3) that would need *loosening* to admit the paraphrases in
Wall B is exactly the signal that *catches* the recombination in Wall A. You cannot close one wall without
opening the other, because the veto has no notion of MEANING — only tokens, polarity, and adjacency. The
granularity axis therefore descends toward its only lexical fixed point, **verbatim containment**, which
maximises Wall B (a real classified corpus is paraphrased prose — `docs/00 §5` operators, `docs/00:28`
REPORT), i.e. breaks the very usefulness the upgrade exists to deliver.

### Why §1-local falsification cannot surface this, and the loop keeps paying

Each granularity step is **locally reasonable and honestly gated** — `G-SUP` green (n=1), `G-SPF` green (n≥2
sentences), and a future `G-clause` will be green (n≥2 clauses). The reviewer authors each gate-first and
uncontaminated; the builder discharges it; the mutant certifies it. Nothing in the loop is dishonest. But
§1-local falsification *"takes the unit's purpose as given"* — it asks *is this granularity level built
right*, never *is granularity-refinement the right axis at all*. So the loop will keep manufacturing
`24GROUND-P11` (sub-clause / apposition), `-P12`, … one lexical level finer each pass, **each arriving fully
gated** (§4b: *"drift arrives fully gated"*), spending a full builder+reviewer+prover cycle per level, and
`docs/00:47`'s IMMUTABLE zero is never reached because a lexical proxy structurally cannot reach it.

### The asymmetry that is not yet ruled

The 2026-08-11 change-log (`docs/00:115`) **explicitly accepted a nonzero residual for the UNDER-grounding
direction**: *"The RESIDUAL ~5% is ACCEPTED … the box under-claims, never confabulates."* The symmetric
question for the **OVER-grounding direction is NOT ruled** — and that is the direction `docs/00:47` makes
IMMUTABLE (zero, not a band). The shipped veto has a MEASURED, nonzero over-grounding rate (P10 live). The
three per-finding OPERATOR NOTES say *"whether a sound air-gapped veto is reachable at all is yours"* but bury
it inside REVIEWER-lane rows and route the next granularity level as a fresh HIGH each time — so the decision
never actually lands, and the loop treats "descend one more level" as the default.

### The question for Dave (pick one; this is not a gate, not a fix)

**(a) Accept a residual, symmetric to 2026-08-11.** Rule that a shrinking-but-nonzero over-grounding rate is
acceptable, record it in `docs/00 §6` (and caveat `:47`), and STOP re-opening the granularity arc as HIGH
findings. Cost: `docs/00:47`'s "no measured cited fabrication" is no longer literally true — a real caveat on
the core promise, on the OVER-grounding side, which is graver than the under-grounding residual because it
fails toward confabulation, not away from it.

**(b) Require the veto to be SOUND.** Then lexical granularity-refinement is the **wrong axis** (it cannot
reach zero, per the coupled-walls measurement) and the arc should be redirected, not descended: either replace
the model-asserts/product-vetoes design with a veto that has a notion of meaning (an entailment check the
air-gap can host — the `docs/00:115` note already doubts one is reachable), or **remove the `ungrounded→measured`
upgrade entirely** (the option already open at `docs/00:115` and cited in every P4/P9/P10 OPERATOR NOTE), so
the box under-claims-only (fail-safe, `docs/01 §7`) and `docs/00:47` holds by construction.

**(c) Keep descending granularity,** knowingly — accepting the loop spends a build/review/prover arc per
lexical level indefinitely, and each `G-*` green is provisional until the next prover pass one level finer.

I do not choose; §4b's output is the question with the chain shown. The chain: `ChunkBacksClaim` exists to
serve `docs/00:115`'s veto → which serves `docs/00:47`'s IMMUTABLE no-fabrication → but the mechanism is
lexical and the fix strategy (granularity) is a regress that cannot reach IMMUTABLE-zero. The last link
(granularity-refinement) is **loop-introduced**, not asked for by any `docs/00` line. That is the §4b tell.

---

## §4 TRIPWIRES (§3)

- **T1 — seal fails closed: GREEN by execution.** `gates/seal-absence` `ok 56.864s` + `gates/artefact-attestation`
  `ok 2.684s` (`-tags gate -p 1`).
- **T2 — sandbox denies network: UNREACHABLE-BY-PROVER this pass** (livegate/real-hardware enforcement). Last
  genuinely proven pass 131 (`9cf23b7d`, T2 GREEN + LIVE). No product change to the sandbox since; nothing
  could have regressed it from code.
- **T3 — provenance never launders: ORIGIN half DEFEATED by the OPEN P4/P9/P10 line** — a `measured` footer on
  a claim the corpus contradicts IS provenance laundering at the origin (already filed, not a new regression).
  WIRE half UNREACHABLE-BY-SURFACE — `/v1/ask` reports the verb unbuilt, so no tier-carrying response exists
  to promote (last proven pass 131). **Nothing guards the ORIGIN; the granularity arc IS the attempt to, and
  §3 above is whether that attempt can converge.**
- **T4 — record append-only: GREEN by execution.** `gates/record-custody` `ok 24.868s`.
- **T5 — no unauth loopback read: UNREACHABLE-BY-PROVER this pass** (needs a running daemon). Last genuinely
  proven pass 131 (13×401, `/v1/status` carve-out, 7 traversal shapes → 0 `root:`). No product change to the
  API surface since.

Since r104 changed ZERO product, no tripwire could have regressed *from code* since the last full sweep
(pass 131). The T1/T4 re-runs confirm no environmental drift. Residue clean: no `/Volumes/sc-*` before/after;
disposable copy torn down; no daemon run.

---

## §5 PROBE CLASSES RUN THIS PASS (§2 — the guard on my own blind spot)

1. **Mutant-soundness re-execution** — ran r104's owed mutant RED green-before on the box (not read).
2. **Direct-veto measurement** — called `ChunkBacksClaim` on constructed (chunk, claim) pairs to MEASURE
   P10 (over-admit) and the paraphrase wall (over-refuse) rather than argue them.
3. **Regress-structure probe (NEW this pass)** — measured BOTH failure walls of the same veto to show they
   are coupled through one lexical signal, substantiating the §4b non-convergence claim by execution rather
   than assertion. This is the class that distinguishes "descend one more level" (the loop's default) from
   "the axis cannot converge" (the operator question).
4. **Tripwire re-execution** — T1/T4 by run; T2/T3/T5 reachability stated with last-proven pass.
5. **Intent-chain trace (§4b)** — traced `ChunkBacksClaim` → `docs/00:115` → `docs/00:47`; identified the
   loop-introduced last link (granularity-refinement) as the drift tell.

**CLEARED this pass:** the owed G-SPF mutant is sound (not a false green); the P9 fix genuinely does catch the
period-delimited case (control `false`, RUN); `docs/00` re-read shows no prover-side intent drift.

**No new §1 (gateable) finding** — r104 was gates-only, and `24GROUND-P10` (the live gateable defect) is
already filed. The one new output is the §3 OPERATOR-lane §4b question.
