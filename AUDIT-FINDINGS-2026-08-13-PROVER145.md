# PROVER pass 145 — out-of-loop falsification at HEAD `88fe88e8`

Date: 2026-08-13. Box: darwin/arm64 (M-series), go1.26.4, `csrutil enabled`, genuine SIP
`/usr/bin/hdiutil` + `/usr/sbin/diskutil` present, RAM-disk attach available, model weights present.

Unit accepted/built since prover pass 144 (`b35f70d4`): **`24SWEEP-P4` / `G-KOT`**
(`gates/knowledge-owns-its-scratch-tools`) — builder `88fe88e8` pinned `services/knowledge`'s six
`hdiutil`/`diskutil` spawns absolute. This is the discharge of my OWN pass-143 finding.

---

## §0 — self-check (§4b), on re-reading `docs/00` from the file

My working summary of the intent — air-gapped NATSEC appliance; three verbs (ANSWER/REPORT/COMPUTE);
provenance tiers never launder; crypto-shred zeroize under one SE-wrapped DEK; fail-closed everywhere;
*no terminal, ever* — matches `docs/00-PRODUCT.md` verbatim. **No drift in my own compression this
pass.** `G-KOT` traces DIRECTLY to `docs/00` §1/§3 (capture-resistance + crypto-shred: a predecessor
mission's decrypted plaintext must not survive on the box). Not a drift candidate; no OPERATOR row.

---

## §1 — the fix is SOUND BY RUN, and load-bearing

Ran the gate live on the box:

```
go test -tags 'gate livegate' -v ./gates/knowledge-owns-its-scratch-tools/
  TestGKOTa … PASS (2.15s)  orphan force-detached despite decoy hdiutil leading PATH; decoyRan=false
  TestGKOTb … PASS (2.09s)  genuine PATH → real orphan force-detached and reported
  ok  4.613s
```

**Bite (right-reason check):** reverting the sweep's `exec.Command(hdiutilBinary,"info")` back to bare
`exec.Command("hdiutil","info")` → `TestGKOTa` **RED**, `detached=[] errs=[]`, orphan stays MOUNTED,
`decoyRan=true`, canary readable. The pin at the `info` USE site is load-bearing exactly as claimed.

**Cleared C1:** the pinning idiom (`const hdiutilBinary="/usr/bin/hdiutil"`, `os.Stat` fail-closed,
slash-path defeats PATH search) is the same shape prover already validated for `G-SWT`/`G-SJB`
(passes 141–144). No circumvention: a path containing a slash does no PATH search.

**Cleared C2 — exec census across ALL product code** (the seam/inherited-env probe class). Every
security-relevant spawn is pinned absolute, no bare-name off ambient PATH survives:
- `cmd/superd/main.go:478` `exec.Command(s.cmd[0],…)` — `s.cmd[0]` is `bundlepath.Compose` off
  `os.Executable()` (symlinks resolved), an ABSOLUTE bundle path, never a PATH name. Seam closed.
- `services/sandbox/sandbox.go` — interpreter (`/usr/bin/python3`), jail (`/usr/bin/sandbox-exec`),
  `ps` (`/bin/ps`) all pinned (`24SBOX-P1/P3/P4`); `resolveInterpreter` execs the pinned interpreter.
- `cmd/scd/provision_ingest.go` — `/bin/bash` absolute; python from `cmd.Env` absolute (`24PROV-P8`).
- `services/knowledge/{scratch_sweep,ramscratch}_darwin.go` — all six now pinned (this unit).

The census that pass 141/142 left "unrun, not cleared" is now closed for `hdiutil`/`diskutil`.

---

## §2 — THE FINDING: `G-KOT` is a ONE-SPAWN gate for a SIX-SPAWN fix (24SWEEP-P5, LOW, REVIEWER)

**Where.** `gates/knowledge-owns-its-scratch-tools/g_kot_owns_its_scratch_tools_test.go` (the whole
gate) vs the fix surface: `scratch_sweep_darwin.go` (3 spawns: `hdiutil info`, `diskutil info`,
`hdiutil detach`) + `ramscratch_darwin.go` (4 spawns: `hdiutil attach`, `diskutil erasevolume`,
2× `hdiutil detach -force`).

**Property claimed.** The unit's CONTRACT/commit says *"the appliance owns EVERY fixed OS tool its
crypto-shred relies on"* and pins all six spawns. **Observation the gate actually makes:** it plants a
decoy **`hdiutil` only**, and only during the `SweepOrphanedScratch()` call. So it observes the pin of
exactly ONE of the six spawns — the sweep's `hdiutil info`.

**Effect measured (RUN, all three on the box, HEAD product otherwise unchanged):**

| mutation (revert one pin to bare-name) | which spawn | `G-KOT` result |
|---|---|---|
| `hdiutilBinary` → `"hdiutil"` at sweep `info`      | 1 of 6 | **RED** (right) |
| `diskutilBinary` → `"diskutil"` at sweep `info dev` | 1 of 6 | **GREEN** (blind) |
| `hdiutilBinary` → `"hdiutil"` at creation `attach`  | 1 of 6 | **GREEN** (blind) |

Five of the six pinned spawns are invisible to the gate. Structurally why: the decoy PATH is set
(`withPATH`) only across the `SweepOrphanedScratch()` call, and only a decoy **`hdiutil`** is installed
— never a decoy `diskutil`; and the creation half runs only inside `MakeOrphanScratchForTest`, which
plants the orphan with the genuine tool BEFORE the decoy PATH exists. So the diskutil pin and all four
creation-half pins are never exercised under substitution by either arm.

**Why the gate and its owed mutants miss it.** `G-KOT` has two Test fns (a: finding, b: control). Both
are satisfied by `hdiutil`-axis mutants alone (info-revert reds a; a forced extraction/refuse error
reds b). So a reviewer running `--verify-coverage` at acceptance — which demands one covering mutant
*per top-level Test fn* — **passes with two hdiutil mutants while the diskutil pin and the four
creation-half pins ship uncertified.** `verify-coverage` counts test-fns covered, not product spawns
certified; a one-tool gate satisfies it.

**Reachability / blast radius.** No live product defect at HEAD — all six spawns ARE pinned; this is a
LATENT-REGRESSION / gate-completeness finding. Its weight is that the creation-half pin is the
**PRIMARY** capture-resistance control, not the backstop: a decoy `hdiutil attach` (or `diskutil
erasevolume`) returning a device node on DURABLE storage lands the mission's decrypted working DB on
flash, defeating the power-loss-clears-plaintext control that RAM-backing exists to provide
(`docs/00` §3). The sweep is the second line; creation is the first. The gate certifies neither the
first-line tool nor the sweep's ownership test — only the sweep's enumerator. A future edit reverting
any of the five uncovered pins is a silent GREEN, which is the exact class this unit was raised against.

**Fix shape (property, for the reviewer — I read the impl, so I do not author the gate; r97 law).**
Extend the differential to observe the CONTRACT's actual property ("EVERY fixed tool"), not the
`hdiutil info` proxy:
1. a **decoy-`diskutil`** arm on the sweep: a decoy `diskutil info` returning a non-`sc-` (or empty)
   Volume Name must NOT let the sweep silently skip a real orphan — assert release-or-reported-error,
   exactly as the `hdiutil` arm; certifying mutant = revert the sweep's `diskutilBinary` pin.
2. a **creation-half** differential: with a decoy `hdiutil`/`diskutil` active during `newRAMScratch`,
   assert the working DB is genuinely RAM-backed (`scratchIsRAMBacked` on the real device) OR creation
   refuses (fail-closed) — never a working DB on non-RAM storage; certifying mutants = revert each
   creation-half pin.
3. OR, if the reviewer chooses not to gate the five, the acceptance record / CONTRACT must state
   explicitly that only the sweep's `hdiutil info` pin is gate-observed and the other five are
   pin-only (defence-in-depth, ungated) — so a later prover/reviewer does not read "owns every tool"
   as "every tool is gated." Silent one-of-six coverage under an "every tool" CONTRACT is the docs/06
   §0 proxy-for-effect gap.

This does NOT reopen `24SWEEP-P4`/`G-KOT` (the fix is sound and the sweep's `info` pin is genuinely
certified). It is the coverage residual the "2 mutants owed at acceptance" note does not, by itself,
force closed.

---

## §3 — tripwires, this pass (all by execution unless marked)

1. **Seal fails closed** — deterministic ephemeral twins `TestG_L23[abcd]_` 4/4 GREEN (signed *Apple
   Development … DUQ6HW6GK5*); persistent-fails-closed `TestG_L23m_` 3/3, loader `TestG_L23n_` 2/2,
   present-key `TestG_L23p_` 2/2 GREEN by run. **The SHIPPED SE-MINT positive branch remains
   UNREACHABLE-by-prover** (needs signed bundle + SE entitlement; OSStatus -25308 unsigned) — last
   genuinely proven on the hardware day; the REFUSAL branches (what the tripwire is FOR) are proven
   every round including this one.
2. **Sandbox denies network** — `TestG12a_NetworkDeniedByEnforcement` **GREEN by run, 0.285s** (LIVE,
   real Seatbelt enforcement).
3. **Provenance never launders** — `TestG12g` compute-only GREEN (deterministic) + tier-launder
   `TestG13e_MlxLabelledSwapStillRefused` **GREEN by run, 1.947s** (LIVE, real weights).
4. **Record append-only** — surface `TestG22a`, EFFECT `TestG22g_RecordRefusesRawDML`, tamper-evident
   `TestG_L22h_`, reopen-carry (unsealed+sealed) all GREEN (deterministic).
5. **No unauthenticated file read on loopback API** — tag→path traversal containment
   `gates/STORE` `TestGStoreI` **GREEN by run, 0.188s**.

No tripwire regressed. The SE-mint positive path is the one load-bearing property no automated pass
can see (unchanged since ~pass 138) — already surfaced to Dave; re-surfaced here as still-standing.

---

## §4 — probe classes run this pass (guard on my own blind spot)

1. Accepted-unit soundness-by-run + right-reason bite (`G-KOT` live, `info`-revert RED).
2. Gate-coverage differential — reverting each of the OTHER five pins and measuring the gate blind
   (diskutil-sweep + creation-attach measured GREEN by run; the other three structurally identical).
3. Inherited-env / exec census across ALL product code (superd, sandbox, provision, knowledge).
4. Tripwire re-execution — all 5, three by LIVE run.
5. §4b intent trace (`G-KOT` → `docs/00` §3) + self-compression check.

**Not manufactured:** the one finding is LOW and explicitly not a live defect — it is a measured
coverage residual on a CONTRACT that claims more than the gate observes. Recorded because a silent
one-of-six coverage is precisely the "GREEN is a weaker claim than it reads" the prover exists to
surface, and because it stops the next pass re-running the same three biting reverts blind.
