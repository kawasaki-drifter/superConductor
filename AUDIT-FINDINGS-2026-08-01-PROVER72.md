# PROVER PASS 72 — out-of-loop falsification at `0c8e7f2c`

**Date:** 2026-08-01 · **HEAD:** `0c8e7f2c` · **Previous prover pass:** 71 at `f9171b91`
**Toolchain:** go1.26.4 darwin/arm64. **Every verdict below was RUN, not reasoned.**
**Working copy:** `rsync -a` (including `.git/`) to `/tmp/p72`; parent copy at `/tmp/p72par`. Both destroyed.

Accepted since pass 71: `24GROUND-P4` (reviewer r40, `d89e7ff8`) and the builder's `24GROUND-P5` +
`24GROUND-P6` fixes (b41, `7c705f12` / `4bfded8b`). **Both of those fixes close findings I raised in pass 71,
so the first duty of this pass was to try to break them.** I could not. The finding below came from asking a
different question of the same code.

---

## 1. FINDING — `24GROUND-P7` (LOW, REVIEWER lane)

### THE REFUSAL RECORD NAMES, AS "THE ADMITTED CHUNK" THAT "KEEPS ITS PLACE", A CHUNK THAT WAS ITSELF REFUSED

**Where.** `services/guard/known_set.go:145-162` (the `case derived[i]:` arm) × `:118-129` (the pass-2 sweep
that sets `canonicalOf[i]`) × `cmd/scd/verbs.go:353-355` (the emitter).

**The property claimed.** Three claims, all load-bearing and all made in the code itself:

- `known_set.go:37-38` — *"`DroppedChunk` records a chunk the guard refused, and WHY, **so that a refusal is
  attributable** rather than silent."*
- `known_set.go:51-53` — *"Reason must stay NON-EMPTY and **ATTRIBUTING** … `dropped` is what makes KS-1(a)
  honest, and a refusal an operator cannot see is the finding `24GROUND-P4` was built to close."*
- The emitted line itself: *"this id is a citation form the resolver accepts for **the admitted chunk** `<id>`
  … **The canonical chunk keeps its place** and this one is not shown."*

**The effect measured.** Over a corpus holding `X`, `[X]` and `[[X]]`, run through
`guard.KnownSetForContext` and emitted through `cmd/scd/verbs.go`'s exact `log.Printf`:

```
known = map[X:true]
cite "[[X]]"    -> ("", ok=false)     <- the fact is not citable
cite "[[[X]]]"  -> ("", ok=false)

scd: corpus chunk "[X]"   NOT shown … for the admitted chunk "X"   … The canonical chunk keeps its place.
scd: corpus chunk "[[X]]" NOT shown … for the admitted chunk "[X]" … The canonical chunk keeps its place.
```

**Both claims on the second line are false, and the line immediately above it is the disproof.** `[X]` is not
admitted and did not keep its place — it was dropped one line earlier. The operator is directed to a chunk
that is not in the known-set. The actual survivor, `X`, is named nowhere in that record.

**Census over a doubly-nested form space** (pads `{"", " "}` × `CiteLabel` nested twice around one base id,
84 ids, all 84 admitted standing alone; every triple driven through the real assembly):

| | triples | with ≥1 drop | **mis-attributing** | rate |
|---|---|---|---|---|
| **HEAD `0c8e7f2c`** | 95,284 | 15,292 | **196** | 1.28% |
| **parent `d89e7ff8`** (pre-`P5`) | 95,284 | 6,649 | **79** | 1.19% |

