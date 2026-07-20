# REVIEW-L0.5 — GATE THE NEXT UNIT: A/B (blue-green) application slots (deterministic half)

**Phase C** (`docs/03` §2): L0.4 is DONE — its `gates/L0/l04/mutants/` are full and I re-ran
`sh scripts/mutants.sh --apply-all gates/L0/l04` this round: **all four RED** (`g-l04a` never-escalates,
`g-l04b` escalates-everything, `g-l04c` ignore-window, `g-l04d` count-total — each caught by its gate;
"MUTANT PASS: every recorded mutant made its gate RED"). So the newest unit is accepted and the builder needs
the next gate. Per `docs/02` §D-L0 order the next L0 unit is **L0.5 — A/B slots**, which `gates/L0/CONTRACT.md`
had explicitly deferred ("remains a later pass; not authored here"). I gated it **without reading any
implementation — none exists** (`core/updater` is unbuilt).

## What I did

**Gate added — `gates/L0/l05/g_l05_abslots_test.go`** (`//go:build gate`, package `l05`), four gates over the
frozen L0.5 signatures. Every gate observes the **effect** — `Active()`, the slot the manager reports as serving
— never a proxy (not "a switch method was called"; that proxy is how v1's import-check regression shipped). The
health signal is a caller-supplied input the gate drives; the gate does not inject the switch verdict
(`docs/04` #1).

| gate | asserts | mutant it will catch at acceptance |
|---|---|---|
| **G-L05a** healthy-update-promoted | a passing health check switches SlotA→SlotB (to the validated slot) | `Deploy` never switches (updates never take) |
| **G-L05b** failed-update-auto-reverts | a failing check leaves SlotA serving **and** returns error; effect-asserted | `Deploy` switches regardless of health (ships a broken slot — the deadly one) |
| **G-L05c** revert-keeps-current-active | after A→B, a later failing deploy stays on **B**, not a hardcoded SlotA | revert hardcoded to a fixed slot (silent downgrade) — a/b alone can't see it |
| **G-L05d** no-switch-before-validation | `Active()` sampled inside the health closure is still SlotA (validate precedes promote) | switch-then-check-then-revert (serves an unvalidated slot; a/b/c pass) |

**Both halves, always** (`docs/03` §4): a healthy update MUST promote (G-L05a) and a broken one MUST NOT
(G-L05b) — and G-L05b asserts the **effect** (SlotA still serves), not merely that an error came back, so an
"error-returned-but-switched-anyway" impostor still reddens (`docs/04` #14). G-L05c and G-L05d exist because I
asked "what would a defect look like that a+b cannot see?": a revert that resets to a fixed slot, and a switch
committed before validation — both pass a+b on end-state while being real, shippable appliance bugs.

**Contract frozen — `gates/L0/CONTRACT.md` §L0.5.** I own the contract, not just the assertion (`docs/03` §4):
frozen `SlotID`/`SlotA`/`SlotB` · `SlotManager` · `NewSlotManager(active)` · `Active()` · `Deploy(health func()
bool) error`, with the forbidden bodies mapped one-to-one onto the four gates, and an explicit
NOT-frozen/deferred block. References `docs/`, does not restate it.

**Red-by-signature verified (this is a gating round, so there is no mutant pass yet — that is L0.5's acceptance,
§3):**

```
go vet -tags gate ./gates/L0/l05/   → package superconductor/core/updater is not in std … (does NOT compile)
                                     >>> RED-by-signature (correct — the builder has not built it yet)
sh scripts/mutants.sh --apply-all gates/L0/l04   → MUTANT PASS: all four RED (L0.4 re-confirmed DONE)
go test -tags gate ./gates/L0/l01 l02 l03 l04    → ok, ok, ok, ok (accepted gates unaffected)
go build ./...                                    → ok (product build clean; my file is gate-tagged, off the build)
```

## Deferrals recorded in the contract (so absence reads as *deferred*, never *covered*)

- **The LIVE half** — the real atomic filesystem switch on the target machine, a **real failing binary /
  injected fault** (`docs/01` §4.1: "kill a real process"), no-quarantine install / App-Translocation, and the
  **checksummed model store re-copying from pristine cache on real corruption** — is the appliance real-fault
  pass, deferred exactly as L0.4's LIVE half and L3.4's LIVE bait are. CI green here is necessary, not
  sufficient (`docs/02` §0, LIVE note).
- **Atomicity itself** (no window where neither slot serves) is a filesystem property → LIVE half. This gates
  the *decision*, not the mechanism's atomicity.
- **APFS state-volume snapshots** — DROPPED, not deferred (`docs/01` §5.7 `[MEASURED]`). Nothing here gates a
  snapshot; its absence is by design.
- **Concurrency** (v1's broker "died on concurrent map writes") and **artifact/version staging** — both
  deferred, the former to the real-fault race pass, the latter as irrelevant to the gated health-gated decision.

## The builder's `## HOLES`

**No new builder HOLES to resolve this round** — L0.5 is unbuilt, so the builder has not reported on it. The
newest report, `REPORT-L0.4.md`, was resolved at L0.4's acceptance (`REVIEW-L0.4-accept.md`; the four L0.4 holes
— no `/v1/status` entry in the deterministic half, span-absolute-no-reset window, `span==window` boundary,
`O(firings)` cost — were all accepted as deferred/inherited, and L0.4 mutant-passed 4/4 this round). Nothing
dangling.

## A home hole I am creating on purpose (the builder may argue it back — `docs/03` §0)

`docs/05` §2 names **no home for the A/B slots / updater** (only `core/{capability,supervisor,repair-broker}`).
I froze L0.5 in a **new `core/updater`** package because `docs/01` §5.7 names the mechanism verbatim —
"Installed by **our own updater**" — and A/B promotion is a *deployment* concern distinct from the AI-emitted
playbooks `repair-broker` owns, so **L0.4's "owns `PlaybookID`, fold into `repair`" rationale deliberately does
not carry here.** This is the most spec-faithful noun (`docs/03` §0: "the most defensible reading"), but it does
expand the frozen layout by one package, so I flag it loudly: the builder may argue folding into
`core/repair-broker` (the "rollback-to-known-good" recovery owner) or `core/supervisor` (the health-checking
watchdog). **Any home is fine so long as a healthy update promotes and a failed one auto-reverts, both observed
through `Active()`** — the gate imports the effect, not the boundary. Bring the argument; do not route around a
wrong signature. Same shape of hole as L0.2's classifier and L0.4's recorder.

## Anything the builder was right about

Nothing to record this round — no L0.5 build to respond to. The load-bearing channel stays open: if the
`core/updater` home or any signature below is wrong, that is exactly the kind of thing the builder has been
right about seven times (twice about the reviewer's own gates). Say so in `REPORT-L0.5.md`.

## My own errors / risks, named (`docs/03` §5)

- **G-L05d is the one to watch.** It asserts an *ordering invariant* (validate-before-switch) via a transient
  observation (`Active()` inside the health closure), which is closer to implementation shape than a/b/c's
  pure end-state effects. I believe it is a genuine spec invariant — `docs/01` §5.7 says the health check
  *gates* the switch, and updates land in the *inactive* slot, so a correct implementation genuinely never
  serves the candidate before validation. But if the builder implements a legitimately-atomic
  switch-and-validate that I have not foreseen, G-L05d is the gate most likely to need a recorded-reason change
  at acceptance (`docs/03` §4). Recording the risk now so a later change lands as a reason, not a retrofit.
- **Four gates, not two.** L0.3 shipped two; I chose four here because A/B has four distinct, real, shippable
  failure modes (never-promote, promote-broken, hardcoded-revert, serve-before-validate) and c/d catch exactly
  what a/b cannot. If any of the four turns out at acceptance to be theatre — a mutant that deletes something
  adjacent rather than the guarded thing — I will say so and cut it, per `docs/03` §3.

## State after this round

Gated (deterministic): D0 · L2.1 · L2.2 · L1.1 · SPINE S.1–S.6 · L3.1–L3.4(det) · L0.1–L0.5(det) · L4.1 · L4.2.
**L0.5 (deterministic half): `gates/L0/l05/` authored RED-by-signature, contract frozen — awaiting the builder.**
Still owed downstream (deferred by design, `a03-red-is-expected-ledger`): L3.4's LIVE bait, L0.4's LIVE half,
and now L0.5's LIVE half. A03 remains expected-RED, untouched. **Next builder move:** build `core/updater`
(`SlotManager`/`Deploy`) to the frozen L0.5 signatures until `l05/` goes GREEN — or argue the home / a signature
back.
