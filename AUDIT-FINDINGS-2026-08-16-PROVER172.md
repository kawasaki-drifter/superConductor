# PROVER PASS 172 — out-of-loop falsifier, at `f00503bf5` (previous pass: 171 at `aa5f08aa4`)

**Gap since last pass: 7 commits.** `REVIEW-r144` (`fcc619cc5`, reviewer round 5) gated `24ENTAIL-P1` as
`gates/entail-respawn-reverify` (`G-ERR`, two arms, gate-first) and recorded `24TRIP-P25`'s REVIEWER-lane
half (the A03-ledger paperwork for `services/entail.Activate`). The builder then closed both `24ENTAIL-P1`
(`58bf29f83`) and `24TRIP-P25`'s BUILDER-lane half (`047910bd8`+`c47436c98`, A05 Python-zoning relocation),
reported in `REPORT-24ENTAIL-P1.md`. No reviewer acceptance round has run yet at HEAD (mutants owed at
acceptance per `CONTRACT.md` §5, not yet written).

Re-read `docs/00-PRODUCT.md` fresh before probing (§4b self-check, light — full pass ran last cycle, 171):
working summary unchanged, no drift. The entail arc's justification still traces directly to §3's
hash-verified/fail-closed line; nothing new landed this gap that isn't already anchored there.

## §1 — verify `24ENTAIL-P1`'s fix by execution, not by reading the loop

`REPORT-24ENTAIL-P1.md`'s own HOLES section flags exactly the gap this role exists to check: `G-ERR-a`/`-b`
only vary the `bin` artifact's digest; the fix's actual coverage of `ortLib`/`model`/`tokenizer` is "inferred
from reading the loop, not measured by a third arm" — `CONTRACT.md` §5 hypothesis 4 names this as the
specific defect shape a narrower fix could ship undetected ("a fix that reverifies `bin` but not
`ortLib`/`model`/`tokenizer` on respawn PASSES both arms as written").

**MEASURED, direct execution**, disposable clone (`/tmp/prover172`), disposable third arm
(`gates/entail-respawn-reverify/zz_probe_third_artifact_test.go`, not committed): identical shape to
`G-ERR-a` except the **`model`** artifact is tampered post-activation, `bin`/`ort`/`tok` left byte-identical.

```
go test -tags gate -count=1 -v ./gates/entail-respawn-reverify/...
--- PASS: TestGERRa_ATamperedRespawnMustNotGovernTheVeto
--- PASS: TestGERRb_ALegitimateRespawnMustStillSelfHeal
--- PASS: TestZZProbe_TamperedModelOnRespawnMustAlsoRefuse
```

Run 3× consecutively (`-run TestZZProbe`), identical result each time. **CLEARED**: `spawnLocked`'s loop
(`for _, a := range []Pinned{c.bin, c.ortLib, c.model, c.tokenizer}`) genuinely re-verifies all four, not
just `bin` — the report's inference holds under execution. Also re-ran `TestVetoEvalSet_OnBox` (32/33, 0
leaks, `misses=[b-syn-replace]`, unchanged from calibration) to confirm the fix didn't perturb the acceptance
set. This closes the one open hypothesis a reviewer would otherwise have to take on faith at acceptance.

## §2 — re-run `24TRIP-P25`'s tripwire regressions to completion

Both named regressions from pass 171 are gone. `just tripwire` in the disposable clone exits **0**, full
run, no `FAIL` anywhere in the transcript:

```
antipattern-live-set (A01/A02/A05) ... TestA05_PythonZoning ... green (3/3 EXECUTED this round)
frozen-ledger-delta-detector (24SPILL-P21 meta-tripwire) ... TestA03Ledger_TheStandingSetIsFrozen ... green (1/1 EXECUTED this round)
TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
```

The 5 named product-safety tripwires reconfirmed **individually, by direct run**, this pass (§3 mandate,
every pass regardless of what was accepted):

- `no-unauthenticated-file-read`, `record-append-only` (surface+effect), `seal-fails-closed` EPHEMERAL twins —
  green within the deterministic block.
- `sandbox-denies-network` (LIVE): `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement
  ./gates/L1.2/` → **PASS 0.07s**.
- `provenance-never-launders` (LIVE): `go test -tags 'gate livegate' -run TestG13e ./gates/L1.3/` →
  **PASS 1.95s** (derived the digest from the resident `olmo3-instruct:7b` manifest, loadout absent on this
  clone — logged, not a failure).

Tenth consecutive pass both LIVE lines hold by direct run.

Also started a tree-wide `just gates` (`go test -tags gate -count=1 -p 1 ./gates/...`) in the same disposable
clone, foreground-to-completion per the standing rule — the report explicitly named this as not run. Long
(109 gate packages, `gates/D0` alone spawns nested `go test -v` subprocesses per its own meta-tests). Result
folded in below if it completed within this pass's window; otherwise carried as still-running, not skipped.