**DIFFERENTIAL — PRE-EXISTING, NOT A REGRESSION, and the `P5` fix strictly improved one sub-population.**
The defect is present at the parent. The absolute count rose only because the widened relation drops more
triples at all (6,649 → 15,292); **the rate is flat.** Measured separately over the *single*-wrap 90-form
space (`24GROUND-P5`'s own space), mis-attribution went **80 → 0**: there the widened relation now reaches
the ROOT canonical directly, so `"[X] "` blames `"X"` rather than the doomed intermediate `"[X]"`. The class
survives only where a chain genuinely cannot be short-circuited — `[[X]]` unwraps **once**, by deliberate
design (*"ONE UNWRAP, NEVER A CLOSURE"*, `grounding.go:190-193`), so its canonical can only ever be `[X]`.
**The one-unwrap property is correct and this finding is not an argument against it.**

**Why the gate and its mutants are blind — the structural reason.** `gates/known-set` is **GREEN at HEAD**
(measured: `ok superconductor/gates/known-set 0.297s`; `services/guard` `ok`). So this is a blind gate, not a
red one. Two independent reasons, and the second is the general one:

1. **No arm anywhere drives a chain.** `H-ks-4` already admits it — *"Three ids where A is the label of B and
   B is the normalisation of C is not enumerated by anything here … no arm tests it."* Every mention of
   `[[X]]` in `gates/known-set/` and in `services/guard/known_set_test.go` is the **pair** `{X, [[X]]}`,
   asserting it is correctly *not* a collision. The triple is never assembled.
2. **THE GATE FREEZES THAT A REASON EXISTS, ONE LINE, AND NAMES SOMETHING — NEVER THAT WHAT IT SAYS IS TRUE.**
   `G-KS-c` has exactly two arms: arm 1 (`a_refusal_record_cannot_forge_operator_lines`) counts physical
   lines; arm 2 (`the_refusal_is_still_attributable`) checks `TrimSpace(Reason) != ""` and
   `ksDroppedNamesTheCollision(dropped)` — *some id is named*. Neither asks whether the named chunk survived.
   **This is the project's own law #1 one level up: a refusal present is not a refusal REACHED; here, a
   reason present is not a reason TRUE.** A mutant cannot red what no arm asserts.

**Reachability and blast radius.** Identical to the `24GROUND-P4`/`P5`/`P6` rows and **neither raised nor
lowered**: it needs a corpus the sanctioned ingester did not write (`ingest.py` content-addresses ids to
64-hex sha256; `corpus_chunk.id` is a `TEXT PRIMARY KEY`). That reach is already adjudicated. **This is an
operator-record accuracy defect, not a grounding defect** — `known` is correct in every case measured, no
wrong footnote is produced anywhere, and `24GROUND-P3`'s integrity class stays CLOSED. The harm is to
`docs/00` §5's operator: the loss of `[[X]]`'s fact is adjudicated as acceptable by `H-b40-2`, **but that
adjudication rests on the loss being legible, and the record that makes it legible points at a phantom.**

**Why this is not `H-b40-2` re-litigated.** `H-b40-2` records that a 3-chain *drops two rows* and concludes
the alternative (a least-drop fixpoint) is order-dependent and worse. I agree and am not reopening it.
`H-b40-2` says nothing about the **record**, and the record is fixable **without touching the drop policy at
all** — the two are orthogonal.

**The shape of the fix — a property, not code.** *Whatever id a refusal record names as the surviving
canonical MUST itself be a member of the known-set that same call returns.* It constrains only the naming,
never which chunks are dropped, so it leaves `H-b40-2`'s adjudicated trade-off intact. (The relation is
antisymmetric by strict length decrease — measured 0 violations over 8,100 ordered pairs — so following
`canonicalOf` to its root terminates.) The reviewer should also consider whether arm 2's *"names the
collision"* assertion is the right level at all: **the record's truth is a SET-level property and every arm
asks it at the PAIR level**, which is r40's own law — *ask each property at the level it lives at*.

---

## 2. CLEARED — what I could not break

Recorded so the next prover does not re-run these blind, and so "nothing found" stays distinguishable from
"stopped looking".

- **C1 — `24GROUND-P5`'s fix is EXACTLY co-extensive with the ambiguity, in BOTH directions.** Over the
  90-form space (all 90 admitted standing alone) and 2,419 probe strings including one further generation
  level so that a *parent* string of both pair members is covered: **4,005 pairs — 0 AMBIGUOUS-BUT-NOT-SWEPT,
  0 SWEPT-BUT-NOT-AMBIGUOUS.** My pass-71 finding is genuinely closed, and closed without over-refusal.
- **C2 — antisymmetry survives the widening.** 0 symmetric violations over 8,100 ordered pairs. One sweep,
  no fixpoint, no ordering dependence, is not lost.
- **C3 — the end property.** Over every pair, every survivor resolves to itself under both forms the product
  renders (`id`, `CiteLabel(id)`): **15,554 resolutions, 0 broken.**
