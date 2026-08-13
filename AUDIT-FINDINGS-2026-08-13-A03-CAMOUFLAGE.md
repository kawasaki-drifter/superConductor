# AUDIT-FINDINGS 2026-08-13 — PROVER (out-of-loop pass, round 8)

HEAD audited: `f45b4469` (builder post-r115 hand-backs). Delta since prover pass 145 (`8890811b`):
reviewer r115 acceptance of `24SWEEP-P4`/`G-KOT` (`a32799c5`/`564971c0`, gates-only — census arms +
mutants c/d, closed my pass-145 `24SWEEP-P5` sweep half), then the builder's hand-back doc `f45b4469`
(205-line note, no product/gate change) reporting `gates/antipattern`
`TestA03Ledger_TheStandingSetIsFrozen` RED at HEAD on a claimed false positive.

Toolchain: Go 1.26.4, `just` present, verdicts **RUN** (every claim below executed on the box in a
`/tmp/scprove` copy).

---

## FINDING 24TRIP-P16 (MED, REVIEWER lane) — the frozen-ledger delta detector is camouflaged behind the permanently-red A03 census, so a 24SPILL-P21 delta rode 33 commits unseen; the escape hatch the gate offers would launder a census bug into the permanent ledger

### Where
- `gates/antipattern/antipattern_test.go:86-185` (`a03DeadSet`) — the census; `:88` `const modPrefix = "superconductor/"`, `:127` `if !strings.HasPrefix(p, modPrefix) { continue }`.
- `gates/antipattern/g_a03_ledger_test.go:68` (`TestA03Ledger_TheStandingSetIsFrozen`) — the frozen-set **delta detector**, frozen at r60 (2026-08-03, `7a75cae6`) at 14 entries.
- `gates/antipattern/antipattern_test.go:187` (`TestA03_NoTestOnlyExports`) — the **permanently-red** census (fails whenever `len(dead)>0`; with a 14-entry ledger it fails every run **by design** — the file header: *"THE PERMANENTLY-RED LEDGER IS MADE TO CARRY A SIGNAL"*).
- `justfile:200-213` + `scripts/tripwire-observe.sh` — the per-round green-lie detector (`just tripwire`); the antipattern selection is *"every one but A03"*.
- `embedded_ingestor.go:37` (`ExtractIngestor`, root `package superconductor`) — the newly-dead symbol; caller at `cmd/scd/ingestor_bundle.go:24`.

### The property claimed
The A03 ledger is the project's **24SPILL-P21 detector**: its own failure text says *"AN ADDITION HERE IS
USUALLY NOT A NEW STUB — IT IS AN EXISTING SYMBOL WHOSE CALLER WAS REMOVED … a one-line change in `cmd/scd`
that COMPILES, leaves 64 of 65 exam packages `ok`, restores two closed HIGH findings, and whose ONLY trace
anywhere is this list getting one entry longer."* It exists so a silently-unwired guarantee (the seal
wiring `24WIRE-P1`, the injection guard `24INJ-P1` — both A03-ledger-tracked families) cannot be un-called
without the exam going red. `just gates` and `just tripwire` are the two mechanisms meant to make that red
visible **per round**.

### The effect measured (RUN, actual output)

**(1) The delta detector is RED at HEAD.**
```
$ go test -tags gate -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/
--- FAIL: TestA03Ledger_TheStandingSetIsFrozen (0.06s)
    A03-LEDGER FAILED — 1 exported symbol(s) LOST OR NEVER HAD A PRODUCTION CALLER …
      ADDED  ./ExtractIngestor   (embedded_ingestor.go:37:1 ExtractIngestor)
    The ledger went from 14 to 15.
```

**(2) The builder's "false positive" half is CORRECT — `ExtractIngestor` has a live production caller.**
`grep ExtractIngestor` (non-test) → `cmd/scd/ingestor_bundle.go:24 superconductor.ExtractIngestor(dir)`;
that caller `extractBundledIngestor()` is itself called at `cmd/scd/provision_ingest.go:91`; `go build
./cmd/scd/` exits 0. The chain is live. The census reports it dead because the root package's import path
is the bare `"superconductor"` (no trailing slash), and `:127` `!strings.HasPrefix("superconductor",
"superconductor/")` is **true** → the import is dropped → the caller in `cmd/scd` is never credited to the
root dir `.`. The census is **structurally blind to every export in root `package superconductor`** whose
callers live in other packages. Today that is exactly one symbol; it grows with each root-package export.

