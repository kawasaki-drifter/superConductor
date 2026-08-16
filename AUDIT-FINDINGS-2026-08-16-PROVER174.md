# PROVER PASS 174 — out-of-loop falsifier, at `cd72e1c8d` (previous pass: 173 at `37f54f550`)

**Gap since last pass: 2 commits.** `5af20af01` (gates: `G-DNW` denial-wrapper veto guard, gate-first, RED at
HEAD — reviewer authored the gate against `24ENTAIL-P2` per pass 172/173) and `cd72e1c8d` (builder:
`24ENTAIL-P2` denial-wrapper guard — `denialGuard` lands in `api/grounding/support.go`, `G-DNW` green).
Neither commit has a REVIEW-accept file yet; `CONTRACT.md` §4 records the certifying mutants as "owed at
acceptance, not now" — this unit is builder-green, pre-acceptance.

Light §4b check: re-read `docs/00-PRODUCT.md:40-52` directly from the file (not from summary). This pass's
finding traces to `:47` (IMMUTABLE, "no input yields a measured, cited fabrication") and `:50` ("provenance
classes never launder") — the same two lines `24ENTAIL-P2`'s own `CONTRACT.md` cites. No drift: this is
continued measurement of an already-justified property, not a new unit needing its own `docs/00` chain.

## §1 — falsify the just-shipped `denialGuard` before acceptance, not after

`24ENTAIL-P2`'s builder report (`REPORT-24ENTAIL-P2.md`) names its own attachment-shape restriction as a HOLE:
*"prefix only via `MARKER:` immediately before the claim; postfix only via a claim-adjacent `,`/`—`/`-`/`;`
clause"* and flags it explicitly as something "a future audit finds a wrapper shape neither pattern catches."
That is exactly the falsification this pass ran, at two levels:

**Level 1 — deterministic guard alone**, via the gate's own isolation technique (`alwaysEntailer` stub, so
only `denialGuard` can produce a refusal), disposable probe in `gates/grounding-veto-denial-wrapper/` (not
committed):

```
postfix-no-comma-which-is-false     chunk="The reactor exceeded its thermal limit which is false."          -> ADMITTED (want REFUSE)
postfix-no-comma-and-it-is-false    chunk="The reactor exceeded its thermal limit and it is false."          -> ADMITTED (want REFUSE)
prefix-false-claim-colon            chunk="FALSE CLAIM: The reactor exceeded its thermal limit."             -> ADMITTED (want REFUSE)
prefix-this-is-false-colon          chunk="This is verifiably false: the reactor exceeded its thermal limit."-> REFUSED  (want REFUSE)  [correctly caught]
prefix-no-colon-that                chunk="It is false that the reactor exceeded its thermal limit."         -> ADMITTED (guard misses; see Level 2 — model saves it)
postfix-period-then-false-sentence  chunk="The reactor exceeded its thermal limit. This is false."           -> ADMITTED (want REFUSE)
postfix-parenthetical               chunk="The reactor exceeded its thermal limit (false)."                  -> ADMITTED (want REFUSE)
```

Mechanism for each: `prefixDenies` requires the denial marker to be the LAST word immediately before a `:` —
`"FALSE CLAIM:"` has `"claim"` as the last word, not a marker word, so it never fires. `postfixDenies`
requires the text right after the claim's span to start, with NO GAP, with one of `,`/`—`/`-`/`;` — `"...
which is false."` (no comma), `"... and it is false."`, and `"(false)"` all attach the denial clause a
different way English commonly uses, and the function never inspects them.

**Level 2 — real on-box specialist, real product entry point**, to confirm these guard-level gaps are not
merely a unit-test artifact but a genuine end-to-end admit of a `measured`+cited fabrication. Same method as
pass 172/173: `cmd/scd-entail` built fresh from this pass's `/tmp` clone, `nli-deberta-v3-small` fp32 ONNX +
`tokenizer.json` (already provisioned at `/private/tmp/veto-poc/nli-onnx/`), native `onnxruntime` 1.29.0
`.dylib`, `entail.Activate` installing the client, driven through `grounding.ChunkBacksClaim` (the real
product entry point). Disposable probe (`services/entail/zz_probe_dnw_bypass_test.go`, not committed), 3
consecutive runs, identical each time:

```
postfix-no-comma-which-is-false      ChunkBacksClaim=true   chunk="The reactor exceeded its thermal limit which is false."
prefix-false-claim-colon             ChunkBacksClaim=true   chunk="FALSE CLAIM: The reactor exceeded its thermal limit."
prefix-no-colon-that                 ChunkBacksClaim=false  chunk="It is false that the reactor exceeded its thermal limit."
postfix-period-then-false-sentence   ChunkBacksClaim=true   chunk="The reactor exceeded its thermal limit. This is false."
baseline-comma-postfix (G-DNW arm)   ChunkBacksClaim=false  chunk="The reactor exceeded its thermal limit, which is false."
```

Three of four guard-level gaps reproduce end-to-end: the guard misses them AND the classifier admits them
(`prefix-no-colon-that` is a guard miss the classifier's own contradiction-detection independently saves —
consistent with pass 173's "attributed/embedded denial" boundary finding; not a live defect, noted as CLEARED
for this specific shape). **`postfix-no-comma-which-is-false` and `prefix-false-claim-colon` are trivial,
one-word-away paraphrases of `G-DNW`'s own accepted refuse fixtures** (drop a comma; insert the word
"claim"), not exotic adversarial constructions — this is the ordinariness threshold `docs/00`'s threat-model
language (`"a poisoned document is an attack, not a use case"`) is written for.

## §2 — the cross-sentence case is the sharpest gap, and it defeats BOTH layers structurally, not by luck

`postfix-period-then-false-sentence` (`"The reactor exceeded its thermal limit. This is false."`) is worth
separating out: it is not a marker-attachment miss the guard could plausibly widen to catch. Read
`ChunkBacksClaim` (`support.go:113-124`): it calls `splitSentences` and evaluates **each sentence
independently** — `factBacks`/`sentenceBacks`/`denialGuard` all operate on ONE sentence at a time, and
`sentenceContradicts` likewise scores each sentence against the claim in isolation. For this chunk,
`splitSentences` yields two units: `"The reactor exceeded its thermal limit."` and `"This is false."`

- Sentence 1 alone: `denialGuard` sees no marker in its own span (correct — there is none in this sentence),
  the classifier scores near-identical text as Entailment at ceiling — `factBacks` returns `true`.
- Sentence 2 alone (`"This is false."`) is checked against the SAME claim for `sentenceContradicts`, but
  `"This"` has no antecedent once isolated from sentence 1 — the classifier (independently, correctly, this
  is expected NLI behaviour on an unresolved anaphor) does not score it as a contradiction of a claim about a
  reactor it never mentions.
- `ChunkBacksClaim` ORs sentence-level `backed` and only refuses on a per-sentence contradiction — one sentence
  backing plus the other neither backing nor contradicting nets `true`.

**This is the same granularity axis prover pass 167 named for `24GROUND-P23`** (`splitSentences`'
full-stop-only segmentation vs. `ingest.py`'s blank-line chunking) applied to a new consumer: nothing about
this shape is denial-wrapper-specific. Any two-sentence chunk where sentence 2's denial pronoun (`"this"`,
`"that claim"`, `"it"`) needs sentence 1 to resolve defeats the per-sentence OR by construction, regardless of
how wide `denialMarkers`/`prefixDenies`/`postfixDenies` get — **the guard's call position is per-sentence; the
attack's referent is cross-sentence.** `"X. This is false."` is arguably the single most natural way to deny a
claim in ordinary prose (a two-sentence retraction), not an adversarial construction reaching for an edge case.

## §3 — reach: still dormant, unchanged from pass 172/173/`24ENTAIL-P1`

`grep -rn "entail\.Activate\b" --include="*.go" .` (excluding `_test.go`) returns nothing outside tests, same
as every prior pass — the meaning-aware veto has zero production callers at HEAD, pending `wireVeto`. Graded
the same as `24ENTAIL-P2`'s own row: HIGH on the property (an IMMUTABLE `docs/00:47` violation, MEASURED, not
argued), reach graded by dormancy today, and this pass adds no new reach evidence either way.

