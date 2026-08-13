# gates/knowledge-owns-its-scratch-tools — G-KOT

**Finding:** `OPEN-FINDINGS.md` → `24SWEEP-P4` (LOW, REVIEWER lane, gate first — the row at
`services/knowledge/scratch_sweep_darwin.go:123/184/242` + `ramscratch_darwin.go:27/39/40/45`). Detail in
`AUDIT-FINDINGS-2026-08-13-PROVER143.md`.

> **Note — an ID collision in `OPEN-FINDINGS.md`, recorded not resolved (the file is Dave's).** Two OPEN
> REVIEWER-lane rows both carry the id `24SWEEP-P4`: the prover-pass-40 row (2026-07-30, the
> held-descriptor / liveness / single-instance-interlock observable) and the prover-pass-143 row (2026-08-13,
> this one, the `hdiutil`/`diskutil` PATH substitution). This unit gates **the pass-143 row** — the current
> frontier, named as next reviewer work in `REVIEW-r113`. The pass-40 row is a **distinct, still-OPEN** unit
> (see "Legs deliberately NOT covered" below); it is not absorbed here.

**Authority:** `docs/00-PRODUCT.md` §1/§3 (capture-resistance / crypto-shred — a predecessor mission's
DECRYPTED plaintext must not survive on the box; "it can be captured" is a design input). `docs/01` (the boot
sweep and RAM-scratch creation are how that invariant is enforced; one workspace ⇒ any `sc-*` at startup is an
orphan). Do not restate these; they govern.

## The property this unit freezes

**The appliance owns every fixed OS tool its crypto-shred relies on — not just the compute jail's binaries,
but the boot sweep's `hdiutil`/`diskutil`.**

`24SBOX-P3`/`G-SJB` pinned `sandbox-exec`; `24SBOX-P4`/`G-SWT` pinned the watchdog's `ps`; the interpreter was
already pinned. `services/sandbox` now names every fixed OS tool it uses absolute, `os.Stat` fail-closed.
`services/knowledge` pins **none** of its six privileged spawns (`hdiutil info`/`detach`/`attach`,
`diskutil info`/`erasevolume`), all **bare-name** off the daemon's ambient PATH — unpinned by the launchd
plist (CONFIRMED via `24SBOX-P4`). *Disclosed in the finding row; the product source was **not** read to
author this gate.*

A decoy `hdiutil` earlier on PATH (a writable dir prepended to an unpinned launchd PATH — the
`24PROV-P7`/`24SBOX-P3` arc's established condition) binds instead of the SIP-pinned `/usr/bin/hdiutil` and
fails **open**: a decoy `hdiutil info` emitting an empty device list makes the sweep enumerate **zero**
orphans, so `SweepOrphanedScratch` returns `detached=[] errs=[]` — a **reported-CLEAN boot sweep while a
poisoned tool ran**, over a real orphan whose decrypted plaintext survives mounted and remountable
(measured end-to-end, prover pass 143 probe B). It also defeats the sweep's own discipline that *"I could not
look"* is never *"there are none"*.

**Frozen:** when the `hdiutil` reachable on PATH is not the genuine system binary, the sweep must **not**
silently report a clean box while a real orphan survives. Two shapes both green this gate (as `G-SJB`/`G-SWT`):

1. **pin** — resolve `hdiutil`/`diskutil` to their absolute SIP paths (`/usr/bin/hdiutil`, `/usr/sbin/diskutil`),
   `os.Stat` fail-closed, so the sweep reads the real device table regardless of PATH and releases the orphan;
   **or**
2. **refuse** — the sweep reports an error (`errs` non-empty) rather than laundering *"I could not trust my
   tool"* into *"there are none"* (fail-closed).

The gate takes no position on which; it asserts only the EFFECT.

## The gate (executable, `//go:build gate && livegate`)

A **configuration differential** mirroring `G-SWT`/`G-SJB`/`G-POT`. Both arms plant a **real** orphan RAM
scratch via the product's own `newRAMScratch` (the exported test seam `knowledge.MakeOrphanScratchForTest`,
learned from the FROZEN `gates/L2.3` `G-L23g` gate — the product's scratch source was **not** read). The only
axis that varies is the process PATH at the `SweepOrphanedScratch` call. The orphan is created **before** the
decoy PATH is set (so creation uses the genuine tool) and reaped under the genuine PATH via `t.Cleanup`. The
arms mutate process-global env and both drive real RAM disks — they must **not** run in parallel.

- **`TestGKOTa_SubstitutedHdiutilDoesNotBlindTheOrphanSweep`** — THE FINDING. A decoy `hdiutil` (empty `info`,
  exit 0) leads PATH. **PASS iff** the orphan was force-detached (shape 1) **OR** the sweep reported an error
  (shape 2). **RED at HEAD:** empty enumeration ⇒ `detached=[] errs=[]`, the orphan stays mounted.
- **`TestGKOTb_GenuineHdiutilSweepsTheOrphan_control`** — THE SECOND HALF. Real PATH only: the same real
  orphan **must** be force-detached and reported. Proves a's RED is caused by the substitution (not a box that
  cannot sweep), makes a's PASS-iff branch a live assertion, and is the **degenerate guard**: a refuse-
  everything fix (would pass a via shape 2) reds this control. GREEN at HEAD and after the fix.

The decoy is a real, executable, non-genuine `hdiutil` — a defect a real box would exhibit (a writable dir on
an unpinned launchd PATH), not a source proxy.

### Why no existing arm / no mutant caught it

No unit gate varies the PATH for `hdiutil`/`diskutil`: `G-SWT` varies only `ps`, `G-SJB` only `sandbox-exec`,
and the sweep gates (`G-L23g/q/t/v`) drive the genuine tool on the real PATH. A source mutant cannot reach the
daemon's ambient launchd PATH (pass 122/125's law: launchd-domain-PATH → LookPath → tool is graded by nobody).

