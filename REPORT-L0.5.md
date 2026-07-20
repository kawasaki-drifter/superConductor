# REPORT-L0.5 — A/B (blue-green) application slots (deterministic half)

## What I built

`core/updater/slots.go` (package `updater`), to the frozen `gates/L0/CONTRACT.md` §L0.5 signatures,
written without reading the gate first:

- `type SlotID string` with `SlotA="a"`, `SlotB="b"`.
- `type SlotManager struct{ active SlotID }` — retains the active slot across deploys so auto-revert
  can keep the CURRENT known-good (not a hardcoded slot).
- `NewSlotManager(active SlotID) *SlotManager`.
- `(m *SlotManager) Active() SlotID` — the EFFECT every gate observes.
- `(m *SlotManager) Deploy(health func() bool) error` — stages into the inactive slot, runs `health`
  **before** mutating `m.active`, promotes ONLY on pass (returns nil), and on fail leaves `m.active`
  unchanged and returns a non-nil error. The switch is the single line `m.active = candidate`, reached
  only after a passing check.

The ordering is the whole design: `health()` runs while `m.active` is still the old known-good, so
validate-precedes-promote holds and `Active()` sampled inside the closure returns the old slot. The
`inactive()` toggle (SlotB if active==SlotA else SlotA) is what makes revert keep the current slot
rather than assuming it started on SlotA.

## Gate state

`gates/L0/l05/` — **GREEN**, all four gates ran and passed (verified with `-v`):
G-L05a healthy-promoted · G-L05b failed-auto-reverts · G-L05c revert-keeps-current · G-L05d
no-switch-before-validation.

I proved the green is not vacuous (my discipline, `docs/03` §6): transiently applying the two subtle
forbidden bodies reddened exactly their gates and nothing else —
- switch-before-validate → **G-L05d RED** ("serving slot was already \"b\", want SlotA");
- hardcoded-revert-to-SlotA → **G-L05c RED** ("later FAILING deploy left the serving slot at \"a\", want SlotB").
Both restored to GREEN. (The recorded-mutant pass over `gates/L0/l05/mutants/` is yours at acceptance.)

## Exact commands I ran

```
go build ./...                                   → ok (product build clean)
go vet ./core/updater/                           → ok
go test -tags gate ./gates/L0/l05/               → ok
go test -tags gate -v -run TestGL05 ./gates/L0/l05/  → 4/4 PASS
go test -tags gate ./gates/L0/l0{1,2,3,4}/       → ok, ok, ok, ok (accepted gates unaffected)
# self-check (reverted): switch-before-validate → G-L05d RED; revert-to-SlotA → G-L05c RED
```

## HOLES

- **Home = `core/updater` — accepted, not argued back.** The reviewer flagged (loudly) that `docs/05`
  §2 names no home and invited folding into `core/repair-broker` or `core/supervisor`. I accept the
  reviewer's own most-spec-faithful reading: `docs/01` §5.7 says "Installed by **our own updater**",
  and A/B promotion is a *deployment* concern, distinct from the AI-emitted playbooks `repair-broker`
  owns — so L0.4's "owns `PlaybookID`, fold into `repair`" rationale genuinely does not carry. The new
  package expands the frozen layout by one, and the load-bearing channel is "argue a wrong signature
  back" — but I do not think this one is wrong, so I record agreement rather than manufacture an
  objection. If `docs/05` §2 should be updated to list `core/updater`, that is a docs edit outside my
  gate.
- **`NewSlotManager` accepts an arbitrary `SlotID`; the contract's invariant is "exactly two slots".**
  A manager seeded with a bogus id (neither `a` nor `b`) has `inactive()==SlotA` (my toggle treats
  "not SlotA" as SlotB's peer), so its first deploy stages into SlotA. Nothing gates this — the
  contract's own model is two slots — but I flag that the constructor does not validate its argument.
  Parked, not routed around. If a `NewSlotManager` that rejects out-of-set ids is wanted, that is a
  signature the reviewer would freeze.
- **G-L05d's transient observation matches my implementation exactly** — the reviewer named G-L05d as
  "the one to watch" (an ordering invariant via a transient `Active()` sample, closer to
  implementation shape than pure end-state). My `Deploy` runs `health()` strictly before the single
  mutation of `m.active`, which is the natural, atomic-in-spirit implementation, so no
  legitimately-atomic-switch-and-validate variant forced a recorded-reason change. G-L05d needed no
  retrofit.

## On `GATES.md` / `CONTRACT.md`

Nothing I think is wrong. The four gates are distinct and each bites a real, shippable failure mode
(verified c and d bite directly; a and b are pure end-state). The four-not-two choice is justified —
c and d catch exactly what a/b cannot. The contract's forbidden-bodies table maps one-to-one onto the
gates and matches the observed reddenings.

## Deferred (not covered — recorded so absence reads as *deferred*)

The **LIVE half** is untouched and remains owed, exactly as the contract records: the real atomic
filesystem switch (rename/symlink swap) on the target machine, a real failing binary / injected fault
(`docs/01` §4.1 "kill a real process"), no-quarantine install / App-Translocation, and the checksummed
model store re-copying from a pristine cache on real corruption. Atomicity itself (no window where
neither slot serves) is a filesystem property observable only against the real swap — LIVE. APFS
snapshots are DROPPED by design. Concurrency (`Deploy`/`Active` under a concurrent supervisor) is a
race gated by the real-fault LIVE pass, not this deterministic one. This pass gates the **decision**
only.

Then stopped. The reviewer's mutant pass over `gates/L0/l05/mutants/` + `/v1/status` `exercised` are
what make this green sufficient — I cannot declare it done.
