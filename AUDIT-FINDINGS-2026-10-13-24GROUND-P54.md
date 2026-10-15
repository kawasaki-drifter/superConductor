# AUDIT FINDINGS — 2026-10-13 — `24GROUND-P54` (PROVER PASS 211)

## Where

`api/grounding/support.go` — `sharesTopicalContent` / `topicalTokenSet` (CWP-3's precondition, added this
window against `24GROUND-P51`/`D-35`, accepted as part of `gates/grounding-contradiction-wire` (`G-CWP`)) ×
`sentenceContradicts` (the function `sharesTopicalContent` gates) × `structuralStopwords` (the pronoun
exclusion list that makes this structural rather than incidental).

## The property claimed

`CONTRACT.md` §1 `CWP-1`/`CWP-3` (`gates/grounding-contradiction-wire/CONTRACT.md`): "a chunk containing a
sentence that genuinely, directly contradicts the claim must not ground that claim, under whichever
Entailer backend is installed, including the real on-box specialist" — and the companion fix (`CWP-3`,
`D-35`) must discriminate on topicality, "mirroring `entityGuard`/`claimContentFloor`'s own posture for the
admission side," so that a bare Contradiction-label-plus-threshold check does not poison chunks whose second
sentence merely shares no subject matter with the claim.

## The effect measured

**`sharesTopicalContent` is bag-of-words exact-token-string overlap** (`topicalTokenSet` over
`contentTokens`, minus `genericVerbs`) — no pronoun resolution, no synonymy, no coreference of any kind.
`structuralStopwords` already strips every personal/demonstrative pronoun (`it`, `its`, `this`, `that`,
`these`, `those`, `they`, `them`, `their`, …) as a stopword on BOTH sides of the comparison. The consequence:
**a second sentence that refers back to the claim's subject by pronoun alone shares zero tokens with the
claim by construction**, so `sharesTopicalContent` returns `false`, `sentenceContradicts` returns `false`
without ever consulting the Entailer, and the chunk is **ADMITTED** — even when the sentence is a genuine,
high-confidence, same-subject contradiction.

MEASURED (disposable white-box probe, `api/grounding/zzprover211_test.go`, package `grounding_test`,
real on-box entailer activated via `gates/entail-pin/loadout-entail.json`'s pins — the same pin `G-CWP`'s own
test activates — deleted after; `git status --short` clean before/after):

```
chunk = "The main valve is open. It is now fully closed."
claim = "The main valve is open."
direct client.Entails("It is now fully closed.", "The main valve is open.")
  -> label=Contradiction(2), prob=0.9709435853411084
grounding.ChunkBacksClaim(chunk, claim) = true   (ADMITTED; want false)

chunk = "The primary seal holds under load. It fails completely at peak pressure."
claim = "The primary seal holds under load."
direct client.Entails("It fails completely at peak pressure.", "The primary seal holds under load.")
  -> label=Contradiction(2), prob=0.9096282874189192
grounding.ChunkBacksClaim(chunk, claim) = true   (ADMITTED; want false)
```

Both pairs: the real backend argmaxes Contradiction at 0.91–0.97 confidence — well above the 0.5 threshold
and far above the "model-miscalibration-on-unrelated-pairs" band CWP-3's own CONTRACT names (its own
`G-CWP-ctl` unrelated-pair control sits at `prob=0.91` too, which is why I checked these are not merely
re-finding that control: both pairs here ARE genuinely, textually contradictory on their shared subject —
the pronoun's referent — not unrelated pairs the model miscalibrates on). `sharesTopicalContent` on each
sentence-2/claim pair returns `false` by direct construction: `contentTokens("It is now fully closed.")`
strips `"it"`/`"is"` as `structuralStopwords`, leaving `{"now","fully","closed"}`, none of which match
`contentTokens("The main valve is open.")`'s `{"main","valve","open"}` (`"the"`/`"is"` likewise stripped).
No `genericVerbs` entry is even reached — the gate never gets that far.