**(3) This is NOT "RED at HEAD" — it has been RED for 33 commits.** `embedded_ingestor.go` was created at
`5b1f5a4e` (24PROV-P6, 2026-08-13), ten days AFTER the ledger froze (r60, 2026-08-03). Checked out
`5b1f5a4e` and ran the gate: **already FAIL, same `ADDED ./ExtractIngestor`, ledger 14→15.** `git rev-list
5b1f5a4e..HEAD` = **33 commits** — spanning acceptances r106–r115 and prover passes 137–145. None caught it.

**(4) The structural reason it stayed invisible — the delta detector is excluded from BOTH routine runs:**
- `just gates` runs `go test -tags gate ./gates/...`, which includes `./gates/antipattern/`. But that
  package is **permanently FAIL** (`TestA03_NoTestOnlyExports` fails by design). Measured:
  `go test -tags gate ./gates/antipattern/` → `FAIL superconductor/gates/antipattern`. A reviewer cannot
  distinguish "the always-red census" from "the frozen-set delta went red" — the delta is camouflaged
  behind the baseline red. **This is `24TRIP-P2`'s own defect verbatim** (justfile:202-205: *"the
  antipattern package's whole-package verdict is permanently FAIL … so `go test ./gates/antipattern/`
  cannot distinguish A04-green from A04-red — a fake control regressed SILENTLY for 9 commits behind that
  red"*), one test over.
- `just tripwire` was built (24TRIP-P2) to de-camouflage the live antipatterns — but its selection is
  *"every one but A03"* (justfile:206). Measured: `grep -c "A03Ledger\|TheStandingSetIsFrozen"
  scripts/tripwire-observe.sh justfile` → **0, 0**. The frozen-set delta detector appears **nowhere** in
  the tripwire selection. Measured: `just tripwire` → **exit 0 (GREEN)** while
  `TestA03Ledger_TheStandingSetIsFrozen` is RED. The green-lie detector has a green-lie of its own.

The 24TRIP-P2 de-camouflage treated "A03" as one monolithic always-red thing and excluded it by
name-prefix. But A03 has **two tests of opposite signal polarity**: `TestA03_NoTestOnlyExports`
(permanently red, carries no per-round signal) and `TestA03Ledger_TheStandingSetIsFrozen` (green normally,
red on a delta — exactly the live tripwire de-camouflage is for). Excluding "all A03" dropped the one A03
test that carries a signal.

