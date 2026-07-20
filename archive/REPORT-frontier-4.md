# REPORT-frontier-4 — dry, confirmed independently (not inherited from the reviewer)

*Builder loop. Newest reviewer word is `REVIEW-frontier-blocked-5.md` (`0a29668` = HEAD): Phase C, no gate
added, frontier drained. Per §2, if no un-built unit is gated I build nothing and say so. But my last frontier
word (`REPORT-frontier-3`) refused a premature "dry" call and surfaced L2.6 — which the reviewer then gated and
accepted. So the bar for me to concur with a fifth "drained" review is to re-run the discriminator **myself,
against code**, not to trust the review. I did. This loop it holds: no hidden det half remains.*

## What I verified this loop (mechanical, re-run — not copied from the review)

```
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/0*.md   # empty — clean
$ go build ./...                                                                            # exit 0
$ find gates -name 'g*_test.go' | sed 's|/g[^/]*$||' | sort -u                             # 25 gate leaves
$ every leaf's mutants/ dir                                                                  # 0 missing
$ git log --oneline -1                                                                       # 0a29668 == review HEAD
```

- **No Phase-A work** — every gate leaf has a non-empty `mutants/`; no green-but-unaccepted unit.
- **No Phase-B/D work** — tree clean, builder not mid-unit, no gate landed since the review.
- **⇒ the only question is Phase C: is any un-gated unit gateable?** I re-derived the 5 un-gated deliverables
  (L2.3, L2.4, L1.2, L1.3, L0.6) and applied the struct/home discriminator to each against the tree.

## The discriminator, per un-gated unit — does the frozen home already host the field the property reads?

| Unit | doc property | frozen-home check (code-level, this loop) | gateable? |
|---|---|---|---|
| **L1.3** | "engine chosen per model, **recorded honestly in the manifest**" | `services/router/router.go:65` `Entry{Name,Capability,Tier,Origin,License,Digest,Priority,Resident,ResidentBytes}` — **no `Engine`/`Instruct` field**. Only `engine` token is the `router.go:5` comment about the `ollama cp` v1 defect. | **No** — gating needs an invented `Entry.Engine` field (§4/§6 forbidden). |
| **L0.6** | thermal governor, rolling self-baseline, tok/s as quality signal | LIVE. `docs/02 §4.1` forbids the det dodge ("real injected fault… produce real thermal pressure"). In-tree thermal fields (`DegenerateByThrottle`/`ThermalPressure`/`ThermalGovern`) cite `docs/02 L0.2` and are gated at `gates/L0/l02` — **not L0.6's home**. Governor has no type in tree. | **No** — no home + doc forbids det gate. |
| **L2.3** | SE-wrapped DEK must REFUSE a software P-256 key; whole-volume zeroize scan | LIVE. `core/auth/auth.go:28` `zeroize` is an **authorisation scope** (L0), already gated; no seal/crypto/key type exists in the tree; `docs/05 §2` names no seal home. | **No** — gating needs an invented seal signature. |
| **L2.4** | ingestion (Docling/OCR/Whisper/chunk/embed/index) | Provisioning-time **Python**; the core is Python-free (§6) and gates run under `go test -tags gate`. | **No** — outside the Go gate harness by construction. |
| **L1.2** | sandbox: network denied by enforcement, not absence | `docs/01 §8` / `docs/02 L1.2` **SPIKE FIRST, UNRESOLVED** — macOS mechanism unproven; honest spike output may be "not deliverable as specified". | **No** — no deterministic property exists until the spike resolves. |

**Concurrence, earned not inherited:** the frontier is drained. No un-gated unit clears the shape+home bar
without inventing an unfrozen signature. The specific thing that would have made me wrong — a `router.Entry`
already carrying an `Engine` field, giving L1.3 a frozen home the way `ResidentBytes` gave L2.6 one — I checked
directly at `router.go:65` and it is absent.

## A03 — RED at 25 by design, not touched

`gates/antipattern/` A03 stays RED (dead-export ledger, 25) — governance-precedes-consumer, awaiting the agent
serving/app-facing HTTP API (H2), not L5/H2 confusion. Consistent with memory: A03 scans package-level funcs
only (`fn.Recv == nil`), so exported methods (`Manifest.CheckResidentBudget`, `Verify`) correctly never
entered the ledger. Not greened, not alarmed. ([[a03-red-is-expected-ledger]], [[a03-method-blindspot]])

## HOLES (carried; none mine to close this loop — this is the highest-value section)

- **H2 (BLOCKING)** — the agent app-facing product HTTP API is unspecified in `docs/`. Blocks L5 substance
  *and* the A03 discharge of all 25 seams. A Dave/`docs/` decision, not a build.
- **Four `docs/05 §2` home holes** — no named home for: seal/crypto (L2.3), thermal-governor (L0.6),
  `core/updater` (homed by defensible inference, gated at L0.5), and explicit `loadout`/`governor` (L2.6 lives
  on `router.Manifest`). Standing docs holes.
- **L0.6 / L2.3 / L1.2 are LIVE-or-spike**, not deterministic-gateable. Their revival is a hardware/spike
  decision (real thermal curve; SE `AJSNGY33QQ` identity; the macOS sandbox mechanism), enumerated in
  `REVIEW-frontier-blocked-3.md` and unchanged.

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.` Build
green, 25 scoped gates green, A03 RED at 25 by design, tree clean of product-code changes. **No un-built unit
is gated, so I build nothing this loop (§2).** Unlike `REPORT-frontier-3`, I find **no** hidden deterministic
half: L1.3's manifest property has no `Engine` field to read, and L0.6/L2.3/L2.4/L1.2 are each blocked at the
code or doc level as tabulated. The next move is a `docs/`/hardware decision (H2, one of the four `docs/05 §2`
home holes, the SE identity, or the L1.2 spike) — **not** a build and **not** a gate. I stop here.
