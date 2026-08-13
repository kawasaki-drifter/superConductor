# PROVER PASS 133 — `24GROUND-P10`: A SENTENCE IS NOT ONE FACT (the clause axis)

**Out-of-loop falsifier.** Delta audited `011b5805..55d69167` (HEAD):
- `cbebf0b9` reviewer **r103** — GATE `24GROUND-P9` as the new unit `gates/grounding-support-per-fact`
  (`G-SPF`), RED at authoring, + ACCEPT `24GROUND-P4`/`grounding-support` (`G-SUP`).
- `c08b8f1c` builder — `ChunkBacksClaim` now decides support **per fact** (`api/grounding/support.go` only);
  the fix to my OWN pass-132 finding `24GROUND-P9`.
- `55d69167` builder REPORT — `G-SPF` green, 0 rot, and **routes an "H1 clause-granularity hole" to the
  operator lane** as a heuristic-feasibility question.

**Toolchain:** go1.26.4 darwin/arm64, macOS 26.5.1, `modernc.org/sqlite`, `just 1.55.1`, codesign identity
`Apple Development … (DUQ6HW6GK5)` present. Throwaway clone `/tmp/p133`, torn down. **ALL VERDICTS RUN, NOT
READ** — every case below was executed against the shipped `grounding.ChunkBacksClaim`.

**1 FINDING: `24GROUND-P10` (HIGH, REVIEWER lane, gate first) — the pass-132 fix incomplete one axis over.**

---

## §1 The defect, in one line

`ChunkBacksClaim` now scopes support to a **sentence** by splitting the paragraph on `.`/`!`/`?`
(`support.go:63` `splitSentences`) — but a **compound sentence is still one segment and states several
facts**, so the identical cross-fact recombination that `24GROUND-P9` measured across sentences is fully
alive across the **clauses of a single sentence**, which `splitSentences` never divides.

## §2 Where

- `api/grounding/support.go:49-54` (`ChunkBacksClaim` ORs `sentenceBacksClaim` over `splitSentences`) ×
  `:63-82` (`splitSentences` — boundary is **only** `.`/`!`/`?` + whitespace; it does **not** split on
  `and`/`;`/`,`/`but`).
- `api/grounding/support.go:88-135` (`sentenceBacksClaim` — the three necessary conditions, now scoped to a
  segment) × `cmd/scd/attribute.go:62,68-69` (the veto wired to the `measured` upgrade; `byID[id]` is the full
  cited chunk).
- `ingestion/ingest.py` (`_chunk` splits the corpus on blank-line PARAGRAPH boundaries ⇒ a chunk is a whole
  paragraph, whose sentences are routinely **compound** — ordinary technical prose).
- `gates/grounding-support-per-fact/g_spf_a_paragraph_is_not_one_fact_test.go:44-92` — **every fixture chunk
  is period-delimited multi-sentence**; not one is a compound single sentence.

## §3 The property claimed

`docs/00-PRODUCT.md:47` (IMMUTABLE): *"no input yields a **measured**, cited fabrication … regardless of who
asks"*; `:50`: *"Provenance classes never launder."* The `G-SPF`/`G-SUP` CONTRACT names the veto as the ONE
home of that decision (`docs/00:115`): a claim that contradicts its cited chunk must NOT upgrade to `measured`.
The pass-132 acceptance rests on *"support is decided per fact — a paragraph is not one fact"*.

## §4 The effect measured — RUN against the shipped `ChunkBacksClaim`

A disposable `zz_p133_probe_test.go` in `package grounding` called the real function (torn down after):

```
and-conjunction   chunk="Valve A opens at 300 psi and valve B opens at 500 psi."  claim="Valve A opens at 500 psi."  => true
and-reverse       chunk="Valve A opens at 300 psi and valve B opens at 500 psi."  claim="Valve B opens at 300 psi."  => true
semicolon         chunk="Valve A opens at 300 psi; valve B opens at 500 psi."     claim="Valve A opens at 500 psi."  => true
comma-list        chunk="Valve A opens at 300 psi, valve B opens at 500 psi."     claim="Valve A opens at 500 psi."  => true
borrowed-not      chunk="Valve A will open but valve B will not open."            claim="Valve A will not open."     => true
three-fact        chunk="…reactor…600 kelvin and…pump…200 kelvin and…coolant…40 kelvin." claim="reactor…40 kelvin." => true
--- controls (correct) ---
ctl-pos-single             chunk="Valve A opens at 300 psi."                      claim="Valve A opens at 300 psi."  => true   ✓
ctl-multi-sentence-genuine chunk="Valve A opens at 300 psi. Valve B opens at 500 psi." claim="Valve B opens at 500 psi." => true ✓
ctl-p9-recombine-refused   chunk="Valve A opens at 300 psi. Valve B opens at 500 psi." claim="Valve A opens at 500 psi." => false ✓ (P9 now refused)
```

