# PROVER — out-of-loop pass, Track B bundle vehicle × Q3 superd self-resolution

**Date:** 2026-07-28 · **HEAD audited:** `7e05552` · **Last prover row in `AUDIT-LOG.md`:** `491ba86`
**Toolchain:** Go 1.26.4 · just 1.55.1 · Xcode `swiftc` (macOS SDK) · `codesign` · macOS 26.5.1 (25F80), M5.
**Method:** verdicts **RUN** in a `/tmp/prover-q3` git clone plus signed, sandboxed Swift probes in
`/tmp/prover-q3-probe`; both torn down. The live tree carries only this file, the `OPEN-FINDINGS.md` rows, and
the `AUDIT-LOG.md` entry. No `gates/` and no product touched.

**Delta since `491ba86`:** the Track B bundle-skeleton session (`072d26d`…`0e8ced6`, attended/out-of-loop) and
**Q3 superd self-resolution** (`c09049c` reviewer gate-first, `5916606` builder, `7e05552` report). This is a
whole delivery vehicle landing, so **§4b ran in full** (below), not just §1–§3.

**Status of the §1 unit:** `gates/superd-resolve` is **built and green but not yet reviewer-accepted** — its
`mutants/` dir does not exist and `just mutants` exits 1 (`MISSING mutants for: g`). The CONTRACT declares this
("Mutants — deferred to acceptance, correctly empty now"), so it is **expected, not a finding** — recorded so
the coverage-invariant RED is not mistaken for a regression of `24MUT-P1`.

---

## Headline

**Q3 fixed one half of Finding B and declared the other half fixed. The other half is measured-broken, today.**

`core/bundlepath` correctly derives superd's run dir and its nested-`scd` target from superd's own executable
path — that part is sound and 9/9 green. But the unit's frozen contract pins `RunDir` as **"byte-identical to
`Anchors.swift`'s `runDir`"** and dates the divergence risk to a hypothetical future Apple relocation. Measured
on the box: **the two paths diverge right now**, because the shell ships `ENABLE_APP_SANDBOX = YES` and the App
Sandbox redirects `HOME` itself into the app's container. Worse, the byte-identity was pinned to a value **no
consumer reads**: the shell's *actual* appliance discovery (`Wire.swift`) uses neither `Anchors.runDir` nor the
derived dir — it still performs the repo-era `.run/` walk-up from the CWD, which inside a sandboxed bundle is
the container. The shipped bundled shell therefore **cannot discover the appliance at all**, and the error it
renders to the operator is a **terminal command**, which `docs/00` §5 forbids in exactly those words.

Three rows: **24BUNDLE-P1** (HIGH, REVIEWER), **24BUNDLE-P2** (MED, BUILDER), **24BUNDLE-P3** (OPERATOR-lane
question).

---

## 24BUNDLE-P1 — HIGH — the shell↔appliance rendezvous seam is broken in the shipped bundle, and the property Q3 froze is pinned to a value nothing reads

### Where

- `core/bundlepath/bundlepath.go:61-63` — the byte-identity claim, in a load-bearing comment.
- `gates/superd-resolve/CONTRACT.md:70` — the same claim, **frozen**: *"`<homeDir>/Library/Application
  Support/superConductor/run` — **byte-identical to `Anchors.swift`'s `runDir`.** If these two disagree the
  rendezvous silently fails, which is half of Finding B."*
- `gates/superd-resolve/CONTRACT.md:155` (`H-sres-appsupport`) — *"They agree today and the rendezvous depends
  on them continuing to. If Apple ever relocates it, the two diverge silently … one platform release away."*
- `gates/superd-resolve/g_sres_test.go:425` — G-SRES-i asserts the Go value against a Go literal.
- `superConductor/Anchors.swift:25-28` (`runDir`), `:39` (creates it), `:43-44` (injects it).
- `superConductor/Wire.swift:54-70` (`locateRunDir`) — the shell's **real** discovery path.
- `packaging/entitlements/superConductor.entitlements` + `superConductor.xcodeproj/project.pbxproj:463,496`
  (`ENABLE_APP_SANDBOX = YES`).

### The property claimed

superd's derived `RunDir` is the same directory the shell believes it is rendezvousing in, so the Track-B
Finding-B split ("two processes that each believe they are rendezvousing and are not") is closed.

### The effect measured

**(1) The two paths differ today.** A Swift binary reproducing `Anchors.swift:25-28` byte-for-byte, built with
`xcrun swiftc`, bundled with `CFBundleIdentifier = com.superconductor.app`, and `codesign`ed with the shipped
`com.apple.security.app-sandbox` entitlement:

```
UNSANDBOXED  ANCHORS_RUNDIR=/Users/dave/Library/Application Support/superConductor/run
             HOME=/Users/dave
