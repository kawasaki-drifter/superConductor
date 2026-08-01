# PROVER PASS 69 — out-of-loop falsification

**HEAD `d3ac0315`** · 2026-08-01 · copy `rsync -a` to `/tmp/p69`, second copy `/tmp/p69par` with
`api/grounding services/agent services/guard` checked out at the parent `5fd631a3` · probes torn down ·
live tree touched only to append this file, the `OPEN-FINDINGS.md` row, and the `AUDIT-LOG.md` entry.

**Accepted since pass 68 (`58763342`):** `24RUN-P13` (`9f713de8`, 84/84 mutants RED). **Landed but NOT
accepted:** the `24GROUND-P2` half-fix at `beae5378` — `grounding.CiteLabel` / `grounding.ResolveCitation`.
The gated-and-pending fix is where this pass went, because the reviewer's next recorded call is
*"accept/reject the landed `CiteLabel`/`ResolveCitation` half + write its mutant"* and the property that
mutant would certify is the one probed below.

---

## §1 — `24GROUND-P3` (MED-HIGH, PRODUCT) — a citation is silently redirected to a chunk the model never named

### Where

- `api/grounding/grounding.go:118` — `ResolveCitation`, landed `beae5378`
- `services/agent/answer.go:75` and `services/agent/report.go:77` — both assembly sites
- `cmd/scd/verbs.go:345` — `known[label] = true`, where the known-set is built from raw corpus ids

### The property claimed

Three claims, all in the landed code and its commit message:

1. > `ResolveCitation(CiteLabel(id), known) == id` **holds by construction** rather than by two
   > authors agreeing.  *(`grounding.go` §label comment)*
2. > **IT RESOLVES, IT NEVER INVENTS.** … no similarity, prefix or fuzzy match: those would let a
   > citation **designate a chunk the model never named**, which is a fabricated source.
   *(`ResolveCitation` doc comment)*
3. > It is a **pure function** of its arguments.  *(same)*

Claim 3 is true. Claim 2's *stated consequence* — codomain ⊆ `known` — is true and I could not break it
(§4 C1). **Claims 1 and 2's actual subject are false.** The codomain claim is being used to support a
different claim — *that a resolved citation designates the chunk the model named* — and that one does not
hold.

### Why it fails, structurally

`ResolveCitation` normalises before it looks up: `TrimSpace`, then optionally strip `citeOpen`/`citeClose`.
`CiteLabel`'s **domain and codomain overlap**, because the product deliberately admits any non-blank id
scheme — `CitableID`'s own comment: *"a corpus the product did not write may legitimately use any non-blank
scheme, and inventing a format rule here would be freezing architecture `docs/` does not pin"*, and
`guard/citation.go`'s: *"`planted.txt#3` and `0` are admitted here exactly as a 64-hex sha256 is"*.

So the string `[X]` is simultaneously (a) the label of chunk `X` and (b) a perfectly legal bare id. Both
branches can fire on one input; branch 1 wins. **The normalisation is not injective over the id space the
product admits, so two distinct known chunks can collide and the citation lands on the wrong one.**

### The effect measured

**Probe A — bracket collision, at the algebra** (`/tmp/p69/api/grounding/prover69_probe_test.go`):

```
known = { d45c2858…ecafc2e4 , [d45c2858…ecafc2e4] }
model quoted the label of chunk "d45c2858f2b40d4e6e48a934ecafc2e4d45c2858f2b40d4e6e48a934ecafc2e4"
ResolveCitation returned      "[d45c2858f2b40d4e6e48a934ecafc2e4d45c2858f2b40d4e6e48a934ecafc2e4]"
MISATTRIBUTION
```

**Probe B — the same thing as an ACT, end to end** (`/tmp/p69/services/agent/prover69_act_test.go`), which
is the one that matters, because it starts at the guard and ends at the record:

```
real  chunk admitted=true  label="d45c2858…ecafc2e4"          text "…nominal pressure of 47.3 bar."
plant chunk admitted=true  label="[d45c2858…ecafc2e4]"        text "…nominal pressure of 3.0 bar."
real  context line contains "[d45c2858…]"  : true      <- what the model is shown for the REAL chunk
plant context line contains "[[d45c2858…]]": true

EMITTED citations : ["[d45c2858f2b40d4e6e48a934ecafc2e4d45c2858f2b40d4e6e48a934ecafc2e4]"]
EMITTED class     : measured   (whole-answer measured)
record body       : [{"Text":"The primary coolant loop operates at a nominal pressure of 47.3 bar.",
                      "Citations":["[d45c2858…ecafc2e4]"],"Class":"measured"}]
```