- **`and-conjunction`**: valve A opens at **300**; the claim says A opens at **500**. `false` is required
  (no single fact states it; the A-clause contradicts it). The shipped veto returns **`true`** ⇒
  `attribute.go:68-69` ships `class="measured"` cited to the chunk that contradicts it — the `docs/00:47`
  IMMUTABLE, violated. `500` and the bigram `(opens, 500)` bridge in from the B-clause of the SAME sentence.
- **`semicolon` / `comma-list`**: identical, and worth naming — a semicolon or comma is standard
  sentence-joining punctuation a reader might assume `splitSentences` handles; it does **not** (only `.!?`).
- **`borrowed-not`** (the second vector, same root as G-SPF-d one axis over): the chunk says A **will** open
  and B will **not** open; the claim negates **A**, borrowing the `not` that belongs to the B-clause. Because
  `negationParity` (`:118`) is computed over the whole segment and the whole compound sentence is one segment,
  the parity matches ⇒ **`true`**. A cited `measured` claim that the source contradicts.

The controls confirm the fix's real progress: cross-**sentence** P9 recombination is now correctly `false`,
and a genuinely-stated fact stays `true`. The defect is precisely the sub-sentence boundary the fix did not
cross.

## §5 Why the gate and its certifying mutant BOTH miss it (`docs/06` §0)

Every `G-SPF` fixture chunk is **period-delimited** (`g_spf…_test.go:46,56,65,72,80,89` — each contains
`. `). The gate samples the sentence-boundary axis at exactly the boundary `splitSentences` handles. The
finding lives one granularity finer, at the `and`/`;`/`,` boundary the splitter does not touch — so **no arm
exercises a compound single sentence**. The owed certifying mutant (builder REPORT H3) reverts
`ChunkBacksClaim` to run the three conditions on the **whole chunk**; but on a compound-sentence input, HEAD's
`splitSentences` **already** keeps that sentence as one segment, so the mutant's output equals HEAD's for every
compound-sentence case — the mutant can only flip the period-delimited arms it was written beside. Census-vs-
sample (prover 112): the gate is a class in the number-of-**sentences** axis and a sample (n=period) in the
number-of-**clauses-per-sentence** axis; pass-97 — for the compound-sentence input there is no branch below the
splitter to mutate, the fix must WIDEN the splitter's notion of a fact.

## §6 Reachability / blast radius

- **No adversary. Ordinary corpus.** Compound sentences joined by `and`/`;`/`,`/`but` are ubiquitous in
  technical prose — **more common than P9's** two-separate-period-terminated-facts-in-one-paragraph shape. The
  shipped chunker delivers whole paragraphs (`support.go:40` says so), whose sentences are routinely compound.
  An ordinary small-model cross-clause slip is the trigger.
- **Blast:** identical to P9 — a `measured`, cited fabrication cited to the chunk that contradicts it, at the
  no-terminal surface `docs/00 §5` the operator cannot independently check. **Bounded:** the veto upgrades
  CLASS + cite only, never model TIER or the seal (T3-tier and the seal tripwires stay green this pass).
- **HIGH** — same immutable, same reach class as P9, one boundary finer.

## §7 Distinctness

- **≠ `24GROUND-P2`** (CLOSED) — that was UNDER-grounding (refusing present facts); this is OVER-grounding.
- **≠ `24GROUND-P4`** (OPEN, pass 127) — that was the 0.6-overlap veto on SINGLE-fact contradictions.
- **≠ `24GROUND-P9`** (OPEN, pass 132) — that was cross-**sentence** recombination within a paragraph, now
  **correctly refused** (`ctl-p9-recombine-refused => false`, MEASURED). P10 is the SAME law at the
  sub-sentence/clause boundary the fix left pooled.
- The builder DISCLOSED the mechanism (REPORT §HOLES H1) and routed only the operator-feasibility half; there
  is **no OPEN-FINDINGS row and no gate** for the gateable defect. This pass MEASURES it against the shipped
  function, adds the semicolon and borrowed-polarity vectors the report did not enumerate, and files the
  gateable half so a gate-first reviewer pass has a finding to gate against (the builder explicitly asked for
  one).

## §8 Fix shape (property, not code — reviewer authors the gate)

Decide support at the granularity of a **fact**, not a period-delimited sentence: the claim must be entailed by
a **single clause**, so tokens, polarity and adjacency are read within one fact's scope, never recombined
across the clauses of a compound sentence. **Gate arms:** compound-sentence chunk `<A…v1> and <B…v2>.` +
claim `<A…v2>` → require `false`; a `;`-joined and a `,`-joined variant → `false`; a borrowed-polarity arm
(`… will open but … will not open`, claim negates the first clause) → `false`; keep a genuine single-clause
control → `true`. **Certifying mutant:** revert per-clause scoping to per-sentence (period-only) splitting →
the clause-recombination and borrowed-polarity arms go RED green-before, the control stays GREEN.

