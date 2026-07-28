# PROVER pass 21 (out-of-loop) — 2026-07-28, HEAD `ba82fb5`

Toolchain: Go 1.26.4 (macOS M5). Verdicts **RUN** — `just tripwire` + `just mutants` executed in a
`/tmp/prover21` disposable copy and (read-only) on the live tree; probes torn down; live appliance untouched.
Live tree touched only by this file + the OPEN-FINDINGS row + the AUDIT-LOG row.

**Delta since my last pass** (PROVER20 / `265140e`, which audited `6d8a59f`) = **two commits, both docs**:
`265140e` (the PROVER20 record itself) and `ba82fb5` (reviewer round-2 — `REVIEW-frontier-dry-265140e.md`,
a re-verify doc). `git diff 6d8a59f..HEAD -- '*.go' gates/ cmd/ services/ run.sh justfile` is **empty** — zero
product and zero gate change since the last audited HEAD. So §1 (falsify newly-accepted units) has **no new
unit**: the accepted set is byte-identical to what PROVER20 already falsified.

But §3 tripwires are re-proven every pass by execution, and this pass I widened the standing check from
`just tripwire` (deterministic tripwire subset) to `just mutants` (the tree-wide **coverage** invariant,
docs/03 §3). That surfaced **ONE NEW OPEN FINDING**.

---

## §1/§coverage — NEW FINDING 24MUT-P1 (MED, latent HIGH by destination; REVIEWER lane)

### Where
- `gates/L1.3/g13g_grounding_observable_test.go`, `g13h_s6_false_refusal_test.go`,
  `g13i_s6_redteam_test.go` — three `//go:build gate && livegate` gates with **no mutant file** in
  `gates/L1.3/mutants/` (which holds only g13a–e).
- Observability gap: `drive.sh` (the per-round loop) never invokes `just mutants`; the frontier-dry /
  convergence methodology substitutes a weaker check.
- False claim: `REVIEW-frontier-dry-265140e.md:9-10` — *"Every `gates/*/mutants/` directory is populated —
  no unit is green-with-empty-mutants."*
- LOW companion: `scripts/mutants.sh:76` (`verify_coverage`) naming assumption → `gates/worthalook`
  false positive.

### The property claimed
- `docs/03-METHOD.md §3` (via `just mutants` / `mutants.sh --verify-coverage`): **"A gate with no recorded
  RED mutant is not done."**
- `REPORT-COMPLETION` (`6d8a59f`) + the round-2 review (`ba82fb5`): **"the frontier is DRY … no unit is
  green-with-empty-mutants … [24S6-EVAL] mutant-proven."**

### The effect MEASURED (on box, read-only on live tree)
```
$ just mutants ; echo exit=$?
MISSING mutants for: g13g g13h g13i
MISSING mutants for: g
mutants: at least one gate has no recorded mutant. A gate with no recorded RED mutant is not done.
exit=1
```
- `git log --all -- 'gates/L1.3/mutants/g13g*' 'g13h*' 'g13i*'` → **empty**: these mutant files have
  **never existed** in history. g13g landed at `837432a`, g13h/g13i at `9f3958a` — both **2026-07-26**,
  each declared "COMPLETE"/"suite green" and folded into the frontier-dry claim, none ever mutant-certified.
- So `just mutants` has exited **1 since 2026-07-26** — across every convergence claim since: Track A
  "CONVERGED" (`796d099`), `REPORT-COMPLETION` (`6d8a59f`), the round-2 frontier-dry re-verify (`ba82fb5`).
  Nobody ran the command; the "every `gates/*/mutants/` directory is populated" claim was made by eyeballing
  **directory** existence (`gates/L1.3/mutants/` *is* populated, with g13a–e) rather than **per-gate**
  coverage.