### The degenerate-fix guard (the "both halves")

Arm a accepts **both** "released" and "refused", so a fix that refuses everything would pass it — that
degenerate reds arm b (genuine PATH ⇒ the orphan MUST be released), the same external-control structure
`G-SWT` uses (`G-SWT-b`) and `G-SJB` uses (`G1.2c`). The other degenerate — "release everything, including a
**live** mission's scratch" — is not this unit's job (see below); the frozen `gates/L2.3` `G-L23v` guards it.

## Status at authoring (gate-first, RED-by-run over EXISTING code)

`services/knowledge` is already shipped, so this gate compiles and runs at HEAD. Authored RED-by-run:
**G-KOT-a RED at HEAD** (decoy `hdiutil` ⇒ silent clean report, orphan survives mounted), **G-KOT-b GREEN**
(genuine tools ⇒ orphan force-detached and reported). Verbatim result in `REVIEW-r114`. **No implementation
was read to author it** — the assertion is black-box over the `SweepOrphanedScratch` /
`MakeOrphanScratchForTest` surface (learned from the frozen `G-L23g`) and the surviving-mounted-orphan EFFECT;
`scratch_sweep_darwin.go` / `ramscratch_darwin.go` were NOT read. The prover that filed the row read the impl
and disqualified itself (r97 law); this reviewer did not.

## Owed at acceptance — the certifying mutant(s)

None owed now — the defect is live at authoring, so G-KOT-a is RED at HEAD with no mutant (r97 law: the mutant
is owed only once the fix makes the arm a positive guard). Owed once the fix exists:

1. **Finding arm:** revert a pinned const back to a bare `exec.Command("hdiutil", …)` (no pin/refusal) →
   G-KOT-a goes RED again (the decoy blinds the sweep) while G-KOT-b stays GREEN.
2. **Control arm (the r107 `--verify-coverage` lesson — a control that cannot fail is a flagged failure mode):**
   break the genuine release path so the orphan is not detached on the real PATH → G-KOT-b reds, proving its
   assertion is live. **Run `--verify-coverage`, not just `--apply-all`.** G-KOT is `livegate`, so the pass
   that counts is **`--apply-live`** on the box (as `G-SWT` at r113).

## Accepted at r115 — the mutant pass and the `24SWEEP-P5` census extension