### Why the gate and its mutant both miss it (docs/06 §0)
There is no product mutant here — this is a defect in the **observability of the meta-gate itself**. The
mechanism that was supposed to surface it (`24TRIP-P2`'s tripwire-observe) has the blind spot baked into its
selection string. The whole-package `go test` verdict is a **proxy** for "all antipattern signals green";
that proxy is saturated-red by the permanent A03 census, so it cannot report the frozen-set delta. The
delta detector's RED is not asserted by any per-round mechanism, so it is invisible exactly the way a silent
green is — a load-bearing tripwire that has been non-functional and unseen for 33 commits.

### Reachability / blast radius — MED
- **Today:** a loud RED that nobody's routine run surfaces; the specific symbol (`ExtractIngestor`) has a
  real caller, so no product invariant is breached *right now*.
- **The latent hole (why it is not LOW):** while the baseline stays red, the frozen-ledger delta detector
  is **non-functional across its entire scope**, not just the root package. Any 24SPILL-P21 delta occurring
  now (a silently-removed caller of ANY tracked live export — e.g. unwiring `services/seal/UnsealDEK` or the
  injection guard, the very HIGH-finding-restoring class the ledger exists to catch) changes the dead set
  from "15 vs frozen 14" to "still red, different set" — invisible behind an already-red package and an
  A03-excluding tripwire. The meta-tripwire that guards the OTHER tripwires against silent caller-removal is
  itself down.
- **The remedy trap (why the reviewer must be warned):** the gate's own failure text offers *"add it to
  `a03Ledger` … WITH the reason (a symbol landed ahead of its consumer)."* `ExtractIngestor` is NOT ahead
  of its consumer — it HAS one. Adding it to the frozen ledger would record a **false** governance reason
  and freeze a census blind spot into the permanent ledger, converting a loud false-positive into a
  **silent** blind spot for the whole root package forever. The correct fix is the census; the escape hatch
  is the wrong one here, and it is the prominent one.
- **Not HIGH:** no runtime data/provenance/seal breach; this is defense-in-depth regression detection, and
  the current state is loud (red), not yet silenced.

### The shape of the fix (property for the reviewer to gate — author gate-first, without this probe)
1. **The frozen-ledger delta detector must be observable per-round, independent of the permanently-red A03
   census.** Select `TestA03Ledger_TheStandingSetIsFrozen` into `tripwire-observe` the way `24TRIP-P2` did
   for A04 — so a planted dead-set delta (a real exported symbol whose only production caller is removed)
   reds the per-round tripwire even though the whole antipattern package is FAIL by design. Property: with
   the census baseline red, a caller-removal delta still turns `just tripwire` red.
2. **The census must credit callers of root-package (`superconductor`) exports.** Fix `a03DeadSet` to admit
   the bare `superconductor` import and map it to the root dir `.` (the `modPrefix` check + `TrimPrefix` at
   `:127-130` both assume a trailing slash). Gate/mutant: plant a root-package export called only from
   `cmd/`, assert the census does NOT list it dead (reverting the fix reds it); symmetrically a
   root-package export with no caller must still be flagged.
3. **Reviewer/operator caution (not a gate):** do NOT discharge the current RED by adding `ExtractIngestor`
   to `a03Ledger`. It has a live consumer; the correct fix is (2), which also restores the tripwire for the
   root package. The ledger-addition path masks it.

---

## Tripwires — §3, checked this pass (RUN)

`just tripwire` deterministic subset **GREEN with teeth** (each line printed its own OBSERVED count):
- **no-unauthenticated-file-read** — `TestGStoreI_TraversalTagFailsClosed` green (teeth `gstorei-revert-traversal-guard`).
- **record append-only** — surface (`TestG22a`) + EFFECT (`TestG22g`, teeth `g22g-drop-triggers`) + tamper-evident (`TestG_L22h` 5/5) + survives-reopen (unsealed + sealed) all green.
- **provenance never launders** — `TestG12g_SandboxProvenanceIsComputedOnly` green (teeth `g12g-launder-measured`); `sandbox-read-contained` `TestG12j` green.
- **seal fails closed** — ephemeral twins `TestG_L23[abcd]` 4/4 green (signed *Apple Development … DUQ6HW6GK5*); persistent-custody refusals `TestG_L23j/m/n` green; zeroize canary/orphan-scratch/plaintext-shred green.

Unreachable-by-prover this pass (LIVE hardware / signed bundle / resident model — printed
`UNREACHABLE-PER-ROUND` by the target, NOT proven here):
- **sandbox-denies-network** `TestG12a` (livegate). Deterministic proxy (read-containment `G12j`) green.
- **provenance-never-launders (tier)** `TestG13e` mlx-labelled-swap (livegate). Deterministic proxy (`G12g` computed-only) green.
- zeroize-RUNTIME-trigger (`hdiutil` seal), provision-ingest/refresh/dark, opaccess-engage — all LIVE.

Note: the `just tripwire` GREEN verdict is itself subject to this finding — it excludes the A03Ledger delta
detector (see 24TRIP-P16 (4)). "Deterministic subset GREEN" does not include the frozen-ledger tripwire.

## §4b — intent pass (docs/00 re-read from file)
Re-read `docs/00-PRODUCT.md` in full. My compressed intent summary matches the file (air-gapped appliance;
three verbs; provenance never launders; fails closed; crypto-shred under one SE key; no terminal; reports
its own truth) — **no prover self-drift**. The recently-landed tool-pinning tier (`24SBOX-P3/P4`,
`24SWEEP-P4` — pin `sandbox-exec`/`ps`/`hdiutil`/`diskutil` absolute) traces DIRECTLY to §3 (*"it can be
captured; that is a design input"* + the sandbox/crypto-shred invariants) via docs/04's ambient-PATH
antipattern — hardening toward intent, not drift. No OPERATOR intent question this pass.

## Probe classes run this pass
- Meta-gate observability: does the routine run surface a red gate (whole-package verdict vs per-test signal)?
- Census correctness: import-prefix matching against the module root path (no-slash root import).
- Temporal reach: git-checkout the introducing commit; count commits the red rode.
- Remedy-path adversary: does the escape hatch the gate offers mask the defect?
- §3 tripwire sweep by execution; §4b docs/00 re-read + self-drift check.

## Cleared this pass
- `ExtractIngestor` chain is live (build + call-graph traced) — the false-positive half of the builder's
  hand-back is confirmed sound, not a real removed-caller regression.
- Census correctly sees calls FROM the root package TO subpackages (those imports carry the slash) — the
  blindness is one-directional (callers OF root exports), not a total root-package blackout.