- **C4 — `24GROUND-P6`'s fix holds.** Pass 71's exact forgery (a victim id carrying a newline plus a verbatim
  copy of `cmd/scd`'s own refusal line) now yields **1 dropped chunk → 1 PHYSICAL LINE**, was 3.
- **C5 — `strconv.Quote` is sufficient for that channel, measured not assumed.** Seven payload classes — LF,
  CR, U+2028 LINE SEPARATOR, U+202E RTL-override, ANSI erase-line escape, NUL, DEL — each admitted by
  `CitableID`/`Screen` and each producing **1 line with zero raw control bytes on the channel.**
- **C6 — duplicate corpus ids are structurally unreachable.** `DerivedFrom` is irreflexive by construction
  (`if derived == canonical { return false }`), so two chunks under one id are invisible to the sweep and
  `known` (a `map[string]bool`) cannot even represent them — one string would designate two chunks with
  *different text*, the exact harm KS-1 names, and it would be a wrong footnote rather than a suppression.
  **It cannot happen:** `corpus_chunk.id` is `TEXT PRIMARY KEY` in `services/knowledge/store.go:180` **and
  byte-identically in `ingestion/corpus.py:22`**, and the ingester uses a plain `INSERT` inside one
  transaction. Executed against the real Python schema: `IntegrityError: UNIQUE constraint failed:
  corpus_chunk.id`, first row retained, transaction rolls back. **The cross-language schema seam agrees.**
- **C7 — no second known-set constructor in the product.** Census of every `KnownSet` mention: the only
  production constructor is `guard.KnownSetForContext`, called once (`cmd/scd/verbs.go:349`). The other
  constructors are `spikes/ground-probe/main.go` (not product) and test code. **The fix is not a hypothesis
  about one caller among several.**
- **C8 — `gates/known-set` GREEN at HEAD**, `services/guard` green. The finding is a blind gate, not a red one.
- **C9 — MY OWN PROBE WAS WRONG, recorded so it is not re-run as a finding.** My first end-property check
  asserted that `" " + id + " "` resolves to `id` and reported **13,808 "broken" resolutions**. It is not a
  defect: a padded form of an *already-padded* id trims to a **different** id, so `" X  "` legitimately
  designates `X` and not `"X "`. That is the normalisation working. Corrected to the product-rendered forms:
  0 broken. **A prover probe that encodes the wrong property manufactures exactly the false finding this role
  is warned against.**

---

## 3. TRIPWIRES — ALL FIVE EXECUTED, none unreachable-by-prover

| # | Property | Verdict |
|---|---|---|
| 1 | **The seal fails closed** | `gates/provision-dek` **ok** 0.353s |
| 2 | **The sandbox denies network by enforcement** | `TestG12a_NetworkDeniedByEnforcement` **PASS 0.09s** (`-tags 'gate livegate'`) — genuinely ran |
| 3 | **Provenance never launders** | `gates/L2.1` **ok** 0.371s + LIVE `TestG13b_SwapOnRealModelRefused` **PASS 1.73s**, `TestG13e_MlxLabelledSwapStillRefused` **PASS 1.52s** |
| 4 | **The record is append-only** | `gates/L2.2` **ok** 0.381s |
| 5 | **No unauthenticated file read on the loopback API** | `TestGStoreI_TraversalTagFailsClosed` **PASS** (targeted, `-v`) |

⚠️ **A SIXTH ROUTE TO A FALSE GREEN, avoided and worth recording.** My first attempt at tripwire 5 was
`go test -tags gate -run 'TestGStoreI' ./gates/...`, which returned a screenful of `ok … [no tests to run]`
and **exit code 0**. The test lives in `gates/STORE` and the pattern matched nothing elsewhere. Per the
standing gotcha, `[no tests to run]` reads `ok`. **Re-run targeted with `-v` and confirmed by an actual
`--- PASS` line.** Tripwire 2 re-confirmed as NOT a hardware-day item: it runs here in 0.09s.

---

## 4. PROBE CLASSES RUN THIS PASS (7) — and an honest coverage note

1. **Probe the fix that closed the last finding** (standing) — both `P5` and `P6` confirmed closed by execution.
2. **Differential against the parent commit** (standing) — separated pre-existing from regression and produced
   the 79→196 / flat-rate result. Without it I would have reported a regression that is not one.
3. **Measure the implemented RELATION against the PROPERTY, exhaustively and in BOTH directions** (sharpened
   from pass 71's class). Pass 71 asked *is the declared law true* and *is its domain right*; this asks *is
   the relation equal to the property* — checking over-refusal as hard as under-refusal. Produced C1.
4. **ASK WHETHER THE RECORD IS TRUE, NOT WHETHER IT EXISTS** (NEW — and the productive one). The gates freeze
   that a reason is present, is one line, and names something. None asks whether what it says is so. *This
   generalises well beyond this unit: any attributability obligation gated as "a reason is present".*
5. **Census the CONSTRUCTORS and WRITERS of a protected value, not the forms of the value** (NEW) — produced
   C6 and C7, both clear.
6. **Cross-language seam: the Go schema versus the Python that actually writes the file** (NEW) — the
   constraint Go declares is only as good as what the provisioning-time writer created. Clear; byte-identical.
7. **Follow the untrusted string to every sink, with exotic payloads** (standing, extended from pass 71) — C5.

**COVERAGE NOTE, and it is the same warning as pass 71 only sharper.** Six of these seven classes landed on
`api/grounding` + `services/guard` — **the fourth consecutive pass on one unit.** Two of the classes were new
kinds and one produced the finding, so the selection is not merely repeating itself; but the *target* is still
whatever the builder last touched. **The tree outside those two packages has not had a directed probe from me
since pass 70; since then it has only ever been observed through the five tripwires.** If pass 73 is quiet on
this unit, that is evidence I have run out of probe kinds here, **not** evidence the tree is sound — and the
right response is to pick a target that the loop has *not* recently moved.

**§4b (intent) — NOT RUN this pass.** It ran at pass 71 (`docs/00` re-read from the file; no self-drift; no
OPERATOR row). It is on a slower cadence and `24INTENT-Q4` remains live and unadjudicated. No new datum on it.

**Process.** One row appended to `OPEN-FINDINGS.md`; **no `Status` field set**, no existing row edited. No
`gates/` file and no product file written. Both `/tmp` copies destroyed, probe code included.