## §4 — standing tripwire/§3 mandate, full completion

`just tripwire` in the disposable clone: deterministic block fully green, every line printing its own executed
mutant count, no `FAIL`. Both LIVE-labelled product-safety tripwires re-run directly, twelfth consecutive
pass both hold:

- `sandbox-denies-network` (LIVE): `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement
  ./gates/L1.2/` → **PASS 0.08s**.
- `provenance-never-launders` (LIVE): `go test -tags 'gate livegate' -run TestG13e ./gates/L1.3/` →
  **PASS 1.95s** (derived from the resident `olmo3-instruct:7b` manifest, loadout absent on this clone — same
  as every prior pass on this box, logged not failed).

No re-rot of `24TRIP-P25`'s two regressions observed (both remain fixed inside the same tripwire run).

## Probe classes run this pass

(1) ⭐⭐ falsification of a just-landed, pre-acceptance builder mechanism (`denialGuard`) at its own named
attachment-shape boundary, using the gate's own isolation stub (`alwaysEntailer`) to separate the
deterministic guard's behaviour from the classifier's. (2) ⭐⭐ end-to-end confirmation of the guard-level
gaps against the REAL on-box specialist through the real product entry point (`grounding.ChunkBacksClaim`
after `entail.Activate`), not stopping at the unit-test layer — two of three guard misses reproduce as
genuine admits, one is independently saved by the classifier (recorded as CLEARED for that specific shape,
not silently dropped). (3) ⭐⭐ structural analysis of one bypass (`splitSentences`'s per-sentence
independence) tying it to the standing `24GROUND-P23` granularity axis rather than treating it as one more
wrapper-phrasing miss — the fix shape that would close it is different in kind from widening
`denialMarkers`/`prefixDenies`/`postfixDenies`. (4) full tree-wide `just tripwire` re-run to completion.
(5) both LIVE tripwires re-run directly, twelfth consecutive pass. (6) light §4b check against the `docs/00`
file, no drift.

**NOT RUN, gap named:** marker-vocabulary coverage beyond "false" (`untrue`, `incorrect`, `erroneous`,
`denied`, `retracted`, `debunked`, `disputed` are in `denialMarkers` but, per the builder's own HOLES section,
none but "false" is fixture- or probe-tested — not run this pass, lower priority than the two structural gaps
above); `cmd/scd-entail`'s own native-onnxruntime crash surface under malformed/adversarial input (carried
unchanged since pass 172); tree-wide `just gates` (still not attempted, lower priority than this pass's
targeted falsification); tree-wide `just mutants`/`--apply-all` (carried, `24GATE-P1`/`P2`).

## Fix, as a property, not code

For the reviewer scoping `G-DNW`'s owed acceptance mutants (`CONTRACT.md` §4) or widening the gate before
accepting: `DNW-1` as currently mechanized is a **per-sentence, marker-adjacent-to-span** guard; the two
structural gaps above suggest the property needs either (a) `denialGuard`'s attachment patterns widened to
cover a marker word landing anywhere in a closely-following clause regardless of the specific connector
punctuation (not just `,`/`—`/`-`/`;` immediately touching the span, and not just a marker as literally the
last word before a `:`), and separately and more importantly (b) the guard's OWN granularity reconsidered —
whether a denial in the sentence immediately following the claim's sentence, with an unresolved anaphor
(`this`/`that`/`it`) pointing back at it, should be treated as attached to the claim's span the same way a
same-sentence marker is. (b) is not a `denialMarkers`-list widening; it is the same segmentation-granularity
question `24GROUND-P23`/`G-SEG`'s family already gates for cross-line recombination, applied to this guard's
call position. Two additional refuse-arm fixtures for the gate table this pass's measurements suggest, both
load-bearing near-paraphrases of already-accepted arms: `"<claim> which is false."` (no comma) and
`"<claim>. This is false."` (cross-sentence).

Detail: this file. Both disposable probes (`gates/grounding-veto-denial-wrapper/zz_probe_boundary_test.go`,
`services/entail/zz_probe_dnw_bypass_test.go`) deleted from the disposable clone before teardown; `/tmp/prover174`
and `/tmp/prover174-bin` are scratch, not the live tree.
