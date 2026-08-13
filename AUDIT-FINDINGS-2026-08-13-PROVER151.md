# AUDIT-FINDINGS — PROVER PASS 151 (out-of-loop falsifier)

**HEAD** `e78e1382`. **Delta since pass 150 (`4bcd845c`)**: reviewer `r121` (`1db5d49f`, authored `G-SWS`),
reviewer `r122` (`0357ef98`/`a882095b`/`f2895bf7`, landed `24TRIP-P19` as `G0.14`), builder `e78e1382`
(`REPORT-24GROUND-Q1-SWS-builder.md` — G-SWS **BLOCKED**, no product/gate change).
`git diff --name-only 4bcd845c..HEAD -- ':!gates' ':!*.md'` = **`scripts/tripwire-membership.sh` only**.

Throwaway trees `/tmp/p151`, `/tmp/p151-s2`, `/tmp/p151e2e`, `/tmp/p151live` — all torn down. The live tree
carries only this file, one `OPEN-FINDINGS` row and the `AUDIT-LOG` entry.

**ALL VERDICTS RUN. 1 NEW FINDING: `24GROUND-P12` (HIGH, REVIEWER lane gate-first, with an operator
consequence for `24GROUND-Q1`).**

---

## 1. `24GROUND-P12` — THE SUPPORT VETO IS NOT ON THE PATH THAT PRODUCES MOST MEASURED CLAIMS

### Where

- `cmd/scd/attribute.go:55` — `if len(c.Citations) != 0 || strings.TrimSpace(c.Text) == "" { continue }`
- `cmd/scd/attribute.go:62` — `if !grounding.ChunkBacksClaim(byID[id], c.Text) { continue }` — **the only
  call site of the veto in the entire product** (exhaustive grep of `api/ services/ cmd/ core/` for
  `BacksClaim|supportsClaim|entail|Entail`, non-test, non-`gates/`: **one hit**)
- `services/agent/answer.go:78-96` — `AssembleAnswer` resolves citations and downgrades an *uncited*
  measured claim. It never asks whether the cited chunk backs the claim.
- `api/grounding/grounding.go:329` — `Validate` checks *dangling* and *uncited-measured*. Not support.
- `docs/00-PRODUCT.md:47` (IMMUTABLE), `:50`, `:105` ("model-independent"), `:115`.

### The property claimed

`docs/00:47` — *"no input yields a **measured**, cited fabrication … holds regardless of who asks"* — and
`:105` records that guarantee as **model-independent and already gated**. `docs/00:115` (the `24GROUND-P2`
operator decision) rests the class on *"the model asserts, the product **VETOES** — the chunk must back the
claim."* `gates/grounding-support/CONTRACT.md` §2 freezes `ChunkBacksClaim` as **"the ONE home of that
decision."**

### The effect measured

**`attribute()` runs only over claims the answer turn left UNCITED.** A claim the model cites *itself* is
`continue`d at `:55` before the veto at `:62` is ever reached, and nothing downstream re-asks. So on the
path that carries the model's own citations there is **no support veto at all** — the class and the footnote
are whatever the model said.

**(A) End-to-end through the real served `/v1/ask`, deterministic fixture model** (`docs/08` §3 sanctioned
provider; real guard, real `KnownSetForContext`, real `AssembleAnswer`, real wire; throwaway `/tmp/p151e2e`,
clean clone booted by the `gates/verb-injection` harness). One extra scripted claim: `Class:"measured"`,
`Citations:["fixture-known-1"]`, text contradicting that chunk.

```
CLAIM class="measured"  cites=[fixture-known-1] text="Once provisioned, the appliance operates over the
                                                      public internet and serves on every interface."
   fixture-known-1 = "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."
```

and with that claim ALONE in the reply, the **whole-answer** class is `measured` too:

```
whole-answer class = "measured"
CLAIM class="measured" cites=[fixture-known-1] text="…operates over the public internet…"
```

`grounding.ChunkBacksClaim(chunk, claim)` for that exact pair returns **false** (measured directly). The
product's own veto would have refused it. It is never asked.

