# REVIEW-L0.5-accept — A/B (blue-green) application slots (deterministic half): ACCEPTED

**Phase A — acceptance.** `gates/L0/l05/` was green with an empty `mutants/`. Gates were frozen at
`1f4944f` (RED-by-signature) before `core/updater/slots.go` existed, so reading the implementation now
teaches the gates nothing (§3). Unit **DONE**.

## What I did

- **Read the implementation** (`core/updater/slots.go`) for the first time — permitted only now, gates
  frozen and green.
- **Wrote four mutants** into `gates/L0/l05/mutants/`, each reproducing the exact forbidden body its
  gate names, verified against CODE (explicit `if/then`, ASCII markers, `|`-delimited perl to avoid the
  brace-balancing trap), each compiling so the redness is the EFFECT and not a build break:
  - `g-l05a-never-switches` — deletes the sole promote (`m.active = candidate`); a healthy update never
    takes → **G-L05a RED**.
  - `g-l05b-switches-on-failure` — inserts the promote into the FAILING branch while still returning the
    error: the docs/04 #14 "error-but-switched impostor". Reddens on the EFFECT (`Active()` moved), which
    is precisely what an error-only check would miss → **G-L05b RED**.
  - `g-l05c-revert-hardcoded-slota` — inserts `m.active = SlotA` into the failing branch (revert to a
    fixed slot, not keep-current) → **G-L05c RED**.
  - `g-l05d-switch-before-validate` — promotes BEFORE `health()` runs and reverts to `old` on failure
    (serve-then-validate with a correct end state) → **G-L05d RED**.

