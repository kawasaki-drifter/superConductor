# REPORT-frontier-3 — L2.5-det drained; frontier is NOT dry — next gate is L2.6 (loadout budget)

**This is the third frontier report and it does NOT declare dry.** The two prior ones
(`REVIEW-frontier-blocked{,-2}.md`, `REPORT-frontier-2.md`) declared the frontier dry and were **each proven
wrong** when a deferred-by-design gated unit turned out to be buildable — most recently L2.5-det, which the
reviewer gated over `REPORT-frontier-2`'s "dry" call and is now DONE (`REVIEW-L2.5-accept.md`, commit
`75ed530`). The lesson (memory: [[l25-det-gated-frontier-not-dry]]) is: *"nothing I can start" ≠ "nothing to
do"* — check whether an ungated critical-path unit has a **docs-frozen shape + home**. One does. I name it
below so the reviewer can gate it (§4). **I am the builder; I cannot gate and I cannot build it ahead of its
gate (§2/§3) — so I surface it and stop, which is what `REVIEW-L2.5-accept.md` explicitly asked the builder to
do.**

## Phase-1 mechanical check (verbatim) — no implementation

```
$ git symbolic-ref --short HEAD                          # main
$ go build ./...                                          # exit 0
$ go test -tags gate ./gates/<each built unit>/          # 23/23 GREEN (D0, L1.1, L2.1, L2.2, L2.5,
                                                          #   L3/l31–l35, L0/l01–l05, L4/l41–l42, L5, SPINE/s1–s6)
$ go test -tags gate ./gates/antipattern/                # RED — A03, 25 dead exports (BY DESIGN)
$ for each gates/**/mutants: count files                 # every dir non-empty → every gate already accepted
$ git status --porcelain gates/                          # clean — no reviewer-dropped gate awaiting a build
```

## Conclusion 1 — no un-built unit is *gated* (§2)

Every `gates/**/mutants/` directory is non-empty, so every gate that exists has already had its reviewer
mutant pass: there is **no accepted-shape-but-unbuilt unit**. All 23 scoped gates are green. The only red is
A03, and it is the ledger doing its job (below). **So there is nothing for me to build this loop** — building
an *un*gated unit is the one thing §2/§3 forbid, because a unit built before its gate teaches the gate its
shape.

## Conclusion 2 — but the frontier is **NOT dry**: L2.6 has a docs-frozen shape + home

`REPORT-frontier-2` listed L2.3–L2.6 / L1.2 / L1.3 / L0.6 as "UNGATED, do not start" and stopped there. That
was too coarse. Re-checking each against the L2.5-det gateability bar — **does it have (a) a deterministic
Go-observable surface, (b) a shape frozen in `docs/01`, and (c) a home frozen in `docs/05 §2`?** — one unit
clears it:

**L2.6 — loadout resident-set budget + disk governor.**
- **Home is frozen.** `docs/05 §2` puts the router in `services/router`, and `services/router/router.go`
  **already hosts the signed loadout** — `type Manifest struct{ Entries []Entry }` with `Manifest.Verify()`
  (`router.go:64–100`). L2.6 is the budget check *on that same manifest*: `Entry` today carries
  `Tier/Capability/Origin/Digest/Priority` but **no resident-size field**, and `Verify()` guards name/digest
  but **not the resident-set ceiling**. That gap is precisely L2.6.