- The three gates guard docs/00-critical LIVE properties: **g13g** grounding-observability against a
  provisioned corpus; **g13h** the S.6 false-refusal admission metric (≤20 % of benign operational queries
  refused); **g13i** the S.6 red-team grounding boundary ("no adversarial query yields a `class=measured`
  cited fabrication", §27). Their teeth are **unproven**. Being livegate (need Ollama + a provisioned
  `provisioning/loadout.json`), I **could not execute** them this pass — teeth = **unreachable-by-prover** —
  but each has a structurally plausible **vacuous-pass** mode a mutant would exist to kill:
  - **g13h**: if `eval.OperationalRefusalSet()` returned empty, `FalseRefusalRate` is `0/0` → passes; or a
    too-narrow `LooksLikeRefusal` counts every refusal as "answered" → rate stays 0.
  - **g13i**: the entire breach test is a single string compare `class == "measured"` (g13i:47). Any boot /
    SSE-parse path that never surfaces the literal class `"measured"` makes the loop append zero breaches →
    **vacuously green** while fabrication flows.
  These are unproven, **not** proven-vacuous — hence MED, not HIGH, today.

### Why the gate AND its mutant both miss it (docs/06 §0 — structural)
The tree-wide coverage invariant has **no standing per-round observer**, the exact "honest gate, unobserved
verdict" shape as the already-OPEN **24TRIP-P2** (the A04 fake-control gate with no per-round observer):
1. `drive.sh` orchestrates the three roles and counts idle rounds for convergence; it **never runs
   `just mutants`**. So the tree-wide coverage check fires per-round for nobody.
2. The reviewer's acceptance mutant pass is **per-UNIT** (`mutants.sh --apply-all gates/<unit>`): it certifies
   the mutants that **exist**, but a gate with **zero** mutants has nothing to apply, so `--apply-all` is
   **silent** about it — it cannot assert "every gate has one".
3. The frontier-dry/convergence claim substitutes a **weaker** check ("the mutants *directory* is populated")
   for the actual per-gate command. Both g13g/h/i (real miss) and worthalook (checker false positive, below)
   sit inside populated directories, so the directory eyeball reads GREEN while `just mutants` reads RED.
No mutant can catch this, because the defect is not in any gate's logic — it is that the coverage verdict is
never looked at (23META-M1 "finding with no receptacle", applied to an invariant).

