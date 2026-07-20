# REPORT-L2.6 — the loadout resident-set memory budget (deterministic half)

**Gate green. I proved each of the four gates bites on a real violation. Awaiting the reviewer's mutant
pass — I cannot declare this done.**

Built to `gates/L2.6/CONTRACT.md` (frozen `2026-07-20`, `REVIEW-L2.6.md`). Home is `services/router`
(package `router`), as the reviewer froze it — the signed loadout `Manifest` already lives there
(`router.go:77`) and the budget is a property *of that manifest*. Additive to L1.1's `Entry`/`Manifest`;
no new package, no new import surface.

## What I built

`services/router/router.go` — additive edits only, the L1.1 surface untouched otherwise:

- **`Entry.Resident bool`** — membership in the ALWAYS-RESIDENT tier (docs/01 §1/§2.2a). Only these are
  charged against the resident-set ceiling.
- **`Entry.ResidentBytes int64`** — the entry's attested resident footprint. REQUIRED (>0) for a
  `Resident` entry; ignored for a non-resident one.
- **`func (m Manifest) CheckResidentBudget(ceiling int64) error`** — a pure function of the manifest,
  callable before `New`/`Serve`. It sums `ResidentBytes` over the `Resident` entries and refuses when
  the charge exceeds `ceiling`. Placed next to `Verify`, its sibling refuse-not-discover guard.

### Behaviour, exactly as the contract froze it
- **Charge is the SUM of the resident set**, not the max/first entry.
- **Only `Resident` entries are charged.** An on-demand model — however large — never counts against the
  always-resident ceiling; the flag gates the charge.