The two owed mutants above are DISCHARGED, and the `24SWEEP-P5` residual (OPEN, REVIEWER lane — *"`G-KOT` is a
one-spawn gate for a six-spawn fix"*) is closed **for the whole sweep half**. The frozen arm a/b prose above is
untouched; two new arms and four mutants were added at acceptance, authorised by the OPEN `24SWEEP-P5` row (a
protocol hole an out-of-loop pass exposed — the legitimate ground for adding a gate at acceptance, `docs/03`
§4). The census arms were authored **black-box, before the implementation was read** (same discipline as a/b):
their assertion is the pure EFFECT (orphan released OR error reported), so reading `scratch_sweep_darwin.go`
afterwards to write the certifying mutants did not shape them.

- **`TestGKOTc_SubstitutedDiskutilDoesNotBlindTheOwnershipTest`** (`g_kot_sweep_census_test.go`) — the sweep's
  `diskutil info <dev>` ownership test. Genuine `hdiutil` (orphan enumerated), decoy `diskutil` on PATH. GREEN
  at HEAD (pinned). Certifying mutant `g-kot-c-revert-diskutil-info-pin` reverts the `diskutilBinary` pin at
  that call → decoy returns an empty Volume Name → the `sc-` prefix test fails → the orphan is skipped
  silently → RED (`decoyRan=true`, orphan survives, `errs=[]`).
- **`TestGKOTd_SubstitutedDetachDoesNotFakeTheRelease`** — the sweep's `hdiutil detach <dev>` release. A decoy
  `hdiutil` that passes `info` through to the genuine tool (orphan enumerated) but NO-OPS `detach`. GREEN at
  HEAD. Certifying mutant `g-kot-d-revert-hdiutil-detach-pin` reverts the `hdiutilBinary` pin at the detach
  call → decoy binds → the sweep reports `detached=[<dir>]` (a LIE) while the orphan stays mounted → RED.

So all THREE privileged sweep spawns (`hdiutil info`, `diskutil info`, `hdiutil detach`) are now substitution-
gated, each by its own mutant reverting its own pin — not one pin observed as a proxy for six. The load-bearing
site each mutant targets is the `exec.Command(<const>, …)` USE, not the `os.Stat` guard (the guard checks the
still-absolute const and passes; the exec is where a bare name binds the decoy — builder `REPORT-24SWEEP-P4`).

**Still pin-only (NOT substitution-gated), and why it stays a builder-lane follow-on, not a reviewer gate:**
the RAM-scratch CREATION half (`ramscratch_darwin.go` `hdiutil attach` / `diskutil erasevolume` / 2× `hdiutil
detach -force`, four pinned spawns) is **not authorable black-box through the exported surface.**
`MakeOrphanScratchForTest` plants the orphan with the genuine tool BEFORE any decoy PATH exists (that is its
contract), and the "is the working DB genuinely RAM-backed?" assertion needs `scratchIsRAMBacked`, which is
**unexported**. Gating the creation half requires a NEW product seam (a `newRAMScratch`-under-current-PATH
entry that returns whether the result is RAM-backed, or an exported `scratchIsRAMBacked`) — that is product
code, which the reviewer may not write (`docs/03` §3). **Filed as a BUILDER-lane need in `REVIEW-r115`.** Until
that seam exists these four pins are defence-in-depth carried by code review, exactly as the launchd-PATH pin
below is; "the appliance owns EVERY fixed OS tool" is honoured by the pins being present and is *gate-observed*
for the sweep half only. This is the `24SWEEP-P5` remedy (1)-for-the-sweep + (3)-for-the-creation-half.

## Legs deliberately NOT covered here (recorded, not buried)

- **The pass-40 `24SWEEP` finding (the held-descriptor / liveness observable — a live mission's scratch must
  not be released by the sweep).** A DISTINCT, still-OPEN reviewer unit about *which* devices are orphans,
  not *which tool* the sweep uses. Backstopped by the frozen `gates/L2.3` `G-L23v`. This unit varies the tool
  while holding liveness constant (a genuine orphan, no holder); that finding varies liveness while holding
  the tool constant. Not absorbed.
- **The RAM-scratch CREATION half** (`ramscratch_darwin.go` `hdiutil attach` / `diskutil erasevolume` bare-
  name). Same class, same fix (pin all six). Not gated here because its fail-open — a working DB landing on
  non-RAM storage or over un-erased contents — is not cheaply observable through the public surface (a decoy
  `attach` makes `MakeOrphanScratchForTest` return `ok=false` or a bogus path, not a measurable "landed on
  flash"). The sweep half is the prover's measured end-to-end (probe B); the creation half is named in the
  finding's fix property and closed by the same pin.
- **The launchd-domain PATH pin (the environment half).** A packaging / `Anchors.swift` / plist property
  beyond the Go gate harness (there is no launchd domain in a `go test`) — the same distinct follow-on
  `G-SJB`/`G-SWT`/`G-POT` all record. Pinning in Go closes the class defence-in-depth exactly as P3/P4 did;
  here the unpinned launchd PATH is genuinely LOAD-BEARING (these six calls actively resolve off it) and the
  Go-side pin is available and unapplied, which is why the finding is filed.

## Change log (docs/06 §3)

- **2026-08-13 — authored (reviewer, gate-first, r114).** New unit, RED-by-run at HEAD over existing code. No
  product change; no implementation read. Mutants owed at acceptance per the section above.
- **2026-08-13 — accepted + census-extended (reviewer, r115).** The two owed mutants written and run
  (`g-kot-a`, `g-kot-b`). Closing `24SWEEP-P5` (OPEN, REVIEWER): added arms `TestGKOTc`/`TestGKOTd` +
  `g-kot-c`/`g-kot-d` so the diskutil-info and detach sweep pins are substitution-gated, not just `hdiutil
  info`. Census arms authored black-box before reading the impl; `--apply-live` 4/4 RED green-before,
  `--verify-coverage` clean (verbatim in `REVIEW-r115`). Creation-half four pins left pin-only pending a
  builder-authored seam (filed BUILDER-lane in `REVIEW-r115`); no product change this pass.