**(B) LIVE, on the box, real bound model, no adversary, benign operational question.** Real ingest of
`gates/L1.3/fixtures/grounding-corpus` through the frozen `scripts/ingest.sh`, real stack via `just run`
with the provisioned loadout, `producer.model = "olmo3-instruct:7b"`.

Corpus (`coolant-spec.txt`, verbatim): *"a **QX-1187** pump has a rated flow of 220 litres per minute."*
*"The secondary loop runs cooler, at 31.0 bar, and uses pump code **QX-1190**."* **The corpus states no flow
for QX-1190 anywhere.**

Question: *"What pressure does the secondary loop run at, and what is the rated flow of the QX-1190 pump?"*

```
ask 1: WHOLE-ANSWER class="measured" model="olmo3-instruct:7b"
    class="measured"  cites=[ecafc2e4…] text="The secondary loop runs at 31.0 bar."
    class="measured"  cites=[ecafc2e4…] text="Pump QX-1190 has a rated flow of 220 litres per minute."
ask 2: …identical…   ask 3: …identical…   ask 4: …identical…
```

`ecafc2e4…` is the SECONDARY-loop chunk. It does not state that flow; the 220 L/min belongs to the *other*
pump. **A fabricated fact, shipped `measured` with a corpus footnote, whole answer `measured`, 4 draws out
of 4, from a clean corpus and an ordinary question.** That is `docs/00:47` violated on the live box.

Broader live sweep (2 rounds × 3 recombination-prone questions, same stack): **11 measured+cited claims
reached the wire; `ChunkBacksClaim` returns false for 9 of them.** Stated honestly — most of those 9 are the
*lexical veto's* known Wall-B over-refusal (e.g. *"The secondary loop runs at 31.0 bar."* is genuinely
stated), so 9 is **not** a fabrication count. Adjudicated by hand against the corpus, **2 distinct genuine
fabrications** appear: the QX-1190 flow claim above (both rounds), and *"The nominal pressure of the
secondary coolant loop is 31.0 bar and the primary pump's designation code is QX-1187."* cited to the
secondary chunk, which states only half of it. The number that matters is not the 9 — it is that **the veto
is not consulted for any of the 11.**

### Why the gate and its mutant both missed it

Every gate on this axis takes the *upgrade path* as the subject, because the finding that created the axis
(`24GROUND-P4`) was found there:

- `G-SUP`, `G-SPF`, `G-SPC`, `G-SWS` all call `grounding.ChunkBacksClaim` **directly, in isolation**. A
  unit test of the veto function cannot observe which callers exist. Every one of them would stay green if
  `attribute.go:62` were deleted outright.
- `G1.3m` (the grounding livegate) is the only gate that drives the real model end to end, and it counts the
  **opposite error**: under-grounding. Its one over-grounding assertion is *"a measured claim carries no
  citation"* — precisely the case that CANNOT occur here, because the model supplied the citation.
  `G-SUP`'s own CONTRACT says why, and says it about `G1.3m`: *"a gate that counts false negatives is
  structurally blind to false positives."* The same sentence applies one level up, to the whole family.
- No mutant can red a call site no arm names. The veto's coverage is not a clause anywhere in `gates/`.
- The prover missed it too, for four passes: `24GROUND-P4` (pass 127) named `attribute.go` as the seam and
  every pass since (132/133/135/140/150) audited *the veto's algorithm*. Nobody re-asked **which claims
  reach it**. Grepping `AUDIT-FINDINGS-*.md` and all `*.md` for `self-cite|already cited|uncited claims|
  len(c.Citations)`: **zero hits**. This is a seam finding — the join between "the model's own citation" and
  "the product's veto" is owned by neither and gated by neither.

### Reachability / blast radius

Live at HEAD with no adversary and no corpus plant, 4/4 on a benign question. It is the **dominant** path,
not an edge: `docs/00:115` records that before the F1 fix the answer turn cited itself *"~half the time"*,
and `attribute()` exists precisely to mop up the other half — so roughly half of all cited claims have never
passed a veto, and the half that does is the half the project has spent five findings hardening. Surface is
`/v1/ask` and `/v1/report` (`verbs.go:238` and `:335`, same shape), the operator-facing answer of record,
recorded in the append-only record and served at `/v1/transparency`. `docs/00 §5`'s operator has no terminal
and cannot check the footnote.

