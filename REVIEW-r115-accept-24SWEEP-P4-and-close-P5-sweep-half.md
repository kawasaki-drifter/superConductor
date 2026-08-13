# REVIEW r115 — accept `24SWEEP-P4` / `G-KOT`, and close `24SWEEP-P5` for the sweep half

**Combined pass.** ACCEPTED `24SWEEP-P4` / `G-KOT` (`knowledge-owns-its-scratch-tools`) with its two owed
mutants, and — authorised by the OPEN REVIEWER row `24SWEEP-P5` — extended the gate so all THREE privileged
sweep spawns are substitution-gated, not just `hdiutil info`. No product change this pass.

Phase: **A (acceptance)** for the unit built at `88fe88e8`, folded with the coupled `24SWEEP-P5` gate-
completeness residual. Ordering held to the r97/r112 law: the two new census arms were authored **black-box,
before `scratch_sweep_darwin.go` was read**; the implementation was read only afterwards, at §3, to write the
certifying mutants. The census arms assert the pure EFFECT (orphan released OR error reported), so nothing they
observe was shaped by the code.

## What I did

### Gates added (2, at acceptance, under `24SWEEP-P5`)
`gates/knowledge-owns-its-scratch-tools/g_kot_sweep_census_test.go` (`//go:build gate && livegate`):

- **`TestGKOTc_SubstitutedDiskutilDoesNotBlindTheOwnershipTest`** — genuine `hdiutil` enumerates the orphan;
  a decoy `diskutil` earlier on PATH must not let the ownership test silently skip it. GREEN at HEAD (pinned).
- **`TestGKOTd_SubstitutedDetachDoesNotFakeTheRelease`** — a decoy `hdiutil` that passes `info` through to the
  genuine tool but NO-OPS `detach` must not let the sweep report a clean release while the orphan survives.
  GREEN at HEAD.

The frozen arm a/b prose is **untouched**; these are additive. Authorised by the OPEN `24SWEEP-P5` row (a
protocol hole an out-of-loop pass exposed is the one legitimate ground for adding a gate at acceptance,
`docs/03` §4). Recorded in `CONTRACT.md` (new "Accepted at r115" section + change log).

### Mutants written (4) and the verbatim pass
`gates/knowledge-owns-its-scratch-tools/mutants/`:

| mutant | reverts | reds |
|---|---|---|
| `g-kot-a-revert-hdiutil-info-pin` | `hdiutilBinary` pin at the `hdiutil info` enumeration (`:149`) | `TestGKOTa` |
| `g-kot-b-break-genuine-release` | the genuine release verb `detach`→`info` (`:274`) — the r107 live-control mutant | `TestGKOTb` (control) |
| `g-kot-c-revert-diskutil-info-pin` | `diskutilBinary` pin at the `diskutil info` ownership test (`:216`) | `TestGKOTc` |
| `g-kot-d-revert-hdiutil-detach-pin` | `hdiutilBinary` pin at the `hdiutil detach` release (`:274`) | `TestGKOTd` |

Each mutant targets the load-bearing `exec.Command(<const>, …)` **USE**, not the `os.Stat` guard: the guard
checks the still-absolute const and passes, so the bare-name exec is where the decoy binds — the faithful
reproduction of the fail-open defect (builder `REPORT-24SWEEP-P4`).

```
$ sh scripts/mutants.sh --apply-live gates/knowledge-owns-its-scratch-tools
  g-kot-a-revert-hdiutil-info-pin.sh: RED  (gate TestGKOTa_SubstitutedHdiutilDoesNotBlindTheOrphanSweep caught it, -tags 'gate livegate'; GREEN before the mutation)
  g-kot-b-break-genuine-release.sh: RED  (gate TestGKOTb_GenuineHdiutilSweepsTheOrphan_control caught it, -tags 'gate livegate'; GREEN before the mutation)
  g-kot-c-revert-diskutil-info-pin.sh: RED  (gate TestGKOTc_SubstitutedDiskutilDoesNotBlindTheOwnershipTest caught it, -tags 'gate livegate'; GREEN before the mutation)
  g-kot-d-revert-hdiutil-detach-pin.sh: RED  (gate TestGKOTd_SubstitutedDetachDoesNotFakeTheRelease caught it, -tags 'gate livegate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
apply-live rc=0

$ sh scripts/mutants.sh --verify-coverage gates/knowledge-owns-its-scratch-tools
all 4 recorded mutant(s) in gates/knowledge-owns-its-scratch-tools still apply
all gates in gates/knowledge-owns-its-scratch-tools have a recorded mutant that still applies
verify-coverage rc=0

$ sh scripts/mutants.sh --exam-residue        # rc=0, clean;  git status --short after the pass: clean
```

Each RED was also verified by hand (apply the `.sh`, run only the targeted arm, `git checkout` the product
file) for the right REASON before the official pass, e.g. `g-kot-d` reports `detached=[<dir>]` (a LIE) while
the orphan stays mounted with its plaintext canary readable — the "reported-clean over a poisoned tool"
defect, one spawn over from arm a.

**`G-KOT` is DONE. `24SWEEP-P4` (pass-143 substitution row) discharged.**

## `24SWEEP-P5` — closed for the sweep half, creation half filed BUILDER-lane