SANDBOXED    ANCHORS_RUNDIR=/Users/dave/Library/Containers/com.superconductor.app/Data/Library/Application Support/superConductor/run
             HOME=/Users/dave/Library/Containers/com.superconductor.app/Data
```

Against the Go side, executed via `core/bundlepath` in the clone, against the **really installed** bundle:

```
GO_HOME=/Users/dave
GO_RUNDIR=/Users/dave/Library/Application Support/superConductor/run
GO_TARGET=[/Applications/superConductor.app/Contents/MacOS/scd.app/Contents/MacOS/scd --run-dir /Users/dave/Library/Application Support/superConductor/run]
GO_ERR=<nil>
```

They are **not** byte-identical. Note the mechanism: the sandbox redirects **`HOME`**, so this is not
avoidable by having the Swift side spell the path the Go way — any `$HOME`-relative derivation inside the
sandboxed shell lands in the container.

**(2) On-box corroboration.** The split is already visible in the installed state:

```
/Users/dave/Library/Containers/com.superconductor.app/Data/Library/Application Support/superConductor/run
  → EXISTS, EMPTY, created 2026-07-28 20:57 (Anchors.register())
/Users/dave/Library/Application Support/superConductor/run
  → No such file or directory
```

**(3) The byte-identity is pinned to a value with no consumer — the real defect.** `Anchors.runDir` is used
for exactly two things: `createDirectory` (the empty dir above) and the `SUPERD_TARGET_CMD`/`SUPERD_RUN_DIR`
injection, which is dead (see Cleared C1). The shell's actual discovery is `Wire.swift`, which reads
`SC_RUN_DIR` (nothing sets it — grepped across `*.swift`, `*.plist`, `*.pbxproj`, `*.sh`, `*.go`: the only
hits are Wire's own read and a `scripts/run.sh:6` comment) and otherwise walks **up from the CWD** looking for
`.run/address`. Running `Wire.swift` **verbatim** inside the signed sandboxed bundle:

```
CWD=/Users/dave/Library/Containers/com.superconductor.app/Data
SC_RUN_DIR=<unset>
DISCOVER_FAILED: The appliance isn't running (no .run/address).
Start it:  SC_LOADOUT=provisioning/loadout.json just run
```

So even if `Anchors.runDir` were fixed to agree with `bundlepath`, the shell would **still** not find the
appliance: the discovery path never consults it. `RunHandle.discover()` throws → `App.swift:64`
`self.error = "\(error)"` → `App.swift:86-87` `Text(err)`. **The bundled Ask surface cannot reach the box.**

**(4) The unit under test is green while this holds.** `go test -count=1 -tags gate ./gates/superd-resolve/` →
`ok` (9/9). `go build -tags gate ./gates/...` → exit 0. `just tripwire` → exit 0. A03 = 13, exactly the floor.

### Why the gate and its mutant both missed it (`docs/06` §0)

The gate is **Go**; the divergent half is **Swift**, and no gate in the tree executes any Swift
(`grep -rln "Anchors\|Wire.swift\|applicationSupport" gates/` returns only `superd-resolve`'s own *prose*).
G-SRES-i asserts the Go value against a **Go literal** — a tautology with respect to the claim, which is about
agreement with a *different language's platform API*. This is the classic proxy: the contract states a
cross-language invariant and gates one side of it.

The `H-sres-appsupport` hole shows the reviewer saw the shape and mis-dated the risk — it anticipated a future
Apple relocation and missed the **present** container redirection, even though `CONTRACT.md:25` quotes Finding
B's second bullet ("the shell's run dir is inside its **sandbox container**") four lines above the claim that
supersedes it. The unit scoped itself out of `Anchors.swift` deliberately ("Not `Anchors.swift`", `:135`) —
defensible for the *target* half, but the *run-dir* half is the half that needed the shell to change too, and
nothing owns the join. **A seam owned by neither unit.**

`REPORT-BUNDLE-SKELETON.md` §6 records the GUI round-trip as *"interactive confirmation; the wire is proven"* —
i.e. as an unobserved-but-expected-to-pass item. It is not: it is broken by construction, and the framing is
what let it sit.

### Reachability / blast radius

**Reachable on every shipped install; no adversary required.** It is the default and only path an operator has
— `docs/00` §5 says the audience is "operators who cannot build software", and the shell is the whole UI.
Impact is on **availability of the product's primary verb**, not on a safety invariant: superd↔scd rendezvous
*correctly* (both use the derived real-home dir), so tier-binding, provenance and the seal are untouched, and
nothing fails open. The box works; the operator's only door into it does not.

Secondary: the empty container run dir is a **decoy** — it reads to an inspecting operator as a working
rendezvous dir.

### The shape of the fix (a property, not code)

1. **One owner for the rendezvous path.** The shell must discover the appliance at the dir superd actually
   derived, not by a CWD walk-up inherited from the repo era. The property to gate: *given a bundled,
   sandboxed shell and a superd-derived run dir, the shell resolves the same absolute path superd resolved* —
   observed by the shell actually reading the `address`/`token` superd's child wrote, never by comparing two
   literals. Note the sandbox constraint the fix must satisfy: a sandboxed process cannot read
   `~/Library/Application Support` at all without an entitlement or a security-scoped bookmark, so "make
   Anchors agree with Go" is necessary but **not sufficient** — this is a design decision (relax the shell's
   sandbox, move the rendezvous into the container and have superd derive *that*, or hand the shell the path
   another way), and it belongs in front of Dave before a gate is authored.
2. **The frozen claim must become observable or be withdrawn.** `CONTRACT.md:70`'s byte-identity is currently
   unobservable from Go and measured-false; `H-sres-appsupport`'s "they agree today" is measured-false and
   should be corrected in the change log regardless of which fix lands.
3. **An observer that executes the shipped client.** See 24BUNDLE-P3 — without one, any fix here is a fix
   nothing can keep.

---

## 24BUNDLE-P2 — MED — a shipped operator-facing error string instructs the operator to use a terminal, which `docs/00` §5 forbids verbatim

### Where

`superConductor/Wire.swift:40-42`, rendered by `superConductor/App.swift:64` (`self.error = "\(error)"`) at
`App.swift:86-87` (`Text(err)`).

### The property claimed

`docs/00` §5: *"**Corollary, and it is a hard rule:** *no terminal, ever.* Not in the recovery UI, **not in an
error message**, not as a stack trace leaking through a failure path."*

### The effect measured

Executed, not read — the string above is the literal stdout of `Wire.swift` running verbatim in a signed,
sandboxed bundle (24BUNDLE-P1 evidence 3):

```
The appliance isn't running (no .run/address).
Start it:  SC_LOADOUT=provisioning/loadout.json just run
```

It reaches the UI through the only error path the Ask surface has. It also names a repo-relative path
(`provisioning/loadout.json`) and a developer tool (`just`) that do not exist on a fielded appliance, so the
instruction is both forbidden and impossible to follow.

Companion, same clause: `App.swift:64` stringifies **every** error into the UI, including
`WireError.http(Int, String)` whose payload is the raw server body — the "stack trace leaking through a failure
path" half of the same rule. Not separately measured; recorded because the fix is the same one.

### Why the gate and its mutant both missed it

Same structural reason as P1: **no gate executes Swift.** The project *does* own this class of check — the
`gates/antipattern` A0x family is precisely a no-fake-controls / no-lies tripwire, and it is Go-only. The
string also predates the bundle (it is honest advice in the repo dev flow), so it entered the shipped surface
by the vehicle changing underneath it, not by anyone writing it wrong — which is exactly the drift `docs/00`
§5 anticipated by naming error messages explicitly.

### Reachability / blast radius

Every failed discovery in the shipped bundle — which, per P1, is currently **all** of them. Severity MED, not
HIGH, because it is a doctrine violation on a failure path rather than a safety-invariant breach; it becomes
cosmetic-only if P1 is fixed and discovery stops failing, but the string would remain for the genuine
"appliance is down" case, which is when the operator is most likely to read it.

### The shape of the fix

The property: *no operator-facing string in any shipped Swift target names a shell command, a developer tool,
a repo-relative path, or a raw server payload.* Replace the instruction with a state the operator can act on
through the UI ("the appliance isn't responding — open Recovery"), and stop stringifying raw errors into the
view. Gating it is a text-scan over the Swift sources — cheap, and the one part of the Swift surface that
**is** gateable from Go today without building the app (`docs/04` #5's comment-stripping caveat applies, as
G-SRES-g already established).

---

## 24BUNDLE-P3 — OPERATOR lane, a question for Dave — the entire L5 Swift surface landed outside every gate and every tripwire

Not a defect; a coverage question that only Dave can answer, surfaced per §3's rule that a load-bearing
property no automated pass can see belongs in front of the operator.

The Track B session added ~700 lines of shipped product in Swift (`superConductor/` shell,
`superConductorRecovery/` lifeboat, `scdHost/`) plus the packaging scripts. **No gate observes any of it.**
Concretely, three properties the project enforces rigorously in Go have **zero** observer on the new surface:

- **`docs/00` §5 no-terminal** — violated today (24BUNDLE-P2), found by a prover probe, not by a gate.
- **`docs/04` no-fake-controls (A01/A02/A04/A05)** — `superConductorRecovery/Recovery.swift:63-71` ships three
  hold-to-confirm buttons, including **Zeroize**, whose entire effect is to set a footnote label. They are
  *declared* stubs in the header and the labels say "stub … (owed)", and `REPORT-BUNDLE-SKELETON.md` §6 owes
  the wiring — so I am **not** calling this a finding. But it is precisely the shape `TestA01`/`TestA02` exist
  to red on the Go side, on the lifeboat, and nothing can see it.
- **The rendezvous invariant** (24BUNDLE-P1) — a cross-language property the Go gate can only assert one side
  of.

**The question:** does the loop's gate discipline extend to the Swift/packaging surface — an `xcodebuild`-driven
gate lane, or a text-scan tier for the cheap properties — or is that surface governed by attended sessions
only? Both are defensible; what is not defensible is the current implicit answer, which is that the surface is
gated *by nothing* while the reports read as though the project's normal discipline applied to it. The
`just tripwire` exit-0 and the 9/9 green in `REPORT-Q3-superd-resolve.md` are both honest and both blind here.

---

## Cleared — probes that failed to break something (recorded so the next prover does not re-run them blind)

- **C1 — the `launchctl setenv` override channel is genuinely dead, so Q3's derivation really does govern.**
  Executed `Anchors.setLaunchdEnv` verbatim from the signed sandboxed bundle: the process **does** spawn
  `/bin/launchctl` (Finding B's "cannot spawn" is imprecise), but launchctl refuses —
  `Not privileged to set domain environment.`, exit status 1 — and `launchctl getenv SC_PROVER_PROBE` came back
  empty. So `SUPERD_TARGET_CMD`/`SUPERD_RUN_DIR` are never injected and superd uses its derived values.
  **Latent hazard recorded, not raised:** `launchctl setenv` writes a *sticky* user-domain variable, and the
  override wins over derivation by design (G-SRES-e). If the shell's sandbox is ever relaxed — option (a) in
  `REPORT-BUNDLE-SKELETON.md` §6, and a plausible fix for 24BUNDLE-P1 — that dead code becomes live, sticky,
  and unchecked for existence (`strings.Fields(rawCmd)` never `Stat`s the target, unlike the derived path).
  Any P1 fix that relaxes the sandbox should delete `Anchors.setLaunchdEnv` in the same change.
- **C2 — the derivation itself is sound and non-vacuous.** `bundlepath.Resolve` run against the really
  installed `/Applications/superConductor.app` returned the nested `scd.app` inner executable (not the bare
  sibling), `err == nil`, and the argv carries `--run-dir` with the same dir it returned. 9/9 green by
  execution.
- **C3 — validate-before-mkdir holds.** `cmd/superd/main.go` mkdirs only after `loadConfig` returns; G-SRES-d
  covers it; no run dir appeared under any temp home in the gate run.
- **C4 — the run-dir-before-compose ordering is real, not incidental.** `main.go` resolves `c.runDir`
  (override or derived) *before* the `default:` branch composes `bundlepath.Compose(lay.Target[0], c.runDir)`.
  G-SRES-f is a genuine observer of it.
- **C5 — no new dead-wire behind the expected A03 RED.** A03 = 13, exactly the floor, same 13 symbols. Both
  `bundlepath.Resolve` and `bundlepath.Compose` have production callers.
- **C6 — the committed superd plist is honestly path-agnostic.** `BundleProgram` is bundle-relative; no
  `SUPERD_TARGET_CMD`/`SUPERD_RUN_DIR`; only the three cadence values. G-SRES-g's claim holds on inspection.
  (The plist *comment* still describes the now-dead injection — already parked as `F-Q3-1`, not re-raised.)
- **C7 — `just mutants` exit 1 is the declared pre-acceptance state**, not a `24MUT-P1` regression:
  `gates/superd-resolve/` has no `mutants/` dir and its CONTRACT says mutants are deferred to acceptance. The
  reviewer's acceptance pass is the receiver.

---

## §3 TRIPWIRES

| Tripwire | This pass |
|---|---|
| **Record is append-only** (g22a / g22g / g-l22h) | **GREEN by execution** (`just tripwire` exit 0) |
| **No unauthenticated file read on loopback** (gstorei) | **GREEN by execution** |
| **Provenance never launders — sandbox/computed** (g12g) | **GREEN by execution** |
| **Injection tag at ingest** (g24i) | **GREEN by execution** |
| **No fake controls** (A01/A02/A04/A05, Go surface) | **GREEN by execution** — but see 24BUNDLE-P3: **zero coverage over the new Swift surface** |
| **Record survives reopen**, unsealed + sealed (g-reopen-g / g-reopen-e) | **GREEN by execution** |
| **Provenance never launders — TIER / tier-bound-to-weights** (G1.3e, G1.3b, G1.3k) | **Carried**, last LIVE-proven round 8 `8870a95`; `gates/L1.3` and the router are byte-identical since — not re-executed this pass (focus was the bundle seam) |
| **Sandbox denies network** (G12a Seatbelt) | **Carried**, last LIVE-proven round 5 `f86de7b`; L1.2 product byte-identical since |
| **Seal fails closed (tamper, SE-signed)** | **unreachable-by-prover** (`SC_SIGN_IDENTITY` unset); seal source byte-identical since `191377d`; last genuinely SE-proven on M5 **2026-07-26** — and note the Track B session exercised `-se-custody` from inside the installed bundle on 2026-07-28, which is corroborating but attended, not a prover verdict |

---

## §4b — the intent pass (full, run because a whole delivery vehicle landed)

**Self-check first.** Re-read `docs/00-PRODUCT.md` from the file before judging any unit. My working summary
matched it, including all three **2026-07-28 vehicle amendments** (nested `scd.app` per Finding A; recovery
shell as launchd **peer** not superd's child; LaunchAgent not Daemon). **No prover self-drift to record.**

**Justification chains for the new units:**

- `superConductor.xcodeproj` at repo root, four targets, one signed bundle → `docs/00` §6 row 2026-07-27
  (delivery vehicle), **directly**. Not drift.
- `scdHost/main.swift` (build-time placeholder) + nested `scd.app` → §6 row 2026-07-28 amendment 1 → §3
  crypto-shred (the keychain group AMFI needs for SE DEK custody). Reaches a §3 product invariant. Not drift.
- `superConductorRecovery/` → §6 row 2026-07-27 (L5.6 lifeboat, "a process cannot be its own lifeboat") and
  §3 bounded self-healing. Directly. Not drift.
- `core/bundlepath` → §6 vehicle row → Finding B (a **measured platform constraint**, not a loop-invented
  capability) → superd must derive rather than be told. The last link is discovered-by-the-loop, but it is a
  constraint the platform imposed on a Dave-decided shape, not capability the design never asked for. **Not a
  drift candidate.**

**Change-log health:** `docs/00` §6 accreted three rows this session, and all three are *corrections toward
the ratified intent under measured platform reality* (the healthy pattern), not new capability. No unit's
CONTRACT justifies itself by citing only another CONTRACT.

**No drift candidate this pass.** The one intent-level item is 24BUNDLE-P3, and it is a *governance* question
(what does the gate discipline cover), not a scope-drift question.

---

## Probe classes run this pass

Named so a future drop in coverage is visible rather than silent:

1. **Cross-language seam probe** — a property asserted in Go about a Swift API, executed on both sides.
2. **Deployment-context differential** — the same code run sandboxed vs unsandboxed, signed with the shipped
   entitlements, in a bundle with the shipped bundle id.
3. **Consumer tracing** — "who actually reads this value?" (the probe that turned a divergence into a
   no-consumer finding).
4. **Shipped-artefact execution** — running `Wire.swift` verbatim rather than reading it.
5. **On-box state corroboration** — inspecting the installed bundle and both candidate run dirs.
6. **Dead-channel liveness check** — is the override path really dead, and what revives it (C1).
7. **Doc-invariant text audit** — `docs/00` §5 hard rules against shipped operator-facing strings.
8. **Gate-coverage census** — which surfaces have *no* observer at all (24BUNDLE-P3).
9. **Tripwire re-execution** + staleness dating.
10. **§4b self-drift check** — `docs/00` re-read from file before judging.

**Not run this pass, and why:** LIVE L1.3 tier-launder re-execution and the G12a Seatbelt sweep (product
byte-identical since their last LIVE proof; the pass focused on the new vehicle surface) — carried with dates
above, not silently dropped.
