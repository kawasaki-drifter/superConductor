# REVIEW-24LOADOUT-P1 — the boot-seam loadout observer

*Reviewer pass. HEAD `3acce6f` (prover round 5, which appended 24LOADOUT-P1). Executed on box (Ollama +
olmo3-instruct:7b resident, Go 1.26.4).*

## Phase

Frontier item = the newest OPEN·REVIEWER-lane row, **24LOADOUT-P1** (prover round 5, `f86de7b`, RUN on box),
never worked. Treated as a frontier unit per `docs/03` §1 / OPEN-FINDINGS rules. All prior REVIEWER-lane rows
(24MUT-P1/P2, 24REC-P3, 24REDACT-P2/P3, 24PROV-P2/P3, 24TRIP-P2/P3) carry accepted / PROVER-VERIFIED
annotations and await Dave's `Status`; no other live reviewer work owed.

## The finding, restated

`scripts/run.sh` (step 3, lines 96–98, 118) unconditionally re-provisions its OWN loadout from the hardcoded
`model="olmo3-instruct:7b"` and launches scd with `SC_LOADOUT` set to THAT, **discarding whatever `SC_LOADOUT`
the caller exported**. `gates/L1.3/helpers_test.go` `bootRealStack` boots the whole L1.3 livegate suite via
`exec.Command("just","run")` with `SC_LOADOUT=<the gate's loadout>` — so the swap/label loadouts that
G1.3b/e/f hand in never reach the served producer. Consequence proven by the prover: **G1.3e reds for the
wrong reason** (served the honest default → 200, expected the swap → 503) and **G1.3f greens vacuously**. The
product still fails closed (a direct boot with a swap loadout 503s); it is the *observer* that is dead. The
boot seam — "does `just run` serve the loadout the caller handed it?" — had **no gate at all**.

## Gate added

`gates/L1.3/g13j_boot_seam_loadout_test.go` (livegate, reviewer-authored, recorded in CONTRACT change log):

- **`TestG13j_JustRunHonorsCallerLoadout`** — boots the served stack through `just run` with a SENTINEL
  loadout whose served identity (`ollama_tag` → `router.Entry.Name` → `producer.model`, per
  `services/inference/loadout.go:71`) is `sc-live-loadout:sentinel`, distinguishable from run.sh's
  self-provisioned `olmo3-instruct:7b`. Asserts the served `producer.model` is the sentinel. **Observes the
  delivery EFFECT, decoupled from the §2.3 digest decision** — so unlike G1.3e it cannot red for the wrong
  reason; a delivery break is exactly what it names.
- **`TestG13j_control_DirectBootServesSentinel`** — the both-half / non-vacuity control. Boots the SAME
  sentinel loadout DIRECTLY into scd (bypassing run.sh) and asserts it serves under the sentinel identity.
  Without it, "`producer.model` != the default" could pass against a stack that serves nothing; with it, the
  main observer's RED provably localises to run.sh's env-drop, not a broken sentinel or product.

Why this seam is a livegate and not a per-round deterministic tripwire (an honest limit, not a shortcut):
run.sh hard-requires a reachable Ollama + resident models at preflight (step 1) and a real provision (step 3)
before it ever reaches the launch line, and under `//go:build gate` `wireVerbs` wires the fixture engine and
**ignores `SC_LOADOUT`** — so the loadout-delivery effect exists only on the live engine. A box-free per-round
observer of this effect is therefore not constructible without heavily stubbing run.sh's whole environment;
G1.3j sits in the LIVE conformance suite (`go test -tags 'gate livegate' ./gates/L1.3/`) alongside G1.3b/e/f,
which is the same reachability class the finding's own fix (b) describes ("boot the served stack with a
sentinel loadout … assert the served producer reflects THAT loadout").

## Execution — verbatim

```
$ go test -tags 'gate livegate' -run 'TestG13j_control_DirectBootServesSentinel' -count=1 ./gates/L1.3/
=== RUN   TestG13j_control_DirectBootServesSentinel
--- PASS: TestG13j_control_DirectBootServesSentinel (6.38s)
PASS
ok  	superconductor/gates/L1.3	6.750s

$ go test -tags 'gate livegate' -run 'TestG13j_JustRunHonorsCallerLoadout' -count=1 ./gates/L1.3/
=== RUN   TestG13j_JustRunHonorsCallerLoadout
    g13j_boot_seam_loadout_test.go:66: G1.3j FAILED (24LOADOUT-P1): `just run` served
        producer.model="olmo3-instruct:7b" — run.sh's SELF-PROVISIONED default — while the caller supplied
        SC_LOADOUT with served identity "sc-live-loadout:sentinel". The boot seam discarded the caller
        loadout, so every L1.3 swap/label livegate (G1.3b/e/f) is decoupled from the product it verifies.
        Fix (a): run.sh must self-provision ONLY when SC_LOADOUT is unset.
--- FAIL: TestG13j_JustRunHonorsCallerLoadout (6.03s)
FAIL
```

