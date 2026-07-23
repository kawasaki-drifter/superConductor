# OPEN FINDINGS — the audit→loop channel

**Operator-curated. This is the only audit artefact the reviewer reads.**

Created 2026-07-23 in response to `AUDIT-FINDINGS-2026-07-23-META.md` M1: three audits produced findings into
root-level `AUDIT-*.md` files that no prompt reads and no role lists, while `docs/06` §3's mandated receptacle
(a `CONTRACT.md` change log) did not exist on 19 of 21 contracts. Eight findings sat unresolved and untracked.

## The rules

- **Audits append.** An out-of-loop pass adds rows here; it never edits `Status`.
- **Dave sets `Status`.** The audit finds; the operator decides. This is the filter `docs/06` §3 intends by
  routing findings "to Dave" — made durable instead of resident in memory.
- **The reviewer acts on `OPEN` only.** `HELD` means the finding awaits an operator decision that the builder
  must not make by default (a cheapest-green fix would foreclose it). `HELD` rows are context, not work.
- **`CLOSED` rows stay,** struck with what resolved them. A finding that was never actioned and a finding that
  was fixed must not look alike — that is the `never-fired` vs `working` distinction the platform applies to
  itself (`docs/00` §2).
- **A reopen of a frozen gate is still recorded in that unit's `CONTRACT.md` change log** (`docs/06` §3). This
  file routes; the contract records.

| ID | Sev | Unit | Finding | Status |
|---|---|---|---|---|
| 21-F1 | HIGH | `antipattern` / `superd` | A03 discharges the self-heal seams against `cmd/superd`, a `main` the appliance never launches — `scripts/run.sh` builds only `./cmd/scd`. Dead-wiring is discharged on a binary that does not ship. | **OPEN** |
| 21-F2 / 23-F3 | HIGH | `justfile` | `just mutants` verified coverage for `gates/D0` only; 32 of 33 gate dirs' mutant passes were mechanically unenforced. | **CLOSED** — `mutants` target walks every gate dir at any depth (2026-07-23). All 33 report coverage. Note: `--verify-coverage` proves a mutant *file exists*, not that it reds; `--apply-all` / `--apply-live` remain the real assurance. |
| 21-F3 | MED | `verbs-substance` | G-VSUB-e accepts *any* committed prompt version, not the one the verb actually served — cross-prompt provenance drift is invisible. | **OPEN** |
| 21-F4 | LOW | `operator` | `operator.NewShell` has zero production callers; the recovery-shell composition survives only as an A03-RED entry. | **OPEN** |
| 23-F1 | HIGH | `L1.3` | G1.3d observes a token, not the effect: a regex (`\bengine\b\s*(==\|!=)`) over two packages. The T3 tier-laundering defence rests on source text. Recommended fix: parametrise the LIVE swap-refusal over both engines, which observes the effect and is immune to spelling. | **OPEN** |
| 23-F2 | MED | `L1.3` | G1.3a accepts `class:"ungrounded"` although its contract says `measured\|inferred`; the grounding effect is never exercised. | **OPEN** |
| 23-F4 | LOW | `L1.3` | G1.3b's refusal oracle is any non-200, with no live assertion the refusal was digest-caused. | **OPEN** |
| 23L12-F1 | HIGH | `L1.2` / `compute` | The RSS cap is advisory against a *fast* single-shot allocation: measured, 300 MB and 800 MB against a 100 MB cap both returned `Outcome==ok` with stdout intact. G1.2e's probe is a sustained climber and its mutant re-observes the same shape, so gate and mutant share the blind spot. COMPUTE inherits it. | **CLOSED** 2026-07-23 — decided as **the honest bound** (`docs/01` §8); reopen recorded in `gates/L1.2/CONTRACT.md`; reviewer authored **G1.2i (kill latency)** at `e399127`, green at HEAD (0.13 s measured against a 3 s bound) with a widen-poll mutant RED. No builder work compelled: the "tighten the interval" residual was **withdrawn from `docs/01` §8** as over-specification — sizing `MaxRSSKB` against the §1 budget is the operative mitigation. **Carried note for the next audit:** the 3 s bound is ~23× the measured kill and its mutant widens to 6 s, so a regression to 1–2 s would pass green; ~500 ms would honour the same anti-coupling and anti-flake reasoning with real regression teeth. Not reopened now — churning a gate frozen the same day costs more than it buys. |
| 23META-M1 | SEVERE | process | The reopen channel was inert: no receptacle, no reader. | **OPEN** — receptacle added (`## Change log` on all 20 contracts) and this file created, 2026-07-23. Residual: triage the `OPEN` rows above, and decide whether `docs/06` §3 should be amended to describe this channel. |