**Control confirmed non-regressed:** re-ran `TestGroundingContradictionWire` (the accepted gate) unmodified
after the probe — all four arms (`G-CWP-neg`, `G-CWP-ctl`, `G-CWP-ctl-genericword`, `G-CWP-sanity`) still
PASS. This finding does not touch any row the unit's own fixture varies; the pronoun-reference shape is
simply never exercised by it.

## Why the gate and its mutant both missed it

`CONTRACT.md` §1's `CWP-3` corollary states the fix must thread between two *named* naive mechanisms
(bare entity identity, bare content-token identity) and supplies exactly one control for each — `G-CWP-neg`
(no entity, must still poison) and `G-CWP-ctl-genericword` (shared generic verb only, must not poison). No
residual, no arm, and no control in either the CONTRACT or the mutant set varies *how the second sentence
refers to the claim's subject* — every fixture row restates the subject by its own name a second time
(`"The seal... The seal..."`, `"Valve B... Valve B..."`). The CONTRACT's own analysis frame (naive entity
match vs. naive token match) has no category for "correct reference, wrong surface form," so a fix that
satisfies both named controls by exact-string membership looks complete against the stated adversarial pair
while remaining silently inert on the single most common way English prose continues a sentence about the
same subject: a pronoun. This is the same structural shape `24GROUND-P19`/`24GROUND-P21`/`entity_test.go`'s
own history already established for `contentTokens`-based matching elsewhere in this file (a membership
test over surface tokens is not a membership test over referents) — CWP-3 reintroduces it in a new
function without inheriting any of that history's fix.

## Reachability / blast radius

**Backend-dependent, Entailer-gated** (unlike `24GROUND-P50`/`P52`'s adjunct-guard findings, which run
ahead of either backend): this specific defect requires the real on-box entailer to be installed and to
correctly argmax Contradiction on the pronoun pair — which it does, measured above, at high confidence. It
reopens exactly the HIGH-severity gap `24GROUND-P44` originally found and `G-CWP` exists to close, for the
single most ordinary sentence-continuation construction in English technical prose: state a fact about a
named subject, then say something further about it with a pronoun. The project's own `docs/00` §3
fabrication asymmetry treats an over-admission as the unsafe direction; this is an over-admission of a
genuine, high-confidence contradiction, not a probabilistic near-miss.

## Shape of the fix (a property, not code)

`sharesTopicalContent`'s precondition needs either (a) a bounded pronoun-resolution step — when the
sentence's only candidate subject is a pronoun, treat it as referring to the chunk's PRIOR sentence's own
topical subject (the immediately preceding sentence in `splitSentences`' per-chunk ordering, a seam already
available to `ChunkBacksClaim`'s loop) rather than requiring the pronoun's surface form to match; or (b) a
narrower carve-out that only suppresses the Entailer call when the second sentence shares NEITHER a topical
token NOR an unresolved personal/demonstrative pronoun subject with the claim — i.e. pronoun-subject
sentences fall through to the Entailer unconditionally, same as the pre-CWP-3 behavior, accepting that this
reopens `24GROUND-P51`'s own unrelated-pair miscalibration specifically for the pronoun-subject case and
stating that as a named residual rather than silently trading one gap for another. Either way, the fixture
needs a THIRD control alongside `G-CWP-neg`/`G-CWP-ctl-genericword`: a pronoun-subject genuine contradiction
(must poison) and, if (a), a pronoun-subject sentence in an unrelated chunk (must NOT poison, guarding
against the resolution step over-firing).

## What I did not check

No corpus-scale replay of how often a pronoun-subject second sentence occurs in the real ingested corpus or
the generator's own output — two hand-built minimal pairs only, the same discipline this file's other
passes (206–210) and the unit's own fixture both use. Whether this is reachable end-to-end through
`/v1/ask` was not measured — this pass, like the unit's own gates, stays at the `ChunkBacksClaim` level.
Demonstrative-pronoun ("this", "that") and zero-anaphora (subject dropped entirely, not applicable to
English finite clauses but relevant if any corpus text is informal/elliptical) variants were not
separately tried; the mechanism (stopword-stripped pronoun, zero token overlap) predicts they would behave
identically, not separately confirmed.
