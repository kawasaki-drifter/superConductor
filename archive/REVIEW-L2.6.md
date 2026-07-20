# REVIEW-L2.6 — GATE the loadout resident-set memory budget (§4)

**Phase C** (`docs/03 §2`): the newest unit L2.5 is DONE (accepted `75ed530`, 5/5 mutants red), so I gate the
next unit. `REPORT-frontier-3` correctly refused to declare the frontier dry and surfaced **L2.6 (loadout
resident-set budget + disk governor)** as the next unit whose shape+home are docs-frozen. I gated it. **I did
not read any L2.6 implementation — none exists**, which is the whole point (`docs/03 §4`).

## What I did

**Added `gates/L2.6/`:**

- **`CONTRACT.md`** — the frozen surface, additive to L1.1's `Entry`/`Manifest` (I own the contract, §4):
  two new fields `Entry.Resident bool` / `Entry.ResidentBytes int64`, and one new method
  `Manifest.CheckResidentBudget(ceiling int64) error`. References `docs/01 §1` / `docs/02 L2.6` — does not
  restate them.
- **`g26_budget_test.go`** (`//go:build gate`, `package l26`) — four gates, each observing the EFFECT (the
  real `CheckResidentBudget` return on a directly-built `Manifest` — no router, no oracle, no model):
  - **G26a** — refuses above the ceiling, passes at/under it, and the ceiling is actually READ (both halves on
    one 6 GiB manifest, ceiling varied 7/6/6−1/5 GiB). Kills always-pass, always-fail, ignored/hard-coded
    ceiling; pins the strict-"exceeds" boundary (== fits).
  - **G26b** — the charge is the SUM, not the max/first (two entries each < ceiling but summing over; plus a
    single-entry control proving it is the sum crossing, not one entry).
  - **G26c** — only the always-resident set is charged; a 16 GiB on-demand model passes, the same model
    flipped to `Resident` refuses. Kills "sum everything" AND proves the flag gates the charge.
  - **G26d** — a `Resident` entry with `ResidentBytes <= 0` attests no footprint and is refused (the
    accretion guard, mirror of `Verify`'s blank-digest); with a real footprint it passes; a non-resident
    zero-footprint entry is NOT refused (rule scoped to the resident set).

**Scope decision — the disk governor is DEFERRED, not gated.** L2.6 is titled "Loadout **+ disk governor**,"
but the disk governor needs **real disk pressure** (`docs/03 §4` names "real disk pressure" as
`//go:build livegate`; `docs/02` D-L0: "Fill a real disk") and is the `DiskGovernor` named in `docs/04 #11` as
a v1 dead export. It is not deterministically gateable now. I scoped this gate to the deterministic
resident-set **memory** budget and deferred the disk governor with a named revival condition (`CONTRACT.md`
"The LIVE half") — the same discipline L2.5 used for its rerank/dense half.

## The `--apply-all` result — N/A this pass (this is §4, not §3)

**`gates/L2.6/mutants/` is intentionally empty.** A mutant patches an implementation, and none exists yet
(`gates/README.md`: "A mutant patches an implementation, so it cannot precede one … Empty before step 3 is
correct"). The mutant pass happens at ACCEPTANCE, after the builder builds. Verbatim state this pass:

```
$ go test -tags gate ./gates/L2.6/   # RED — does not compile: Entry.Resident / Entry.ResidentBytes /
                                      #   Manifest.CheckResidentBudget undefined. That IS the signature
                                      #   check (gates/README.md); correct pre-build state, same shape as A03.
$ go test -tags gate ./gates/L1.1/   # ok (cached) — additive fields, L1.1's Entry literals are all keyed,
                                      #   so the new zero-valued fields do not disturb it. Frozen unit unharmed.
$ go build ./...                      # exit 0 — no product code touched (reviewer never writes product code, §6).
```

## The builder's HOLES (from REPORT-frontier-3) — resolved or deferred

- **"The next gate is L2.6, and only the reviewer can write it. … Highest-value item."** — **RESOLVED.** Gated
  here. This is the builder→reviewer channel working exactly as `docs/03 §5` says it must: the builder refused
  to declare the frontier dry (two prior "dry" calls were each proven wrong), re-checked each ungated unit
  against the L2.5-det gateability bar, and named the one unit with a docs-frozen shape+home. It was right.
- **"`docs/05 §2` names no explicit `loadout`/`governor` package."** — **RESOLVED as far as the docs allow.**
  §2 line 44 lists only `router/`. I placed the budget on `Manifest` in `package router` because that is where
  the signed loadout already lives (`router.go:75`) and the budget is a property *of that manifest* — the most
  defensible reading. Recorded in `CONTRACT.md` Holes; `docs/05 §2` should name the home or confirm it.
- **"H2 (BLOCKING) — agent app-facing product HTTP API unspecified; blocks L5 substance and the A03 discharge
  of all 25 seams."** — **DEFERRED, not mine.** A Dave/`docs/` decision, not a gate. Unchanged by L2.6.
- **"`docs/05 §2` names no `core/updater` home for the A/B slot manager."** — **DEFERRED, standing docs hole,**
  not L2.6's. Unchanged.

## A03 — unchanged and RED by design

I added no product symbol, so `gates/antipattern/` A03 is unchanged (25 dead exports, RED by design — the
governance-precedes-consumer ledger; memory [[a03-red-is-expected-ledger]]). Not greened, not alarmed. **Note
for the builder:** when L2.6 lands, `CheckResidentBudget` will itself become an exported symbol whose only
caller is this gate until the loadout-assembler/provisioning path consumes it — i.e. it will *add to* A03's
ledger, exactly as `FuseRRF`/`Trim` did at L2.5. That is expected, not a regression.

## New holes I am recording (in `CONTRACT.md`)

- **The `>` vs `>=` boundary is my reading, not a docs-frozen fact.** `docs/01 §1` freezes "overflow" /
  "exceeds," not whether a resident set *equal to* the ceiling fits. I read equal-fits (strict `>`). If Dave
  intends equal-to-ceiling to refuse, `docs/01 §1` should say so and G26a's boundary flips. Flagged so the
  builder does not have to guess and so a later doc change is traceable.
- **The exact ceiling is not frozen** (`~5–7 GB` is a range), so `ceiling` is a function argument, not a
  constant. The gate pins behaviour around whatever ceiling is passed, never a value.

## My own errors / self-check

- I chose the contract surface (`Resident`/`ResidentBytes`/`CheckResidentBudget`) rather than mirroring an
  existing implementation shape — because none exists (§4). The risk is that I invented *policy* the docs
  leave open; I mitigated it by making the ceiling an argument (not a const), scoping the footprint rule to
  the resident set, and recording the boundary as a hole rather than smuggling it in as fact. If a reader
  finds a policy call baked into the gate that `docs/01 §1` does not support, that is my error to fix — say so
  and I will, and record why (`docs/03 §6`).
- I verified the mutation-relevant claims against CODE, not comment: I confirmed L1.1's `Entry` literals are
  keyed (`grep`) before asserting the added fields keep L1.1 green, and confirmed `router.go` has no
  `Resident`/budget symbol before asserting the red is a genuine does-not-compile. The `--apply-all` mutant
  proof is owed at acceptance and is not claimed here.

## Verdict

**`gates/L2.6/` is authored, frozen, and RED for the right reason** (missing frozen symbols → does not
compile). L1.1 green, product build clean, A03 unchanged. The unit is **not** done — done requires the builder
to build to green and a reviewer mutant pass to make every gate red (`docs/03 §3`). **Next move is the
builder's: implement `Entry.Resident`/`ResidentBytes` + `Manifest.CheckResidentBudget` to `gates/L2.6/`.**