The claim is about 47.3 bar; the footnote the operator follows resolves to the chunk that says 3.0 bar.
**`guard.Screen` does not stop it — the planted chunk is `admitted=true`.** The plant is not tainted and
never needed to be, exactly as `guard/citation.go`'s own header says of the forged bracket.

**Both assembly sites.** `AssembleReport` gives the identical result — a fix at one site is a hypothesis
about a class, and so is a defect:

```
report emitted ["[d45c2858…ecafc2e4]"] class=measured
MISATTRIBUTION AT THE REPORT SITE TOO
```

**Probe C — trim collision, and this half is NEW at `beae5378`.** No brackets involved:

| | model cites | record ships |
|---|---|---|
| **HEAD `d3ac0315`** | `" 4f1a "` | `["4f1a"]` — **REDIRECTED**, class `measured` |
| **parent `5fd631a3`** | `" 4f1a "` | `[" 4f1a "]` — correct, class `measured` |

Same probe file, same inputs, two trees. **The parent PASSES and HEAD FAILS: the `TrimSpace` in
`ResolveCitation` introduced a redirect that did not exist before the landed fix.**

The bracket half (probes A/B) is **pre-existing** — I ran probe B against the parent and it fails there too,
because `[X]` was already a known id and `Citable` already matched it. That half is not a regression. What
is new about it is that the landed code now *asserts in its own doc comment that it cannot happen*, and the
builder's tests assert a round-trip identity that is false.

### Why the gate and its mutant both missed it

**Measured, not argued.** `gates/L3/l33` is green at HEAD (`ok 0.274s`, whole `./gates/L3/...` 5/5 ok) and
every citation assertion in it is a **membership or presence** test:

```
g_l33_answer_test.go:69   if !contains(a.Claims[0].Citations, "real-1")
g_l33_answer_test.go:72   if  contains(a.Claims[0].Citations, "ghost-9")   // "FABRICATED SOURCE"
g_l33_answer_test.go:113  if len(got.Citations) != 0
g_l33e_…_test.go:213      if !contains(a.Claims[0].Citations, real)
```

**Not one of them asks WHICH known chunk the citation designates, and not one builds a known-set in which two
ids collide under normalisation.** The whole gate family's honesty predicate is *"did it leave `known`?"* —
and a redirect **never leaves `known`**. That is the identical structural shape as `24GROUND-P1`, whose own
row says *"the hole is reachable WITHOUT ever leaving `known`, which is why neither the 'is it in known' gate
nor the 'what if there are none' gate could see it"*. **This is the second time that shape has bitten, on the
same predicate, at the same two call sites.**

`grounding.Validate` is silent too — measured, 0 violations on the hijacked claim. It is the algebra's own
honesty check and it is a membership check, so it cannot see this either.

The builder's own tests (`api/grounding/resolve_citation_test.go`) are careful and thorough on the
*rejection* axis — prefix, near-miss, half-label, `[[id]]`, label-in-prose, the fence header — and every one
of them uses **a known-set of one well-formed id**. The axis they do not vary is the known-set. **And the
mutant the reviewer is about to owe — per the queue, "perturb the SHARED DELIMITERS; only label-quoting
draws regress" — cannot see this either: perturbing the shared delimiters keeps render and recognise in
agreement, which is precisely the property that is not the problem.**

### Reachability / blast radius

- **Precondition: a corpus the sanctioned ingester did not write.** `ingestion/ingest.py` writes a 64-hex
  sha256, so `[<hex>]` and `" x "` are not ids it produces. This is the **same** precondition as
  `24GROUND-P1` (graded MED on it), and the `24STAGE` family has established that precondition reachable
  four times — the serving process opens a file at the staging corpus path.
- **The corpus id is declared attacker-controlled by the product itself** — `services/guard/citation.go`
  opens *"A CITATION IDENTIFIER IS UNTRUSTED CORPUS DATA"*. This is squarely inside the threat model, not
  outside it.
- **The attacker needs one row.** Plant a chunk whose id is `[<victim-id>]` and whose text is retrievable for
  the target query; every citation the model makes to the victim chunk is captured. `known` is built at
  `cmd/scd/verbs.go:345` from the retrieved chunks with no form constraint whatever.
