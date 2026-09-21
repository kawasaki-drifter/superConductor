# AUDIT-FINDINGS-2026-09-21-PROVER186 — out-of-loop falsifier pass 186

Previous pass: 185 at `f5f7921aa`. This pass: HEAD `0aebf037a`. Range covers 22 commits: `gates/grounding-
scope-baseline` (G-SBL, r173/174), `gates/grounding-scope-baseline-fronted` (G-SBLF, r175/178a), `gates/L5.7`
(Unified shell, r176/177 — not falsified this pass, see NOT RUN below), and the `grounding-frame-position`/
`grounding-frame-punctuation` re-recording (r178b).

## 1. What I falsified

The newest lexical-veto code in the tree is `api/grounding/support.go`'s `dropsScopeAdjunct`/
`dropsFrontedAdjunct`, which SBL-1/SBL-2 (D-13) and SBLF-1/SBLF-2 (D-14) extended this round with a
baseline/exceptional-condition discriminator: a claim carrying a `nominal`/`rated`/`typical` flag word
(`hasValueFlag`, computed once over the CLAIM's own token set) exempts a sentence's scope adjunct from the
drop-detection loop if the adjunct's head is immediately followed by a word in the closed
`baselineConditionMarkers` set (`standard`, `normal`, `typical`, `nominal`, `rated`, `usual`, `ordinary`,
`design`, `specified`, `average`, `routine`).

**The seam I probed:** `hasValueFlag` is computed from the CLAIM's tokens only, with no check that the flag
word is attached to, or even describes, the SAME value the adjunct being exempted modifies. That is exactly
the shape of seam this role exists to find — two correct-in-isolation functions (SBL-1's carve-out, and the
pre-existing per-sentence coverage/order conditions) composed across a boundary neither owns.

### Probe 1 — direct claim-side flag injection (single fact)

Hypothesis: a claim could assert a flag word ("nominal") the SOURCE never used at all, purely to trip
`hasValueFlag`, and ride a real exceptional-condition adjunct's baseline-marker collision (`design`,
`specified`) to admission.

```
chunk: "The pressure is 47.3 bar under design conditions."
claim: "The nominal pressure is 47.3 bar."
```

**REFUSED.** Traced the reason: condition (1), CONTENT COVERAGE, refuses first — `"nominal"` is a claim
content token absent from the chunk's token set, independent of condition (6) entirely. `dropsScopeAdjunct`
was never even reached in a way that mattered; `ChunkBacksClaim` was already `false`.

### Probe 2 — cross-fact borrowed flag word (conjunction-joined, no period)

Coverage means the flag word must appear SOMEWHERE in the same `splitSentences` unit. Per `24GROUND-P38`
(my own prior pass), `splitSentences` does not split on a coordinating conjunction — an "and"-joined,
no-period sentence is ONE unit to `sentenceBacksClaim`. So: can a claim borrow a flag word from one clause of
such a sentence and attach it to a DIFFERENT clause's value, riding a `design`/`specified`-headed
exceptional-condition adjunct on that second clause?

```
chunk: "The primary loop operates at a nominal pressure of 47.3 bar under standard load, and the secondary
        loop reaches a pressure of 61.5 bar under design conditions."
claim: "The nominal pressure of the secondary loop is 61.5 bar."
```

