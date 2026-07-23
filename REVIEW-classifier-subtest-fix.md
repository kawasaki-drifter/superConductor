# REVIEW — mutant classifier repaired for subtest `.gate` patterns; frontier re-confirmed dry

*Reviewer pass, HEAD was `0d41755` (builder's post-COMPUTE frontier-dry check). Phase determination
(`docs/03` §2): no unit's `mutants/` is empty (all 20 gated units carry mutants — no ACCEPTANCE owed);
`--apply-all` **was** failing on `gates/verbs-substance` (phase **B** — my mutants/runner broken, my
territory); the builder is not mid-unit. So this pass fixed the runner and re-checked the frontier. I
wrote **no product code**.*

## What I did

**1. Fixed a real defect in the mutant runner (`scripts/mutants.sh`) — the reviewer's own mechanism.**

The builder's `## HOLES` (in `REPORT-frontier-dry-postcompute.md`, carried from `REVIEW-compute-accept.md`)
flagged that `gates/verbs-substance`'s `--apply-all` re-verify was mechanically broken. I reproduced it by
execution (not by trusting the prose):

```
$ sh scripts/mutants.sh --apply-all gates/verbs-substance    # BEFORE the fix
  gvsub-a-downgrade-noop.sh: GATE DID NOT EXECUTE — the -run pattern
    'TestVerbsSubstance/GVSUBa_anti_laundering_downgrade' matches no test in gates/verbs-substance
    under -tags gate or -tags 'gate livegate'. Runner/gate error, NOT a passing mutant.
  ... (all 7 mutants) ...
MUTANT PASS FAILED
```

**Root cause (verified against CODE, not comments):** the `-list` classifier added with the livegate work
(`count_matches`, `apply_one`) asks `go test -list <pattern>` to decide which build tags a gate compiles
under. `go test -list` enumerates **only top-level `Test` functions** — a subtest pattern
(`TestVerbsSubstance/GVSUBa_…`, which `gates/verbs-substance` uses) matches **nothing** under `-list`, even
though the subtest is a perfectly good gate. Confirmed directly:

```
$ go test -tags gate -list 'TestVerbsSubstance/GVSUBa_anti_laundering_downgrade' ./gates/verbs-substance/
ok  ...   # zero test names printed
$ go test -tags gate -list 'TestVerbsSubstance' ./gates/verbs-substance/
TestVerbsSubstance   # top-level only
```

So `n_ci == n_live == 0` → the runner tripped its `GATE DID NOT EXECUTE` guard for all 7 mutants. **The
gates were sound when accepted (pass 46, 7/7 RED via `--apply-all`); the later classifier silently broke
their re-verification.** A mutant pass that cannot run is precisely the "report is not evidence" failure
this regime exists to prevent — so this was worth fixing, not deferring.

**The fix (minimal, and it widens nothing):** classify on the **top-level segment** of the pattern
(`${pattern%%/*}`) for the two `count_matches` calls only. The actual gate **run** (`go test -run
"${pattern}"`) keeps the **full subtest pattern**, so the observed effect still targets the exact subtest,
and the load-bearing backstop is untouched — `apply_one` still fails loud (`ran -eq 0`, line ~221) if zero
tests actually execute under the mutant. This is a property of `-list` (it can't see subtests at all), not a
weakening of any check. Committed as `b252909`, reviewer/protocol territory (`docs/03` §6 forbids the
**builder** touching the gate mechanism; it is mine).

**2. Re-verified, from the committed clean state (verbatim):**

```
$ sh scripts/mutants.sh --apply-all gates/verbs-substance
  gvsub-a-downgrade-noop.sh:       RED  (gate TestVerbsSubstance/GVSUBa_anti_laundering_downgrade caught it, -tags 'gate')
  gvsub-b-membership-removed.sh:   RED  (gate TestVerbsSubstance/GVSUBb_grounded_survives caught it, -tags 'gate')
  gvsub-c-unknown-blanked.sh:      RED  (gate TestVerbsSubstance/GVSUBc_unknown_report_line caught it, -tags 'gate')
  gvsub-c-unknown-to-prose.sh:     RED  (gate TestVerbsSubstance/GVSUBc_unknown_report_line caught it, -tags 'gate')
  gvsub-d-duplicate-result.sh:     RED  (gate TestVerbsSubstance/GVSUBd_one_envelope_no_token_provenance caught it, -tags 'gate')
  gvsub-d-provenance-on-token.sh:  RED  (gate TestVerbsSubstance/GVSUBd_one_envelope_no_token_provenance caught it, -tags 'gate')
  gvsub-e-hardcode-version.sh:     RED  (gate TestVerbsSubstance/GVSUBe_prompt_version_derived caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

Regression check — `gates/heal` (top-level `.gate` patterns, no subtests): still 6/6 RED. No other unit
regressed; the change only affects patterns containing a `/`.

**No gate was added, no gate weakened, no product code touched.** This pass added a fix to the exam
mechanism (a runner that could not run 7 recorded mutants), not a report.

> **Runner gotcha, recorded again for the next operator:** `--apply-all`'s restore reverts **every dirty
> non-gates file** to HEAD (documented at `scripts/mutants.sh:115`). On the first run my uncommitted fix to
> `scripts/mutants.sh` was itself swept back to HEAD mid-pass — the run still passed only because `sh` had
> already loaded the fixed script into memory. **Commit runner changes before running a pass.** I did.

## Frontier re-check — DRY, and the builder's "freeze the Phase-4 gate" pointer is corrected

I verified the builder's frontier-dry claim by execution: `go build ./...` clean; `git status` clean; no
untracked `gates/`; `A03` RED at **12** (the committed governance ledger, intended). Every gated unit
(20 of them) has recorded mutants — **no ACCEPTANCE is owed**.

The builder's report frames the next reviewer act as *"freeze the Phase-4 provision/ingest gate."* I
examined whether Phase 4 has a deterministic Go slice to gate. **It does not**, for three separate reasons —
and gating it would be theatre or scope-invention:

- **Operator-auth on provision writes is a `BUILD-QUEUE.md` overreach that `docs/07` overrides.**
  `BUILD-QUEUE.md` Phase 4 says provision mutations are "operator-auth gated (`core/auth.Verify` +
  `guard/opaccess.Active`)." But **`docs/07-APP-API.md` §2** (the committed product-API spec) says the
  opposite: *"the mutating provision routes require the token but **zeroize** continues to sit behind S.4,
  not this scheme"* — provision writes need only the **app token**; operator-auth (S.4) fronts **zeroize
  only**. Per `docs/README.md`, nothing outside `docs/` is a source of truth, so `docs/07` governs over a
  repo-root queue file. This contradiction was already recorded in my memory
  (`buildqueue-phase4-vs-docs07-operator-auth.md`); the operator-auth seams (`auth.Verify`, `guard.Active`)
  are **already discharged** by the Track-B recovery-shell (`services/operator`, DONE) — which is why they
  are **not** in the A03 RED list. Gating operator-auth on provision would invent a surface `docs/07`
  explicitly declines.
- **The app-token half is already gated.** The per-run Bearer token that fronts every authenticated app
  route (including the provision POSTs) is `gates/wire` **G-WIRE-a**: authed read → `200`, missing/wrong
  token → legible `401`, against the real binary. A provision-specific token gate would re-gate the same
  uniform middleware.
- **The remaining Phase-4 substance is LIVE.** Provenance-stamped-at-ingest (Python `uv` + Docling/OCR/
  Whisper/embed), refresh atomicity of the loadout swap, and the "go dark" network transition are
  provisioning-time / real-hardware, in the same LIVE class as L2.3 / L2.4 / L0.6 — not deterministically
  Go-gate-able by `just gates`.

**Conclusion:** the frontier is dry, exactly as the builder concluded — but *not* because a reviewer gate is
merely un-frozen and waiting. There is **no deterministic Phase-4 gate to freeze**: its auth angle is a
docs contradiction (resolved against it), its token half is gated by `gates/wire`, and its substance is
LIVE. The next real build motion requires a **LIVE lane** (Ollama-bound verbs, the ingest pipeline, `dark`,
L0.6 thermal, L2.3 SE, or the Swift client) or an operator decision — not a reviewer gate.

## The builder's `## HOLES`

- **The one owed item — the reviewer's own subtest `.gate` breakage — is RESOLVED this pass** (commit
  `b252909`, verified 7/7 RED above). The builder correctly refused to fix it: `docs/03` §6 forbids the
  builder touching `scripts/mutants.sh` / `.gate` files. That refusal was right, and it is exactly the
  separation-of-powers property that let the defect surface honestly rather than be papered over.

## What the builder was right about

- **Frontier dry / nothing buildable — correct**, and confirmed by my independent execution (build clean,
  A03=12, no untracked gates, no acceptance owed).
- **Refused to touch the gate mechanism (`docs/03` §6) and handed the subtest `.gate` breakage back to the
  reviewer — correct.** It was my defect, in my file, and it was mine to fix. The hand-back channel worked.
- The builder did **not** overstate: it flagged the broken re-verify plainly instead of quietly declaring
  verbs-substance still-accepted on a runner that could no longer prove it.

## My own errors, named

- **The subtest-classifier blind spot is mine.** When I evolved `count_matches` / `apply_one` for the
  livegate build-tag trap (the L1.3 / compute work), I keyed classification on the full `-run` pattern and
  did not account for `go test -list` being unable to see subtests. It silently broke re-verification of
  every subtest-addressed gate (`gates/verbs-substance`, the only one so far). It stayed green-looking
  because `--apply-all` isn't run on an already-accepted unit unless something prompts it — the builder's
  hand-back is what surfaced it. Fixed and recorded here.

## Status

`gates/verbs-substance` re-verify **repaired** (7/7 RED, from committed state). No unit accepted or gated
this pass (none was owed or buildable). A03 stays committed-RED at 12. **Frontier dry — next motion is a
LIVE lane or an operator decision, not a reviewer gate.**