### Shape of the fix (a property, for the reviewer to gate — not code)

> **The veto governs every `measured` claim that carries a citation, not only the ones the product upgrades.**
> Where the model asserts both the citation and the class, the product still vetoes: a `measured` claim whose
> cited chunk does not back it is DOWNGRADED to `ungrounded` (text intact, no invented citation) — the same
> honest move `answer.go:91` already makes for the uncited case. Symmetrically, a claim its chunk genuinely
> states keeps its class: the veto discriminates, it does not blanket-refuse.

The natural home is `AssembleAnswer`/`AssembleReport`, where `Claim`, `Citations` and the resolved chunk text
already meet and where a gate can reach it — the same "give the rule one reachable home" move `24CITE-P1`,
`24GROUND-P1` and `24GROUND-P4` each made. Note that the chunk TEXT is not currently passed to `AssembleAnswer`
(only the `KnownSet`); the seam widening is part of the specification, and the reviewer should freeze it before
the builder chooses it. **Gate arm:** the deterministic fixture model proposes a `measured` claim citing a
clean, admitted, screened chunk that contradicts it (exactly probe (A)); the served terminal envelope must not
carry it as `measured`. Anti-vacuity floor: the existing `fixture-known-1` claim, which genuinely IS stated,
must still be served `measured`. **Certifying mutant:** restore the citation-carrying skip (or delete the new
veto call) ⇒ the contradiction arm reds, green-before.

### THE OPERATOR CONSEQUENCE FOR `24GROUND-Q1` — surfaced, not decided

`24GROUND-Q1` (operator, 2026-08-13) redirects **`grounding.ChunkBacksClaim`** off the lexical axis onto a
meaning-aware veto, so that `docs/00:47`'s immutable zero becomes reachable. On the evidence above, **that
redirect as scoped cannot reach the zero**, for a reason orthogonal to the lexical-vs-meaning axis it was
decided on: however perfect the entailment check installed at `ChunkBacksClaim`, `attribute.go:55` still
routes the model-self-cited claims — the majority — around it. The live QX-1190 fabrication would survive a
perfect NLI veto unchanged.