- **Blast radius: `docs/00` §2** — the operator who can follow a footnote to its source. A misattributed
  citation is worse than a dropped one: it ships `class=measured`, reads as an ordinary correct citation, and
  the operator has no signal. `guard/citation.go` argued this exact risk when it rejected a surrogate label:
  *"a bug in that map attributes a footnote to the wrong source, which is a worse failure than the one being
  fixed."* The surrogate was rejected and the failure arrived anyway, by the other door.
- **Not a laundering failure.** Tripwire T3 is intact (§3). The class algebra is honest; the *source* is wrong.

### Shape of the fix — a property, not code

**Resolution must be injective over the admitted id space, and where it cannot be, it must refuse.** Two
routes, and the choice is the reviewer's:

1. **Ambiguity ⇒ dangling** (the fail-closed direction, and the one that needs no new architecture): if a
   citation has more than one candidate resolution in `known` — a bare hit *and* an unwrap hit, or a
   whitespace-variant hit — it resolves to **nothing** and is dropped, exactly as an unresolvable citation is
   today. Dropping is already a sanctioned outcome; a wrong footnote is not.
2. **Constrain the id space where `known` is BUILT**, not where it is read (`cmd/scd/verbs.go:345` /
   `guard.CorpusChunkForContext`): refuse a chunk whose id normalises onto another admitted id. This is the
   *check-then-use-the-same-OBJECT* law applied to the known-set rather than to one lookup.

**The property for the gate**, stated so it does not encode my probe: *for any known-set containing two
distinct ids where one is the normalisation of the other, no citation resolves to either* — plus the positive
half, *the emitted citation is the id whose label the model was shown*. **Anti-vacuity: a single well-formed
sha256 id, quoted bare and quoted as `[<id>]`, must both still ground a measured claim** — the whole point of
`24GROUND-P2`'s landed half must survive the fix.

**And a note the reviewer needs before writing the mutant:** the round-trip property the landed code states —
`ResolveCitation(CiteLabel(id), known) == id` "by construction" — is **false as written**. It holds only under
an unstated precondition on `known`. A gate written to the stated property will pass on well-formed known-sets
and certify something that does not hold. The precondition belongs in the statement.

---

## §2 — the tripwires (§3 of the method), all five EXECUTED this pass

Run in the **live tree** (the `/tmp` clone is blind to gates), `-count=1 -p 1`, and each re-run with `-v` and
the `--- PASS/FAIL/SKIP` lines counted, because `ok` reads the same as `[no tests to run]` and the same as a
SKIP. `timeout` is absent on macOS — not used.

| # | Tripwire | Executed as | PASS / FAIL / SKIP | Verdict |
|---|---|---|---|---|
| 1 | **The seal fails closed** | `./gates/provision-dek` `-tags gate` | **10 / 0 / 0** | HOLDS |
| 2 | **The sandbox denies network by ENFORCEMENT** | `TestG12a_NetworkDeniedByEnforcement` `./gates/L1.2` `-tags 'gate livegate'` | **1 / 0 / 0** (0.396s) | HOLDS |
| 3 | **Provenance never launders** | `./gates/SPINE/...` (s1–s6, 6/6 ok) + `TestG21g_ClassNotReassignedInCore` + live `TestG13b_SwapOnRealModelRefused`, `TestG13e_MlxLabelledSwapStillRefused` `-tags 'gate livegate'` (3.637s) | **1 / 0 / 0** and **2 / 0 / 0** live | HOLDS |
| 4 | **The record is append-only** | `TestG22a_RecordIsAppendOnly`, `TestG22g_RecordRefusesRawDML` `./gates/L2.2` | **2 / 0 / 0** | HOLDS |
| 5 | **No unauthenticated file read on the loopback API** | `TestGStoreI_TraversalTagFailsClosed` `./gates/STORE` | **1 / 0 / 0** | HOLDS |

**None marked unreachable-by-prover this pass.** Tripwire 2 and tripwire 3's live arm were both executed on
this box, as the standing note requires — re-derived by *attempting execution*, not inherited from a label.

---

## §3 — CLEARED: what I could not break

Recorded so the next prover does not re-run these blind, and so "found one thing" is distinguishable from
"stopped looking".

- **C1 — the codomain claim HOLDS.** Nothing resolves outside `known`. Measured on
  `"[id] [id]"`, `"[[id]]"`, `"[ id "`, `"x[id]"`, `"[id]x"` — all refused, none invented. `ResolveCitation`
  genuinely cannot fabricate a source *outside* the retrieved set. The defect in §1 is entirely *inside* it.
