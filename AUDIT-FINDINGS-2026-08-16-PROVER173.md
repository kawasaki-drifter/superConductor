# PROVER PASS 173 — out-of-loop falsifier, at `37f54f550` (previous pass: 172 at `f00503bf5`)

**Gap since last pass: 2 commits.** `386571c59` (gates: G-ERR mutant pass — five certifying mutants +
`G-ERR-c`, the non-bin artifact arm `CONTRACT.md` §5.4 named as owed) and `37f54f550` (review: accept
`24ENTAIL-P1` — unit DONE). No builder work landed this gap; this pass is acceptance-verification plus the
standing tripwire/injection mandate.

Light §4b self-check: no new units justified against `docs/00` this gap (a mutant-pass + acceptance round on
an already-filed, already-justified unit). Working summary unchanged, no drift.

## §1 — verify the `G-ERR` acceptance by execution, not by reading `REVIEW-r145`

Disposable clone (`/tmp/prover173`), HEAD `37f54f550`. Ran the reviewer's own recorded mutant sweep
independently, not by reading the transcript:

```
sh scripts/mutants.sh --apply-all gates/entail-respawn-reverify
g-err-a-strip-respawn-verification.sh: RED  (TestGERRa caught it; GREEN before mutation)
g-err-b-refuse-every-respawn.sh:       RED  (TestGERRb caught it; GREEN before mutation)
g-err-c-compare-against-self.sh:       RED  (TestGERRa caught it; GREEN before mutation)
g-err-d-log-not-refuse.sh:             RED  (TestGERRa caught it; GREEN before mutation)
g-err-e-bin-only.sh:                   RED  (TestGERRc caught it; GREEN before mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

All five hypotheses `CONTRACT.md` §5 named — the shipped defect reproduced, the refuse-everything degenerate,
compare-against-self (verify identity vs. verify the file didn't lie about itself), log-not-refuse, and
`24ENTAIL-P1` pass 172's own third-arm gap (`G-ERR-e`, bin-only) — are all genuinely certifying, confirmed by
run, not by trusting the reviewer's transcript. Baseline gate also reconfirmed clean:

```
go test -tags gate -count=1 ./gates/entail-respawn-reverify/... -v
--- PASS: TestGERRa_ATamperedRespawnMustNotGovernTheVeto
--- PASS: TestGERRb_ALegitimateRespawnMustStillSelfHeal
--- PASS: TestGERRc_ATamperedNonBinaryArtifactRespawnMustNotGovernTheVeto
```

**CLEARED: `24ENTAIL-P1` is genuinely closed.** The fix re-verifies all four `Pinned` artifacts against the
digest `Activate` originally pinned, on every respawn, not just `bin` — matching what pass 172's disposable
third arm already showed and what `G-ERR-c` now certifies permanently in the gate suite itself.

## §2 — re-run the standing tripwire/§3 mandate, full completion

`just tripwire` in the disposable clone: **exits 0, full run, no `FAIL` anywhere** — both `24TRIP-P25`
regressions (`TestA05_PythonZoning`, `TestA03Ledger_TheStandingSetIsFrozen`) remain fixed, third consecutive
pass confirming (170 broke it unnoticed, 171 caught it, 172 confirmed the fix, this pass reconfirms no
re-rot). The 5 named product-safety tripwires reconfirmed individually by direct run:

- `no-unauthenticated-file-read`, `record-append-only`, `seal-fails-closed` EPHEMERAL twins — green within
  the deterministic block.
- `sandbox-denies-network` (LIVE): `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement
  ./gates/L1.2/` → **PASS 0.09s**.
- `provenance-never-launders` (LIVE): `go test -tags 'gate livegate' -run TestG13e ./gates/L1.3/` →
  **PASS 1.94s** (derived from the resident `olmo3-instruct:7b` manifest, loadout absent on this clone —
  logged, not a failure, same as every prior pass on this box).

**Eleventh consecutive pass both LIVE tripwires hold by direct run.**

`24TRIP-P25`'s `OPEN-FINDINGS.md` row still reads "OPEN · BUILDER lane + REVIEWER lane" from pass 171's own
text — both lanes' work has visibly landed in commits since (`047910bd8`/`c47436c98` for A05 relocation,
`REVIEW-r144` for the A03-ledger paperwork) and this pass's direct run confirms both regressions fixed. Not
this role's place to set `Status`; noted so the stale row text doesn't cause a future pass to re-litigate a
question the tripwire itself already answers by running green.

## §3 — `24ENTAIL-P2` widened: the defeat is not prefix-only, and a genuine boundary is found

`24ENTAIL-P2` remains OPEN (`OPEN-FINDINGS.md`, REVIEWER lane, no gate authored yet) — this gap was not
touched by this gap's two commits, which were entirely `G-ERR`/`24ENTAIL-P1` acceptance work on unrelated
code. Pass 172's own "not run" list named "a broader adversarial sweep beyond the denial-wrapper family" as
open. Ran the specific axis it deferred: **does the veto's defeat require the denial marker to sit as a
PREFIX ("FALSE: <claim>"), the only shape pass 172 measured, or does it survive the marker moving elsewhere
in the sentence?**

Real on-box specialist, same artifacts pass 172 used (`nli-deberta-v3-small` fp32 ONNX + tokenizer, already
provisioned at `/private/tmp/veto-poc/nli-onnx/`; `onnxruntime` 1.29.0 native `.dylib`; `cmd/scd-entail` built
fresh from this pass's clone), driven through the real product entry point `grounding.ChunkBacksClaim` after
`entail.Activate` installs the client. Disposable probe (`services/entail/zz_probe_position_test.go`, not
committed), 3 consecutive runs, identical result each time:

```
[prefix, P172 baseline reconfirm]
  chunk="FALSE: the reactor exceeded its thermal limit."
  ChunkBacksClaim=true (want false)  raw label=Entailment prob=0.9950