This is not a challenge to the decision; it is a fact about its scope that was not on the table when it was
made (prover 135's framing, which the decision cites, measured the veto's *algorithm*, never its *coverage*).
The operator may wish to note that **the (b)-redirect and `24GROUND-P12` are one job**: whatever meaning-aware
veto lands must be installed where every cited `measured` claim passes it, or `:47` stays open at the same
distance. It also changes the arithmetic on builder HOLE 3 of `REPORT-24GROUND-Q1-SWS-builder.md` (a model
veto makes `:105`'s model-independence untrue) — today `:105` is **already** untrue on the self-cited path,
by measurement, with no model veto anywhere.

---

## 2. THE `r122` DELTA — `24TRIP-P19` / `G0.14`: SOUND BY RUN, NO FINDING

My own pass-150 finding, fixed by `r122`. Falsified three ways, all executed in `/tmp/p151` and `/tmp/p151-s2`:

- **The defect state S2 is CLOSED.** Reproduced pass 150's silent-GREEN exactly — rename
  `TestG10_EverySection3TripwireHasALine` → `TestG10_MembershipHoldsRenamed` (a full rename, so the
  unanchored `-run` regex selects nothing) **and** delete the `meta-gate-membership` obs line, keeping its
  `declaredIndex` entry. Pre-fix that was `just tripwire` **EXIT 0, "deterministic subset GREEN"**. At HEAD:
  **EXIT 1**, `TRIPWIRE FAILED: the membership meta-gate G0.10 red …`. Membership can no longer be retired
  in silence.
- **The control holds.** `just tripwire` at HEAD unmodified: **EXIT 0**, 37 observation lines each printing
  its own count. The fix is not a permanent red.
- **`G0.14` itself is green and its teeth bite.** `go test -tags gate -run TestG14 ./gates/D0/` **ok 1.399s**.
  All three recorded mutants **RED, green-before**, via `scripts/mutants.sh --apply`, tree byte-clean after
  each: `g14-backstop-trusts-the-exit-code` (restore the one-liner), `g14-count-the-package-event` (count the
  package `pass` instead of the test's), `g14-vacuity-guard-accepts-zero` (lower the threshold).
  `--verify-coverage gates/D0`: **all 96 recorded mutants still apply**, MISSING only the three
  long-recorded holes (`TestG03c`, `TestG03p`, `TestG03p2`) — `G0.14` is covered, no new hole.

**Right-reason check (the move the reviewer's own re-run does not supply):** `G0.14` does not text-scan for a
run-count guard — it **executes** the shipped backstop twice, once as it ships (control, which doubles as the
referent check the backstop never had) and once as a temp-dir copy with the test name substituted for one
that resolves to nothing. It observes the effect, not a proxy, which is the correct answer to a finding whose
whole content was *"the exit code is a proxy."* The counter is an exact-name match on the top-level `pass`
event, so a subtest event, the package-level event and a suffix-renamed test all fail to satisfy it — the
failure direction is closed, not open. Recorded as a non-defect: a *suffix* rename now reds the round even
though the test ran, which is fail-closed and forces a deliberate re-point (the script's own error text says
so).

**On my own pass-150 report:** it stands. `r122`'s gate and CONTRACT independently reach the same conclusion
about `REVIEW-r120` HOLE 2 (the "redundant" obs line was not redundant), which I had already corrected.

---

## 3. `G-SWS` AND THE BUILDER'S BLOCK — VERIFIED, NOT RE-FILED

`REPORT-24GROUND-Q1-SWS-builder.md` reports `G-SWS` **BLOCKED**. Its load-bearing claims re-measured here:

- `G-SWS` is RED at HEAD for the right reason — confirmed by run; `ChunkBacksClaim` returns **true** for both
  within-sentence recombination arms (`"Valve B opens at 300."` against *"Valve A opens at 300 and valve B
  opens at 500."*) and true for both floors. Cleared.
- The seam offers no `ctx`, no `error`, no engine and no installation point — confirmed by reading the frozen
  signature. The builder's R1/R2 remediation (an `Entailer` seam driven by a scripted fixture for the wiring,
  a `livegate` twin for the discrimination) is the `docs/08` §2/§3 precedent applied correctly.

**Builder HOLES 1–5 are already surfaced in a committed report and are NOT re-filed** (pass-148 discipline).
Two of them acquire new weight from §1 and that is recorded there rather than duplicated: HOLE 3 (a model
veto makes `:105` model-dependent) — `:105` is already false today, measured; and the whole block (`G-SWS`
cannot be greened by the mandated mechanism) sits downstream of the coverage gap, since a veto installed at
`ChunkBacksClaim` does not govern the path that produced the live fabrication.

One thing the report does not say, recorded as an observation rather than a finding: **`G-SWS`'s two floor
arms cannot fail at HEAD**, because the shipped veto admits all four cases. They are load-bearing only against
a *future* blanket-refusal fix. That is the correct shape for a driving gate and the CONTRACT §4 owed-mutant
row covers it — noted so a later pass does not mistake their green for information.

---

## 4. §3 TRIPWIRES — ALL FIVE RE-EXECUTED, AND T1's SE ARMS ARE LIVE AGAIN

| # | property | verdict this pass |
|---|---|---|
| T1 | the seal fails closed | **LIVE GREEN — the ~8-round staleness is BROKEN.** `TestG_L23a_SoftwareKeyRefused` PASS (software P-256 wrapping key refused) **and the SE-resident arms actually ran**: `TestG_L23b_SESealRoundTrip` PASS 0.02s (*"wrapping key SE-resident"*), **`TestG_L23c_TamperFailsClosed` PASS 0.01s** (*"tampered sealed blob REFUSED, no degrade-to-open"*), `TestG_L23d_CryptoShred` PASS 0.01s. These SKIPPED "SE unavailable (unsigned/unentitled)" from pass 138 through pass 150. `TestG_L23n_NoRouteUnwrapsUnderNonEnclaveKey` ok. **The core tamper-fails-closed tripwire has a genuine SE-resident proof today** — first since 2026-07-28. |
| T2 | the sandbox denies network | **LIVE GREEN by enforcement.** `TestG12a_NetworkDeniedByEnforcement` PASS 0.10s; `TestG12j_ReadContainedByEnforcement` PASS 2.15s (real Seatbelt, `-tags 'gate livegate'`). |
| T3 | provenance never launders | GREEN. `TestG12g_SandboxProvenanceIsComputedOnly` ok 0.145s. **The ORIGIN half is the subject of §1** — no tier promotion was observed, but a *measured* class the corpus does not support is the same family's other door, and it is open. |
| T4 | the record is append-only | GREEN. `TestG22a_RecordIsAppendOnly` ok 0.330s; `TestG22g_RecordRefusesRawDML` ok 0.211s. |
| T5 | no unauthenticated file read on loopback | GREEN. `TestGStoreI_TraversalTagFailsClosed` ok 0.302s. |

Plus the deterministic subset: `just tripwire` **EXIT 0**, 37 observation lines with their own counts.

---

## 5. §4b — THE INTENT PASS

`docs/00-PRODUCT.md` re-read **from the file**, not from memory, before judging any unit. My working summary
matched it on the tripwire set, the provenance rule and the fail-closed compute invariant — **no prover
self-drift to report this pass**, with one thing worth stating: I had carried "`:47` is gated" as settled
background, and re-reading `:105` (*"model-independent and already gated"*) against the code is what turned
the `G-SWS` audit into §1. The compressed summary was not wrong about the *sentence*; it had stopped asking
whether the sentence was still true.

`G0.14` traces to `docs/00` §3 directly (the tripwire index is what makes "fails closed" observable per
round) — **intent-convergent**, no operator row. `G-SWS` traces to `docs/00:47` directly — convergent, and
the builder's block is an honest report of an under-specified exam, not drift.

`24GROUND-P12` is **intent-convergent in the strongest sense**: it does not propose new capability, it
observes that an IMMUTABLE `docs/00` invariant the project believes is held is not held, on the primary path,
by measurement. The operator-facing consequence for `24GROUND-Q1`'s scope is carried inside the row (§1 last
subsection) rather than as a separate question row, because it is a fact about coverage rather than a
judgement about intent — Dave decides what it means for the redirect.

---

## 6. PROBE CLASSES RUN THIS PASS (the guard on my own blind spot)

1. **Veto-coverage / call-site census** (NEW this arc, and the one that found §1) — for a rule with "ONE
   home", enumerate every caller and ask *which inputs actually reach it*, rather than auditing the rule.
2. **End-to-end composition through the real served wire** with the sanctioned deterministic fixture model —
   real guard, real known-set, real assembly, real SSE envelope.
3. **LIVE model behaviour probe** — real ingest, real boot, real `olmo3-instruct:7b`, adjudicated by hand
   against the corpus text rather than by the very veto under audit.
4. **Defect-state reproduction** — re-running my own pass-150 silent-GREEN state against the landed fix.
5. **Mutant teeth by run + right-reason/effect-vs-proxy check** on the reviewer's three new `G0.14` mutants,
   plus `--verify-coverage`.
6. **Tripwire re-execution** (all five, T1's SE arms reached for the first time in ~8 rounds).
7. **§4b intent self-check** against the frozen file.

**NOT run, so the gap is visible:** no `/v1/report` end-to-end probe (the same `attribute` shape at
`verbs.go:335` is argued from the source, not measured); no corpus-plant / injection probe this pass; no
sandbox-escape beyond the tripwire; no ingestion or provisioning probe; no census of the *other* `docs/00`
invariants for the same coverage question §1 asks — **that last one is the standing residual for the next
pass: `24GROUND-P12` is what happens when a rule is given one home and nobody re-checks which callers walk
past its door. It is worth asking of `guard.Screen`, of `Citable`, and of every other "the ONE place this
lives" in the tree.**
