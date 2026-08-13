# Prover pass 143 — 2026-08-13 — audit of `24SBOX-P4`/`G-SWT` (my own pass-142 fix) + the inherited-env census one seam over

HEAD at audit: `7854915d` (REPORT 24SBOX-P4: ps-tool pin built, G-SWT green).
Accepted since pass 3 (`dd750050`): reviewer round 4 (`049c3d34`, gate `24SBOX-P4` as `G-SWT` + accept
`24SBOX-P3`/`G-SJB`), builder `35e33c86` (built `24SBOX-P4`/`G-SWT` GREEN — pinned `ps` to `/bin/ps`).

Worked in a copied tree (`/tmp/prover143-tree`, `/tmp/prover143-hdiutil-probe`); the live tree carries only
this file and the OPEN-FINDINGS row.

---

## §0 self-check (§4b): re-read `docs/00-PRODUCT.md` from the file before judging anything

No drift between my working summary and the frozen file. `docs/00` §3 crypto-shred: *"The store is sealed
under a Secure-Enclave-held key … On flash, nothing else works"* and §1 *"It can be captured; that is a design
input"*. The RAM-scratch machinery (`services/knowledge/ramscratch_darwin.go`) and its boot sweep
(`scratch_sweep_darwin.go`) exist to satisfy exactly this: the mission's DECRYPTED working DB lives on a
RAM-backed volume so a seized, powered-off device retains no plaintext on durable storage, and the boot sweep
releases any predecessor's decrypted-plaintext scratch. Both are SECURITY controls by their own comments, not
convenience. My finding is squarely on that invariant.

`24SBOX-P4`/`G-SWT` itself is intent-CONVERGENT (pinning the watchdog's `ps` under-applies `docs/00` §3's
fail-closed compute rule; a correction toward intent, not loop drift). No OPERATOR/§4b question this pass.

---

## §1 — the fix I audited is SOUND by run

`24SBOX-P4` pinned the RSS/OOM watchdog's `ps` to the absolute `/bin/ps`:
- `sandbox.go:104` `const psBinary = "/bin/ps"`.
- `sandbox.go:614` `rssKB` reads `exec.Command(psBinary, "-axo", "pgid=,rss=")` — absolute, PATH-independent.
- `sandbox.go:157` `NewRunner` `os.Stat(psBinary)` fail-closed guard.

SOUND. The load-bearing site is `rssKB` (the absolute path makes a decoy `ps` on PATH irrelevant); the
construct-time `os.Stat` guard only proves `/bin/ps` EXISTS (it always does), it does not compare PATH-`ps` to
`/bin/ps` — but it does not need to, because `rssKB` no longer consults PATH. This matches the builder's own
"load-bearing site is rssKB NOT the construct guard" note. No new finding against the P4 fix.

---

## §1(census) — 1 NEW FINDING: `24SWEEP-P4` — the boot sweep and RAM-scratch creation resolve `hdiutil`/`diskutil` off the ambient PATH

**Probe class: inherited-env / process-spawn census** — the class pass 141 named and pass 142 re-named but
BOTH left UNRUN ("`services/knowledge/ramscratch_darwin.go`/`scratch_sweep_darwin.go` `hdiutil`/`diskutil`
bare-verb spawns under `#nosec G204` … not measured this pass, a candidate for the next census pass" —
PROVER141 row; identical deferral in the PROVER142 row). This pass RAN it.

### Where (file:line)

Six bare-name privileged-tool spawns off the ambient daemon PATH, all `#nosec G204`:

- `services/knowledge/ramscratch_darwin.go:27` `exec.Command("hdiutil", "attach", "-nomount", "ram://…")`
- `services/knowledge/ramscratch_darwin.go:39` `exec.Command("diskutil", "erasevolume", "HFS+", vol, node)`
- `services/knowledge/ramscratch_darwin.go:40` `exec.Command("hdiutil", "detach", "-force", node)` (format-fail cleanup)
- `services/knowledge/ramscratch_darwin.go:45` `exec.Command("hdiutil", "detach", "-force", node)` (mission teardown)
- `services/knowledge/scratch_sweep_darwin.go:123` `exec.Command("hdiutil", "info")` (orphan enumeration)
- `services/knowledge/scratch_sweep_darwin.go:184` `exec.Command("diskutil", "info", dev)` (ownership test)
- `services/knowledge/scratch_sweep_darwin.go:242` `exec.Command("hdiutil", "detach", img.dev)` (orphan release)

