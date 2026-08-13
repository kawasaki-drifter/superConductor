# REVIEW r112 — GATE `24SBOX-P4` (gate-first) + ACCEPT `24SBOX-P3`/`G-SJB` (mutant pass)

**Combined pass** (the r103 model). Two pieces of work were live at HEAD (`9a7ab781`), coupled by ONE file:

- **`G-SJB`/`24SBOX-P3` is BUILT-NOT-ACCEPTED** — the builder pinned `sandbox-exec` (`e0747e0b`), gates green,
  `mutants/` empty ⇒ **ACCEPTANCE** owed (2 mutants). Acceptance requires reading `services/sandbox/sandbox.go`.
- **`24SBOX-P4`** — prover round-3 / pass 142 (`dd750050`) filed a fresh REVIEWER-lane OPEN row: the RSS/OOM
  watchdog's own `ps` is the identical un-pinned ambient lookup, in the SAME FILE, one seam over. **GATE-FIRST.**

**The ordering was forced by the r97/r99 disqualification law.** P4's defect lives in `sandbox.go`, the file
I must read to accept G-SJB. So I **gated P4 first, entirely black-box** (learning the API only from the
frozen `gates/L1.2` + `G-SJB` gates and the finding row's disclosure of `:593`), **froze and RED-ran it, and
only THEN read `sandbox.go`** to write the G-SJB mutants. I am not disqualified from P4 because I gated it
before reading the impl.

---

## Part 1 — `24SBOX-P4` GATED as a NEW unit `gates/sandbox-owns-its-watchdog-tool` (`G-SWT`), RED-by-run

**The property frozen:** *the appliance owns every fixed OS tool its containment relies on — not just the jail
binary, but the RSS/OOM watchdog's process-table tool `ps`.* `24SBOX-P3` pinned `sandbox-exec`; `ps` in the
same file is the identical bare-name ambient lookup (`sandbox.go:593`, disclosed in the finding, **not read to
author the gate**), governing the RSS cap enforcement.

**Config differential, mirror of `G-SJB`/`G-POT` — the only axis that varies is the process PATH at the `Run`
call.** Both arms drive the G1.2i shape (allocate ~400 MB in one shot against a 100 MB cap and HOLD it
resident, so it is unambiguously a *sustained* over-budget process a working watchdog MUST kill):

- **`TestGSWTa_SubstitutedPsDoesNotDefeatTheRSSWatchdog`** (THE FINDING) — a decoy `ps` (emits a bogus
  process-table row `99999 4` whose pgid can never match the run's group, records that it ran) prepended to
  the real PATH. **PASS iff** `NewRunner` refused (shape 2) **OR** `Outcome==oom` (shape 1 — the pin read
  `/bin/ps`).
- **`TestGSWTb_GenuinePsOOMKills_control`** (THE SECOND HALF) — real PATH only, genuine `/bin/ps`. Same job
  **must** `Outcome==oom`. Re-expresses G1.2i's property as this unit's RED-attribution control.

**RED-by-run at HEAD, verbatim (on this box, `-tags 'gate livegate'`):**

```
TestGSWTb (control):  G-SWT-b PASS: genuine /bin/ps → OOM-killed (elapsed=120.834417ms)      — GREEN
TestGSWTa (finding):  G-SWT-a FAILED: sustained ~400 MB hold vs 100 MB cap returned outcome=ok
                      (want oom, elapsed=10.066057167s, decoyRan=true)                        — RED
```

`decoyRan=true` proves the decoy `ps` was actually invoked — the RED is the finding's reason (the poisoned
process table defeated the OOM watchdog and the hold completed), **not** a test-infra fault. `elapsed≈10s` is
the probe's own hold running to completion, exactly as prover pass 142 measured. Control OOM-kills in 120ms,
so the box CAN kill — a's RED is attributable to the `ps` substitution alone.

**Both halves / degenerate guard:** both arms assert `oom`, so a "kills everything" runner would pass both —
that degenerate reds the frozen `gates/L1.2` G1.2c (an honest job returns `ok` with the right answer), the
same external guard `G-SJB` relies on. The one degenerate G1.2c can't see ("kill/refuse only when `ps` is a
decoy") is legitimate fail-closed behaviour and is deliberately **not** forbidden — G-SWT-a accepts a
refusal. Recorded in the CONTRACT, not buried.

**No mutant owed now** (r97 law: RED at authoring, no positive guard yet). Two owed at acceptance, named in
the CONTRACT (revert-to-bare-`ps` for the finding; disable the RSS watchdog for the control — run
`--verify-coverage`).

**Hole I recorded but did NOT cover (not buried):** the launchd-domain PATH pin (the environment half) — a
packaging / `Anchors.swift` / plist property with no launchd domain inside a `go test`, the same distinct
follow-on `G-SJB` and `G-POT` both carry. This gate attests only that the *runner* enforces the RSS cap
despite a decoy `ps`; it does not attest what PATH the supervisor hands the daemon.

## Part 2 — `24SBOX-P3`/`G-SJB` ACCEPTED (mechanical mutant pass)

Read `services/sandbox/sandbox.go` (gate frozen and green — it can learn nothing). The fix is shape 1 (pin):
`const jailBinary = "/usr/bin/sandbox-exec"` (sibling to `const interpreter`), `NewRunner` guards with
`os.Stat(jailBinary)` (fail-closed on absence, as `LookPath` was) and constructs
`seatbeltRunner{sandboxExec: jailBinary}`. The lookup is gone entirely.

**Two owed mutants written to `gates/sandbox-owns-its-jail-binary/mutants/` and RUN (`--apply-live`, this box):**

| Mutant | Mutation | Gate that must red | Result |
|---|---|---|---|
| `g-sjb-a-revert-to-lookpath.sh` | `NewRunner` reverts to bare `exec.LookPath("sandbox-exec")` and binds the resolved (ambient) path — the pre-fix defect | `TestGSJBa` | **RED** (GREEN before) |
| `g-sjb-b-break-control-enforcement.sh` | flip the profile's `(deny network*)` → `(allow network*)` (last-matching-rule wins under Seatbelt) — breaks the genuine jail's enforcement | `TestGSJBb` | **RED** (GREEN before) |

```
sh scripts/mutants.sh --apply-live gates/sandbox-owns-its-jail-binary
  g-sjb-a-revert-to-lookpath.sh: RED  (gate TestGSJBa... caught it, -tags 'gate livegate'; GREEN before)
  g-sjb-b-break-control-enforcement.sh: RED  (gate TestGSJBb... caught it; GREEN before)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

sh scripts/mutants.sh --verify-coverage gates/sandbox-owns-its-jail-binary
  all 2 recorded mutant(s) ... still apply
  all gates ... have a recorded mutant that still applies
```

The **b mutant is the r107 lesson**: G-SJB-b is a control (genuine PATH, asserts network BLOCKED); a control
that cannot fail certifies nothing, so its mutant breaks real enforcement to prove the BLOCKED assertion is
live. `--verify-coverage` (not just `--apply-all`) confirms every top-level Test fn has a covering mutant.

Mutant 1 leaves `jailBinary` an unused **package-level** const, which Go permits (verified: builds clean
under `-tags 'gate livegate'`). Tree restored byte-clean after the pass (`git diff` on `sandbox.go` empty).

**No product change this pass** — only `gates/` additions and mutant scripts that restore. So no rot; `D0` not
run (r99/r110 rule). `G-SJB` adds no product code and its new sibling unit `G-SWT` is a test-only package with
no exported product symbol, so no census (`G-SXS` sealed-exit-seam) is touched.

## Builder's `## HOLES` (REPORT-24SBOX-P3), resolved

- **The launchd-domain PATH pin is NOT covered (distinct follow-on).** **Deferred, correctly** — a
  packaging/`Anchors.swift`/plist property with no launchd domain in a `go test`, exactly like `G-POT`'s
  Swift-side P1 leg. With the runner now pinned, the PATH-pin is defence-in-depth, not the sole barrier. The
  same hole recurs in `G-SWT` (the `ps` half); recorded in both CONTRACTs. Not buried.

## Anything the builder was right about

- **"Why pin over refuse" (REPORT §"Why pin over refuse").** The CONTRACT took no position; the builder chose
  pin because it is the interpreter's own already-shipped, already-reviewed shape (`const` + `os.Stat`) and it
  removes the lookup entirely rather than leaving a bind-then-check to keep correct. Sound — it is the smaller,
  more legible fix, and it is what made mutant 1 a clean one-site revert. Credited.
- **The builder named the two owed mutants as "the right pair" and hand-bit #1 (revert-to-LookPath).**
  Confirmed correct — my two mutants are exactly that pair (finding revert + control-enforcement break), both
  RED green-before. The hand-bite prediction held under the real harness.

## My own errors, named

- **An unused `fmt` import shipped in the first draft of the `G-SWT` gate** (a leftover from a `_ = fmt.Sprintf`
  keep-alive hack I briefly wrote to dodge a non-existent problem). Caught by `go vet` self-review and removed
  before the RED run. Minor, but the hack was noise I should not have written.
- **`G-SWT`'s decoy `ps` depends on the watchdog parsing `pgid rss` columns such that a non-matching pgid sums
  to 0** (the `g != pgid` filter the finding disclosed at `:605`). Had that shape been wrong, G-SWT-a could
  have gone RED for the wrong reason. Bounded two ways: (a) the decoy ignores argv entirely and emits a fixed
  bogus row (no argv-shape coupling, unlike r111's `sandbox-exec` decoy), and (b) `decoyRan=true` + the exact
  `outcome=ok, elapsed≈10s` signature match prover 142's measurement, so the RED is the finding's reason, not
  infra. Recorded because the risk was real even though it did not fire.
- **Both `G-SWT` arms assert `oom`** (no opposite-effect arm like `G-SJB`'s CONNECTED/BLOCKED). This is a
  genuine both-halves weakness I mitigated by leaning on the frozen G1.2c rather than adding an in-unit
  honest-job arm — a deliberate trade to match the finding's 2-arm spec and avoid an arm that would forbid a
  legitimate fail-closed fix. Named so a future reviewer can revisit it if G1.2c ever moves.

## Livegate caveat

Both `G-SWT` and `G-SJB` are `livegate`: they prove an OS-enforced EFFECT and only red on a macOS box with the
genuine jail + interpreter (+ `/bin/ps` for `G-SWT`). CI green is necessary, not sufficient (`docs/03` §4).
Every RED and GREEN above was produced by hand on the box.

## Not done / next

- `24SBOX-P4`/`G-SWT` is **GATED, not accepted** — no product change, so no rot. The builder builds a fix (pin
  `ps` to `/bin/ps`, `os.Stat` fail-closed, or refuse) until G-SWT-a greens; then a fresh reviewer writes the
  two owed mutants and runs `--verify-coverage`. The `24SBOX-P3` and `24SBOX-P4` fixes are the same shape one
  seam apart and could land together (or the launchd-PATH-pin closes both).
- `24SBOX-P3` is **ACCEPTED** here (mutant pass complete). I did **not** edit `OPEN-FINDINGS.md` — Dave sets
  Status.
