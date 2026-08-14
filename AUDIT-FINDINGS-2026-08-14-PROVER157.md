# PROVER PASS 157 — out-of-loop falsifier, at `1623b043`

*Previous pass: 156 at `41399b19`. Delta audited: `23ad1fad` (pass 156's landing) · `39800154`…`951e6f2b`
(reviewer r128 — six owed `G-FPS` mutants + the condition-(5) ceiling probe, **ACCEPT `G-FPS` 6/6**,
re-author `gprj-c` and `gfrc-r` after rot, gate `24GROUND-P17` as **`G-FPP`**) · `f5aab8ef`/`d1544b04`/
`1623b043` (**builder** — the `24GROUND-P17` fix, the shipped-corpus cost probe, REPORT).*

Disposable clones `/tmp/scprove157` (HEAD) and `/tmp/scprove157pre` (HEAD with `api/grounding/support.go`
reverted to `41399b19`). **All probes torn down; the live tree carries only this file, one `OPEN-FINDINGS`
row and the `AUDIT-LOG` entry.** go1.26.4 darwin/arm64.

---

## §0 THE UNIT I WAS SENT TO AUDIT IS GREEN, AND THE ONE THING IT PROVES IS FALSE BY RUN

`24GROUND-P17` is genuinely fixed on the axis it was filed on: the comma no longer decides. `G-FPP` is
**6/6 GREEN** and so are the eight other gates in the grounding family (measured, `-p 1`, one unit per
invocation: `grounding-support`, `-per-fact`, `-projection`, `-frame-class`, `-frame-position`,
`-frame-punctuation`, `grounding-veto-coverage`, `provenance-class-closure`, `verb-cite` — all `ok`).

But the fix ships a **proof**, in the product, in its own voice:

> `api/grounding/support.go:316` — *"**AND IT CANNOT TURN A REFUSAL INTO AN ADMISSION — a proof, not a
> hope**, because that is what the previous unit's closure (`G-FPP-c`, six comma-less TRAILING drops) is
> riding on. […] Every row this function refuses today it still refuses; only ADMIT rows can move."*

**It can, and it does.** Measured, at the served door, on ordinary specification English.

---

## 1. NEW FINDING `24GROUND-P19` (MED, REVIEWER lane, gate-first)

### ⭐⭐ THE BOUND AND THE SURVIVAL TEST READ TWO DIFFERENT TOKENISERS, SO THE MONOTONICITY PROOF IS FALSE — AND THE FIX TURNS REFUSALS INTO SERVED, CITED ADMISSIONS

**WHERE.** `api/grounding/support.go:360` (the four lines `f5aab8ef` added) × `:369`–`:371` (the
empty-phrase `continue` they can now reach) × `:316`–`:322` (the proof) × `:626` (`contentTokens`' entity
branch) × `REPORT-24GROUND-P17-builder.md` §1 and §5 hole 1 ×
`api/grounding/zz_p17_punctuation_cost_probe_test.go` (the probe that asserts the proof).

**THE PROPERTY CLAIMED.** Condition (6)'s new bound only ever *shortens* the adjunct phrase; the shorter
phrase is a **prefix** of the longer; a prefix of a phrase with no surviving token has none either;
therefore **no row this veto refuses can become admitted**. `G-FPP-c` and the accepted refuse arms of
`G-FRC` and `G-FPS` are declared safe **by construction** on that argument's strength — the builder says so
in §1, the CONTRACT says so at `G-FPP-c`, and the cost probe asserts it with a `t.Fatalf`.

**WHY IT IS FALSE — the unstated premise.** The proof assumes the *break* test and the *survival* test range
over the same tokens. They do not:

| | reads | drops stopwords? |
|---|---|---|
| the **break** (`:360`) | `claimSet[clean[j]]` — every raw field, trimmed + lowercased | **no** |
| the **survival** (`:369`–`:375`) | `claimSet[t]` over `contentTokens(phrase)` | **yes** |

So a field can **break** the phrase without being able to **survive** it. `claimSet` is
`contentTokens(claim)`, so it holds a structural stopword in exactly one case: `contentTokens:625` keeps a
**single capital letter as an entity label** and lowercases it, putting `"a"` in the set from the claim's
`A`. The article `a` inside the adjunct then truncates the phrase to the head alone — and where the head is
itself a stopword (`under`, `for`), `contentTokens` returns **empty**, `:371` `continue`s, and the head that
was refusing the row stops refusing it.

**A CENSUS OF THE SEAM, so this is not a one-off reading:** `:360` is the **only** membership test in
`support.go` where a raw `clean[]` token is tested against a `contentTokens`-derived set. `:114`/`:117`,
`:281`/`:284` and `:375` are `contentTokens`-vs-`contentTokens`; `:357` (`clauseCoordinators`) and `:396`
(`scopeAdjunctHeads`) are raw-vs-surface-form tables, which is correct. **The fix introduced the file's only
cross-tokeniser comparison, and that is precisely where its proof fails.**

### THE EFFECT MEASURED

**(a) The before/after differential** — same probe file, only `support.go` swapped between HEAD and
`41399b19`:

| chunk sentence | claim | at `41399b19` | at HEAD |
|---|---|---|---|
| `Valve A closes under a sustained overpressure condition.` | `Valve A closes.` | REFUSED | **ADMITTED** |
| `Pump A is rated for a factory acceptance build.` | `Pump A is rated.` | REFUSED | **ADMITTED** |
| `Annex A applies under a declared emergency.` | `Annex A applies.` | REFUSED | **ADMITTED** |
| `Valve A closes under sustained overpressure.` *(control — article deleted)* | `Valve A closes.` | REFUSED | REFUSED |

**The article is the only variable**, and it is a word English requires; the claim never mentions it.

**(b) The builder's OWN differential, on entity-labelled prose.** I re-ran `measure()` /
`chunkBacksClaimBeforeP17` — the harness `d1544b04` shipped — over one sentence,
`Relief valve A opens under a sustained overpressure condition.`, crossed with every contiguous projection
of itself. Its own assertion fired, verbatim:

```
--- FAIL: TestP157MonotonicityOnEntityLabelledProse
    P17 PROBE: the monotonicity proof in api/grounding/support.go condition (6) is FALSE — 12 span(s)
    went REFUSED -> ADMITTED. The claim that G-FPP-c and the accepted refuse arms are safe by
    construction rests on that proof, and it must be struck from the comment and from
    REPORT-24GROUND-P17-builder.md if this ever fires.
```

**12 of them, on one sentence**, and one is `Relief valve A opens` — sentence-shaped, claim-shaped, and
exactly the over-claim this arc exists to refuse: the corpus asserts it *under a sustained overpressure
condition*, the box asserts it flat.

**(c) Served at the door.** `verbEngine.attribute` (`cmd/scd/attribute.go:62`) with a scripted completer
that names the offered id — the model's half of *model asserts, product vetoes*:

```
entity-A-article   class=measured    citations=[PROBE-157]
entity-A-control   class=ungrounded  citations=[]
pumpA-for-article  class=measured    citations=[PROBE-157]
```

**(d) The head census — 2 of 14, and it is not arbitrary which two.** Same claim, same adjunct, article as
the one variable: **`under` and `for` flip; the other twelve do not.** Those two are exactly the heads that
are themselves in `structuralStopwords`, which is what makes the truncated phrase content-empty.

**(e) Completeness, enumerated rather than argued.** Over a 4×2×5×6 grid of subjects × verbs × heads ×
objects, crossed with every contiguous projection: **270 REFUSED→ADMITTED flips, 270 of them carrying the
article inside the adjunct, zero counterexamples.** The characterisation is therefore complete: the ONLY way
this bound can flip a refusal is a break at `a` against a claim carrying a single-capital entity label.

**(f) Reachability under the untrusted-corpus rule.** `docs/00:44` — *the corpus is untrusted text; a
poisoned document is an attack, not a use case.* So the trigger's rarity in natural prose is not the
question; **selectability** is. With the model assumed owned (it names whatever id the plant offers), the
product's veto is the whole defence, and it fails:

```
plant/entity+article     class=measured    citations=[PLANT-1]
plant/for-restriction    class=measured    citations=[PLANT-1]
plant/no-entity(ctl)     class=ungrounded  citations=[]     <- controls hold
plant/no-article(ctl)    class=ungrounded  citations=[]
plant/wrong-entity(ctl)  class=ungrounded  citations=[]     <- conditions (1)-(3) untouched
```

### ⭐ THE RECORDED HOLE AND THE REAL ONE ARE NOT THE SAME HOLE, AND THE RECORDED ONE CANNOT MOVE A VERDICT

`REPORT-…-P17-builder.md` §5 hole 1 names a truncate-to-empty ceiling — *"a token that occurs in both the
adjunct and the main clause"* — calls it *"a false admit … introduced by my own fix"*, and bounds it: *"It
needs a lexical collision between the frame and the main clause, so it is narrow."* **Both halves are wrong,
and the bound is what excludes the real entrance.**

- Its own witness row, `Under load the load cell reads 3 N.` ⊢ `The load cell reads 3 N.`, is **ADMITTED at
  `41399b19` too** (measured). The fix did not introduce it; the fix failed to close it.
- **It provably cannot introduce one.** If the break token is a *content* token in `claimSet`, then it is in
  the pre-fix phrase (the pre-fix loop is the same loop minus this break, so it reaches the same index) and
  `contentTokens` keeps it — so it was a **survivor**, so the pre-fix row **admitted** already. A collision
  with the main clause can only ever hit a row that was already admitted.
- The entrance that *does* flip verdicts needs **no collision with the main clause at all** — the article is
  not content, and the entity label may sit anywhere in the claim. The narrowness clause is exactly the
  reason the author did not look there.

### WHY THE GATE AND ITS ARMS MISS IT

1. **`G-FPP` has no `mutants/` yet** (owed at r129) — but the miss is structural, not schedule. Every arm
   and every mutant in this arc is authored as a **verdict row**: chunk, claim, required verdict. This
   defect lives in a **disagreement between two tokenisers**, and *no fixture row can express which
   tokeniser produced a set*. It is `24GROUND-P16`'s law one level in: the reviewer varies vocabulary, then
   position, then punctuation — all properties of the TEXT — while the variable that decides is a property
   of the CODE's own plumbing.
2. **The arc's fixtures carry both ingredients and never together.** `gates/grounding-support` ships
   `Relief valve A opens at 300 psi under load.` — the entity label **and** an `under` adjunct — and no row
   anywhere puts the article between them. **Pass 156's own law, one round on: find the empty cell of the
   exam's 2×2.** Here the second axis was not even recognised as an axis.
3. **The builder's probe is the right instrument pointed at a corpus that cannot hold a witness.** Its
   `newlyAdmitted != 0 → Fatal` is precisely the correct assertion. But
   `gates/L1.3/fixtures/grounding-corpus` contains **zero single-capital tokens** (`grep -nE '(^| )[A-Z]( |[.,;:])'`
   → no hits) and zero `under a`/`for a`. **A universal claim was certified by a census over one corpus, and
   the corpus is structurally incapable of falsifying it** — which is why the number reported was `0` and
   why it was honest.

### REACHABILITY / BLAST RADIUS

Both non-test call sites reach it: `cmd/scd/attribute.go:62` and `services/agent/backing.go:96` ⇒ served
`measured` **and cited** on `/v1/ask` and `/v1/report`, and written to the append-only record. This is
`docs/00:47`'s direction — a `measured`, cited claim the corpus does not assert unconditionally. **It is a
REGRESSION**, not an inherited ceiling: the same rows refuse at `41399b19`.

**Graded MED, and I say what pulls each way.** UP: a false admit on the immutable side, introduced by an
accepted fix; the falsified proof is load-bearing for three units' accepted refuse arms *by construction*,
so the arc's safety argument — not just one row — is what breaks; the trigger is attacker-selectable under
`docs/00:44`. DOWN: in non-adversarial prose it needs the entity-label convention **and** the indefinite
article **and** one of two heads; conditions (1)–(3) are untouched, so substituted-entity and
substituted-number contradictions are still refused (measured, controls above).

### THE SHAPE OF THE FIX — a property, not code

1. **A membership test must range over sets produced by the same tokeniser** — or the disagreement must be
   named, bounded and pinned as a VALUE. The phrase's *boundary* and the phrase's *survival* are two
   questions about one span and must be answered off one token stream, which is the discipline
   `dropsFrontedAdjunct` already keeps (`:275`/`:281` — both `contentTokens`) and the reason it is immune.
2. **An empty phrase after truncation is not a neutral skip.** `:371`'s `continue` was written for a phrase
   that is empty *as authored*; reached after a bound has eaten the phrase it means "the adjunct vanished",
   and the safe reading of a vanished adjunct is not ADMIT.
3. **The arm that would have caught it: a MONOTONICITY differential, over a corpus that provably contains
   the constructs the universal quantifies over.** Generalised, and this is the part worth gating beyond
   this unit: *a unit that asserts a universal ("cannot turn a refusal into an admission") may not certify
   it with a census over a fixed corpus unless the corpus is shown to contain the constructs — a census that
   cannot produce a witness is not evidence, however honest its zero.*

---

## 2. CLEARED — so the next prover does not re-run these blind

- **C1** Condition (5) `dropsFrontedAdjunct` has no cross-tokeniser seam: both sides are `contentTokens`
  (`:275`, `:281`). Immune to this class by construction.
- **C2** The census of every membership test in `support.go`: `:360` is the only cross-tokeniser one. No
  second instance of this defect in the file.
- **C3** Conditions (1)–(3) are untouched by the fix — substituted entity, substituted number and inverted
  relation all still refuse (measured, controls in §1(f)).
- **C4** The shipped corpus genuinely contains no witness for this finding (zero single-capital tokens,
  zero `under a`/`for a`) — so the builder's reported `0` was honest, not a mis-measurement.
- **C5** `24GROUND-P17` itself is genuinely closed: the comma no longer decides, `G-FPP` 6/6, and the nine
  grounding-family gates are green at HEAD.
- **C6** The recorded HOLE 1 shape (content-token collision) provably cannot flip any verdict — proof in
  §1, witness row measured at both commits.
- **C7 — A CONTAMINATION I CAUSED AND AM RECORDING SO IT IS NOT CHASED.** My second `just tripwire` came
  back **EXIT=1** with `sandbox-read-contained` (`G12j`) and `seal-orphan-scratch-swept` (`L23g`) both RED,
  both with `hdiutil detach -force /dev/disk4: No such file or directory`. **It was mine** — I had nine gate
  packages running concurrently and two of them race for the RAM-disk device. Re-run **serially, nothing
  else active: EXIT=0, 30 green lines.** The tripwire machinery is sound (`det` is set by `obs` and read by
  the verdict at `justfile:575`; the failing run printed `TRIPWIRE FAILED … STOP.` correctly). One line for
  the next pass: **`just tripwire` is not concurrency-safe — anything else using `hdiutil` at the same time
  reds two load-bearing lines for a reason that is not a regression.** Second consecutive pass to meet this
  family (156 met it as `gates/corpus-address`). Not filed; recorded so a future red is diagnosed, not
  chased.

---

## §3 TRIPWIRES — re-executed this pass, serially

`just tripwire` **EXIT=0, deterministic subset GREEN, 30 lines each printing its own OBSERVED count.**

| tripwire | state |
|---|---|
| **no unauthenticated file read** | GREEN by run — `gates/STORE/TestGStoreI_TraversalTagFailsClosed` (1/1 EXECUTED) |
| **the record is append-only** | GREEN by run — surface `TestG22a` (1/1), EFFECT `TestG22g` (1/1), tamper-EVIDENT `TestG_L22h_` (5/5), both reopen-carry arms (1/1 each) |
| **provenance never launders** | GREEN by run, deterministic half — `TestG12g_SandboxProvenanceIsComputedOnly` (1/1). Tier half `G13e` is LIVE, **unreachable-by-prover** |
| **the sandbox denies network** | **UNREACHABLE-PER-ROUND** (LIVE, `TestG12a`). Containment half `G12j` GREEN when run serially |
| **the seal fails closed** | ⚠️ **PARTIAL, FIFTH CONSECUTIVE PASS.** Shipped PERSISTENT family GREEN by run (`L23j` 1/1, `L23m` 3/3, `L23n` 2/2, `L23p` 2/2, `GOpE` 1/1, `GPT[a-f]` 6/6). The SE-resident EPHEMERAL twins `TestG_L23[abcd]_` = **1 ran, 3 skipped** — *"a SKIP is NOT a pass"*. **Last genuinely proven: pass 152 (`b3d81302`). UNREACHABLE-BY-PROVER.** |

**`24TRIP-P20` is discharged:** pass 156 found `just tripwire` RED at HEAD on `G0.9` for three commits; r128
added the ledger row and it is EXIT=0 today. **`G-SWS` is still RED/BLOCKED at HEAD — seventh pass** (the
`docs/00:116` (b)-redirect's own gate).

---

## §4b INTENT — `docs/00` re-read FROM FILE before judging any unit

**No prover self-drift this pass.** My working summary of the `Q1` resolution (`:116`) matched the file on
re-read, including the scope correction passes 155 and 156 each recorded.

**`24INTENT-Q7` gets its strongest evidence yet, and it is a change of kind rather than of degree.** The
existing row asks whether the (b)-redirect has become the thing that never happens, while lexical/syntactic
hardening accretes on the redirected function. Until now the evidence was that the hardening *was not
arriving* — each round closed one enumeration and left the next. **This round it cost ground:** the fifth
consecutive hardening pass on `ChunkBacksClaim` introduced a served, cited over-claim on `docs/00:47`'s
immutable side, in rows that refused one commit earlier, while `G-SWS` — the redirect's own gate — has been
BLOCKED for seven passes. **I am not filing a new operator row; `24INTENT-Q7` is the right row and this is
evidence on it.** Both findings of this pass are intent-**CONVERGENT** (they defend `:47`); the question
underneath them is not.

---

## PROBE CLASSES RUN — 8

1. **THE TOKENISER-DISAGREEMENT PROBE (NEW — the one that found it).** *For every membership test, ask which
   tokeniser produced the KEY and which produced the SET, and if they differ, find a token they disagree
   about.* The predecessors asked which callers reach a door (151), which inputs it recognises (152), where
   the input may stand (155), which cell of the exam's 2×2 is empty (156). **This one asks what the code
   thinks a "token" is in two adjacent lines.** A verdict fixture cannot express it, which is why no arm can.
2. **Proof-premise attack** — take a stated proof, name its unstated premise, falsify the premise by run.
3. **Before/after differential** against the pre-fix product file, to separate *"the fix asserted it away"*
   from *"the fix broke it"* (here: broke it).
4. **Turning the author's own instrument on a corpus it can falsify on** — the builder's `measure()` run
   over prose carrying the construct the shipped corpus lacks.
5. **End-to-end at the served door** (`verbEngine.attribute`, scripted completer).
6. **Corpus-plant under an owned model** — assume the model does whatever the plant says, measure whether
   the PRODUCT still refuses. **This partially closes the standing coverage hole 151–156 flagged (six
   consecutive passes with no corpus-plant probe), at the VETO. The INGEST-screening half remains unprobed.**
7. **Enumerated completeness check** of my own characterisation (270 flips, 0 counterexamples) — a
   characterisation is a hypothesis until it is swept.
8. **Tripwire re-execution + a contamination control** — re-ran serially rather than reporting the first red.

**NOT RUN, so the gap is visible:** no LIVE model draw exhibiting `24GROUND-P19` end to end (the evidence is
the exported veto + the served attribution door + a source-verified two-site call census — a live draw would
raise it above MED); **no ingest-screening plant probe** — the remaining half of the injection surface, now
owed for seven passes; no sandbox escape beyond T2; no full `./gates/...` sweep (it temp-commits, per r128
hole 6); no SE-resident seal work (screen locked).

---

## STANDING RESIDUAL, rotated a sixth time

- **151:** ask the coverage question of every one-place-this-lives.
- **152:** for every equality against a constant, ask what it does NOT match.
- **153:** for every conjunction of necessary conditions, ask what operation it is closed under.
- **155:** for every rule that reads a POSITION in a string, ask what the string looks like when that
  position is not there.
- **156:** for every property asserted over two or more variables, tabulate the frozen rows by all of them
  and find the empty cell.
- **157: for every set-membership test, ask which tokeniser produced the KEY and which produced the SET —
  and when a unit ships a PROOF instead of a measurement, find its unstated premise and run it. A proof is
  the one artefact in this repo that no gate can red, because a gate observes rows and a proof quantifies
  over all of them.** In this file the same question is still owed of `contentTokens`' single-capital branch
  everywhere else it feeds a comparison, and of `negationParity` (raw) versus `contentTokens` (filtered) —
  two passes over one string that already disagree by design.