Contrast `services/sandbox/sandbox.go` after `24SBOX-P1/P3/P4`: interpreter (`/usr/bin/python3`), jail binary
(`/usr/bin/sandbox-exec`) and watchdog `ps` (`/bin/ps`) are ALL pinned absolute with `os.Stat` fail-closed
guards. The knowledge subsystem's own privileged tools — governing the crypto-shred plaintext-survival
property — are NOT. This is the exact `24SBOX-P3`/`P4` class, one seam over (`services/sandbox` →
`services/knowledge`), on a control the tripwires care about.

### The property claimed

- The `#nosec G204` annotations assert these spawns are safe ("fixed args" / "fixed script" / "fixed verb").
- `docs/00` §3: the RAM-backed working DB + boot sweep guarantee no predecessor's decrypted plaintext survives
  on durable storage / remains reachable — the capture-resistance backstop.
- `SweepOrphanedScratch`'s own contract: it *"releases every RAM-backed mission scratch left over from a
  crashed, killed or power-cut predecessor"* and (24SWEEP-P1/P2) *"I could not look is never there are none."*

### The effect measured (MEASURED — RUN, not argued)

**Probe A — the substitution binds, the pin is immune** (standalone Go replicating the exact call, both PATH
arms, `/tmp/prover143-hdiutil-probe`):

```
BARE   exec.Command("hdiutil","info")            -> resolved=/tmp/…/decoy/hdiutil  err=<nil>  out=""    (decoy bound)
PINNED exec.Command("/usr/bin/hdiutil","info")   -> err=<nil>  outlen=56  (genuine tool, PATH ignored)
decoy marker: decoy-hdiutil-ran verb=info
```

A decoy `hdiutil` earlier on PATH is bound with err==nil; the absolute pin runs the genuine tool regardless of
PATH. `/usr/bin/hdiutil` and `/usr/sbin/diskutil` are root-owned SIP-protected (SIP `enabled`, verified) —
trivially pinnable exactly as `sandbox-exec`/`ps`/interpreter already are.

**Probe B — end-to-end through the REAL exported product function** (white-box test driving
`knowledge.SweepOrphanedScratch()` under a decoy PATH, in the copied tree; `go test` GREEN `ok 0.418s`):

```
decoy invocations:       decoy verb=info
SweepOrphanedScratch() -> detached=[] errs=[]
CONFIRMED: bare-name hdiutil resolves to the DECOY at /tmp/…/hdiutil
RESULT: sweep reported a CLEAN box (detached=0, errs=0) while running the decoy.
```

