# AUDIT FINDINGS — 2026-07-21

Out-of-loop audit per `docs/06-AUDIT.md`. HEAD `0c32076`. First scheduled run (no prior `AUDIT-LOG.md`),
so scope is the units accepted in the current campaign: **wire, verbs, verbs-substance, heal, operator,
superd** (Phase-1/2 transport+verbs and Phase-5/Track-B self-heal).

**Toolchain limitation (read honestly):** the Go toolchain is **not** available in this audit environment
(`go version` → not found). Verdicts below are therefore **READ, not RUN** — I could not `go test`/`go vet`
the mutations I describe. Each finding is grounded in the committed source at the cited `file:line`; the
recommended reopens should be re-confirmed by running the named mutation once a Go toolchain is present.
Where I could disprove a suspected finding from source alone, I did (see "Cleared", below) rather than
report it.

Four findings: 2 HIGH, 1 MEDIUM, 1 LOW.

---

## F1 — HIGH — A03 dead-wiring gate discharges the self-heal seams on a `main` the appliance never launches

**Where:** `scripts/run.sh:14–25` (launches only `cmd/scd`); `cmd/superd/main.go:105`
(`heal.NewLoop(...)`), and the `supervisor.Canary` / `repair.NewFlightRecorder` references superd carries;
A03 gate `gates/antipattern/`. Confirmed empirically by the builder in `REPORT-superd.md` ## HOLES #2
(A03 22→19 on building `cmd/superd`).

**The proxy.** A03 is the tree's dead-wiring enforcement: an exported symbol is "discharged" (drops off the
RED ledger) once it has a *production caller* — defined mechanically as a reference from a non-`test`,
non-`gate` package. `cmd/superd` is such a package (a real `main`, no build tag), so its references to
`heal.NewLoop`, `supervisor.Canary`, and `repair.NewFlightRecorder` discharged all three seams, moving A03
22→19 (the tree now sits at 12, "confirmed by execution" per HEAD `0c32076`).

**The effect it cannot see.** `just run` → `scripts/run.sh` builds and launches **only** `.run/scd`
(`cmd/scd`); it never builds or starts `cmd/superd` (grep of `run.sh`: single `nohup .run/scd …`, no
`superd`). So the **shipped, running appliance has no self-heal loop, no flight recorder, no supervisor
canary** — those three seams are reachable only from a binary the appliance does not start (superd
supervising real services is deferred to Phase 7, per the same REPORT). A03 reads them **green** anyway,
because "referenced by a production package" ≠ "reachable in the shipped appliance," and A03 observes the
former as a proxy for the latter.

**Why the in-loop pass missed it.** The builder *flagged this exact divergence* in `REPORT-superd.md`
HOLE #2 ("A03 currently equates 'referenced by a production package' with 'exercised by the shipped
appliance,' and those diverge exactly here … do not green A03 … the reviewer's to adjudicate"). The
subsequent reviewer passes report **"A03=12 confirmed by execution"** — which confirms the *count* by
compiling the references, precisely the proxy the builder warned about, not the *effect* (appliance
launch). The reviewer shared the gate's blind spot: "execution" here means the Go compiler resolved the
references, not that `just run` exercised them. This is the permanent-green debt `docs/06 §0` predicts —
three self-heal seams frozen green over an appliance that does not run them.

**Recommended reopen.** Reopen the A03 semantics (recorded in `gates/antipattern` and/or the superd
CONTRACT change log): a seam discharges only when the shipped `just run` topology reaches it, OR the three
self-heal seams revert to RED until `cmd/superd` is in the run topology (Phase 7). Until then A03=12 should
be read as A03≥15. Decision is Dave's.

---

## F2 — HIGH — `just mutants` enforces coverage for `gates/D0` only; six newly-accepted units' mutant passes are mechanically unenforced

**Where:** `justfile:22` — `mutants:` → `bash scripts/mutants.sh --verify-coverage gates/D0`.
`scripts/mutants.sh` has a real `--apply-all <gatesdir>` mode (applies each recorded mutant and fails any
that stays GREEN), but **nothing invokes it** — not the justfile, not `.pre-commit-config.yaml`, not
`drive.sh`, not any CI (grep for `apply-all` / `verify-coverage` tree-wide returns only the justfile's
`gates/D0` line and one comment inside a mutant script).

**The gap.** For `gates/{wire,verbs,verbs-substance,heal,operator,superd}` the mutant `.sh`/`.gate` pairs
exist on disk, but the assertion that each one actually **reds its gate** rests entirely on terminal output
pasted into the REPORT/REVIEW files. `--verify-coverage` (the one thing `just mutants` runs) is a
**file-existence** check pointed at `gates/D0` — it does not execute a single mutant, and it does not look
at the six new units at all. So the mechanical rule that is supposed to prove "no gate is vacuous" is wired
for exactly one unit.

