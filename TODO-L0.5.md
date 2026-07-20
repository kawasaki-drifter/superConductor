# TODO-L0.5 — A/B (blue-green) application slots (deterministic half)

Gate: `gates/L0/l05/g_l05_abslots_test.go`. Contract: `gates/L0/CONTRACT.md` §L0.5.
Home (recorded reviewer hole): **new `core/updater`** package `updater`. Reviewer invited an
argument to fold into `repair-broker`/`supervisor`; I accept `core/updater` — see decision below.

## Signatures (frozen — implement to these)
- `type SlotID string`; `SlotA="a"`, `SlotB="b"`
- `type SlotManager struct{ /* unexported */ }`
- `NewSlotManager(active SlotID) *SlotManager`
- `(m *SlotManager) Active() SlotID`  — the EFFECT every gate reads
- `(m *SlotManager) Deploy(health func() bool) error`

## Semantics that make each gate green
- Deploy sequence MUST be: pick inactive → run health() → **only if true** switch → return.
  - a: health true ⇒ Active becomes the OTHER slot (SlotA→SlotB), nil.
  - b: health false ⇒ Active UNCHANGED (SlotA), **non-nil error** (effect is the refusal, docs/04 #14).
  - c: revert keeps CURRENT active (toggle from live slot), never hardcoded SlotA.
  - d: at the instant health() runs, Active() still returns the OLD known-good (validate-before-switch).

## Plan
1. [DONE] Build `core/updater/slots.go` to the frozen signatures.
2. [DONE] `go test -tags gate ./gates/L0/l05/` → GREEN.
3. [DONE] `go build ./...`, `go vet` clean; accepted gates l01–l04 unaffected.
4. [DONE] Write REPORT-L0.5.md. Mutants + /v1/status + reviewer pass are the reviewer's, not mine.

## HOLES
- **Home = `core/updater`.** I accept the reviewer's most-spec-faithful reading (`docs/01` §5.7
  "Installed by our own updater"; A/B promotion is a deployment concern, not an AI-emitted playbook).
  Not arguing it back. Recorded so absence-of-argument reads as agreement, not oversight.
- **Inactive-slot toggle for non-{A,B} active.** `NewSlotManager` takes an arbitrary `SlotID`; the
  contract says "exactly two exist". I toggle as: inactive = SlotB if active==SlotA else SlotA. So a
  manager seeded with a bogus id deploys into SlotA. Not gated; contract's own invariant is "two
  slots". Parked, not routed around.