- **Control GREEN**: `producer.model="sc-live-loadout:sentinel"` — the product honours a directly-delivered
  loadout; the sentinel machinery (cp + provision-to-genuine-digest + serve) works.
- **Observer RED (right reason)**: `producer.model="olmo3-instruct:7b"` through `just run` — run.sh threw the
  caller loadout away. This is the finding, reproduced as a standing gate.

`go vet -tags 'gate livegate' ./gates/L1.3/` clean. Probe tag `sc-live-loadout:sentinel` and `.run/`
torn down by test cleanup (verified: `ollama ls` clean, no `.run/`). No product `*.go` or script edited.

## Handoff — fix (a) is the BUILDER's

The finding's fix (a) — **run.sh must self-provision the loadout ONLY when `SC_LOADOUT` is unset**, honouring a
caller/operator-supplied loadout otherwise (the pre-`867a6ea` pass-through) — is a `scripts/run.sh` change.
`run.sh` is product/boot territory: its `SCD_BUILD_TAGS` twin regression was builder-authored (`88413f0`). The
reviewer does not write it. G1.3j is now the RED gate that drives it: when run.sh honours the caller loadout,
G1.3j greens (and G1.3e/f return to genuinely testing the swap). The acceptance mutant for G1.3j (re-drop the
`SC_LOADOUT` pass-through → G1.3j reds, control stays green) is deferred until fix (a) lands — it cannot revert
code that does not yet exist.

## The finding's HOLES / claims — resolved

- **"Product is SOUND; observer is dead."** Confirmed independently: my `_control` (direct boot, loadout
  delivered) serves under the sentinel identity → the product honours `SC_LOADOUT`; only the `just run` seam
  drops it. The RED is a boot-seam artifact, not a product regression — exactly as the prover measured
  (its measurement (3): direct-boot swap → 503).
- **"G13/G13h/G13i work only because run.sh's default olmo3 happens to match their need (fragile, worth
  reviewer confirming)."** Confirmed by construction: those gates need the default olmo3 and run.sh provides
  it, so they pass — but for the same reason they cannot detect a caller-loadout drop. G1.3j is the missing
  observer; I did not disturb g13g/h/i (out of scope, and their coverage is 24MUT-P1's remediated lane).
- **"Same 'honest gate, unobserved verdict' shape as 24TRIP-P2/P3/24MUT-P2, here the input-delivery seam."**
  Agreed; G1.3j is the input-delivery observer, the analogue of those units' per-round observers, at the one
  reachability the seam permits (livegate).

## The prover was right

- The seam diagnosis is exact and the fix decomposition (a: run.sh honours the loadout; b: a standing observer
  that reds on a re-drop) is the right shape. I implemented (b) verbatim to its concrete spec and it reproduced
  the RED on the first run. The regression-lineage call (`867a6ea` dropped both `SC_LOADOUT` and
  `SCD_BUILD_TAGS`; only the latter was caught + restored at `88413f0`) is corroborated by the git history I
  read — this is the second, previously-undetected casualty of one rewrite.
- The warning that a naive "green it" fix (relaxing G1.3e's 200-vs-503 oracle) would mask the seam permanently
  is correct: G1.3j deliberately does NOT touch G1.3e; it adds an orthogonal effect observer so neither gate
  has to absorb the other's failure mode.

## My own errors / limits, named

- **No box-free per-round observer.** The finding's aspiration ("same shape as the 88413f0 restoration, a
  standing gate") is only partly met: G1.3j is a livegate, and the loop's per-round `just tripwire` skips
  livegates. I judged a hermetic deterministic harness (stub `ollama` + a fake `/api/version` server +
  intercepted `go build` + a stub scd, to observe the env the launched process receives) too fragile to be
  trustworthy, and — because run.sh's real provision needs live Ollama regardless — it would still not be
  box-free. So a future re-drop reds G1.3j on the next LIVE conformance run, not on the next `just tripwire`.
  This is the residual hole; recorded here honestly rather than papered over with a brittle gate.
- **No mutant yet.** G1.3j ships gate-first, RED against current run.sh; its mutant waits for fix (a) (above).
  Per `docs/03` §3 this unit's *new* gate is therefore not "done" until fix (a) lands and the mutant certifies
  it — I am not claiming otherwise.

## Frontier after this pass

24LOADOUT-P1's reviewer half (fix b, the observer) is **built + executed (RED/GREEN verified)**; its builder
half (fix a, run.sh) is handed off. `Status` is Dave's. No other live reviewer-lane work owed.