- **A `Resident` entry with `ResidentBytes <= 0` is refused**, whatever the ceiling — the mirror of
  `Verify`'s blank-digest rule (docs/01 §1: "always resident" accretes). Checked per-entry during the
  walk, so it refuses even when the summed set would otherwise fit (G26d's 100 GiB ceiling).
- **"Exceeds" is strict** (`charge > ceiling` ⇒ error; `== ceiling` ⇒ nil). This is the reviewer's
  reading — see Holes; the docs freeze "overflow," not the `==` boundary.
- **No hard-coded ceiling** — it is the argument, per the docs' `~5–7 GB` range (cf. `classCeiling`).

## Gate state — `gates/L2.6/` GREEN, each gate proven to bite

```
go test -tags gate -count=1 ./gates/L2.6/    # ok — all four gates GREEN
go test -tags gate ./gates/L1.1/             # ok — frozen unit unharmed (keyed literals, zero-valued new fields)
go build ./...                               # exit 0 — clean
gofmt -l services/router/router.go           # clean
```

Per §6 ("prove any check bites before trusting its green") I applied throwaway mutants — each reverted,
none committed (`grep MUTANT services/router/router.go` is empty; commit `085790f` is the clean version):

| gate | throwaway mutant I applied | result |
|---|---|---|
| **G26a** refuse-above / pass-within | drop the `charge > ceiling` check (always-pass) | **RED** — G26a/b/c all fail; overflow not refused |
| **G26b** charge is the SUM | `charge = max(charge, ResidentBytes)` instead of `+=` | **RED** — 4+3 GiB set (max 4 < 5) wrongly passed |
| **G26c** only resident charged | drop the `!Resident { continue }` skip (charge everything) | **RED** — 16 GiB on-demand wrongly charged; also broke G26d's non-resident-zero half |
| **G26d** resident must attest footprint | drop the `ResidentBytes <= 0` refusal (charge zero silently) | **RED** — G26d only; zero-footprint resident entry wrongly passed |

G26d's mutant failed **only G26d** — it is isolated and non-redundant with a-c.

## `/v1/status exercised` — no capability registered (same as L2.5 / L3.5)

`CheckResidentBudget` is a pure library method with **no runtime call site yet** — nothing in the serving
path provisions a loadout and calls it. Like `FuseRRF`/`Trim` (L2.5) and the salience ranker (L3.5), it
registers **no** capability, so there is no `exercised` state to report. The `exercised` ledger is a fact
about a *fired runtime capability*; this method becomes exercisable only when the loadout-assembler /
provisioning path (downstream of L1.3 serving) calls it. No stub, no fake registration — absence is the
honest representation of a symbol with no caller (§6). The reviewer anticipated this in `REVIEW-L2.6.md`.

## HOLES

- **A03 CANNOT SEE `CheckResidentBudget` — the reviewer's ledger prediction does not hold, because it is a
  METHOD.** `REVIEW-L2.6.md` (§"A03") predicts: *"when L2.6 lands, `CheckResidentBudget` will itself
  become an exported symbol whose only caller is this gate until the loadout-assembler consumes it — i.e.
  it will *add to* A03's ledger, exactly as `FuseRRF`/`Trim` did at L2.5."* **That is wrong.** `FuseRRF`
  and `Trim` are package-level funcs — A03 flags them (both appear in the current 25-symbol ledger).
  `CheckResidentBudget` is a method on `Manifest` (`func (m Manifest) CheckResidentBudget`), and A03 only
  scans package-level functions: `gates/antipattern/antipattern_test.go:99` guards `fn.Recv == nil`, so
  every symbol with a receiver is skipped. I confirmed against CODE, not comment: A03 ran against the
  committed build and its list is **still 25**, and `CheckResidentBudget` is absent from it — as is
  `Manifest.Verify` (also a method). So L2.6's governance symbol is a dead export that the
  governance-precedes-consumer ledger structurally cannot record. This is a **blind spot in A03**, not a
  defect in L2.6 (G26a–d fully exercise the method): the "wire it or delete it" ledger silently exempts an
  entire shape — exported methods with no production caller. **I did not touch A03** (§6: never fix a
  reviewer bug myself — diagnosed and handed back). If the intent is that method-shaped dead governance be
  tracked, A03's `fn.Recv == nil` needs to admit exported methods (keyed by receiver type + method name);
  if methods are deliberately out of scope, `REVIEW-L2.6.md`'s prediction and the A03 doc note should say
  so, because otherwise L2.6's dead export hides.
- **`docs/05 §2` names no explicit `loadout`/`governor` package** (line 44 lists only `router/`). Budget
  placed on `Manifest` in `package router` — the most defensible reading (where the signed loadout lives).
  Same class as the L0.2/L0.4/L0.5 home holes. Docs should name the home or confirm it. (Reviewer already
  recorded this in `CONTRACT.md` Holes; unchanged by the build.)
- **The `>` vs `>=` boundary is the reviewer's reading, not docs-frozen.** `docs/01 §1` freezes "overflow"
  / "exceeds," not whether a set *equal to* the ceiling fits. Implemented as equal-fits (strict `>`). If
  Dave intends equal-to-ceiling to refuse, `docs/01 §1` should say so and G26a's boundary flips.
- **The disk governor (the LIVE half of L2.6) remains deferred** — the contract's own decision, not a gap
  I opened. It needs real disk pressure on a real volume (`docs/03 §4` `//go:build livegate`) and the
  blob-provisioning path that pulls model weights, which does not exist yet. Revival condition is in
  `CONTRACT.md` ("The LIVE half"). L2.6-det therefore advances the critical path only halfway.
- **No caller means no field-real exercise.** The gate proves the budget arithmetic on a hand-fed
  `Manifest`; only the provisioning path will prove the *real* loadout's resident footprints are the ones
  charged. Recorded, not fixable now (freezing the assembler surface is the forbidden invention).

## On `GATES.md`/`CONTRACT.md`

The contract's signatures are clean and the four gates are two-sided and non-redundant (G26d isolated
above; G26b's max-mutant proves sum-vs-max is distinct from the ceiling read). Nothing in the L2.6 gate
itself I think is wrong. My one substantive disagreement is with `REVIEW-L2.6.md`'s **A03 prediction**,
not with the gate — recorded as the first HOLE above, since it is the highest-value signal this pass:
the acceptance mutant plan for A03 should not assume `CheckResidentBudget` lands in the ledger, because
A03 (line 99, `fn.Recv == nil`) cannot see it.

Then stopped. The reviewer's mutant pass is what makes this green sufficient.