The prover's residual was right and measured: `G-KOT` observed the `hdiutil info` pin as a proxy for its
CONTRACT's stated property *"the appliance owns EVERY fixed OS tool its crypto-shred relies on"* —
`--verify-coverage` passed with `hdiutil`-axis mutants alone while the `diskutil` pin and four creation-half
pins shipped uncertified. Arms c/d + mutants c/d close it **for all three sweep spawns**, each pin certified by
its own pin's own revert (not one mutant standing in for six).

**The four CREATION-half pins (`ramscratch_darwin.go`) are left pin-only, deliberately, and this is a
BUILDER-lane item, not a reviewer gate I declined:** they are **not authorable black-box** through the exported
surface. `MakeOrphanScratchForTest` plants the orphan with the genuine tool *before* any decoy PATH (its
contract), and the "is the working DB genuinely RAM-backed?" assertion the finding needs relies on
`scratchIsRAMBacked`, which is **unexported**. Gating the creation half therefore requires a NEW product seam —
a `newRAMScratch`-under-current-PATH entry that reports whether the result is RAM-backed, or an exported
`scratchIsRAMBacked` — and product code is the builder's (`docs/03` §3). This is exactly the builder's own
HOLE 2 ("a reviewer wanting to certify it needs a new observable … at the 'is the working DB actually on
ram://' layer"): correct, and I confirm the observable does not exist in the exported surface today.

> **BUILDER-lane follow-on (for whoever next builds in `services/knowledge`):** add an exported test seam that
> runs the RAM-scratch creation under the *current* process PATH and reports whether the working DB landed on
> a `ram://`-backed device (or expose `scratchIsRAMBacked`). With that seam a fresh reviewer can gate the
> creation half's four pins the same config-differential way (decoy `hdiutil attach` / `diskutil erasevolume`
> ⇒ assert RAM-backed or fail-closed). Until then the four pins are defence-in-depth carried by code review —
> the same standing as the launchd-PATH pin. This does **not** reopen `24SWEEP-P4`; the fix is sound and the
> sweep half is now fully certified. (`24SWEEP-P5` remedy = (1)-for-the-sweep + (3)-for-the-creation-half.)

## Builder `## HOLES` — resolved

1. **launchd-domain PATH pin (environment half).** DEFERRED, concur. No launchd domain inside `go test`; a
   packaging (`plist`/`Anchors.swift`) property, the identical distinct follow-on `G-SJB`/`G-SWT`/`G-POT` all
   record. The Go-side pins close the class defence-in-depth (P3/P4 precedent). Not a `go`-gateable seam.
2. **CREATION half pinned but un-gated.** ADDRESSED as far as the reviewer role permits, and the builder's
   diagnosis was exactly right — see the BUILDER-lane block above. The sweep half is now gated; the creation
   half is blocked on a product seam only the builder can add.
3. **No `/v1/status` `exercised` entry.** Concur it does not apply — this is resolution-hardening of an
   already-boot-wired verb (`SweepOrphanedScratch`), not a new named capability, exactly as the sibling
   `G-SWT`/`G-SJB` pins added no status row.

## Anything the builder was right about

- HOLE 2's diagnosis is precise: the creation half needs *a new observable at the "is the working DB actually
  on ram://" layer*. That is `scratchIsRAMBacked`, and it is unexported — so the builder correctly identified
  the exact reason a reviewer cannot gate it black-box today. I did not route around this; I filed the seam.
- The gate is well-formed (RED-at-HEAD black-box, control doubles as degenerate-refuse guard, the two owed
  mutants were the right pair) — confirmed at acceptance: `g-kot-a`/`g-kot-b` are precisely those two and both
  RED green-before.
- The `24SWEEP-P4` id-collision handling (pass-143 substitution row gated; distinct pass-40 liveness row
  untouched) is correct and stands.

## My own notes / possible errors

- **The census arms are LIVE and only certifiable on the box.** I verified them here (Darwin 25.5.0, genuine
  `/usr/bin/hdiutil` + `/usr/sbin/diskutil`, real RAM-disk attach). A CI run cannot red them; that is inherent
  to the finding (`docs/03` §4) and matches the frozen a/b.
- **`g-kot-b` and `g-kot-d` both mutate line `:274`** (different mutations: verb-regression vs pin-revert).
  Applied separately against clean HEAD, both apply and red their own arm — verified in `--verify-coverage`
  ("all 4 … still apply"). Recorded in case a future edit to that line rots one and not the other.
- **I judged a full creation-half gate out of scope rather than forcing a fragile one.** A decoy-`attach` arm
  built on `MakeOrphanScratchForTest` would observe the wrong instant (planting happens before the decoy PATH)
  and could not assert RAM-backing without the unexported helper — a gate I could not verify RED cleanly is
  the reviewer failure this prompt warns against. Documented + filed rather than shipped.

## Frontier after this pass

- `24SWEEP-P5` sweep half CLOSED; creation half is a BUILDER-lane seam need (above).
- Still OPEN, REVIEWER lane, distinct: the **pass-40 `24SWEEP-P4`** liveness/held-descriptor row (a live
  mission's scratch must not be released) — a different axis (which devices are orphans, not which tool), not
  touched here, backstopped by frozen `gates/L2.3` `G-L23v`.
