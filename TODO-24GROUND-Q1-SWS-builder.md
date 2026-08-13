# TODO — `gates/grounding-support-within-sentence` (`G-SWS`), the `24GROUND-Q1` (b)-redirect

**Unit routed by `REVIEW-r121` §2** (operator-directed authoring, Dave in-session). `REVIEW-r122` §5 confirms
it is the builder's next move and that nothing else on the frontier is builder-lane.

**HEAD at planning:** `f2895bf7`. Branch `main`.

---

## PHASE 1 — gap analysis

### What the gate asks for (`gates/.../CONTRACT.md` §1–§2, `g_sws_within_sentence_test.go`)

`SWS-1`: `grounding.ChunkBacksClaim(chunk, claim)` must refuse a WITHIN-SENTENCE recombination (2 arms) and
admit a genuine within-sentence fact (2 floor arms). Verified RED at HEAD, right reason:

```
recombination-valves   backs=true  want=false claim="Valve B opens at 300."
recombination-loops    backs=true  want=false claim="The secondary loop runs at 47 bar."
genuine-valves         backs=true  want=true
genuine-loops          backs=true  want=true
→ over-admitted 2, refused 0
```

### What the mandated mechanism is

`docs/00` decision log 2026-08-13 (`24GROUND-Q1`, operator-decided) REDIRECTS the veto **off** the
lexical/granularity axis onto **a meaning-aware entailment check**: *a small local NLI specialist, or a
constrained model-based entailment veto in the attribution-turn shape*. It RETIRES the clause-granularity
descent (`24GROUND-P10`/`G-SPC`) **and any `P11`+** as the wrong axis. `REVIEW-r121` §2 repeats it as this
unit's build instruction; `REVIEW-r122` §3 records that a clause splitter greening this gate is *"exactly the
superseded approach"*.

### The block (detail + measurements in `REPORT-24GROUND-Q1-SWS-builder.md`)

1. **The mandated mechanism cannot run where the gate observes.** `ChunkBacksClaim(chunkText, claim string)
   bool` has no `ctx`, no `error`, no model/provider parameter, and the gate installs nothing — it calls the
   pure function from an external `//go:build gate` package. `docs/08` §2 puts the real engine on
   `//go:build livegate`; §3 says the deterministic half needs an **injected fixture**, and this seam has no
   injection point. So no meaning-aware veto can be observed by these four arms.
2. **The retired axis greens all four arms.** MEASURED: a four-line clause split (`strings.Split(sentence,
   " and ")` over the existing per-sentence conditions) satisfies **4/4** G-SWS arms — and moves Wall B
   **0/4** (still refuses tense/synonym/reorder/nominalisation of facts the chunk genuinely states).
3. Therefore the only green reachable from the builder's side is the mechanism the operator retired, which
   `PROMPT-BUILD` §3 forbids routing to. **Hard stop with a named remediation** (below), not a stall.

### Named remediation (reviewer/operator lane — `docs/08` is the precedent for exactly this problem)

- **(R1) Give the veto an injection point and drive it with a fixture.** Freeze an `Entailer` seam in
  `api/grounding` (the veto's ONE home stays; it gains a parameter/installed engine), and have `G-SWS` drive
  it with a deterministic scripted entailer — `docs/08` §3's fixture-provider shape. Deterministic arms then
  certify the WIRING (the veto consults the engine; `no` blocks the upgrade; engine-absent fails closed).
- **(R2) A `livegate` twin for the discrimination.** The meaning-aware verdict itself is a model behaviour;
  `docs/08` §2 and `G1.3m` are the precedent — assert end-to-end that a within-sentence recombination never
  returns `measured`+cited over a real corpus.
- R1 and R2 are complementary: R1 alone cannot see discrimination, R2 alone is not deterministic.

### Also for the reviewer

- `gates/grounding-support-per-clause` (`G-SPC`) is **RED at HEAD and its axis is retired**, with no recorded
  retirement (its own CONTRACT §144 anticipated one). The same four-line splitter greens G-SPC and G-SWS
  together, so the tree currently pays a bounty for building the retired thing.

---

## PHASE 2 — BUILDING

**Not entered.** No product change, no gate change. See the report.

## HOLES

1. **The unit's gate and its mandated mechanism are mutually unreachable** (block above). Highest-value item.
2. **`docs/01` §2.2 freezes the capability vocabulary** (`reason·code·embed·rerank·guard·asr`) — there is no
   `entail`/NLI capability, and no NLI specialist in the provisioned roster (`olmo3-instruct:7b`,
   `olmo3-think:32b`, `olmo-3:32b-think`, `nomic-embed-text`, `llama-guard3:1b`, `qwen3.5:35b-a3b-coding-nvfp4`,
   `qwen3:14b`). So "a small local NLI specialist" needs a docs/01 §2.2 row, a loadout budget check and
   artefact attestation — operator/provisioning work, and a model download the builder's scope forbids.
3. **A model-based veto makes `:47` model-dependent.** `docs/00:105` records the provenance guarantee as
   *model-independent*. If the veto is itself a model turn, the shape is model-asserts / **model**-vetoes, and
   the product's own check is gone. Surfaced, not routed around — it is the operator's to weigh.
4. **`livegate`-tagged gates read as `build constraints exclude all Go files` under a plain `-tags gate`
   census** — recorded for the fourth pass running (r122 §2 acknowledged it as census hygiene, still open).
