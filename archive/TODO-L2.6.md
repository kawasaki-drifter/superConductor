# TODO-L2.6 — loadout resident-set memory budget (deterministic half)

Gated by REVIEW-L2.6.md. Home: `services/router/` (Manifest lives in package router, router.go:75).

## Gap analysis vs gates/L2.6/{CONTRACT,g26_budget_test}.md

Additive to L1.1's `Entry`/`Manifest`. Three frozen symbols to add:

- [ ] `Entry.Resident bool` — membership in always-resident tier; only these are charged.
- [ ] `Entry.ResidentBytes int64` — attested resident footprint; REQUIRED (>0) for a Resident entry.
- [ ] `Manifest.CheckResidentBudget(ceiling int64) error` — pure fn over the manifest.

### Behaviour the gates pin
- G26a: sum of resident set > ceiling ⇒ error; == ceiling ⇒ nil (strict `>`); ceiling actually read.
- G26b: charge is the SUM, not max/first. Single-entry control passes.
- G26c: only Resident entries charged; on-demand (huge) not charged; flag gates the charge.
- G26d: Resident entry with ResidentBytes <= 0 ⇒ error (footprint rule, scoped to resident set),
  even at absurdly-high ceiling; non-resident zero-footprint NOT refused.

### Order note
Per-entry footprint check (<=0) must be able to refuse even when the sum fits (G26d ceiling=100GiB).
So footprint refusal happens during iteration, before the sum-vs-ceiling compare.

## Build order
1. Add two fields to `Entry`. (keyed L1.1 literals ⇒ L1.1 stays green)
2. Add `CheckResidentBudget` method to `Manifest`.
3. `go test -tags gate ./gates/L2.6/` GREEN; `go test -tags gate ./gates/L1.1/` still green; `go build ./...`.
4. /v1/status exercised check + REPORT-L2.6.md.

## HOLES
- (from CONTRACT) `docs/05 §2` names no explicit loadout/governor package — budget placed on Manifest
  in package router (most defensible; where signed loadout lives). Reviewer/docs to confirm home.
- (from CONTRACT) boundary `>` vs `>=` is reviewer's reading; docs freeze "overflow" not the ==case.
- Disk governor = LIVE, deferred with revival condition (blob-provisioning path under real disk pressure).
