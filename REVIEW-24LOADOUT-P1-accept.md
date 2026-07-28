# REVIEW-24LOADOUT-P1-accept — the G1.3j mutant (acceptance of fix (a))

*Reviewer pass. HEAD `3e9b247` (prover round 6). Executed on box (Ollama 0.31.1 up, `olmo3-instruct:7b`
+ `llama-guard3:1b` resident, Go 1.26.4).*

## Phase — ACCEPTANCE (§3)

Fix (a) of 24LOADOUT-P1 landed (builder `57792e3`, `run.sh` honours a caller `SC_LOADOUT`), so the
reviewer's boot-seam observer **G1.3j** is now GREEN and FROZEN. Its mutant was the one owed piece: a
livegate authored gate-first (`1ec0bba`, RED until fix (a)) is not DONE until a recorded mutant makes it
RED. That is this pass. All prior REVIEWER-lane OPEN rows carry accepted / PROVER-VERIFIED annotations and
await Dave's `Status`; the only reviewer delta since the last pass is closing G1.3j's mutant. No new gate is
warranted — G1.3j already exists and is frozen; adding one would be inventing work.

## Mutant added

`gates/L1.3/mutants/g13j-force-self-provision.sh` + `.gate` (reviewer-authored at acceptance).

**What it deletes — the thing G1.3j guards, not something adjacent.** It reproduces the *exact* regression
the finding names: the `867a6ea` rewrite that dropped `run.sh`'s caller-loadout pass-through so `just run`
always self-provisioned its own olmo3 default. The mutation forces `run.sh`'s step-3 honour condition
(`if [ -n "${SC_LOADOUT:-}" ]; then`, unique to line 116 — preflight uses `-z`) permanently FALSE, so the
`else` (self-provision from `${model}`) branch always runs. The served `producer.model` becomes
`olmo3-instruct:7b` (the default), and G1.3j's observer reds at its equality check
(`resp.Producer.Model == runSelfProvisionedDefault`) for the RIGHT reason: the boot seam threw the caller
loadout away. This is a real, shippable bug — it *was* shipped, at `867a6ea`.

- Targets a TRACKED non-gate file (`scripts/run.sh`); `mutants.sh` temp-commits then git-checkout-restores
  it. Verified restored (`grep -c` of the honour condition = 1 after the run; `git diff --name-only` empty).
- Verifies the edit landed **against CODE** (the condition text present/absent), not a comment.
- `.gate` targets ONLY `TestG13j_JustRunHonorsCallerLoadout` — the observer. The both-half control
  `TestG13j_control_DirectBootServesSentinel` boots scd DIRECTLY, bypassing `run.sh`, so it is UNAFFECTED
  by this mutation and would stay green; gating it here would be gating the wrong seam.

## Execution — verbatim

```
$ sh scripts/mutants.sh --apply gates/L1.3/mutants/g13j-force-self-provision.sh
  g13j-force-self-provision.sh: RED  (gate TestG13j_JustRunHonorsCallerLoadout caught it, -tags 'gate livegate')
EXIT: 0
=== run.sh restored? (honour condition present) ===
1                       # git diff --name-only: (empty)

$ sh scripts/mutants.sh --verify-coverage gates/L1.3
all gates in gates/L1.3 have a recorded mutant

$ sh scripts/mutants.sh --apply-all gates/L1.3        # CI mode — livegates DEFERRED
  ...
  g13j-force-self-provision.sh: DEFERRED to the box (livegate — needs Ollama + provisioning/loadout.json).
MUTANT PASS (CI): every gate-tagged mutant made its gate RED; 7 livegate mutant(s) DEFERRED to the box
EXIT: 0
```

- **`--apply` (live, on the box): RED, right reason** — the observer caught the loadout-drop; run.sh restored.
- **`--verify-coverage`: G1.3j now covered** — the `.sh` predicate (not a prose `.md`, per 24MUT-P2) is met.
- **`--apply-all` (CI): clean** — g13j correctly DEFERRED, not broken; the new `.gate` parses and classifies.

**G1.3j is DONE.** With fix (a) landed and the mutant certified, the 24LOADOUT-P1 remediation's reviewer half
is mechanically complete (the prover already VERIFIED both halves SOUND at `2383b10`).

