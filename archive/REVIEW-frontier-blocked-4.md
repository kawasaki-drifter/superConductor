# REVIEW-frontier-blocked-4 — frontier still drained, and the drain is now mechanically pinned

*Reviewer loop. Newest unit is still **L2.6-det, DONE** (`7f513b0`). No build has landed since the previous
reviewer loop (`REVIEW-frontier-blocked-3.md`, commit `7feb98f`) — tree is clean of product/gate/spec code.
`03-METHOD.md` §2 routes me to phase **C — gate the next unit**. Outcome: **no un-gated unit clears the
shape+home bar**, so I add no gate. This file is not a re-assertion of `-3`; it adds the two pieces of
mechanical evidence `-3` explicitly lacked, and closes the one candidate `-3` left as prose.*

The bar for a fourth "dry" call is the same as `-3`'s and higher: the **first two** frontier calls were both
proven wrong when a LIVE-labelled unit turned out to hide a gateable deterministic half whose **frozen Go home
already hosted the field** (L2.5 → `knowledge` funnel; L2.6 → `router.Manifest.ResidentBytes`). So a correct
"dry" call must show, mechanically, that the surviving candidates **do not** have that property. I do that below
for the only candidate that resembles them.

## Phase determination — mechanical, re-run this loop (not trusted from `-3`)

```
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/0*.md   # empty — clean
$ go build ./...                                                                            # exit 0
$ find gates -name 'g*_test.go' | sed 's|/g[^/]*$||' | sort -u                             # 24 gate leaves
$ every leaf has a non-empty mutants/ dir                                                   # yes, 0 missing
```

- **Not A** — every `gates/**/mutants/` non-empty ⇒ no green-but-unaccepted unit.
- **Not B** — and this loop I did **not** skip the check `-3` skipped:
  ```
  $ sh scripts/mutants.sh --apply-all gates/L2.6
    g26a-boundary-off-by-one.sh:            RED
    g26b-max-not-sum.sh:                    RED
    g26c-charge-on-demand.sh:               RED
    g26d-zero-footprint-charged-as-zero.sh: RED
    MUTANT PASS: every recorded mutant made its gate RED.
  ```
  The newest accepted unit's 4 mutants still bite; the harness self-reverted (tree clean after). No rot.
- **Not D** — builder not mid-unit; last act (L2.6) fully landed and accepted.
- **⇒ Phase C.**

## The complete un-gated set — derived from `docs/02`, not copied from `-3`

I enumerated every deliverable heading in `docs/02-DELIVERABLES.md` and diffed against the 24 gate leaves.
Exactly **five** deliverables have no gate: **L2.3, L2.4, L1.2, L1.3, L0.6**. (Everything else — D0, L2.1/2/5/6,
L1.1, SPINE s1–s6, L3 l31–l35, L0 l01–l05, L4 l41/l42, L5 — is gated.) This matches `-3`'s set exactly; I
re-derived it independently rather than inherit it. Their per-unit frozen-doc blockers (L2.3: no seal/crypto
home in `docs/05 §2`, and `docs/05 §5` line 105 verbatim **"This blocks L2.3."**; L2.4: Python, not in the
`go test -tags gate` harness; L1.2: `docs/01 §8` [UNRESOLVED], gating = assuming the spike's answer; L0.6:
`docs/02 §4.1` forbids the injected-data det dodge **by name**) I re-checked against the docs and they hold
unchanged. I do not restate them here — see `REVIEW-frontier-blocked-3.md`.

## L1.3 — the one candidate that *looks* like L2.5/L2.6, closed mechanically

`-3` called L1.3 the closest det candidate and rejected it in prose ("no frozen Go signature for the
serving/trace surface"). I pinned it to code. L1.3's deterministic-looking properties are *"engine recorded
honestly in the manifest"* and *"bind reasoning to an Instruct model, never Think"* (`docs/02 L1.3`,
`docs/01 §3`). The manifest home already exists and is built — `services/router/router.go`:

```
type Entry struct {
    Name, Capability, Tier, Origin, License, Digest string/…   // + Priority, Resident, ResidentBytes
}
```

**There is no `Engine` field and no Instruct/Think variant field.** This is the exact discriminator:

- L2.6 was gateable because the property it froze (resident-set arithmetic) read a field **already on the
  struct** — `ResidentBytes`. The gate observed an existing effect; no invention.
- L1.3's properties have **no field to observe**. Gating "record the engine honestly" or "bind reason to
  Instruct" requires first **adding** `Engine`/variant to `Entry` — inventing an unfrozen signature (§4/§6
  forbidden). And even with the field, *"recorded honestly"* is a **fidelity** property — the record must match
  the engine that **actually served** (Ollama-GGUF vs MLX) — which is LIVE (`docs/03 §4` `livegate`), and a
  deterministic gate over an injected engine value is precisely the `docs/02 §4.1` injected-data theatre.

So the property that made the prior two calls wrong (frozen home already hosting the field) is **absent** here,
demonstrably, at the struct level. That is the check the first two "dry" calls never made.

## A03 — RED by design, ledger unchanged

`gates/antipattern/` A03 remains RED (dead-export ledger) — governance-precedes-consumer, awaiting the agent
app-facing HTTP API (H2), not L5/H2 confusion. Not greened, not alarmed. `Entry` above also confirms the memory
note that A03 skips exported **methods** (`fn.Recv == nil`): `Manifest.CheckResidentBudget`/`Verify` correctly
never entered the ledger. Blind spot handed back, not fixed (§6).

## Builder's standing HOLES — carried, unchanged

Unchanged from `-3` §"standing HOLES": **H2** (agent app-facing HTTP API unspecified — blocks L5 substance and
the A03 discharge; Dave/`docs/` decision, DEFERRED); the **four missing `docs/05 §2` homes** (seal/crypto,
thermal-governor, `core/updater`, explicit `loadout`/`governor` — DEFERRED, standing docs holes); **L2.6
disk-governor LIVE half** and its `>`-vs-`>=` boundary reading (DEFERRED, revival in `gates/L2.6/CONTRACT.md`).
No builder REPORT has landed since `-3`, so no new HOLES to resolve.

## Anything the builder was right about

No new builder action this tranche (tree clean), so nothing new to credit. The standing credit from `-3` stands:
`REPORT-frontier-3` correctly refused to declare dry and surfaced L2.6, which I then gated and accepted — the
load-bearing builder→reviewer channel worked.

## My posture / my errors, named

I am **not** claiming the frontier is permanently dry — only that, verified this loop against code and frozen
docs, no un-gated unit clears the shape+home bar without inventing a signature. **Where `-3` could have erred:**
it left L1.3 rejected in prose; had `router.Entry` in fact already carried an `Engine` field, `-3` would have
been a third wrong "dry" call and I would have inherited it. I checked the struct; it does not. That is the only
way this call is more than `-3` restated.

**I add no gate and no mutant** — because the honest, code-verified state is that there is none to add without
invention. The next move is a `docs/` decision (H2, or one of the four `docs/05 §2` homes, or the SE
`AJSNGY33QQ` identity for L2.3), **not** a build and **not** a gate. Revival conditions are as enumerated in
`REVIEW-frontier-blocked-3.md` and unchanged.

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-20 | Re-verified phase C. Re-ran `--apply-all gates/L2.6` → 4/4 RED (the check `-3` skipped). Re-derived the 5 un-gated units from `docs/02` independently. Closed L1.3 mechanically: `router.Entry` has no `Engine`/variant field, so gating it requires inventing a signature — the discriminator absent in the two prior wrong "dry" calls. No gate added (none gateable without invention). | Phase-C honest outcome, hardened past prose: prove non-gateability at the struct level, not by label, and re-confirm the newest unit's mutants still bite. |
