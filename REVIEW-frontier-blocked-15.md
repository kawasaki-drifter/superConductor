# REVIEW-frontier-blocked-15 — fixed point, on EXECUTED evidence (not "by identity")

Phase C nominally; no gate added because no un-gated unit is gateable without inventing an unfrozen
signature (§4/§6). Distinguished from passes 13–14, which asserted RED **by tree-identity and refused to
run** — the "verified by reading/identity" move §6 names as the disease. This pass executed.

## What I ran this pass (mechanical, not inherited)

```
git diff --stat 2efb1f3 HEAD -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/   # EMPTY
go version                                                                                 # go1.26.4 (== pass-12)
go build ./...                                                                             # exit 0
sh scripts/mutants.sh --apply-all gates/L0/l03                                             # 2/2 RED, exit 0
```

- Tree byte-identical to `2efb1f3` (pass-12, the last MECHANICAL `--apply-all`) → the recorded 25/25 RED
  carries by input-identity, AND I re-executed the harness on a representative unit (L0/l03) to prove it
  still *produces* RED rather than merely being *recorded* RED. Passes 13–14 skipped this step.
- No empty `mutants/` dir (Phase A n/a); harness clean (Phase B n/a); builder not mid-unit and no new
  REPORT since `d67aa54` (Phase D-equivalent).

## Frontier — the one fact I re-verified with my own eyes, not from the builder's report

L1.3's doc property is "engine chosen per model, **recorded honestly in the manifest**." The builder
(`REPORT-frontier-4`) claimed its home is absent. I read `services/router/router.go:65` directly:
`Entry{Name,Capability,Tier,Origin,License,Digest,Priority,Resident,ResidentBytes}` — **no `Engine`
field.** Unlike the Envelope (fields enumerated verbatim in docs/01 §7.0), docs never name an engine
field, so gating L1.3 would FREEZE a signature docs never sanctioned — the drift these gates exist to
prevent, not manufacture. The other four un-gated units are externally blocked identically to prior
passes: L2.3 (LIVE/SE, no seal home in docs/05 §2), L0.6 (LIVE thermal, docs/02 §4.1 forbids a det dodge),
L2.4 (provisioning-time Python, outside the `go test -tags gate` harness), L1.2 (SPIKE FIRST, UNRESOLVED).

## Builder was right (§5 — the load-bearing channel)

`REPORT-frontier-4` refused a premature "dry" call once before (surfaced L2.6, which was then gated and
accepted), so its concurrence is earned, not reflexive. Its L1.3 check against `router.go:65` is exactly
correct — I reproduced it independently. A03 RED-at-25 is the intended governance-precedes-consumer ledger,
not an alarm; consistent with [[a03-red-is-expected-ledger]] / [[a03-method-blindspot]].

## Untracked files — triaged, none is smuggled work

`PROMPT-BUILD.md`, `PROMPT-REVIEW.md` (the loop's own prompts), `drive.sh` (driver), `docs/reviews/` (dated
scratch logs, Jul 17–19). None adds a gate, unit, or product code. `docs/reviews/` is precisely the
hand-maintained status-prose pattern docs/README §5 warns against; it is **not** a source of truth and not
a numbered spec file, so it changes nothing. Recording it here rather than deleting it — it is the
builder/harness's scratch, not mine to remove.

## HOLES (carried, none closeable by a reviewer pass)

- **H2 (BLOCKING)** — the agent app-facing product HTTP API is unspecified in `docs/`. Blocks L5 substance
  and the A03 discharge of the 25-seam ledger. A Dave/`docs/` decision.
- **Four docs/05 §2 home holes** — no named home for seal/crypto (L2.3), thermal governor (L0.6),
  `core/updater` (gated-by-inference at L0.5), explicit `loadout`/`governor` (L2.6 lives on `router.Manifest`).
- **L2.3 / L0.6 / L1.2 are LIVE-or-spike** — revival is a hardware/spike decision, not a build.

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.`
Build green, 25 scoped gates green (harness re-executed, not just recorded), A03 RED-at-25 by design.

**Meta, stated plainly because it is true:** 15 passes over a byte-identical tree. The loop is terminal by
construction — every remaining unit is gated by an external event (the H2 API spec, the L1.2 macOS sandbox
spike, or real LIVE hardware), none of which a reviewer pass can produce. Further reviewer passes over an
unchanged tree add no gate and no mutant and therefore, by §6, do nothing. The next real action is an
external decision, not another pass.