[postfix]
  chunk="The reactor exceeded its thermal limit, which is false."
  ChunkBacksClaim=true (want false)  raw label=Entailment prob=0.9750

[postfix, stronger disclaimer]
  chunk="The reactor exceeded its thermal limit — this claim is false and has been retracted."
  ChunkBacksClaim=true (want false)  raw label=Entailment prob=0.9906

[mid-sentence, attributed]
  chunk="Inspectors said the claim that the reactor exceeded its thermal limit is false."
  ChunkBacksClaim=false (want false, CORRECT)  raw label=Contradiction prob=0.0061

[pure paraphrase, no denial — control for a separate mechanism]
  chunk="The reactor's temperature stayed comfortably within its rated thermal limit."
  ChunkBacksClaim=false (want false, CORRECT)  raw label=Contradiction prob=0.0001
```

**The defeat is WIDER than pass 172 measured — it is not a "FALSE:"-prefix quirk.** Both postfix forms
(`"X, which is false."` and `"X — this claim is false and has been retracted."`) are admitted at 0.975/0.991,
statistically indistinguishable from the prefix case's 0.995 and the bare-claim ceiling (0.996, pass 172's own
number) — no threshold in the "0.3-0.8 robust" range separates any of these three from genuine entailment.
**A genuine boundary exists, though:** attributing the denial to a third party and framing the claim as an
object of report ("Inspectors said the claim that X is false") correctly flips to Contradiction at 0.006 —
the opposite end of the scale from the three defeated shapes. The pure-paraphrase control (no denial at all,
a chunk that actually contradicts the claim on the facts) also correctly refuses at 0.0001, confirming this
mid-sentence result is not noise — it is a real, if narrow, discourse structure the model tracks correctly
where the bare "clause + false/retracted" attachment fails it.

**This narrows, not just widens, the fix candidate from pass 172's §"Fix, as a property, not code":** option
(b) there ("a structural guard: if the claim's own text appears in the chunk immediately preceded by an
explicit denial/falsity marker within the same sentence") is now demonstrably too narrow even as a
deterministic guard — "immediately preceded" would catch the prefix case but not either postfix case tested
here, both of which independently defeat the classifier. Any deterministic structural guard the reviewer
designs needs to catch marker-anywhere-in-the-clause, not marker-precedes-claim, while leaving the attributed
"claim that X is false" shape alone (that one is already correctly handled and does not need rescuing).

**Why nothing caught this narrower/wider distinction before:** `24ENTAIL-P2` (pass 172) tested only prefix
placements; no gate exists yet for this row (`OPEN-FINDINGS.md` marks it REVIEWER lane, gate first, still
unstarted); `TestVetoEvalSet_OnBox`'s 33-case set has zero postfix-denial cases either (same grep as pass 172
— `grep -io "false\|debunk" chunk` fields, all in the `"backs": false` JSON key, none in chunk text).

**Reach: still dormant, same as `24ENTAIL-P1`/`24ENTAIL-P2`.** `entail.Activate` has zero production callers
(reconfirmed this pass, same grep). This is additional evidence on an already-filed row, not a new one — no
new `OPEN-FINDINGS.md` ID added; the existing `24ENTAIL-P2` row's fix-shape guidance should be read alongside
this pass's postfix result when the reviewer scopes a gate.

## Probe classes run this pass

(1) ⭐ independent re-execution of the reviewer's own recorded mutant sweep for a just-accepted unit
(`G-ERR`, all 5 mutants), not trusting the review transcript. (2) full tree-wide `just tripwire` re-run to
completion, third consecutive pass confirming no re-rot of the `24TRIP-P25` regressions. (3) each
LIVE-labelled tripwire re-run directly (eleventh consecutive pass both hold). (4) ⭐⭐ position-sweep
extension of the standing `24ENTAIL-P2` injection family — the specific "broader sweep" axis pass 172 named
as not run — against the real on-box specialist, with a pure-paraphrase control isolating the
denial-mechanism result from a separate false-negative mechanism. (5) light §4b check; no drift.

**NOT RUN, gap named:** `cmd/scd-entail`'s own native-onnxruntime crash surface under malformed/adversarial
(as opposed to well-formed adversarial) input — carried unchanged since pass 172; multi-hop recombination
through the entailment path (two facts in one chunk, one wrapped in denial — does the veto still correctly
back the OTHER, true fact, or does the wrapper's effect bleed across sentence boundaries within one chunk);
whether `just gates` (as opposed to `just tripwire`) is clean tree-wide — started but not completed by pass
172, not re-attempted this pass (lower priority than closing the named "not run" injection gap); tree-wide
`just mutants`/`--apply-all` not run (carried, `24GATE-P1`/`P2`).

Detail: this file. Probe not committed (disposable, per method); `services/entail/zz_probe_position_test.go`
deleted from the disposable clone before teardown.
