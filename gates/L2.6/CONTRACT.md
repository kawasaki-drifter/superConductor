# `gates/L2.6` — loadout resident-set budget: the frozen contract

*`docs/01-ARCHITECTURE.md` §1 owns the hardware budget; `docs/02-DELIVERABLES.md` L2.6 owns the scope. This
owns the signatures. It does not restate them — read §1 first.*

The budget, verbatim from `docs/01 §1`:

> **This is a router-enforced budget, not a guess.** The loadout assembler checks the resident set against the
> ceiling **at provisioning time** — online, where a too-heavy loadout is cheap to fix — and refuses rather
> than discovering the overflow in the field. *"Always resident" accretes*; it is gated as a budget precisely
> so it cannot silently drift.

Home: `services/router/` (`docs/05 §2` — the router; the signed loadout `Manifest` already lives in
`package router`, `router.go:75`). See **Holes** — `docs/05 §2` names no separate `loadout`/`governor`
package, so the budget check lands on the `Manifest` it governs, in `package router`, which is the most
defensible reading and where the shape it guards already is.

---

## The two halves — and why this gate is the deterministic one

L2.6 is titled "Loadout **+ disk governor**." Those are two governors that fail in different ways, so they are
gated apart — the same split already used for L2.5, L0.4, L0.5, L3.3 and L3.4.

| governor | guards | needs | gated |
|---|---|---|---|
| **the loadout resident-set memory budget** | the always-resident tier does not exceed its RAM ceiling | nothing; pure arithmetic over a hand-fed manifest | **THIS GATE** |
| the disk governor | free disk before pulling model blobs | **real disk pressure** on a real volume | **LIVE — deferred** |

**This gate freezes and observes only the deterministic half: the resident-set memory budget.** It is a frozen
*decision* in `docs/01 §1` (a router-enforced budget over the ~5–7 GB always-resident tier, checked at
provisioning, refusing on overflow), and it has a v1-class defect it exists to catch — a loadout that
discovers its overflow *in the field* instead of refusing at construction (the `refuse-not-discover` shape of
`docs/04 #6`, already the spine of `Manifest.Verify()`), plus `docs/04 #11`'s `DiskGovernor` /`Loadout`
exported-but-never-enforced dead symbols.

The disk governor is LIVE (`docs/03 §4`: "real disk pressure" is `//go:build livegate`; `docs/02` D-L0 note:
"Fill a real disk") and is deferred with a revival condition below.

Every property below is observed by handing `CheckResidentBudget` a directly-built `Manifest` — no router
construction, no availability oracle, no blob loader, no model. The value checked is the production code's own
returned `error`, so the budget may be reported **Operational**, not merely compiled.

## `services/router` — the frozen surface (additive to L1.1's `Entry`/`Manifest`)

L1.1 froze `Entry` and `Manifest` (`gates/L1.1/CONTRACT.md`). L2.6 is **additive**: two new fields on `Entry`
and one new method on `Manifest`. L1.1's gates construct `Entry` with keyed literals, so the new zero-valued
fields do not disturb them — L1.1 stays green.

```go
// Added to Entry — the resident-set budget dimension.
type Entry struct {
	// ... L1.1's frozen fields (Name, Capability, Tier, Origin, License, Digest, Priority) ...

	// Resident marks membership in the ALWAYS-RESIDENT tier (docs/01 §1/§2.2a — embedder,
	// reranker, guard, ASR, injection screener are always resident; the primary reasoning
	// model and the hot-swap specialist are NOT — they have their own budget lines and load
	// on demand). Only Resident entries are charged against the resident-set ceiling.
	Resident bool

	// ResidentBytes is the entry's attested resident memory footprint, in bytes, measured at
	// provisioning. REQUIRED for a Resident entry: a resident model that attests no footprint
	// is how "always resident" accretes silently (docs/01 §1), so it is refused — the mirror
	// of Verify's blank-digest rule. Ignored for a non-resident entry.
	ResidentBytes int64
}

// CheckResidentBudget refuses a loadout whose ALWAYS-RESIDENT set exceeds the RAM ceiling — at
// provisioning time (this is a pure function of the manifest, callable before New/Serve), so the
// overflow is caught online and refused, never discovered in the field (docs/01 §1, docs/02 L2.6;
// the refuse-not-discover shape of docs/04 #6).
//
//   - The charge is the SUM of ResidentBytes over the Resident entries — not the largest, not the
//     first. Non-resident entries are NOT charged, whatever their ResidentBytes.
//   - "Exceeds" is strict: charge > ceiling ⇒ error; charge == ceiling ⇒ nil (it fits). [reviewer
//     reading — see Holes; docs freeze "overflow", not the boundary.]
//   - A Resident entry with ResidentBytes <= 0 attests no footprint ⇒ error, whatever the ceiling.
//
// ceiling is the always-resident budget in bytes. It is a PROVISIONING INPUT, not a constant,
// because docs/01 §1 gives a RANGE (~5–7 GB) — pinning an exact ceiling here would freeze policy
// the docs left open (cf. classCeiling, reviewer-owned in L1.1). The gate constructs its own.
func (m Manifest) CheckResidentBudget(ceiling int64) error
```