**Why the in-loop pass missed it.** This is the same enforcement-scope hole `docs/06 §2.5` recorded on
2026-07-19 ("`just mutants` verified coverage for `gates/D0` only — every other unit's mutant pass rested
on pasted terminal output"). It was never remediated; the six units accepted on 2026-07-20 inherit the
unenforced state. An in-loop reviewer who pastes a green `--apply-all` transcript into a REVIEW cannot, by
construction, notice that no committed target re-runs it — the transcript *is* the evidence to them.

**Recommended reopen.** Point `just mutants` at `--apply-all` across every accepted unit (or wire a
per-unit `--apply-all gates/<unit>` into the acceptance step and pre-commit), so a mutant that silently
stops redding is caught by a target, not by a human re-reading a log. Re-run once a Go toolchain is
present to confirm each recorded mutant still reds.

---

## F3 — MEDIUM — G-VSUB-e accepts *any* registered prompt version, not the one the verb actually served (reachable cross-prompt provenance drift is invisible)

**Where:** gate `gates/verbs-substance/g_verbs_substance_test.go:109–128` + helper `:225–235`
(`committedPromptVersions()` iterates **all** of `prompts.Names()`); production `cmd/scd/verbs.go:170–171`
(Ask stamps via `e.askPrompt.Text`); registry `api/prompts/prompts.go:72–91` (exactly two artifacts:
`ask`, `report`).

**The proxy.** G-VSUB-e's contract row claims to catch "provenance that can drift from the instruction that
produced the answer" (docs/04 #15). What the test actually asserts is
`producer.prompt_version ∈ { VersionOf(p.Text) : p ∈ registered prompts }` — i.e. the version is *some*
committed prompt's version. With two prompts registered, the accepted set is
`{ VersionOf(ask), VersionOf(report) }`. The gate never binds the stamped version to the **ask** prompt the
Ask verb actually served.

**The reachable mutation the recorded mutant would not catch.** The recorded G-VSUB-e mutant
(`mutants/gvsub-e-hardcode-version.sh`) changes the stamp to `"drift-" + prompts.VersionOf(promptText)` — a
value *outside* the registered set, so the gate reds. But a nastier one-token mutation dodges it: in
`cmd/scd/verbs.go:171` change the version-stamping argument from `e.askPrompt.Text` to `e.reportPrompt.Text`
(leaving the `generate(... e.askPrompt.Text ...)` call at `:159` intact). The answer is then genuinely
produced under the **ask** instruction but stamped `VersionOf(report)` — which *is* in the accepted set, so
**G-VSUB-e stays GREEN**. Provenance now names the wrong instruction: exactly the drift the gate exists to
forbid, made unobservable by the "any registered version" proxy. The in-loop author's mutant reached for a
garbage string; the reachable defect is a *valid-but-wrong* sibling version, which no in-loop mutant in the
set exercises.

**Recommended reopen.** Bind the assertion to the served prompt: assert
`producer.prompt_version == prompts.VersionOf(prompts.Get("ask").Text)` for the Ask stream (and the report
prompt for the Report stream), not membership in the whole registry. Add the cross-prompt-swap mutation to
the recorded set.

---

## F4 — LOW — operator recovery-shell composition is accepted "operationally done," but `operator.NewShell` has zero production callers (survives only as an A03-RED entry)

**Where:** `services/operator/operator.go:41` (`func NewShell`); only caller is the gate
`gates/operator/g_operator_test.go`. No `cmd/` package constructs the `Shell`, calls `Zeroize`, or calls
`EngageOpAccess` (grep of `cmd/` for `NewShell`/`Zeroize`/`EngageOpAccess` → none; only a `/v1/status`
*comment* mentions the recovery shell).

**Why this is only LOW today.** Unlike F1, this dead export is **honestly on the ledger** — `NewShell` is
one of the remaining A03-RED entries (`REPORT-operator.md`: "A03 22 incl new `NewShell` (RED-by-design,
wiring pending)"), so nothing currently reads it as green. The operator gate observes real effects (did the
shred hook fire? which guard layers are on?), which is sound. The residual risk: the operator unit's
"operational-done" bar rests entirely on an **in-process** composition gate, while the crypto-shred /
op-access surface is unreachable in the shipped binary. That is acceptable *only while A03 keeps it RED*.

**Recommended action (watch, not reopen).** Flag so that if a future pass greens A03 for `NewShell` it must
be because a launched `just run` topology constructs the Shell — not because some not-yet-launched `main`
references it (cf. F1, where that slip already happened for the self-heal seams). No reopen needed now.

---

## Cleared (suspected, then disproved from source — recorded so a later pass doesn't re-chase them)

- **H-heal-record-on-refusal is NOT open.** `REPORT-heal.md` ## HOLES states "No gate disambiguates this"
  (whether repeated refused/non-allow-listed playbooks should escalate). That REPORT text is **stale**: the
  accepted tree includes **`gates/heal/g_heal_e_refusal_test.go` (G-HEAL-e)**, which asserts on the real
  effect (`o.Escalated` stays false across repeated refusals, `:46–47`). The hole is closed by a gate that
  observes the effect, not by assertion. Not a finding.
- **verbs-substance G-VSUB-a/b/c/d observe real SSE effects,** not proxies: the gate boots the real
  fixture-tagged binary, drives `/v1/ask` + `/v1/report`, and asserts on the terminal `result` envelope
  (`ungrounded` present, `measured`+citation survives, literal `UNKNOWN` line, exactly-one-envelope /
  no-token-provenance). Production grounding is structural (`services/agent/answer.go:68–70` downgrade;
  `cmd/scd/verbs.go:166–183` streams token deltas with no provenance). Sound.
- **operator G-OP-a..d observe effects** (shred hook fired; guard layers on/off), not "Verify was called."
  Sound.

---

*Auditor notes: read-only pass, no git writes, no edits to `gates/`, nothing fixed. Verdicts are READ (no
Go toolchain); re-run the named mutations under `go test -tags gate` to convert F1/F2/F3 from READ to RUN
before reopening. The decision to reopen any accepted unit is Dave's, recorded in the unit's `CONTRACT.md`
change log per `docs/06 §3`.*