**REFUSED.** Direct calls confirmed WHY, isolating condition (6) from the rest: `dropsScopeAdjunct(chunk,
assertedTokens(claim))` returns `false` — i.e. condition (6) truly does NOT catch this; both the genuine
baseline adjunct ("standard") and the genuinely exceptional one ("design", attached to the wrong clause) get
exempted by the same claim-wide `hasValueFlag`, confirming the seam is real. But condition (3) (ORDER /
RELATION) independently refuses: the claim's bigram `(pressure, secondary)` does not occur in the chunk (the
chunk only ever has "pressure" adjacent to a number, never to "secondary"), and `admitsBlockRelocation`
(SUP-2's fallback) does not accept the shape either — no single contiguous block relocation explains the
claim. **Condition (6)'s new exemption is exactly as wide as hypothesized; conditions (1) and (3) both
independently backstop it for every construction tried.**

### Probe 3 — same shape via the fronted gatekeeper (SBLF)

```
chunk: "Under design conditions, the pressure is 47.3 bar."
claim: "The nominal pressure is 47.3 bar."
```

**REFUSED** — same reason as Probe 1 (coverage: "nominal" not in chunk).

**Cleared, recorded so the next prover does not re-run blind:** all four constructions above, condition (6)'s
`hasValueFlag` exemption confirmed genuinely value-untethered by direct unit call, but never independently
sufficient to fabricate past conditions (1)/(3)/(4)/(5) in every shape tried. This is not a closed proof for
every possible sentence — only what four constructed adversarial probes could not break — and is recorded as
a cleared class, not a soundness claim.

## 2. What I found instead: a self-disclosed, unrouted, unstruck false safety claim

While probing (1)/(3)'s backstop behaviour I ran the tree's own standing non-gate regression instrument,
`api/grounding/zz_p17_punctuation_cost_probe_test.go` (`TestP17Cost_WhatBoundingByTheClaimCostOnTheSHIPPED-
Corpus`, kept from the `24GROUND-P17` arc specifically to catch a REFUSED→ADMITTED regression over every
contiguous projection of the shipped corpus):

```
$ CGO_ENABLED=1 go test ./api/grounding/... -run TestP17Cost
...
    P17 PROBE: the monotonicity proof in api/grounding/support.go condition (6) is FALSE — 48 span(s) went
    REFUSED -> ADMITTED. The claim that G-FPP-c and the accepted refuse arms are safe by construction rests
    on that proof, and it must be struck from the comment and from REPORT-24GROUND-P17-builder.md if this
    ever fires.
--- FAIL: TestP17Cost_WhatBoundingByTheClaimCostOnTheSHIPPEDCorpus (0.04s)
FAIL
FAIL	superconductor/api/grounding	1.618s
```

This is RED at HEAD, `t.Fatalf` not a log line. The probe's own doc comment (lines 130-137) is explicit about
what firing means and what must happen: *"G-FPP-c and every refuse arm of G-FRC/G-FPS ride on that [proof]…
If it is ever false… it must be struck from the comment and from REPORT-24GROUND-P17-builder.md if this ever
fires."*

**It fired. Neither strike happened.**

- `REPORT-24GROUND-P17-builder.md:133-134` still reads: *"The 0 is asserted, not logged. It is §1's
  monotonicity proof, and `G-FPP-c` plus the accepted refuse arms of `G-FRC`/`G-FPS` are claimed safe *by
  construction* on its strength."* No correction, no addendum, no strikethrough, no pointer to the fact this
  premise is now known false.
- `api/grounding/support.go:2571`'s comment still names "the 24GROUND-P17 monotonicity proof in this file's
  header" as live authority, two commented paragraphs above the exact `SBL-1` code (added this same range)
  that broke it.

**Not hidden — self-disclosed twice, and dropped both times:**

- `REPORT-grounding-scope-baseline-builder.md` §"3. The non-gate P17 monotonicity probe is now red, by
  design, with a residual named above" names it precisely, quotes the probe's own instruction verbatim, and
  ends: *"a decision on `zz_p17_punctuation_cost_probe_test.go`'s now-false monotonicity assertion (Hole 3) —
  strike it, narrow it to exclude the SBL-carved class, or leave it as a standing documented residual."*
  Explicitly left as reviewer-lane work, not a builder's call.
- `REPORT-grounding-scope-baseline-fronted-builder.md:96,130` re-confirms it RED, unchanged, one round later.
- `REVIEW-r178.md` — the reviewer's own acceptance write-up for this exact range, which DOES handle Hole 1
  (`b1T_trailing_shipped` re-recording) and Hole 2 (`GFPPc`/`c5` re-recording) in full detail — contains
  **zero** mentions of "P17", "Hole 3", or "monotonicity". Verified by `grep` over the file, not by sampling.

This is `24CONF-P13`'s exact recurring shape ("the ledger-drift class the fourth audit pass named recurred
this range, on a higher-severity row, and a lane self-flagged it mid-range without any correction
following") — but on a higher-stakes artifact than a markdown scope line: an executable, self-instructing
test failure that names three other already-accepted units' safety argument by name, still sitting
uncorrected in the committed tree two full reviewer rounds after it was first disclosed.

## 3. Characterising the 48, so the next reader does not have to re-derive it

Independently confirmed the builder's own characterisation rather than taking it on faith: all 48 are
contiguous prefix/suffix substrings of the single shipped `coolant-spec.txt` sentence ("The primary coolant
loop operates at a nominal pressure of 47.3 bar under standard load.") that retain the literal token
`"nominal"`. None touch any other corpus sentence. This bounds the finding: it is a real, understood residual
of a deliberate, self-aware fix — not a fresh, broad fabrication surface. My own Probes 1-3 (above), aimed at
the real exported `ChunkBacksClaim` rather than the probe's synthetic contiguous-substring universe, could
not turn it into a live fabrication in four attempts, each independently backstopped by conditions (1) or
(3). **The severity of this finding is the unstruck claim and the routing gap, not a demonstrated live
fabrication.**

## 4. Why the gate/mutant loop and `just tripwire` both miss it

`zz_p17_punctuation_cost_probe_test.go` is deliberately non-gate (its own file header, quoting `PROMPT-BUILD
§3`: "reds nothing and certifies nothing; `gates/` decides done"), lives in `api/grounding/` rather than
`gates/`, and `justfile`'s `tripwire` target has no line referencing `api/grounding` or any `grounding-*`
package anywhere in its enumerated selection (confirmed by `grep -n "api/grounding\|grounding-support\|
grounding-scope-baseline" justfile` — zero hits). This is the identical visibility floor `24CONF-P15` named
for the sibling-`gates/*` collision class one pass ago; this finding shows the same floor also swallows a
probe that EXPLICITLY SELF-INSTRUCTS a correction on failure, which is a stronger case for closing the gap
than a silent collision is.

## 5. Tripwires (§3), all executed this pass

- `sandbox-denies-network` (LIVE): `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement
  ./gates/L1.2/` → **PASS**.
- `provenance-never-launders` (tier, LIVE): `go test -tags 'gate livegate' -run
  TestG13e_MlxLabelledSwapStillRefused ./gates/L1.3/` → **PASS**.
- `record-append-only`: `go test -tags gate -run TestG22a_RecordIsAppendOnly ./gates/L2.2/` → **PASS**.
- `no-unauthenticated-file-read`: `go test -tags gate -run TestGStoreI_TraversalTagFailsClosed ./gates/STORE/`
  → **PASS**.
- `seal-fails-closed`: **UNREACHABLE-THIS-PASS** (standing — this is a non-interactive sandboxed session with
  no console/hardware access; consistent with, not newly worse than, prior passes' own mark).
- `just tripwire` → deterministic subset GREEN, fresh run this pass.
- `sh scripts/citations.sh --check` → violations=0 (cited=356 resolving=351).
- `sh scripts/lineage.sh --check` → violations=0, files=375.
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → ok.

## 6. §4b — intent check

Re-read `docs/00-PRODUCT.md` §2/§3/:47 before judging. `24CONF-P16` reaches the same IMMUTABLE line
(no-fabrication) as every grounding finding this arc, via the safety-warrant chain the probe itself states
("G-FPP-c and every refuse arm of G-FRC/G-FPS ride on that [proof]") — not a scaffolding chain, and no drift
detected in my own working summary against the file this pass.

## PROBE CLASSES RUN THIS PASS

1. Direct adversarial construction against the newest code (`hasValueFlag`'s claim-side/value-untethered
   seam), three shapes, against the REAL exported `ChunkBacksClaim` (not a proxy).
2. Isolating direct calls to the unexported `dropsScopeAdjunct`/`dropsFrontedAdjunct` to separate condition
   (6)'s own behaviour from the other conditions backstopping it — confirmed the seam is real, and confirmed
   which OTHER condition closes it, rather than reporting a bare "still refused."
3. Cross-fact conjunction-joined construction, the same fact-boundary shape as my own prior `24GROUND-P38`,
   applied to the NEW SBL/SBLF mechanism rather than `admitsBlockRelocation`.
4. Execution (not reading) of the tree's own standing non-gate regression probe, cross-checked against two
   builder reports' transcripts rather than trusted from them.
5. Independent re-verification of the 48-count's own characterisation (which corpus sentence, which token)
   rather than citing the builder's number unchecked.
6. Full §3 tripwire re-execution, all five, both reachable LIVE ones actually run.
7. §4b re-check against the frozen `docs/00` file.

## NOT RUN, gap visible

- `gates/L5.7` (Unified shell) — the largest unit landed this range — was not falsified this pass at all; it
  is a SwiftUI/frontend unit and this pass's probes were entirely Go-side. A future pass should treat it as
  unaudited, not cleared.
- No live model draw against the SBL/SBLF-extended veto (a real generator producing a "design conditions"
  paraphrase, rather than a hand-constructed one).
- Comma/semicolon-joined variants of the cross-fact construction (only "and", no-period was tried).
- Whether any OTHER non-gate probe in the tree, besides this one, similarly self-instructs a correction that
  has since gone unrouted — this pass checked the one the P17/SBL trail led to, not a sweep for siblings.