## Forbidden

- **No overflow discovered in the field.** An over-ceiling loadout is refused by `CheckResidentBudget` at
  provisioning, synchronously, as a pure function of the manifest — never deferred to a serve-time surprise.
- **The budget is the SUM of the resident set.** Not the max single entry, not the first, not "everything." A
  check that reads one entry, or that charges the on-demand reasoning/specialist models against the
  always-resident ceiling, is the defect.
- **On-demand models are not charged.** A non-resident entry — however large its footprint — never counts
  against the always-resident ceiling. `Resident` gates the charge.
- **A resident entry with no attested footprint is refused.** `ResidentBytes <= 0` on a `Resident` entry is a
  hole in the budget through which the resident tier drifts; it is refused, not silently charged as zero.
- **No hard-coded ceiling.** The ceiling is read from the argument; the same manifest passes under a generous
  ceiling and is refused under a tight one.

## The LIVE half — the disk governor, DEFERRED with its revival condition

**Not gated here, and not stubbed here.** The disk governor — refusing to pull model blobs when free disk on
the real volume is below a floor — needs **real disk pressure** (`docs/03 §4`; `docs/02` D-L0: "Fill a real
disk"), so its gate is `//go:build livegate`, CI-green-necessary-not-sufficient. It is also the `DiskGovernor`
named in `docs/04 #11` as a v1 dead export, so its LIVE gate must observe **enforcement** (a real pull refused
under real pressure), not the mere existence of the symbol.

**Revival condition:** when the blob-provisioning path (the loadout assembler that pulls/stages model weights
onto the volume, downstream of L1.3 serving) exists and can be driven against a real filesystem under real
disk pressure. Only then can "a pull is refused when free disk < floor, and proceeds when above" be frozen
against a real volume — freezing it now would mean inventing the pull/stage surface, which is exactly the
invention this discipline forbids.

## Holes

- **`docs/05 §2` names no explicit `loadout`/`governor` package** (line 44 lists only `router/ origin-aware
  capability router`). The resident-set budget is placed on `Manifest` in `package router` because that is
  where the signed loadout already lives (`router.go:75`) and the budget is a property *of that manifest*.
  Recorded as the most defensible reading; `docs/05 §2` should name the home or confirm it. (Same class as the
  L0.2/L0.4/L0.5 home holes.)
- **The boundary (`>` vs `>=`) is the reviewer's reading, not a docs-frozen fact.** `docs/01 §1` freezes
  "overflow" / "exceeds the ceiling"; it does not state whether a resident set *equal to* the ceiling fits.
  Read here as: equal fits (strict `>` refuses). If Dave intends equal-to-ceiling to refuse, `docs/01 §1`
  should say so and this gate's G26a boundary flips.
- **The exact ceiling is not frozen** (`~5–7 GB` is a range), so it is a function argument, not a constant.
  The gate does not pin a ceiling value; it pins the *behaviour* around whatever ceiling is passed.

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-20 | Created — deterministic half (resident-set memory budget: `CheckResidentBudget`, `Entry.Resident`/`ResidentBytes`). | Gate the next docs-frozen critical-path unit (REPORT-frontier-3 surfaced L2.6 as gateable: frozen shape `docs/01 §1`, frozen home `services/router`). Disk-governor LIVE half deferred with a named revival condition. |