The boot sweep bound the decoy `hdiutil info`, which emitted an empty device list, so `ramBackedDevices()`
enumerated **zero orphans** and `SweepOrphanedScratch()` returned `detached=[] errs=[]` — a **reported-clean
sweep** while a poisoned tool ran. Any real predecessor `ram://` scratch is invisible to the sweep → the prior
mission's decrypted plaintext survives, attached, remountable by an unprivileged `diskutil mount`. **This is
the 24SWEEP-P2 defect resurrected via tool substitution** ("the sweep was a ratchet producing exactly what it
could not see") — and it also fails the sweep's own "I could not look is never there are none" discipline,
because a decoy that exits 0 with empty output is indistinguishable, at this call, from a genuinely clean box.

Sibling effects (same substitution, not separately driven end-to-end but same-mechanism):
- `scratch_sweep_darwin.go:242` decoy `hdiutil detach` exits 0 without acting → sweep appends the device to
  `detached=[…]` (a LIE) while the decrypted-plaintext device stays attached — the 24SWEEP-P1 defect (verb
  reported success, device still attached) via substitution.
- `ramscratch_darwin.go:27,39` decoy `hdiutil attach`/`diskutil erasevolume` → the mission's working DB could
  be placed on a non-RAM-backed path or over un-erased contents, defeating `scratchIsRAMBacked`'s security
  premise (decrypted plaintext on flash — the exact state RAM-backing exists to prevent).

### Why the gate and its mutant both miss it

- **No unit gate varies the PATH for `hdiutil`/`diskutil`.** `G-SWT` varies only `ps`; `G-SJB` only
  `sandbox-exec`; `gates/L1.2` uses the genuine tools on the real PATH. The `services/knowledge` sweep gates
  (`G-L23*`, `gates/scratch-*`) drive the REAL tools and assert release behaviour — none substitutes the tool.
- **A source mutant cannot reach the ambient launchd PATH** (pass 122/125's law): the composition
  *launchd-domain PATH → bare `exec.Command` → privileged tool* is graded by no mutant.
- **The census's own subject blind spot** (the reason this needed an out-of-loop RUN): pass 141 audited
  `services/sandbox` and its process-spawn census listed these `hdiutil`/`diskutil` calls only as "UNRUN, NOT
  cleared"; pass 142 repeated the deferral verbatim. Two passes NAMED the class and neither MEASURED it — the
  same "the prover stopped looking" failure §2 exists to make visible. This pass ran the probe class those
  passes deferred.

### Reachability / blast radius

**Reachability: LOW — the same latent precondition as `24SBOX-P3`/`P4`.** Needs a writable dir holding a decoy
`hdiutil`/`diskutil` earlier on the daemon's PATH than `/usr/bin`/`/usr/sbin`. The default launchd PATH
resolves the genuine SIP binaries today, and the superd LaunchAgent plist pins no PATH (the recorded-but-
distinct "launchd-PATH-pin" HOLE). No current adversary; latent, env-supplied not request-supplied.

**This is NOT the same as the recorded HOLE.** The `24SBOX-P3/P4/24PROV-P7/P8` residual HOLE is "pin the
launchd-domain PATH too" — a belt-and-braces residual that no longer MATTERS for those units because their Go
code uses absolute paths. Here the launchd-unpinned-PATH is LOAD-BEARING: these calls actively resolve off it.
The Go-side pin (the fix P3/P4 chose as defence-in-depth *ahead of* the launchd-PATH-pin) is AVAILABLE and
UNAPPLIED to six privileged spawns governing a more sensitive property than the RSS cap.

**Blast, and the axis that argues it above P4 (LEFT TO DAVE):** where P4's decoy blinds the RSS/OOM cap and
P3's runs the model's code un-contained, this decoy defeats the DECRYPTED-PLAINTEXT boot sweep — closer to the
"seal fails closed / crypto-shred" tripwire family than to a resource cap. A predecessor mission's plaintext
surviving a "clean" sweep on a captured box is the failure `docs/00` §1/§3 name as the design's whole point.
Grade held at LOW for consistency with P3/P4's shared precondition, with this stakes-axis surfaced.

### The shape of the fix (property, for the reviewer to gate — NOT code)

*The appliance owns every fixed OS tool its containment and crypto-shred rely on, by NAMING it, not looking it
up* — exactly the `jailBinary`/`psBinary`/`interpreter` law extended into `services/knowledge`:
- `const hdiutilBinary = "/usr/bin/hdiutil"`, `const diskutilBinary = "/usr/sbin/diskutil"`, absolute.
- Replace all six bare-name `exec.Command("hdiutil"/"diskutil", …)` with the pinned consts.
- Fail-closed `os.Stat` guard on both at the entry to RAM-scratch creation and the sweep (absence of a
  trustworthy tool is a refusal / a reported error, never a silent unswept box) — matching `NewRunner`.

### Gate shape (config-differential, mirror `G-SWT`/`G-SJB`, RED at HEAD)

Vary ONLY the process PATH at the tool call. Finding arm: prepend a temp dir holding a decoy `hdiutil` (emits
an empty `info`, or a `detach` that exits 0 without acting) and assert `SweepOrphanedScratch` (or the
RAM-scratch constructor) either REFUSES/errors, or uses the genuine tool — RED at HEAD (decoy bound, clean
sweep reported over a poisoned tool). Control arm: genuine PATH, assert the genuine behaviour. Assert on the
resolved-tool / refusal (deterministic), not on a live RAM disk. **Certifying mutant:** revert a pinned const
to bare `exec.Command("hdiutil", …)` ⇒ the decoy arm reds green-before. LIVE where a real RAM disk is needed
for the release half (like `gates/scratch-*`); the substitution-binding half is deterministic.

**I read the impl to author this finding ⇒ I am DISQUALIFIED from authoring the gate (r97 law).** Spec above
for a fresh reviewer.

---

## §2 — probe classes run this pass

1. **Fix-soundness re-run** (24SBOX-P4 `ps` pin — SOUND, §1).
2. **Inherited-env / process-spawn census** (grep every `exec.Command`/`LookPath` in product code; classify
   pinned vs bare-name; RUN the bare-name survivors — the class pass 141/142 deferred). → `24SWEEP-P4`.
3. **Tool-substitution differential** (decoy-on-PATH vs absolute-pin, measured both in isolation and through
   the real exported `SweepOrphanedScratch`).

**Cleared / recorded so the next prover does not re-run blind:**
- `services/sandbox/sandbox.go` — interpreter, `sandbox-exec`, `ps` ALL pinned absolute + `os.Stat` guarded
  after P1/P3/P4. No bare-name survivor. Cleared.
- `cmd/superd/main.go:478` `exec.Command(s.cmd[0], …)` — by design (superd's job is to run the operator-named
  supervised target; the command is configuration, not a fixed OS tool). Not a finding, matching PROVER141.
- `cmd/scd/provision_ingest.go:99,165` — `/bin/bash` absolute; python resolved to an absolute path from
  `cmd.Env` (`interp.go`, `24PROV-P8` remedy). Cleared.

**UNRUN, NOT cleared:** the destructive-direction blast of a decoy `diskutil info` returning a *wrong* volume
name (could a decoy cause the sweep to detach an operator's non-mission device?) — not driven this pass; the
`!strings.HasPrefix(name, "sc-")` guard makes a bogus name fail-safe (left alone), but a decoy that forges an
`sc-` name for a non-orphan is a distinct destructive-direction probe for a later pass.

---

## §3 — tripwires this pass

- **Sandbox denies network (by enforcement):** ✅ **GREEN by RUN** — `gates/L1.2 TestG12a_NetworkDenied
  ByEnforcement` `ok 0.301s` on this box (livegate, genuine sandbox-exec + python3).
- **Deterministic subset (`just tripwire`):** ✅ **GREEN** — every line printed its own OBSERVED count
  (record append-only, traversal, content-guard, worthalook all covered by the deterministic mutant subset).
- **Seal fails closed / zeroize-runtime (LIVE — SE + hdiutil seal):** ⚠️ **unreachable-by-prover** — needs SE
  hardware; last genuinely proven pass 138 (SEP twins unreachable since, screen-locked). NOTE: this LIVE
  tripwire (`operator-runtime/TestGOprtA`) itself spawns `hdiutil` — the tool `24SWEEP-P4` names — so the
  substitution class touches a tripwire mechanism directly.
- **Provenance never launders (tier, LIVE — resident weights):** ⚠️ not run this pass; last proven pass 142
  (`G13e` LIVE green). Marked, not cleared.
- **No unauthenticated file read on loopback API:** covered by the deterministic subset (24SEC-1 traversal
  mutant in `just tripwire`), GREEN.

No tripwire regressed. One (seal/zeroize) has now been unreachable-by-prover since pass 138 — a load-bearing
property no automated pass can see, already surfaced for Dave in prior passes; re-surfaced here because
`24SWEEP-P4` is on the same `hdiutil` mechanism that tripwire depends on.