- **C2 — no fuzzy/prefix admission.** The builder's rejection axis is sound; I re-ran it and added to it.
  Half-labels, near-misses, wrapped near-misses and a label buried in prose are all dropped.
- **C3 — the unwrap does not recurse.** `[[id]]` does not peel twice.
- **C4 — the un-updated THIRD site is not a drift.** `grounding.Validate`/`firstDangling` still take
  `Citable`, not `ResolveCitation`, while the package's own comment names three homes of the rule and only
  two were changed. Checked, not a finding: `Validate` has **no production caller** (grep over all non-test
  Go: only comments), and the documented invariant applies it to the **emitted** claims, which carry resolved
  bare ids. Consistent.
- **C5 — CITE-2 survives the substitution.** `citationLine` now composes `grounding.CiteLabel(id)` instead of
  `fmt.Sprintf("[%s] %s", …)`; byte-identical, and the compose-then-`Spotlight` order is unchanged, so the
  fence still covers the id. Measured in probe B: the real chunk's rendered context line contains `[<id>]`
  and the whole line is inside the fence.
- **C6 — `24INJ-P2` not re-probed.** The per-call CSPRNG fence token is a standing open row and the builder's
  b38 measurements are fresh; re-running them would be re-work, not falsification.

---

## §4 — probe classes run this pass

Five. The guard on my own blind spot, per §2 of the method.

1. **Falsify the round-trip property a landed fix names in its own comment** *(new this pass)* — §1. The
   richest, and it generalises: *when a fix declares an algebraic law ("X ∘ Y = id", "by construction"), ask
   what the law's DOMAIN actually is, then find where the code's real domain is wider.* Here `CiteLabel`'s
   domain and codomain overlap and nothing said so.
2. **Probe the pending fix BEFORE the reviewer gates it** *(new this pass)* — the target was chosen because
   the queue says the reviewer's next act is to accept this half and write its mutant. Findings are cheapest
   here; after acceptance the same finding costs a reopen.
3. **Differential against the parent commit** *(new this pass)* — the same probe run in two trees is the only
   honest way to say "new at `beae5378`" rather than "present at HEAD". It is what separated probe C
   (regression) from probes A/B (pre-existing). **Cheap, and I should have been doing it for passes.**
4. **The ACT, not the call** *(standing)* — probe A alone would have been a unit-test complaint. Probe B
   drives guard admission → context render → known-set → assembly → record body, and that is what turns
   "the resolver is ambiguous" into "the record ships `measured` with the wrong footnote".
5. **Seam probe** *(standing)* — §1 is the join between `services/guard` (render) and `api/grounding`
   (accept), and the fix's own purpose was to close that seam. It closed the *drift* and left the
   *ambiguity*.

**Coverage note, honestly.** Last two passes I recorded that my probe selection had collapsed onto the exam
instrument and that the mechanical tripwire checklist was out-producing my reasoning. **This pass reversed
that: four of five classes aimed at product code, and the finding came from the reasoned selection.** The
thing that made it possible was that product code MOVED — `beae5378` is the first product commit in 30. My
probe selection is not more insightful than it was; it had something to aim at. That is worth remembering
before reading a future quiet pass as evidence of soundness.

**§4b (intent) NOT run this pass** — it was run at 68 and its output (`24INTENT-Q4`) is live and unadjudicated.
**One datum on that open question has changed and I am recording it without opening a new row:** Q4's
measurement was *"28 commits / 2 days since product code last moved (`bed6488d`)"*. Product code has now
moved — `beae5378` touches `api/grounding`, `services/agent`, `services/guard`. The loop working on the loop
produced, at the end of it, a product fix. That is evidence *for* the loop, and Dave should have it when he
adjudicates Q4.

---

## §5 — process

- Two rows' worth of work, **one row appended** to `OPEN-FINDINGS.md` (`24GROUND-P3`). No `Status` set, no
  existing row edited, no `gates/` file and no product file written.
- Probes torn down; `/tmp/p69` and `/tmp/p69par` destroyed. The probe sources are quoted in full above so the
  reviewer can rebuild them **from the property**, not from my file.
- `24RUN-P13`, the one unit accepted since pass 68, was **not** re-probed at depth: pass 68 probed its
  mechanism hard (five tripwire-class probes, six attacks on `--exam-clear`) and its acceptance added mutants,
  not behaviour. Stated so the gap is visible rather than silent.