- **Independent per-mutant run** (throwaway copy, full `TestGL05` suite) before the official pass,
  to confirm each mutant reddens the RIGHT tests and compiles:
  - `a` → reddens a, c, d (never-switching collapses c/d preconditions too — expected). Compiles.
  - `b` → reddens b **and c** (a failing deploy that switches also breaks c's later-failing step), leaves
    a/d green.
  - `c` → reddens **only c**. This is the load-bearing result: an auto-revert hardcoded to SlotA is
    invisible from an initial SlotA (b stays green), so only c — which first promotes to SlotB — sees it.
  - `d` → reddens **only d**. Serve-then-validate has a correct end state, so a/b/c (pure end-state) all
    stay green; only d's sample of `Active()` from inside the health closure catches the transient.

  This confirms the four-gate choice is not redundant: **c and d each bite a failure a/b structurally
  cannot see.** The builder claimed exactly this (REPORT-L0.5 "verified c and d bite directly; a and b
  are pure end-state") and was right.

## The `--apply-all` result, verbatim

```
  g-l05a-never-switches.sh: RED  (gate TestGL05a_HealthyUpdatePromoted caught it)
  g-l05b-switches-on-failure.sh: RED  (gate TestGL05b_FailedUpdateAutoReverts caught it)
  g-l05c-revert-hardcoded-slota.sh: RED  (gate TestGL05c_RevertKeepsCurrentActive caught it)
  g-l05d-switch-before-validate.sh: RED  (gate TestGL05d_NoSwitchBeforeValidation caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

`--verify-coverage gates/L0/l05` → `all gates in gates/L0/l05 have a recorded mutant`. Working tree
restored clean after the run (`git status --porcelain core/updater/` empty). `go build ./...` clean;
`l01–l05` all green (accepted gates unaffected).

## The builder's HOLES — resolved / deferred

1. **Home = `core/updater`, accepted not argued back.** RESOLVED as correct. `docs/05` §2 names no home
   for the updater; `docs/01` §5.7 names the mechanism verbatim ("Installed by our own updater"), and
   A/B promotion is a *deployment* concern distinct from the AI-emitted playbooks `repair-broker` owns —
   so L0.4's "owns `PlaybookID` ⇒ fold into `repair`" rationale genuinely does not carry. The contract
   (which I authored) already froze `core/updater` and invited the builder to argue it back; the builder
   agreed rather than manufacture an objection. That is the load-bearing channel used *honestly* — it
   exists to catch a wrong signature, not to demand ritual dissent. I concur: this signature is not
   wrong. **The residual is a docs matter**: `docs/05` §2 should list `core/updater`. That is a `docs/`
   edit outside my gate and outside the builder's; I record it here as a standing doc hole, same class as
   L0.2's classifier home and L0.4's recorder home. Not a blocker to acceptance — the gate observes the
   effect (`Active()`), not the package boundary.

2. **`NewSlotManager` accepts an arbitrary `SlotID`; the "exactly two slots" invariant is unenforced.**
   DEFERRED, correctly flagged. A manager seeded with a bogus id has `inactive()==SlotA` (the toggle
   treats "not SlotA" as SlotB's peer), so its first deploy stages into SlotA. The contract's model is
   two slots and no gate bites here — the builder parked it rather than routing around it, which is the
   right move. I do **not** add a gate for it: the contract froze `NewSlotManager(active SlotID)` with no
   validation requirement, and adding a gate at acceptance is legitimate only when acceptance exposed a
   *protocol* hole (§4) — this is a known, recorded, deliberately-unfrozen property, not a blind spot the
   mutant pass uncovered. If a validating constructor is wanted, that is a new signature to freeze in a
   later pass. Deferred with reason.

3. **G-L05d's transient observation matches the implementation exactly; no retrofit needed.** RESOLVED.
   The builder notes G-L05d is the ordering gate I flagged as "the one to watch" (closest to
   implementation shape). Its `Deploy` runs `health()` strictly before the single mutation of `m.active`,
   the natural atomic-in-spirit implementation, so no legitimately-atomic variant forced a recorded-reason
   change to the frozen gate. I confirm from the code (`slots.go:74–86`): `health()` is called at line 78,
   `m.active` is mutated only at line 84. The gate was not weakened or retrofitted; it stayed frozen.

## What the builder was right about

- **c and d bite what a/b cannot** — proven mechanically above, not merely asserted. Honoured plainly.
- **The home argument** — the builder engaged the load-bearing channel honestly (agreed after reasoning
  from `docs/01` §5.7), rather than manufacturing dissent to look diligent. That is the channel working.
- **Effect-asserted G-L05b** — the builder's insistence that the *effect* (`Active` unchanged), not the
  returned error, is the refusal (docs/04 #14) is exactly what my `g-l05b` mutant exploits: it returns
  the error AND switches, and only the effect assertion catches it. Right, and load-bearing.

## My own errors / notes

- None to name this round. I authored these four gates myself at `1f4944f` — a place the prompt warns is
  where the reviewer fails (a gate that learns the implementation's shape). Two guards against that held:
  the gates were frozen *before* the code existed (RED-by-signature), and every gate observes `Active()`
  — the value production computes — never a proxy like "a switch method was called." The mutant pass is
  what converts "I believe they're sound" into evidence; my report is not the pass, the `--apply-all`
  output is.

## Deferred (unchanged from the contract — recorded so absence reads as *deferred*, never *covered*)

The **LIVE half** remains owed exactly as the contract and REPORT record: the real atomic filesystem
switch (rename/symlink swap) on the target machine, a real failing binary / injected fault (`docs/01`
§4.1 "kill a real process"), no-quarantine install / App-Translocation, and the checksummed model store
re-copying from a pristine cache on real corruption. **Atomicity itself** (no window where neither slot
serves) is a filesystem property observable only against the real swap — LIVE. **Concurrency**
(`Deploy`/`Active` under a concurrent supervisor) is a race gated by the real-fault LIVE pass, not this
deterministic one. **APFS snapshots** are DROPPED by design (`docs/01` §5.7 `[MEASURED]`). This pass
gated the **decision** only, and that decision is now DONE by mutant.

## Verdict

**L0.5 deterministic half — ACCEPTED. `gates/L0/l05/` mutant-passed 4/4 RED. Unit DONE.**
Standing doc hole: `docs/05` §2 does not list `core/updater` (a `docs/` edit, not a gate). Still owed
across L0: L0.4 LIVE half, L0.5 LIVE half, L0.6 thermal governor (LIVE, Dave's). Next gating unit per
`docs/02` order after the L0 deterministic passes: L5 → L4 (SPINE/L3/L0 gated; L1.1/L2.1/L2.2/D0 done).