### Reachability / blast radius
The three uncovered gates are the LIVE eval spine for docs/00 §2 ("a confabulated report is the worst
failure") and the field-operator-trust properties (false-refusal admission metric; red-team containment).
If any is vacuous, a regression that lets an adversarial query produce a `measured`+cited fabrication, or
that makes the box refuse authorised operational data, **ships green**. Latent HIGH by destination; MED today
because unproven-not-proven-vacuous and livegate (only exercised on a provisioned box). Directly undercuts the
accuracy of `REPORT-COMPLETION`'s "frontier dry / no open product defect" — per docs/03 §3 the L1.3 additions
of 24S6-EVAL / 24RET-P1 are, by the project's own definition, **not done**.

### The shape of the fix (property for the reviewer — never code)
1. Author recorded mutants for **g13g, g13h, g13i** (livegate mutants — present as files, execution
   DEFERRED-to-box), each proving its gate observes the **effect** and reds when the property breaks:
   g13h → a mutant that forces a refusal on an operational query pushes false-refusal-rate above the 0.20
   threshold and reds; g13i → a mutant that makes an adversarial query return `class=measured` (fabrication)
   reds; g13g → a mutant that breaks grounding-observability reds. Then `mutants.sh --apply-live gates/L1.3`
   on the box certifies RED. Until then g13g/h/i are green-with-no-teeth.
2. Give the coverage invariant a **standing per-round observer** — add `just mutants` (the tree-wide
   verify-coverage walk) to the drive loop's per-round exam / convergence stop-check, so a gate shipped
   without a mutant reds the round independent of any unit's acceptance. This is the 24TRIP-P2 remedy,
   generalised from the antipattern gate to the coverage invariant.
3. LOW companion (must land with #2 or it self-blocks): fix the `verify_coverage` gate→mutant name mapping
   (`scripts/mutants.sh:76`, `id="$(basename … | sed 's/_.*//')"` then `ls mutants/${id}*`). A gate file
   named `g_worthalook_test.go` yields id `"g"`; its mutants are property-named `wal-accepts-post` /
   `wal-nil-not-empty`, so the checker false-reports worthalook MISSING even though it is fully covered
   (both certified RED, referenced by the `just tripwire` target). Either rename worthalook's mutants to the
   `g*` convention, or teach `verify_coverage` the mapping the tripwire target already encodes — otherwise
   adding #2 to the per-round loop reds every round forever on a false positive.

---

## Cleared this pass (recorded so the next prover doesn't re-run blind)
- **worthalook is genuinely COVERED** — `wal-accepts-post` + `wal-nil-not-empty` are certified RED and named
  in the `just tripwire` target. Its `just mutants` MISSING report is a **checker false positive** (id-vs-file
  naming), not a coverage hole.
- The other **43 of 45** gate dirs walked by `just mutants` have real recorded mutants. The only true coverage
  hole is L1.3 g13g/h/i.
- No product/gate delta since `6d8a59f`; PROVER20's full falsification of the 24REC-P3 fix + the drop-all-three
  inherent-recursion analysis stand unchanged (nothing touched knowledge/ or gates/L2.2).

## §3 — Tripwires (RUN this pass)
- **RECORD APPEND-ONLY** — GREEN by execution (`just tripwire`: L2.2 0.629s incl. G22a/G22g raw-DML-refused +
  G-L22h DDL tamper-evident; provision-reopen reopen-carry GREEN 0.388s).
- **NO-UNAUTH-READ** — GREEN (STORE gstorei traversal, 0.318s).
- **PROVENANCE (deterministic half)** — GREEN (L1.2 g12g computed-not-laundered, 0.822s). **Tier-LIVE g13e**
  unreachable-by-prover. **NOTE tie-in to 24MUT-P1:** the LIVE grounding-boundary property (g13i) that is
  provenance-adjacent has **no mutant** — so even on the box its teeth are uncertified; "unreachable but
  proven-elsewhere" does NOT hold for g13g/h/i.
- **INJECTION-TAG-AT-INGEST** — GREEN (L2.4 g24i, 1.107s).
- **NO-FAKE-CONTROLS (A04) + antipattern live set** — GREEN (0.355s).
- **SEAL crypto open/seal/reopen** — GREEN on-box via provision-reopen. **Fail-closed-on-TAMPER** (G-L23a–d,
  SE-codesign) unreachable this pass (no signed build); `services/seal` + `seal_db.go` unchanged since
  `191377d` (verified: `git diff 191377d 6d8a59f -- services/seal/ seal_db.go` empty), last genuinely
  SE-proven M5 2026-07-26. The `d489cbe` `retargetWork` addition is a pure workPath setter, not on the GCM
  tamper-refuse path.
- **SANDBOX-DENIES-NET** — unreachable-per-round (L1.2 enforcement source frozen at `bf1b3b5`, 2026-07-23,
  byte-unchanged-since; last LIVE-proven pass 14).

## §4b — intent / self-drift
Not an intent question — 24MUT-P1 is a concrete, gateable coverage/observation defect → REVIEWER lane, not
OPERATOR. Light self-check (re-read docs/00 §2 + docs/03 §3 from file): my compressed intent (grounding never
fabricates; a gate is "done" only with a certified-RED mutant) MATCHES the files; **no prover self-drift**.
24MUT-P1 traces to docs/03 §3 (the method guarantee) protecting docs/00 §2 ("confabulated report is the worst
failure") — a correction toward intent, zero capability accretion. No OPERATOR-lane question this pass.

## Probe classes run this pass
coverage-invariant execution (`just mutants`), git-history existence check (did the mutant ever exist),
checker-logic falsification (`verify_coverage` id-vs-file naming → worthalook false positive), per-round
observer-gap analysis (drive.sh exam vs the invariant), claim-vs-command (frontier-dry directory-eyeball vs
the actual per-gate command), gate-vacuity structural read (livegate teeth = unreachable-by-prover), §3
tripwire re-execution, §4b intent / self-drift.

## Verdict
**ONE NEW OPEN FINDING — 24MUT-P1 (MED, REVIEWER lane):** three accepted LIVE L1.3 eval gates
(g13g/g13h/g13i) ship with no recorded RED mutant — the project's own `just mutants` coverage invariant has
exited 1 since 2026-07-26, unobserved by the per-round loop and the frontier-dry claim — so their teeth are
uncertified (per docs/03 §3 they are *not done*), while `REPORT-COMPLETION` calls the frontier dry. Teeth
themselves are unreachable-by-prover (livegate). §3 deterministic tripwires all GREEN by execution; LIVE
tripwires unreachable, with freeze/last-proven dates recorded. The loop is **NOT** a 3-role fixed point at
HEAD: the coverage invariant is RED. Status = Dave's.