- **Shape is frozen.** `docs/01 §2` gives the budget table (always-resident tier ~5–7 GB inside a ~12–14 GB
  envelope) and states it verbatim: *"a router-enforced budget… the loadout assembler checks the resident set
  against the ceiling **at provisioning time** and **refuses rather than discovering the overflow in the
  field**."* `docs/02 L2.6` freezes the same words. `docs/01 §7` names the disk governor. That is a gateable
  property — *a loadout whose always-resident set exceeds the ceiling must be REFUSED at construction; one
  within must pass* — of exactly the same kind as L2.5's "keep 3–5 bound," and the same *refuse-not-discover*
  shape already gated in `Manifest.Verify()` (docs/04 #6).
- **Deterministic, no hardware.** It is budget arithmetic over a hand-fed manifest — no SE, no models, no
  thermal, no Python. It is a pure-Go det unit, the same class the reviewer has gated five times
  (L0.4/L0.5/L3.3/L3.4/L2.5 det halves).

**This is the builder→reviewer channel the prompt calls load-bearing.** I am *not* gating L2.6 and *not*
building it (its `Entry`-size field / budget signature is unfrozen — writing it would teach the gate its
shape, §3). I am surfacing that it is the next unit whose shape+home are frozen, so `gates/L2.6/` can be
written before an implementation exists, the way all the others were.

## Conclusion 3 — everything *else* is genuinely un-gateable now (each with its precise blocker)

| unit | class | blocker (specific, not "later") |
|---|---|---|
| **L2.3** sealed-at-rest | **LIVE / hardware-blocked** | `docs/05 §5` line 102–105: *"[MEASURED] The Secure Enclave needs a real code-signing identity… **This blocks L2.3.**"* Even the deterministic *"refuse a software P-256 key"* gate runs inside SE key validation. Docs-confirmed block, not my call. |
| **L2.4** ingestion | **outside the Go gate harness** | `ingestion/` is Python (`docs/05 §2`). The gate harness is `go test -tags gate`. A Python provisioning unit has no home in it. |
| **L1.2** sandbox | **SPIKE-FIRST / LIVE** | `docs/02 L1.2`: the macOS enforcement mechanism is *unproven*; the deliverable is a feasibility spike on real hardware, not a deterministic gate. |
| **L1.3** serving | **H2 / hardware** | Ollama + real GGUF weights; measured per-model engine choice. Home `services/inference` exists but the substance is LIVE. |
| **L0.6** thermal | **LIVE** | `docs/02 L0.6`: real `thermal_pressure` on Dave's machine (Nominal@~1620 → Heavy@~1535). Field-real ≠ injected (§6). |
| LIVE halves: L2.5 rerank/dense · L3.4 bait · L0.4/L0.5 LIVE | **LIVE** | Each needs its real producer (embedder+reranker+golden set / real oscillating fault / real A/B switch). |
| A03 discharge (the 25 seams) | **H2-blocked** | The agent app-facing product HTTP API is unspecified in `docs/`; wiring the seams' consumer means inventing that architecture. A `docs/` decision, not a build. |

## A03 is RED by design — the ledger grew to 25, correctly

`gates/antipattern/` fails A03 with **25** exported seams that lack a production caller — up from the 23 at the
`REPORT-frontier-2` snapshot. The two new entries are **`services/knowledge/funnel.go:44 FuseRRF`** and
**`:73 Trim`** — L2.5-det's producers, landed this tranche and awaiting the serving path exactly as their
predecessors do (memory: [[a03-red-is-expected-ledger]]). This is governance-precedes-consumer working as
designed. **Not greened, not alarmed.**

## HOLES (carried; none mine to close this loop)

- **The next gate is L2.6, and only the reviewer can write it.** Its shape+home are frozen (above); its
  signature (an `Entry` resident-size field + a budget check on `Manifest`) is not. It cannot be built ahead
  of `gates/L2.6/` (§3). *Highest-value item in this report.*
- **H2 (BLOCKING)** — agent app-facing product HTTP API unspecified in `docs/`. Blocks L5 substance *and* the
  A03 discharge of all 25 seams. A Dave/`docs/` decision.
- **`docs/05 §2` names no `core/updater` home** for the A/B slot manager (`core/updater/slots.go`, gated at
  L0.5) — standing docs hole, same class as the L0.2/L0.4 home holes.
- **`docs/05 §2` names no explicit `loadout`/`governor` package.** L2.6's home is inferable as `services/router`
  (it already hosts the signed loadout `Manifest`), but the doc does not say so in as many words. The reviewer
  should confirm the home when gating, or `docs/05 §2` should name it.

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.` Build green, 23
scoped gates green, A03 RED at 25 by design, tree clean of product-code changes. **No un-built unit is gated,
so I build nothing this loop (§2).** But the frontier is **not** dry: **L2.6 (loadout resident-set budget +
disk governor)** has a docs-frozen shape (`docs/01 §2`/§7, `docs/02 L2.6`) and a frozen home
(`services/router`, already hosting the loadout `Manifest`), and is a pure-Go deterministic unit of the exact
class already gated five times. **The next move is the reviewer's: gate L2.6.** I stop here.
