# PROVER PASS 141 (round 14) — out-of-loop falsifier

**HEAD `93917af7` (a REPORT-COMPLETION over the idle loop). Product unchanged since `dc52a37c` (the
reviewer's r109 gates pass) — the prior prover pass 140 (`ec63a856`) verified that HEAD and found NO NEW
FINDING.** Toolchain: go1.26.4 darwin/arm64, `modernc.org/sqlite`, `just 1.55.1`, Ollama models resident on
disk (`nomic-embed-text`, `olmo3-instruct:7b`, `qwen3:14b`, `llama-guard3:1b`, … present in `ollama list`),
codesign identity `Apple Development … (DUQ6HW6GK5)` present, **screen LOCKED this pass**
(`CGSSessionScreenIsLocked = True`, measured via `ioreg -n Root` → plist) so the SEP will not issue keys.
Throwaway copy `/tmp/scd-prover141` + probes `/tmp/lp141/*` torn down; live tree carries only this findings
file, the `OPEN-FINDINGS` row and the AUDIT-LOG entry.

**This is an idle-HEAD pass.** The three roles were declared idle at HEAD; nothing new was built since pass
140's verified target. So §1 (falsify the delta) has no delta to falsify. The value of a prover pass on an
idle HEAD is exactly the two things §1 cannot supply: (a) re-execute the §3 tripwires, which regress silently
and are not tied to any acceptance; (b) run a **probe class prior passes did not** — here the
**inherited-environment census** named as the standing residual of the `24PROV-P6/P7/P8` arc ("the same
[config-differential] question is unasked of every other relative path, ambient env var and inherited
descriptor the daemon consumes", pass-125 blind-spot note).

**1 NEW FINDING: `24SBOX-P3` (LOW), REVIEWER lane, gate first.** All verdicts RUN.

---

## §0 — self-check first (a prover-drift note, caught mid-pass)

Running the census I found `docs/00-PRODUCT.md:103` / `docs/01-ARCHITECTURE.md:559-560` record the deprecated
`sandbox-exec` risk as *"mitigated by OS pinning"*, and my first framing of the finding was "docs claim the
sandbox binary is pinned, code resolves it by ambient PATH — a docs-vs-code mismatch." **That framing was
wrong and I corrected it before it reached the finding.** `docs/01:508-510` defines "OS pinning" precisely:
the appliance **pins its OS version** so a deprecated `sandbox-exec`/Seatbelt keeps *existing and working* on
a fixed macOS — it is a mitigation for *availability over time*, NOT a claim that the binary's *path* is
pinned as an integrity control. So there is **no docs-vs-code mismatch**; the finding below stands on its own
merits (the interpreter-vs-jail resolution asymmetry and the fail-open) with the false crutch removed. Logging
the self-correction per PROMPT-PROVE §4b ("the prover noticing its own compression is the single most valuable
thing").

---

## §1-adjacent — `24SBOX-P3`: the appliance pins its interpreter but resolves its jail binary from ambient PATH

**Where.** `services/sandbox/sandbox.go`:
- `:79` `const interpreter = "/usr/bin/python3"` — the interpreter is a **pinned absolute** constant, and
  `:117` `os.Stat(interpreter)` + `:120` `resolveInterpreter()` (which execs it and demands an absolute
  `sys.executable`, refusing on any doubt) treat it as an owned artefact.
- `:113` `sb, err := exec.LookPath("sandbox-exec")` — the **containment binary** (Seatbelt front-end; the sole
  network-denial enforcement, T2) is resolved by `exec.LookPath` against the **ambient PATH**.
- `:124` returns `&seatbeltRunner{sandboxExec: sb, interp: real}`; `:286`
  `exec.Command(r.sandboxExec, "-f", profilePath, r.interp, scriptPath)` execs whatever `sb` resolved to.
- Production caller: `cmd/scd/compute_prod.go:96 sandbox.NewRunner()` — the shipped compute path.

**The property claimed.** `NewRunner`'s doc (`:101-104`): *"It fails closed: it refuses if sandbox-exec or the
interpreter is absent… It never returns a runner that would fall back to running code un-sandboxed — absence
of containment is a refusal to run, not a silent unsandboxed execution."* The invariant the design rests the
compute jail on (docs/01 §8, `(deny default)` + `(deny network*)`) is that the process at `r.sandboxExec` **is
Seatbelt** applying the scoped profile.

**The effect measured.** `NewRunner` fails closed on **absence** but not on **wrong binary**. `exec.LookPath`
returns the *first* `sandbox-exec` on PATH, not the SIP-protected `/usr/bin/sandbox-exec`, and nothing anywhere
re-verifies the resolved path (grep for any `restricted` / `IsAbs(sandboxExec)` / `== /usr/bin/sandbox-exec` /
`Stat(sandboxExec)` in `services/sandbox` + `cmd/`: **none**). MEASURED, standalone Go probe
(`/tmp/lp141/lp.go`, replicating `exec.LookPath("sandbox-exec")`):

```
default PATH  (/usr/bin:/bin:/usr/sbin:/sbin)      -> "/usr/bin/sandbox-exec"        err=<nil>
poisoned PATH (/tmp/lp141/evil:/usr/bin:/bin)      -> "/tmp/lp141/evil/sandbox-exec" err=<nil>
```

and `ls -ldO /usr/bin/sandbox-exec` → `flags: restricted,compressed` + `codesign` Identifier
`com.apple.sandbox-exec` (the genuine SIP-pinned binary). So:
- Under a **default** launchd PATH the real binary resolves → **no live defect today. Latent.**
- Under a PATH with a writable dir prepended containing an executable named `sandbox-exec`, `LookPath` returns
  the **shadow with `err=<nil>`** → `NewRunner` returns a runner with **no refusal**, and `Run` execs the
  shadow as the jail. A shadow that ignores `-f profilePath` and simply `exec`s the interpreter runs the
  model-generated `job.py` **un-contained → network OPEN, store writable** — the exact state
  `NewRunner`'s doc promises can never occur silently. **This fails OPEN**, on the T2 tripwire binary.

(I did not build a malicious `sandbox-exec` and drive an end-to-end network-open through `Run` — the LookPath
poisoning + the measured absence of any post-resolution verification + the fail-open structure are the RUN
core; the end-to-end demonstration is an un-run extension, noted honestly.)

**Why the gate and its mutant miss it.** `gates/L1.2` proves containment holds *when the real Seatbelt runs*
(`TestG12a` network-denied-by-enforcement, GREEN by run this pass, 0.298s) — it takes `r.sandboxExec` as *the*
sandbox and never varies WHICH binary that name resolves to. There is no arm on the resolution axis, and a
source mutant cannot reach the daemon's ambient PATH (the same structural blind spot the whole `24PROV`
CWD/PATH arc turns on: pass-122/125's law — the composition *launchd-domain PATH → LookPath → containment
binary* is graded by nobody). `NewRunner`'s own fail-closed test exercises *absence* (LookPath err), never
*substitution*.

**Reachability / blast radius — LOW, argued honestly.**
- **Latent, env-level, not request-level.** PATH is launchd-domain / operator-supplied, never request-supplied
  (checked: the only request-derived value on the compute path is the corpus/question, not PATH). Under the
  default launchd PATH the real binary resolves — there is no live misbehaviour today. Exploiting it needs
  something to prepend a writable dir carrying `sandbox-exec` to the *daemon's* PATH, and the `24PROV-P7` arc
  already established launchd pins **no PATH** for this domain (the plist + `Anchors.swift` set neither), so
  the daemon inherits whatever PATH it is launched with.
- **Graded LOW, matching `24PROV-P8`'s profile** (latent, env-supplied, no current effect, fails on the "one
  feature away"). **The axis that could argue it to MED — and I leave that to Dave — is the blast: this one
  fails OPEN on the T2 network-denial tripwire, where `24PROV-P7/P8` fail CLOSED and legible.** A silent
  un-contained compute run defeats network denial *and* the read-only-store guarantee at once. I record the
  fail-open explicitly rather than bury it, and grade conservatively (LOW) because reachability requires PATH
  influence and there is no live effect at default PATH.
- **The tell is the asymmetry, not a hypothetical attacker.** Inside the *same constructor*, the author
  pinned the *less* security-critical artefact (the interpreter — absolute const, exec-and-verify, refuse on
  doubt) and left the *more* security-critical one (the jail binary the whole T2 tripwire rests on) to ambient
  PATH. The author already decided pinning matters here; the containment binary got the weaker treatment. The
  fix is near-free and removes a fail-open.

**Shape of the fix (property for the reviewer to gate — NOT code).** *The appliance owns its jail binary,
identically to how it already owns its interpreter.* Resolve `sandbox-exec` to the pinned absolute
`/usr/bin/sandbox-exec` (or resolve via LookPath and then **refuse unless the result is that absolute path and
carries the SIP `restricted` flag**), so a `sandbox-exec` earlier on PATH cannot become the containment
process — absence *or substitution* is a refusal to run, never a silent swap. This is the `24PROV-P7` law —
*a program resolved by an environment-dependent lookup is not an artefact the appliance owns* — applied one
seam over, to the load-bearing jail binary.
- **Gate arm (config-differential, mirror of `G-POT`):** same binary, same corpus; construct the runner with
  a PATH that prepends a dir containing a decoy executable named `sandbox-exec` ⇒ assert `NewRunner` **REFUSES**
  (does not return a runner bound to the decoy); control PATH (only `/usr/bin/sandbox-exec` reachable) ⇒
  constructs and the real jail denies network. Assert on the *resolved path / refusal*, not on a network
  effect, so the arm is deterministic.
- **Certifying mutant:** revert the pin/verification to bare `exec.LookPath("sandbox-exec")` ⇒ the decoy arm
  reds (constructs a runner bound to the decoy) green-before.

**Distinct from the existing `24SBOX` rows.** ≠ `24SBOX-P1` (read-scope of the profile — *what the real jail
allows*); ≠ `24SBOX-P2` (an evidence/build-tag defect on the read-containment gate). This is *which binary
becomes the jail at all* — a resolution defect upstream of both.

**Cleared / lower-interest siblings from the same census (recorded so the next prover does not re-run blind):**
- `services/sandbox/sandbox.go:79` interpreter — **pinned absolute, exec-verified, refuses on doubt.** Not a
  finding; it is the *positive control* that makes P3's asymmetry legible.
- `cmd/superd/main.go:478 exec.Command(s.cmd[0], s.cmd[1:]...)` where `s.cmd` = `SUPERD_TARGET_CMD` (env) — a
  PATH-resolvable spawn, but `superd`'s entire job is "run the operator-named target command", so PATH
  resolution of an operator-named command is **by design**, not a mis-pinned fixed security control. Lower
  interest; not filed.
- `cmd/scd/provision_ingest.go` interpreter/PATH — **already the `24PROV-P7/P8` arc**, not re-filed.
- `services/knowledge/ramscratch_darwin.go` / `scratch_sweep_darwin.go` `hdiutil`/`diskutil` spawns — bare
  verbs resolved by PATH under `#nosec G204 -- fixed args`; **same class as P3** (privileged tools resolved by
  ambient PATH) but I did not measure them this pass — noted as **unrun**, a candidate for the next census
  pass, NOT cleared.

---

## §3 — tripwires, re-executed this pass (RUN)

| Tripwire | Verdict this pass | Evidence |
|---|---|---|
| **T1 seal-fails-closed** | Persistent-custody family **GREEN by run**; **ephemeral SEP twins UNREACHABLE** | `just tripwire` deterministic subset GREEN (record-tamper-DDL 5/5, reopen-carry unsealed+sealed). Ephemeral `TestG_L23[abcd]_` need SEP key issuance → **screen LOCKED** (measured) → cannot run. **Last genuine 4/4 codesigned proof: pass 138 (`2a07f2d6`); now 3 passes stale (138 last-live, 140+141 locked).** See staleness note below. |
| **T2 sandbox-denies-network** | **GREEN — LIVE by enforcement** | `TestG12a_NetworkDeniedByEnforcement` `ok gates/L1.2 0.298s`. (This is the very property `24SBOX-P3` says a substituted jail binary would silently defeat — green *given the real Seatbelt runs*, which is exactly the assumption P3 falsifies at the resolution step.) |
| **T3 provenance-never-launders** | **GREEN — WIRE + TIER LIVE** | `TestG12g_SandboxProvenanceIsComputedOnly` `ok 0.223s` + `TestG13e` (mlx labelled-swap refused) `ok gates/L1.3 1.926s` (live weights). ORIGIN half = the `24GROUND` arc, redirected to a meaning-aware veto by Dave's Q1 (`24GROUND-P10`/`G-SPC` retired) — tracked, not a silent regress. |
| **T4 record-append-only** | **GREEN by run** | `just tripwire`: surface `TestG22a`, EFFECT `TestG22g` (raw-DML refused), tamper-DDL `TestG_L22h_` 5/5, reopen-carry. |
| **T5 no-unauthenticated-file-read** | **GREEN by run — fuller than pass 140** | Traversal template `TestGStoreI_TraversalTagFailsClosed` (`ok STORE 0.204s`) **plus** the auth/loopback surface pass 140 skipped: `TestGWireA_AuthFailsClosed`+`TestGWireC_LoopbackOnly` (`ok wire 7.171s`), `TestGVerbsA_AuthFailsClosed` (`ok verbs 9.289s`), `TestGL5b_AppFacingSurfaceIsLoopbackOnly` (`ok L5 3.510s`). |

**Tripwire-staleness note (PROMPT-PROVE §3).** T1's **ephemeral SEP seal twins have been
unreachable-by-prover for 3 consecutive passes** (138 last genuine 4/4 → 140 locked → 141 locked). The cause
is operational (screen lock), not structural — the persistent-custody family IS reachable and green every
pass, and the recovery procedure is codesign-and-run the L2.3 test bundle on an unlocked box. But a
load-bearing tripwire that only a human-present, screen-unlocked session can prove is itself the §3-named
condition ("a tripwire unreachable for many passes is a finding: a load-bearing property no automated pass can
see"). **Surfaced for Dave: the ephemeral-seal tripwire needs a periodic human-present codesigned run; 3
passes since one happened.** Not a product defect — a coverage gap in the automatable perimeter.

---

## §4b — intent, light (pass 140 ran it full over the same HEAD; product unchanged since)

`docs/00-PRODUCT.md` re-read FROM FILE. My compressed summary of the intent matched it (the self-check in §0
is the one place it had drifted, and I corrected it in-pass). No unit changed since 140's full §4b, so nothing
new to trace. The `24SBOX-P3` finding is **intent-convergent**, not a drift candidate: pinning the containment
binary serves `docs/00`'s "the box fails closed" and the compute-jail invariant directly — it is the design's
own rule, under-applied, not a loop-introduced elaboration. No new OPERATOR row.

---

## Probe classes this pass (5)

1. **inherited-environment / process-spawn census** — enumerated every `os.Getenv`/`LookupEnv`/`Environ`,
   `exec.Command`/`LookPath`, `Getwd`/`Chdir` in `services`+`cmd`+`api`; traced each to pinned-vs-ambient
   resolution. **NEW class this arc (the standing residual of `24PROV-P6/7/8`).** → `24SBOX-P3`.
2. **security-control-resolution asymmetry** — within one constructor, is the load-bearing artefact pinned as
   tightly as the incidental one? MEASURED (interpreter absolute-pinned vs jail LookPath'd). → the P3 tell.
3. **LookPath substitution under poisoned PATH** — MEASURED by standalone Go probe (default vs prepended
   writable dir), + SIP `restricted`-flag confirmation on the real binary.
4. **post-resolution verification audit** — grep for any re-check of the resolved sandbox-exec path/identity:
   none. RUN (static, exhaustive over `services/sandbox`+`cmd`).
5. **tripwire re-execution** (T1–T5; T2/T3-tier LIVE, T5 fuller than 140; T1 ephemeral SEP unreachable) — RUN.

## Blind-spot note

An idle-HEAD pass earns its keep only by (a) re-proving the tripwires — done, and it caught a 3-pass staleness
on the ephemeral-seal tripwire worth surfacing — and (b) a probe class no prior pass ran. Class 1 (the
inherited-environment census) is that class; it found the jail-binary resolution asymmetry the whole `24PROV`
arc's own law predicts one seam over, on a *more* load-bearing artefact than any ingest path, and I graded it
conservatively (LOW, latent, env-supplied) while flagging the one axis (fail-open on a tripwire) that could
argue it up — that call is Dave's, not mine. The honest residual: I did NOT measure the
`hdiutil`/`diskutil` PATH-resolved privileged spawns in `services/knowledge/*_darwin.go` (same class as P3);
they are **unrun, not cleared** — the next census pass should drive them. `/tmp/scd-prover141` + `/tmp/lp141`
torn down; live tree carries this file, the `OPEN-FINDINGS` row and the AUDIT-LOG entry only.
