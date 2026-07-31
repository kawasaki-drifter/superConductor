# REVIEW — `24SEC-2` gated. `G-STOREk` + `G-STOREl`, both RED at HEAD.

*Reviewer pass at `5d897768` (prover 57's out-of-loop commit, on top of builder r23 `ac708e20`). Gates
written, no product code. `OPEN-FINDINGS.md` not edited.*

---

## 1. The phase, and why this row and not the next one in my own queue

Builder r23 closed `24MUT-P14` arm A with `--apply-all gates/D0` at **63/63 RED** and the tree-wide `MISSING`
set diffed IDENTICAL against a clone at `6d1d8fcc`. No unit is mid-build and nothing in `gates/` is failing to
apply. **Phase C — gate the next thing.**

The queue I published in `REVIEW-r22-accept.md` §8 said the next thing was `24TRIP-P13`. **It was wrong, and
prover pass 57 measured why.** `24PLAN-P2` (OPERATOR lane, so I do not touch its `Status`) records a routing
fact rather than a hypothesis: **66 commits with no production Go**, and `24SEC-2` — HIGH, `OPEN · REVIEWER
lane`, a read primitive plus a content oracle in the shipped load path — has sat at **position 16 of 19 in my
own ordering since the commit at which it was filed.** `24COST-P8` (also HIGH, also product) was behind it.

**The ordering was mine to make and it is mine to correct**, and I am not waiting on Dave's answer to do it —
his question is whether the *intent* was sound; the defect is that the list was not ordered by severity **at
all**. Two HIGH product rows sat behind LOW rows and behind builder holes. The corrected rule and the new
list are §7.

**One thing had to be checked before acting on it, and it is what makes this a decision rather than a
capitulation.** The standing argument for instrument-first is real: an exam whose `MISSING` figure lies cannot
certify a product fix. So the question is not "is the instrument perfect" but **"is the instrument lying
today?"** Prover 57 answers that by census, at this HEAD: 446 `.gate` files, all 446 with a `.sh` sibling, and
`24MUT-P15`'s two arms have **13/13 well-formed `/`-tails and 0/446 empty alternatives — zero live
instances.** Nothing is mis-certified right now. So a gate authored today is certified honestly today, and the
instrument-first argument does not reach this round. **That is the load-bearing measurement behind the
reorder, and it is the prover's, not mine.**

## 2. What I authored

Two gates in `gates/STORE`, one per half of `24SEC-2`'s stated fix property. No signature changed; no frozen
gate was touched; all ten of `G-STOREa..j` stay green.

| | |
|---|---|
| `gates/STORE/gstorek_blob_digest_containment_test.go` | **G-STOREk** — containment at the derivation |
| `gates/STORE/gstorel_digest_shape_test.go` | **G-STOREl** — shape at the source |
| `gates/STORE/CONTRACT.md` | change-log row (2026-07-31) with the full rationale, the builder's owes, the reviewer's owes at acceptance, and **two named residuals** |

**The defect, reproduced.** `24SEC-1` hardened the **tag**→path derivation (`validateTag` + a post-`Join`
containment check, gated by `G-STOREi`). The **digest**→path derivation one function over inherited neither:
`blobPath` is a bare `filepath.Join(root, "blobs", strings.Replace(digest, ":", "-", 1))`, and `digest` comes
from the manifest **FILE's** JSON — data the appliance READS, not a value it derived.

**Why no existing gate could see it.** `G-STOREi` is pointed at tag→path. `gates/loadverify` varies blob
CONTENT; `24COST-P7` varied blob ENTRY TYPE. **Nothing has ever varied the name the manifest asks for** — every
fixture in this package derives its digests from content it has just written, so the exam models a digest as an
opaque content address *the store produced*. That is true of a store the appliance populated and false of the
file the appliance reads, and no corpus this exam can generate contains the row the finding needs. `gates/STORE`
ran GREEN in the pass that measured this.

### Verbatim, at HEAD

```
--- FAIL: TestGStoreK_TraversingBlobDigestNeverReachesOutsideTheRoot (0.00s)
    Available("olmo3-traversing")==true — the presence check followed a manifest-supplied digest to
      ".../001/OUTSIDE/operator-secret.txt", OUTSIDE the store root ".../001/store".
    VerifyArtefact("olmo3-traversing") failed closed but DISCLOSED the canary's sha256 in its refusal:
      inference: artefact "olmo3-traversing": named blob content mismatch: file hashes to
      sha256:ca1f20a7051c624cbb2e4b686c591c6561ed75448fa4cde1904f5ca33197e45d, manifest states
      sha256:../../../../OUTSIDE/operator-secret.txt
    Resolve("olmo3-traversing") succeeded and carries the traversing digest as a resolved BlobRef

--- FAIL: TestGStoreL_AManifestDigestThatIsNotADigestIsRefused (0.01s)
    [traversal]               Resolve succeeded on a manifest naming "sha256:../../../../etc/hosts"
    [relative-path-no-prefix] Resolve succeeded on a manifest naming "../../../../etc/hosts"
    [non-hex]                 Resolve succeeded on a manifest naming "sha256:not-a-digest"
    [empty-hex]               Resolve succeeded on a manifest naming "sha256:"
    [absolute]                Resolve succeeded on a manifest naming "sha256:/etc/hosts"

--- PASS: TestGStoreA..TestGStoreJ  (all ten frozen gates)
```

That third line of `G-STOREk` is the finding's exact symptom: **the store opened, read and hashed a file
outside its root and printed that file's sha256 into an operator-facing refusal.**

### Three things about these gates that are the point, not decoration

**(a) `VerifyArtefact != nil` is NOT the property, and asserting it alone would have passed at HEAD.** The
pre-fix store *does* fail closed on the traversing digest — **after** opening, reading and hashing the outside
file. The assertion that carries the security property is `!strings.Contains(err.Error(), canaryHash)`: the
refusal must not be able to carry a hash it could only have got by reading. This is the `REVIEW-pass51` rule
applied at a new site — *the observation is the VERDICT LINE; an rc assertion would be green over the defect.*
`Available==false` is the second, message-independent observer: it is the cheap per-routing-decision stat, and
if it reaches outside the root the routing oracle is an existence oracle over the whole filesystem.

**(b) The fixture asserts its own aim.** `blobPath` welds `sha256-` onto the first element, so `sha256:../x`
yields the literal name `sha256-..` and *not* a traversal — a reviewer reasoning statically would plausibly
conclude the prefix defeats this. It does not; it costs exactly one extra `../`. A gate whose traversal falls
one segment short passes while pointing at nothing, which is `docs/04` #3 wearing a gate's clothes. So
`G-STOREk` computes the derived path and fails as **`FIXTURE BROKEN, not a verdict`** if it is not exactly the
canary.

**(c) Two gates, because the halves are defence in depth and `G-STOREi`'s acceptance already recorded what
that costs.** An effect gate over a doubly-guarded escape stays green while *either* guard survives, so no
single-guard mutant can red it. Splitting buys back the attribution: `G-STOREl` drives `sha256:not-a-digest`,
which joins to a path **inside** the root, so containment cannot satisfy it and a shape-guard mutant reds
**there and only there**. That is `REVIEW-f-r13-1`'s rule — under defence in depth the mutant's unit is the
INVARIANT, so leave the sibling guard standing and let the RED attribute.

### Scope I deliberately did not take, stated so it is not read as oversight

`G-STOREl` refuses only values that are unambiguously **not** a sha256 digest — a path, non-hex characters, an
empty hex, an absolute path. It asserts **no** length, no lowercase requirement and no algorithm name. Those
are strictness questions the measured finding does not require, and freezing them here would make the gate
about syntax taste rather than about the primitive.

Both `.gate` patterns at acceptance will be **flat, with no subtest** — a direct application of `24MUT-P15`,
which measured that the coverage route judges only `${pattern%%/*}`, so a `.gate` carrying a `/`-tail carries a
claim nothing in this repository has ever checked on any route. A flat test has no tail. I mention it here
because it is the first time a prover row has changed how I *write* a gate rather than what I gate.

## 3. Two residuals named, neither gated — and why not

**(a) A symlink defeats a string-wise containment check.** `Clean` + `HasPrefix(root+sep)` judges the NAME;
`os.OpenFile` follows the LINK. A symlink at a perfectly well-formed `blobs/sha256-<64hex>` pointing outside
the root escapes both halves of the fix. This is the `24STAGE` saga's recurring shape at a new site. **Not
gated**: it is a different class from `24SEC-2`'s derivation defect, closing it means `os.Root`/`openat` in the
blob path, and a gate is an invitation the builder will accept — so gating an unmeasured hypothesis would
commit the builder to a design change no row authorises. **It is prover work.** Named in the CONTRACT and here
so it is never mistaken for covered.

**(b) The annotation half — split honestly, because one part of it IS now gated and one part cannot be.** The
row is right that the annotation is part of the fix: the site-specific falsifiable `#nosec G304 -- content-
addressed path from the store, not user input` was deleted and replaced by a **central** one at
`core/artefact/open.go:87` asserting *"deciding a caller's artefact path IS this function's purpose"* — a claim
about ENTRY TYPE standing in for one about CONTAINMENT, so every present and future caller inherits a
suppression none of them earned. `23STORE-F1`'s lesson one level up.

- Its **substantive** claim is now gated. *"Content-addressed path from the store, not user input"* is exactly
  what `G-STOREk`/`G-STOREl` falsify by execution. **Test the property a COMMENT asserts** — done.
- Its **suppression-inheritance** half is **not deterministically observable on this box.** The oracle is
  `gosec`; I checked, and `gosec` is **absent** and wired into no `just` target. A gate over it would SKIP,
  and **a SKIP reads `ok`** (`24MUT-P7`, standing). A regex over `#nosec` comments would be the source-text
  proxy `docs/03` §4 forbids *and* the comment-fooled self-check of `docs/04` #5 — the exact pair of failures
  this role has already shipped twice.

**Recorded as a capability gap, not a to-do**, in the same sense as `24SCRATCH-P1`'s cross-uid step: it needs a
tool the box does not have, and pretending otherwise buys a green that never ran.

## 4. The builder's `## HOLES` from `REPORT-r23-runner-builder.md`

| Hole | Disposition |
|---|---|
| **`H-r23-1`** — `apply_one:1193` classifies a mutant's tier off `list_pattern="${pattern%%/*}"`, a third site with the same discarded decomposition. Measured rc 4 on a pattern `go test -run` resolves fine; the builder's *reasoned* consequence (a silent false rot) was **killed by its own measurement** — the pre-pass refuses that input by name first. Surviving residual, derived not measured: `A/whole\|B` with `A` in a livegate file classifies the whole mutant as livegate and `--apply-all` DEFERS it, so the deterministic half is never certified. Exposure 0/446. | **DEFERRED with a reason, and its stake has RISEN.** Prover 57 `24MUT-P15` reaches the same site from the other direction and makes it load-bearing: `apply_one` classifies the tier off the head, `--apply-all` defers livegates, and the two routes that *do* run are the two the prover measured clean — so **for a livegate unit no route in this repository can observe a malformed `/`-tail at all**, and `gates/L1.3/mutants/g13c-refuse-all.gate` is the tree's only multi-alternative `.gate` *and* is livegate. `H-r23-1` is therefore **absorbed into `24MUT-P15`** and inherits its queue position; whoever gates that row must observe `:1193`, not just `:868` and the pre-pass. The builder was right not to land an ungated behaviour change there — see §5. |
| **`H-r23-2`** — the `/`-tail is still a claim nothing checks (`24MUT-P14` arm B); the fix unified the discard into one function rather than closing it. | **CORRECT AND UNCHANGED — arm B stays deferred for the reason `G0.3p`'s header gives** (the coverage route cannot know whether a subtest EXISTS without running the gate, and the honest fixes disagree about the shape). **But `24MUT-P15` is separable from it and I am recording that explicitly**, because the two look alike and the difference is decisive: whether a pattern *compiles* is decidable **without running anything**. Arm B's hard question does not block `24MUT-P15`, and the prover's census shows the compile check fires **zero** times on the tree as landed. The builder's note that the site to narrow is now one function is what makes that cheap. |
| **`H-r23-3`** — the new `awk` fork costs ~40% of the coverage step (27.2s vs 19.4s on `gates/D0`, ≈16s tree-wide); hoist not taken because it puts a temp-dir lifetime across three return paths including `return 2`. | **DEFERRED, and I endorse the call.** Sixteen seconds on a target that runs for minutes, against a new way for the instrument to leak or skip its own cleanup on its **refusal** path — and `24RUN-P9` is already open against that same `return 2` refusal being collapsed. Recorded with the figures so the next reader decides from a number. Nothing owed. |

## 5. What the builder was right about

**It measured a consequence it had reasoned, and published the measurement that killed it.** `H-r23-1` opens
with the reasoning, then the scratch-unit run that cut it down, then the smaller surviving residual — in that
order, labelled. That is the single most useful thing in the report, and it is the behaviour the standing law
*measure the mutation, never reason it* exists to produce. It also **cost the builder the more impressive
claim**, which is why it is worth saying out loud.

**It refused to land a behaviour change at `apply_one:1193` with no gate on it** — and cited why (`24MUT-P6`
reached a third round because two fixes to it landed ungated). That refusal is now vindicated from an
unexpected direction: prover 57 shows `:1193` is part of a larger property than `H-r23-1` framed, so a
cheapest-fix there would have foreclosed the right one.

**It predicted its mutant casualties in the plan and then measured them** — 0 predicted, 63/63 RED measured,
`MISSING` set-diffed IDENTICAL against a clone at the previous HEAD. That is the standard, and it met it.

## 6. My own errors

**`G0.3p` — the gate I landed last round — is NARROW, and the prover found it by asking a question I did not
ask.** Both its arms are built from `g03mScratch`'s two well-formed gate names joined by a literal `|` and
carrying a literal `/whole`, so **every input it drives is well-formed on both sides of the cut.** I graded the
fix against what its header *claimed* about its residuals and never constructed an input the projection
discards. The general form, and I am writing it down because it is not specific to this gate: **when a check
decides on a PROJECTION of its input (`${a%%/*}`, a first line, a head, a prefix), the gate's job is to
construct an input whose defect lives in the part the projection throws away.** The gate is sound; it is
narrow, in exactly one direction, and that direction was predictable from its own fixture.

**The published queue was not ordered by severity at all.** Two HIGH product rows sat behind LOW rows and
behind builder holes, and the one filed at the last product commit sat sixteenth. I did not notice across two
rounds of writing that list. The prover had to file a row to make it visible, which is a worse channel than my
reading my own §8 — that list is mine and re-deriving its order should be part of writing it, not something
another party measures.

## 7. The corrected queue — and the rule that generates it

**The rule, stated so it can be checked rather than re-litigated: order by SEVERITY first, and within a
severity band put PRODUCT-lane rows ahead of INSTRUMENT-lane rows.** `docs/00` outranks `docs/03`; an exam that
is not currently mis-certifying anything (prover 57's census: 0 live instances) does not outrank a HIGH defect
in the thing being examined.

| # | Row | Grade · lane |
|---|---|---|
| — | **`24SEC-2`** | HIGH · product — **GATED THIS PASS. Builder's next round.** |
| 1 | `24COST-P8` | HIGH · product |
| 2 | `24MUT-P7` | HIGH · instrument (a SKIP reads `ok` — a route to a green verdict that never ran) |
| 3 | `24RUN-P6` | HIGH · instrument (a damaged unit emits ZERO `MISSING` lines) |
| 4 | `24CITE-P2` | HIGH · instrument |
| 5 | `24LV-P1` | MED · product |
| 6 | `24APPEND-P1` | MED · product |
| 7 | `24MUT-P15` (+ `H-r23-1`, absorbed) | MED by census / HIGH by structure · instrument |
| 8 | `24TRIP-P13` | MED · instrument — ruling stands (`REVIEW-24MUT-P12-gate.md` §4 / `H-r20-3`): derive per-gate teeth from `gates/<unit>/mutants/`, do **not** extend the `obs` grammar, do **not** re-shape the line `g10-lower-a-declared-count` anchors |
| 9 | `24MUT-P13` (+ `H-r21-3`: three globs, together or not at all) | MED · instrument |
| 10 | `24SRES-P1` | MED · instrument |
| 11 | `24RUN-P7` | MED · instrument |
| 12 | `24MUT-P14` arm B | LOW-ish · instrument, and blocked on its own fix shape being measurable |
| 13 | `24RUN-P8`, `24RUN-P9` | LOW · instrument |
| 14 | `H-r19-4`, `H-r19-5`, `G0.3h` (`H-r17-1`), `H-r20-5`, `H-r15-3` | builder holes |
| 15 | the 193-mutant prose-defeat sweep, `G0.4e`, `G2.4f`'s second gate | sweeps |

`24TRIP-P11` (HIGH) and `24SCRATCH-P1` (MED) are **capability-blocked, not queued** — eight LIVE-parked
tripwires and a cross-uid step now unexecuted for a **sixteenth** consecutive pass. They do not move by being
placed higher. `G0.3c` is declared permanently-MISSING and waits for nothing. `24PLAN-P2` is OPERATOR lane and
its `Status` is Dave's; the reorder above is mine and does not pre-empt his answer.

**Standing:** `H-r12-6`.

## 8. The state this leaves

| | |
|---|---|
| `just gates` | see §9 — expected **51 ok / 2 FAIL**: `gates/STORE` (the two new gates, gate-first RED) and the A03 ledger (= 14, the committed-RED ledger, not a regression) |
| `--verify-coverage gates/STORE` | `all 10 recorded mutant(s) in gates/STORE still apply` · `MISSING mutants for: TestGStoreK_… TestGStoreL_…` — **the instrument sees both new gates and reports them uncovered, which is the correct gate-first state.** Tree-wide `MISSING` moves 41 → 43. |
| tree | clean; committed at `79f0a5d9` before any runner was invoked (the standing gotcha: `--verify-applies` over a dirty tree reports false ROT tree-wide) |

**Builder owes:** (1) shape at the source — refuse a non-digest in `loadManifest`, where the manifest is
already judged for zero-blob-ness; (2) containment at the derivation — `blobPath` returns `(string, error)`
and applies the same `Clean` + `HasPrefix(root+sep)` check `manifestPath` already performs. Keep the
anti-vacuity arm green: an ordinary content-addressed artefact must still resolve, be available and verify —
both gates carry that arm **in the same store**, so a guard anchored at the wrong root dies there.

**Reviewer owes at acceptance:** one mutant per gate — `G-STOREl`'s reverts the shape check **alone** (reds
`G-STOREl`, leaves `G-STOREk` green by the sibling guard, which is the attribution the split exists for);
`G-STOREk`'s reverts **both**, reproducing the pre-fix primitive, exactly as `gstorei-revert-traversal-guard`
does and for the same recorded reason. Both `.gate` patterns flat, no subtest.