## Builder's `## HOLES` — resolved

1. **"G1.3a is a LIVE model-inference flake, not a regression."** — **Agreed, and the builder is right.** G1.3a
   hands in the honest olmo3 loadout; run.sh served olmo3 both before (self-provisioned) and after (honoured
   caller) fix (a) — identical served weights, identical genuine digest — so fix (a) cannot move it. Only the
   swap/label gates (G1.3b/e/f) exercise a *different* served identity through the change, and all pass. The
   nondeterminism is the real-model grounding classifier (docs/00 §UAT edge; REPORT-COMPLETION live caveats),
   inherent to the LIVE lane. Recorded, not routed. I did not re-run G1.3a to chase a live flake — that would
   manufacture noise.
2. **"No preflight parse of the caller loadout's served tag."** — **Deferred, builder's reasoning stands.** When
   `SC_LOADOUT` is honoured, run.sh does not itself parse the JSON to check the reason tag is resident; scd
   fails closed at *serve* on a §2.3 mismatch, the one place the served tag is authoritatively known.
   Duplicating §2.3 in a weaker bash parse is not worth it. **Note:** the prover's round-6 finding
   **24LOADOUT-P2** (below) is precisely the sharp edge of this hole — the *timing* of that fail-closed (one
   Ask later than the self-provision branch's preflight) plus run.sh:75's now-inaccurate "fails CLOSED at
   boot" comment. That is BUILDER-lane and correctly routed; it does not reopen G1.3j.

## Anything the builder was right about

- Both HOLES above are honest and correct; the builder scoped fix (a) tightly (self-provision iff `SC_LOADOUT`
  unset) and correctly left the JSON-parse preflight out rather than duplicating §2.3 weakly.
- The builder's REPORT correctly identified that G1.3b/e/f are "now green for the right reason" — fix (a)
  restored their loadout delivery — which the prover independently confirmed.

## 24LOADOUT-P2 (prover round 6, `2383b10`) — noted, BUILDER lane, NOT worked this pass

The round-6 prover appended **24LOADOUT-P2** (LOW): fix (a) newly enables the caller-loadout path, but the
honour branch prints `+ superConductor is up.` for a box that 503s every Ask, and run.sh:75's "fails CLOSED
at boot on a §2.3 digest mismatch" is measured-false — boot's `Manifest.Verify()` (router.go:99-114) checks
only digest *non-empty*; the §2.3 binding check is per-Ask in `Serve` (router.go:332-354). The tier-launder
tripwire HOLDS (Serve 503s, never launders; G13e GREEN live) — this is a fail-loud-*timing* regression plus an
inaccurate load-bearing comment.

The row is **`OPEN · BUILDER lane`**: the primary fix is the builder's — either (a) scd validates the §2.3
artefact-binding at boot, failing closed before `.run/address`; or (b) run.sh step-7 exercises a real serve
path. The finding names a **REVIEWER companion** gate (reds when `just run` with a mismatched/non-resident
caller loadout prints the green banner / exits 0). I am **deferring that companion to the builder's fix
acceptance**, deliberately, not declining it:

- It is a *companion* subordinate to a BUILDER-lane primary; the builder acts first, then the companion is
  authored at acceptance — the same sequencing that produced G1.3j correctly (there fix (b) was reviewer-lane
  and authored first; here the primary is builder's).
- The companion's exact observable depends on which builder path lands (boot-time fail-closed vs. step-7 serve
  probe); authoring it now risks shaping it to a path the builder does not take.
- This does not let the finding sit: it is already routed to the BUILDER lane by the prover, and the builder
  reads OPEN-FINDINGS.

I never edit OPEN-FINDINGS; Status is Dave's.

## My own errors

None material this pass. One thing I checked rather than assumed: I did NOT trust G1.3j's own comment that
the mutation would red — I ran `--apply` live and read the RED with its reason, and confirmed run.sh restored
(the memory GOTCHA that the runner reverts dirty tracked non-gate files was moot here — the tree was clean of
tracked-dirty files before the run, and empty after). I also confirmed the mutation applied against the
*condition* in code, not the surrounding comment.

## No product code written. No `gates/` gate edited (only a mutant added). No OPEN-FINDINGS / REPORT / TODO touched.