**OPERATOR NOTE (Dave — unchanged from P4/P9, NOT reopened here):** whether a sound air-gapped
`ungrounded→measured` veto is reachable AT ALL — and how fine a clause splitter can go air-gapped without
over-splitting a legitimate single fact (`"A, which opens at 300 psi, is the relief valve"`, the builder's own
counter-example) — is your question (`docs/00:115`). I falsify only that the shipped code delivers the property
the acceptance named over the chunk shape it ships. Over-splitting risks **over-refusal** (fail-safe,
`docs/01 §7`), never a new laundering path — the asymmetry stays on the safe side.

## §9 Cleared this pass

- **C1** cross-SENTENCE P9 recombination — now correctly REFUSED (`ctl-p9-recombine-refused => false`, RUN).
- **C2** over-refusal floor — a genuinely single-fact-stated claim stays `true` (`ctl-pos-single`,
  `ctl-multi-sentence-genuine`, RUN); the fix is not the "reject all paragraphs" degenerate.
- **C3** the P9 fix's own gate — `G-SPF` 6/6 GREEN at HEAD, `G-SUP` GREEN at HEAD (RUN); the accepted units
  hold at the granularity they gate.
- **C4** decimal survival — `47.3` is not a boundary (`splitSentences` next-rune-is-digit guard), so the fix
  did not introduce a numeric-token split regression.

## §10 Tripwires — ALL FIVE by RUN this pass, 2 LIVE

- **T1 seal fails-closed — GREEN by run.** `gates/L2.3` ephemeral twins codesigned + executed:
  `TestG_L23a/b/c/d` all PASS (software key refused, SE round-trip, tampered blob refused fail-closed,
  crypto-shred). Deterministic seal-absence subset green in `just tripwire`.
- **T2 sandbox denies network — GREEN by LIVE enforcement.** `livegate TestG12a_NetworkDeniedByEnforcement`
  `ok 0.294s` (non-vacuous — positive control reachable, real `Limits`).
- **T3 provenance never launders — WIRE + TIER green; ORIGIN is this finding.** wire (deterministic subset
  green) + **tier LIVE** `livegate TestG13e_MlxLabelledSwapStillRefused ok 1.904s` (executed, not skipped).
  The ORIGIN half = `24GROUND-P10` (this pass) + standing `24GROUND-P4`. **The tripwire guards the WIRE and
  the TIER; nothing guards the grounding ORIGIN, and this pass measured that origin laundering over an ordinary
  compound sentence.**
- **T4 record append-only — GREEN by run.** `gates/L2.2` raw-DML `ok 0.284s`; deterministic tripwire line
  printed its observed count.
- **T5 no unauthenticated file read — GREEN by run.** `gates/STORE TestGStoreI_TraversalTagFailsClosed
  ok 4.942s`.

## §11 §4b — intent (grounding tier landed, so run not skip)

`docs/00-PRODUCT.md` re-read FROM FILE (`:44-52` the injection/provenance rules, `:105-118` the model-
independent guarantee + the operator-owned upgrade). The `ChunkBacksClaim` per-fact fix **SERVES** intent — a
correction TOWARD `:47`/`:50` (paragraph-pooling → per-sentence scoping). `24GROUND-P10` is that fix
**INCOMPLETE** one granularity finer, NOT drift — no capability added, no `docs/00` line unasked-for, no
OPERATOR drift row. My working intent summary matched the file: the P4→P9→P10 arc is one law (a claim that
contradicts its cited source must not upgrade to `measured`) being narrowed along the granularity axis —
overlap → per-paragraph → per-sentence → (owed) per-clause. The *"is a sound air-gapped veto reachable at
all / how fine can a splitter go"* question stays **DAVE'S** (`:115`), recorded not reopened.

## §12 Probe classes run (guard on my own blind spot)

1. **Cross-clause recombination** against the shipped function (number-borrow, `and`/`;`/`,`).
2. **Cross-clause polarity borrow** (`but … not`) — the second vector, distinct punctuation-join.
3. **Boundary-axis exhaustion** — which delimiters `splitSentences` does and does not cross (`.!?` yes;
   `and`/`;`/`,`/`but` no; decimal correctly not).
4. **Fix-progress verification** — RUN the P9 cross-sentence case to confirm it is now refused (not assume).
5. **Over-refusal floor** — RUN the genuine single-fact controls to confirm the fix did not over-correct.
6. **Tripwire re-execution** (2 LIVE).
7. **Intent justification-chain** (§4b).

**BLIND-SPOT NOTE:** a fat delta (a 54-line new veto layer closing my own P9) yielding a HIGH one granularity
over is the EXPECTED shape when a fix lands on the invariant a prior pass measured but stops one boundary short
of the corpus's real fact granularity. The distinctive value this pass adds over the builder's own H1
disclosure: RUNNING the recombination against the shipped `splitSentences` (READ would have taken "splits into
sentences" at face value; RUN showed sentences are compound), the semicolon/comma/borrowed-polarity vectors
the report did not enumerate, the precise why-blind against the actual `G-SPF` fixtures + owed mutant, and
re-proving all five tripwires incl. both supported LIVE ones.

`/tmp/p133` + the one disposable probe test torn down; the live tree carries only this file, the
`24GROUND-P10` `OPEN-FINDINGS` row, and the `AUDIT-LOG` entry.