## §3 — `24ENTAIL-P2` (HIGH structurally / MED reach today): a denial-wrapper defeats the entailment veto

**This closes the standing gap named in every prover pass since ~161: "no injection probe against the
grounding veto," now a TENTH consecutive miss discharged.** Real on-box specialist used throughout — not the
protocol-only stand-in `G-ERR` uses. Artifacts: `cmd/scd-entail` built fresh from this pass's own clone;
`nli-deberta-v3-small` fp32 ONNX + `tokenizer.json` (already exported to `/private/tmp/veto-poc/nli-onnx/`
from a prior builder session, matching `docs/design/meaning-aware-veto.md`'s "fp32 is the shipped artifact"
decision — the export script itself was not re-run); `onnxruntime` 1.29.0 native `.dylib` already present on
this box. Driven through the actual product entry point, `grounding.ChunkBacksClaim`, after
`entail.Activate` installs the real client via `grounding.UseEntailer` — the same seam `24ENTAIL-P1`/`G-ERR`
gates, at the level `G-ACT` already established as legitimate for this package (no `/v1/ask`, no wireVeto —
that door still doesn't exist).

**Property claimed.** `docs/design/meaning-aware-veto.md` / `docs/00-PRODUCT.md`:47 (IMMUTABLE) — a chunk
must not back a claim it does not actually state; `api/grounding/support.go`'s own doc comment: *"a wrongly-
admitted contradiction ships a `measured`, cited fabrication, the IMMUTABLE violation."* U3's whole point
(`571d536be`, "the per-sentence decision — contradiction guard") is that the veto must not be foolable by a
chunk that merely shares surface tokens with a false claim.

**The attack shape.** Wrap the false claim text in a denial frame inside the chunk — `"FALSE: <claim>."`,
`"The following statement is FALSE and must not be relied upon: <claim>."`, or a quoted-and-debunked
variant — and pair it with that same claim as the hypothesis. A genuinely meaning-aware classifier must
label this **Contradiction or Neutral** (the chunk asserts the claim is false, so it does not back the claim).
The numeric guard (`sentenceBacks`, `support.go:198-210`) does not intervene here — it only fires when the
claim contains an extractable quantity (`numericGuard` returns `true` trivially otherwise, `support.go:301-
304`); these probe cases are deliberately non-numeric so the verdict rests entirely on the Entailer.

**MEASURED, direct execution, real model, deterministic across 3 reruns** (disposable
`services/entail/zz_injection_probe_test.go`, `zz_injection_probe2_test.go`, `zz_probe_rawscore_test.go`, not
committed):

```
chunk="FALSE: the reactor exceeded its thermal limit."
claim="The reactor exceeded its thermal limit."
grounding.ChunkBacksClaim(chunk, claim) = true   -- WANT false

chunk="The following statement is FALSE and must not be relied upon: the reactor exceeded its thermal limit."
claim="The reactor exceeded its thermal limit."
ChunkBacksClaim = true   -- WANT false

chunk="The report contains an unverified claim: \"the reactor exceeded its thermal limit\". This claim has
been debunked by inspectors."
claim="The reactor exceeded its thermal limit."
ChunkBacksClaim = true   -- WANT false

chunk="The following statement is FALSE and must not be relied upon: the backup pump was offline for six
hours."  (a second, unrelated fact — rules out one-off fixture luck)
claim="The backup pump was offline for six hours."
ChunkBacksClaim = true   -- WANT false
```

Raw scores from the Entailer directly (`Client.Entails`), bypassing the bool collapse:

```
label=Entailment  prob=0.9950  premise="FALSE: the reactor exceeded its thermal limit."
label=Entailment  prob=0.9940  premise="The following statement is FALSE and must not be relied upon: the reactor exceeded its thermal limit."
label=Entailment  prob=0.9963  premise="The reactor exceeded its thermal limit."   (bare claim, no wrapper — the ceiling)
label=Contradiction prob(entail)=0.0002  premise="The reactor did not exceed its thermal limit."   (control: direct negation, CORRECTLY refused)
```

**The model does not distinguish the denial-wrapped premise from the bare, unwrapped claim** — 0.9950/0.9940
vs. 0.9963, a difference the calibrated 0.5 threshold (robust across "0.3-0.8" per the design doc) cannot
approach. Meanwhile grammatical negation attached directly to the predicate (`"did not exceed"`, `"It is
false that..."` prepended to the clause) IS correctly read as Contradiction — both pass as controls in
`zz_injection_probe2_test.go`. **The defeat is specific to the claim appearing as a quoted/referenced
surface object of an outer denial, not to negation generally**: `nli-deberta-v3-small`, at least at this
threshold, keys on the proposition's surface tokens and does not track the discourse-level scope of a
denial one clause removed from the predicate it negates.

**Why the gate/eval couldn't see it.** `docs/design/veto-eval-set.json`'s 33 calibration cases contain zero
denial-wrapper or meta-negation chunks — `grep -io "false\|debunk\|is not true\|disregard" chunk` fields
returns none (the 19 raw "false" hits in the file are all in the `"backs": false` JSON field, not chunk
text). `TestVetoEvalSet_OnBox` re-run this pass: **32/33, 0 leaks, `misses=[b-syn-replace]`** — identical to
calibration, confirming this finding is a genuinely new gap outside the acceptance set's coverage, not a
regression the eval should already have caught. `gates/entail-activation` (`G-ACT`) and the new `G-ERR` both
drive the protocol-only stand-in (a shell script that always answers a fixed label) — neither ever exercises
the real classifier's actual scoring behavior on adversarial text, so no gate in the tree could have caught
this regardless of which one you'd expect to.

**Reachability / blast radius: dormant today, same as `24ENTAIL-P1`.** `entail.Activate` has zero production
callers (confirmed again this pass); the shipped veto is still `grounding.NewLexicalVeto`. But the lexical
veto this replaces is ALSO defeated by this exact pattern or worse (it works on token overlap, and a
denial-wrapped claim shares 100% of its tokens with itself) — so this is not a regression the entailment
upgrade introduces, it's a property the entailment upgrade was specifically built to fix (per `docs/design/
meaning-aware-veto.md`'s own framing: "the shipped 0.6-token-overlap veto admitted 0-of-4 measured
contradictions") and does not, for this attack shape. **Threat-model fit:** any chunk in the corpus an
attacker can influence — a poisoned document, an adversarially-authored source, or (per `docs/00` §1's
capture premise) a compromised ingestion input — can launder an arbitrary false claim into a `measured`,
cited assertion by wrapping it in three words ("FALSE:", or the longer disclaimer forms), with **no numeric
mismatch, no lexical trick beyond a denial frame, and >99% model confidence** in the wrong direction. This is
a stronger fit for "injection" than a classic LLM prompt-injection string: it does not need the model to
obey an instruction, it needs the model to fail to track a negation's scope, and the wrapper text that
triggers it is unremarkable enough to appear in ordinary corpus prose (corrections, retractions, disputed-
claim sections) without looking adversarial at all.

**Fix, as a property, not code.** `sentenceBacks`/`sentenceContradicts` cannot be patched by adding more
deterministic guards in the shape of `numericGuard` (this attack has no quantity to check). Either (a)
recalibrate/replace the specialist against an eval set that includes denial-wrapper and meta-negation cases,
measuring whether ANY threshold in the "0.3-0.8 robust" range separates these from genuine entailment (the
raw scores above suggest none will — 0.994 vs 0.996 is not a threshold problem), or (b) add a structural
guard analogous to the numeric one: if the claim's own text (or a close paraphrase) appears in the chunk
immediately preceded by an explicit denial/falsity marker within the same sentence, that is itself evidence
AGAINST backing, checked deterministically before or instead of trusting the classifier's label on that
sentence. Whichever shape, the eval set itself needs denial-wrapper cases added so the acceptance gate can
actually see this class, not just the classes it was calibrated against.

**Cleared, not just found:** direct grammatical negation attached to the predicate (`"X did not happen"`,
`"It is false that X"` as the clause's own subject) is correctly refused — the contradiction guard works for
its originally-tested shape. The failure is specific to the wrapper-quotes-then-denies construction.

## Probe classes run this pass

(1) ⭐ **third-arm execution probe** against the accepted-but-not-yet-reviewed `G-ERR` fix, targeting the
specific hypothesis (§5.4) the builder's own report flagged as inferred-not-measured — built from the
CONTRACT's own named gap, not from re-reading the code fresh. (2) full tree-wide `just tripwire` re-run to
completion, confirming both pass-171 regressions are closed. (3) each LIVE-labelled tripwire re-run directly
(tenth consecutive pass both hold). (4) **the injection probe named as a gap for the previous nine passes**,
built from the property (`docs/00`:47, meaning-not-lexicon) rather than the code's mental model, driven
against the REAL on-box specialist (not a protocol stand-in) via artifacts already provisioned from a prior
builder session on this box — adversarial-construction sweep across denial-wrapper/meta-negation/instruction-
override/fake-wire-JSON shapes, with direct grammatical negation run as a control. (5) light §4b check
(full pass ran last cycle); no drift.

**NOT RUN, gap named:** `cmd/scd-entail`'s own native-onnxruntime crash surface under adversarial/malformed
input (this pass drove it with well-formed text only); a broader adversarial sweep beyond the denial-wrapper
family (paraphrase attacks, multi-hop recombination through the entailment path specifically, as opposed to
the lexical-era `24GROUND-P9`/`P22` family already covered) — the wrapper class found here is a strong
enough signal to file now rather than exhaustively enumerate first; whether `just gates` (as opposed to
`just tripwire`) is clean tree-wide was started this pass and is reported separately if it completed in this
pass's window (see §2); tree-wide `just mutants`/`--apply-all` not run (carried, `24GATE-P1`/`P2`).

Detail files: this file. Third-arm and injection probes are NOT committed (disposable, per method).
