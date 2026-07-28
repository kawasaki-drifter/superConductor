# Prover pass 25 — out-of-loop falsification at HEAD `18301ea`

*Role: `PROMPT-PROVE.md`. Writes no product code and no `gates/`. Findings only.*

**Last audited sha:** `e372ca9` (prover pass, round 1) → **this pass:** `18301ea`.
**Units accepted since:** Q3 `gates/superd-resolve` (ACCEPTED `0ce7dc1`, 10/10 mutants RED).
**Units built-not-yet-accepted:** Q4 `gates/runsh-banner` (built `bb7a1a8`, 3/3 green; awaits `--apply-all`).
**Toolchain:** Go 1.26.4 on the box. Ollama resident. Apple Development signing identity present.
**All verdicts below are RUN, not READ**, except where explicitly marked unreachable.
**Probe tree:** `/tmp/prov24` (`git clone` of the repo), torn down. Live tree touched only to append findings.

---

## §4b self-check — did the prover drift?

`docs/00-PRODUCT.md` re-read **from the file, before judging any unit**, per §4b. My working summary of the
intent (air-gapped single-box NATSEC appliance; three verbs; provenance never launders; seal fails closed;
one workspace/one key/one zeroize; no terminal ever) **matches the file**. No self-drift to report this pass.

---

## F1 — MEDIUM — superd's "moot refusal" path silently operates out of the PRODUCTION rendezvous dir

**Where:** `cmd/superd/main.go:88-108` (`loadConfig`) + `core/bundlepath/bundlepath.go` `Resolve`
(`RunDir` is populated *before* the bundle-shape check), effect at `cmd/superd/main.go:149` (`os.MkdirAll`).

**The property claimed.** `gates/superd-resolve/CONTRACT.md` — *"Fail closed — and fail closed before any
side effect… **there is no fallback to the bare sibling, to `$PWD`, or to `.run/`.** A guess is how a
supervisor supervises the wrong binary and reports success."* G-SRES-d freezes the effect: outside a bundle
with no overrides, superd exits non-zero **having created no run dir**.

**The effect measured.** The contract's own permission — *"`Resolve` may return a populated `RunDir`
alongside `ErrNotBundled`, and the caller may treat the refusal as moot when an override supplies the
target… **No gate constrains that choice**"* — makes the **fourth override cell** (target set, run-dir
unset, outside a bundle) behave as follows. MEASURED, executed, torn down:

```
$ cp bin/superd /tmp/p1/plain/superd          # NOT a bundle
$ cd /tmp/p1/cwd && env -i HOME=/tmp/p1/fakehome \
    SUPERD_TARGET_CMD=/tmp/p1/worker.sh \
    SUPERD_TICK=100ms SUPERD_HYST_N=3 SUPERD_HYST_WINDOW=30s /tmp/p1/plain/superd

superd: supervising [/tmp/p1/worker.sh] out of /tmp/p1/fakehome/Library/Application Support/superConductor/run

$ find /tmp/p1/fakehome
  /tmp/p1/fakehome/Library/Application Support/superConductor/run
  /tmp/p1/fakehome/Library/Application Support/superConductor/run/flight.jsonl
  /tmp/p1/fakehome/Library/Application Support/superConductor/run/served      # contents: "a"
```

`Resolve` **returned `ErrNotBundled`** and superd used half of the refused result anyway: it created and
operated out of `$HOME/Library/Application Support/superConductor/run` — **the production rendezvous dir the
bundled LaunchAgent superd derives** — and **said nothing about the refusal**. `resolveErr` is discarded
unread on the `rawCmd != ""` branch (`main.go:98-101`).

This directly contradicts the contract's own diagnostic principle, which G-SRES-d states as a requirement:
*"an operator must learn **where it looked**, not merely that it refused."* Here superd looked, was refused,
and told nobody — while acting on the refusal's residue.

**Why the gate and its mutant both missed it — the structural reason (`docs/06` §0).** The unit gates three
of the four override cells and the fourth is the hole:

| `SUPERD_TARGET_CMD` | `SUPERD_RUN_DIR` | gate | behaviour |
|---|---|---|---|
| unset | unset | **G-SRES-d** | fail closed, nothing created ✔ |
| set | set | **G-SRES-e** | env wins ✔ |
| unset | set | **G-SRES-f** | derive target, overridden dir ✔ |
| **set** | **unset** | **— none —** | **production run dir, no diagnostic** |

The miss is not an oversight of coverage; it is a **justification that was never measured**. The contract
permits the moot path on the stated grounds that it *"is how `gates/superd` and `gates/superd-deploy`, which
run superd from a plain build directory, keep working"*. Measured: **both of those gates set BOTH variables**
(`gates/superd/g_superd_test.go:212-213`, `gates/superd-deploy/g_deploy_test.go:269-270`). **No caller in the
tree exercises the path the permission exists to protect.** The permission was reasoned about abstractly,
recorded as "decided, not overlooked", and never checked against a real caller — so no mutant could attack
it, because a mutant orbits the behaviour the reviewer modelled, and the reviewer modelled a caller that does
not exist.

Note this is the *inverse* of the contract's own change-log row 2, where the same permission's justification
was already corrected once for citing `scripts/run.sh` (a driver that does not launch superd). The citation
was repointed at `gates/superd*`; **the new citation was not verified either.**

**Reachability / blast radius.**
- **Not reachable from the shipped LaunchAgent.** G-SRES-g keeps both keys out of the committed plist, so
  production superd is fully derived. Confirmed.
- **Reachable as the contract-sanctioned dev configuration.** The contract states the overrides are
  *"**independent** — setting one must not require the other"*. A developer who sets only
  `SUPERD_TARGET_CMD` is doing precisely what the contract sanctions and gets the production dir.
- **What is in that dir raises the cost above "a stray directory".** `cmd/scd/main.go` writes into
  `--run-dir`: `token` (`:153`, the per-run bearer), `address` (`:280`, what clients discover),
  `store.db` (`:127`, **the sealed store**), `status.ledger` (`:103`), `pids` (`:283`). superd itself writes
  `flight.jsonl` and `served` and reads `probe.json` / `deploy.json`. A dev superd in this state spawns a dev
  scd with `--run-dir <production dir>`, which **overwrites `address` and `token`** — any client discovering
  the appliance then talks to the dev instance with the dev token — and **writes `served`** (measured: `"a"`),
  which is the L0.5 blue-green slot superd reports serving. If the live appliance had deployed slot `b`, a
  dev instance silently rewrites the live deploy state to `a`.
- **Latent today, not live.** `~/Library/Application Support/superConductor/` **does not exist on this box**
  (measured — consistent with `24BUNDLE-P1`). The collision arms on the hardware day when the LaunchAgent
  first runs. That is what grades this MEDIUM rather than HIGH.
- This is Finding B's own failure shape — *"two processes that each believe they are rendezvousing and are
  not"* — **inverted**: two processes that rendezvous when they must not.

**Fix property (for the reviewer to gate — NOT code).** A refusal must not be half-consumed. When `Resolve`
returns `ErrNotBundled`, superd must not silently adopt the derived `RunDir`: either the run dir is also
required to come from an override in that state (fail closed, consistent with G-SRES-d), or the moot path
is explicitly permitted **and says so on stderr, naming the executable path it resolved from and the dir it
fell back to** — the same evidence G-SRES-d already demands of the refusing path. The gate to write is the
missing fourth cell: superd outside a bundle with **only** `SUPERD_TARGET_CMD` set must not create
`$HOME/Library/Application Support/superConductor/run` without having announced that its derivation was
refused. The mutant that certifies it: consume `lay.RunDir` on the error path silently (today's behaviour).

---

## F2 — LOW — the measured-false byte-identity claims were swept from the contract and the gate strings, but survive verbatim in the ACCEPTED unit's production source

**Where:** `core/bundlepath/bundlepath.go:61`, `:55`, `:88-89`.

**The property claimed.** `gates/superd-resolve/CONTRACT.md` change-log **row 3** rules the
`Anchors.swift` byte-identity claim **MEASURED FALSE** ("and false NOW, not one platform release away"),
and states the principle: *"Leaving a measured-false claim in a frozen contract is the 'comment asserts a
property the code lacks' shape this project reds on."* **Row 4** then corrected four prose strings inside
`g_sres_test.go` for exactly this reason. Row 2 separately corrected the `scripts/run.sh` mis-citation.

**The effect measured.** The sweep covered the contract and the gate file. It did **not** cover the
production source of the unit being accepted:

```
core/bundlepath/bundlepath.go:61:  // Byte-identical to Anchors.swift's runDir. If these two ever disagree,
                                   // the shell and the supervisor silently stop sharing a directory
core/bundlepath/bundlepath.go:88:  // It is byte-identical to the command Anchors.swift composed for
                                   // SUPERD_TARGET_CMD and to how scripts/run.sh launches scd.
core/bundlepath/bundlepath.go:55:  // ... (scripts/run.sh, the gates/superd family, all of which run superd
                                   //      from a plain build directory)
```

Line 61 asserts the agreement row 3 measured false. Line 55 repeats the citation row 2 retracted. Line 61's
second sentence — *"if these two ever disagree"* — still dates the divergence to the future, which is the
precise error row 3 was written to correct.

**Why the gate and its mutant both missed it.** No gate in the unit reads `bundlepath.go`'s comments;
G-SRES-i imports the package and compares a Go value to a Go literal (the contract itself now says so).
Structurally: the correction pass was scoped to *the artefacts the reviewer owns* (contract, gate file) and
the implementation is the builder's, so a reviewer-authored correction has no natural reach into it — and
the mutants attack behaviour, which is correct here. Nothing in the loop diffs comments against retracted
claims.

**Reachability / blast radius.** No runtime effect. The cost is that the next reader of the seam learns the
invariant the project has already measured false — and this is now the **fourth** instance of this exact
class (`F-Q3-1`, `F-Q3-2`, `F-Q4-1` parked, `24BUNDLE-P2`), which is what lifts it from noise to a pattern
worth a row.

**Fix property (for the reviewer to gate).** When a change-log row rules a claim measured-false, the sweep
is the whole unit — contract, gate strings **and** the implementation's comments. The gateable version is a
scan asserting that no source file in the unit repeats a string a contract change log has retracted; the
cheap, honest version is a checklist item at acceptance. The reviewer decides which is proportionate.

---

## F3 — OPERATOR lane — §4b intent question: Q4 reaches no `docs/00` invariant

**This is a QUESTION FOR DAVE, not a routed lane and not a gateable defect** (`PROMPT-PROVE` §4b).

Track A's whole tier landed, which is §4b's trigger. Tracing each unit to a **product invariant in
`docs/00`**:

- **Q1** (L0.5 A/B slots + launchd anchor) → `docs/00` §3 *"Bounded self-healing… roll-back-to-known-good"*. **Direct.**
- **Q2** (provision reopen / record carry) → `docs/00` §3 crypto-shred + the append-only record. **Direct.**
- **Q3** (superd self-resolution) → `docs/00` §6, the 2026-07-27 vehicle row as amended 2026-07-28
  (SMAppService anchor, nested `scd.app`). **Direct** — an operator-decided row *in* `docs/00`.
- **Q4** (`run.sh` stale banner line) → **no `docs/00` sentence.** Its contract says so explicitly:
  *"This is **not** a `docs/00` §5 no-terminal matter. §5 governs the shipped operator surface; `run.sh` is a
  developer tool whose whole product is terminal text."* Its stated authorities are `docs/04-ANTIPATTERNS.md`
  (#2, #5) and **the 24LOADOUT precedent**. `BUILD-QUEUE.md:67-68` agrees: *"One line, but it routes through
  the loop **BECAUSE of the 24LOADOUT precedent**."*

**The chain, shown.** Q4 exists because a stale line might hide a regression → because the last "trivial"
`run.sh` edit produced three findings (`24LOADOUT-P1/P2/P3`) → because the loop's own observers are wired
through `run.sh`'s boot seam. **The last link is loop-introduced.** 24LOADOUT is an artefact the loop
generated about itself; it is not something the design asked for. By §4b's letter that makes Q4 a **drift
candidate** — and it arrived fully gated (contract, 3 gates, mutants pre-registered, report, review), which
is exactly the shape §4b says local falsification cannot see.

**The honest counter-argument, so this is not one-sided.** The developer surface is real, a dead instruction
did cost three findings once, the ruling (delete, don't repoint) is well-argued, and the unit was two deleted
lines. This may be legitimate hygiene rather than drift.

**The question for Dave.** *Q4's justification reaches `docs/00` only via `docs/04` + a precedent the loop
generated about itself; its own contract disclaims the one `docs/00` link it might have had. Drift, or did I
lose the thread?* And the secondary observation, offered as signal rather than verdict: **Q4 was the last
queued Track A unit, and it is the one with the weakest `docs/00` anchor** — which is the mild tell §4b
warns about, a queue accreting work no product invariant asked for as it runs out of work that one did.

---

## F4 — LOW — REVIEWER lane — `just tripwire` classifies `seal-fails-closed` as *unreachable-per-round*, but it is reachable in ~1 second

**Where:** `justfile:57` (`tripwire` target), the *"unreachable-per-round (LIVE hardware / unbuilt)"* block.

**The property claimed.** The target lists `seal-fails-closed → L2.3/TestG_L23{a..d} (LIVE/SE — PROVEN on M5
2026-07-26)` under **unreachable**, i.e. not observable by an automated round. `PROMPT-PROVE` §3 makes a
long-unreachable tripwire itself a finding, on the grounds that the project then has a load-bearing property
no automated pass can see.

**The effect measured.** It is not unreachable on this box. A signing identity is present, and the whole
family executes:

```
$ security find-identity -v -p codesigning
  1) ... "Apple Development: dave@davehill.org (DUQ6HW6GK5)"   (1 valid identity)

$ go test -tags 'gate livegate' -c -o /tmp/l23.test ./gates/L2.3/
$ codesign --force --sign "Apple Development: dave@davehill.org (DUQ6HW6GK5)" /tmp/l23.test
$ /tmp/l23.test -test.run 'TestG_L23[abcd]' -test.v -test.count=1

--- PASS: TestG_L23a_SoftwareKeyRefused   (software P-256 wrapping key REFUSED — not SE-resident)
--- PASS: TestG_L23b_SESealRoundTrip      (DEK sealed under SE key + round-trip; key SE-resident)
--- PASS: TestG_L23c_TamperFailsClosed    (tampered sealed blob REFUSED — fail closed, no degrade-to-open)
--- PASS: TestG_L23d_CryptoShred          (blob under a destroyed SE key unsealable by another key)
PASS
```

Total wall clock ~0.05s of test time. The only missing ingredient was `SC_SIGN_IDENTITY` being unset.

**Why this matters and why nothing caught it.** The gates `t.Skipf` when SE is unavailable rather than
failing, so the classification is self-fulfilling: nobody discovers the capability is present because nothing
tries. The project is therefore **voluntarily blind to a seal regression between hardware days** — and
`seal-fails-closed` is tripwire #1, the one whose silent failure `docs/00` §3 says is the whole product.

**Reachability / blast radius.** No current defect: the seal family is GREEN, executed this pass. The risk is
purely observational — a regression landing today would be invisible to every round until the next attended
hardware session.

**Fix property (for the reviewer).** If a signing identity is discoverable (`security find-identity -p
codesigning`), the seal family belongs in the **deterministic, executed** block of `just tripwire`, signed on
the fly, rather than the unreachable list. Where no identity exists it must still degrade to
*unreachable-and-said-so* — never to a silent skip counted as coverage, which is `24MUT-P1`'s rule.

---

## Tripwires — §3, checked this pass

| tripwire | verdict | how |
|---|---|---|
| **The seal fails closed** | **GREEN — RUN this pass on real SE hardware** | `TestG_L23a..d`, signed, executed (see F4). Previously believed unreachable-per-round; it is not. |
| **Zeroize / crypto-shred canary** | **GREEN — RUN** | `TestG_L23d` above + deterministic `TestG_L23e` canary scan. |
| **The sandbox denies network** | **GREEN — RUN, by enforcement on real hardware** | `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` → `ok 0.321s`. |
| **Provenance never launders (COMPUTE)** | **GREEN — RUN** | `L1.2/TestG12g_SandboxProvenanceIsComputedOnly`, deterministic set. |
| **Provenance never launders (TIER)** | **GREEN — RUN LIVE** | `go test -tags 'gate livegate' -run TestG13e ./gates/L1.3/` → `ok 2.017s`, against the **real** `provisioning/loadout.json` (copied from the live tree; the gate refuses to invent it). |
| **The record is append-only** | **GREEN — RUN** | `L2.2/TestG22a` (surface), `TestG22g` (EFFECT, raw 2nd connection DML refused), `TestG_L22h_` (DDL tamper-evident). |
| **Record survives reopen** | **GREEN — RUN** | `provision-reopen/TestGReopenG` (unsealed) + `TestGReopenE` (sealed, observed this round). |
| **No unauthenticated file read on the loopback API** | **GREEN — RUN** | `STORE/TestGStoreI_TraversalTagFailsClosed` (the `24SEC-1` traversal template). |
| Injection tag at ingest | GREEN — RUN | `L2.4/TestG24i_InjectionTagged`. |
| No fake controls (A04) | GREEN — RUN | `antipattern/TestA04_NoFakeControls`. |

**Deterministic `just tripwire`: GREEN** (`STORE`, `L2.2`, `L1.2`, `L2.4`, `L2.3`, `antipattern`,
`provision-reopen`, `worthalook` — all `ok`).

**Still unreachable-by-prover this pass** (unattended, no hardware session): the LIVE `provision` family
(`GProvA/B/C` — needs a resident embedder mid-provision), `operator-runtime` `GOprtA` zeroize **runtime
trigger** and `GOPRTb/b2` op-access engage (need `hdiutil` seal + a real operator grant). Last genuinely
proven: the attended sessions of 2026-07-26/27. **Nothing in this pass upgrades or downgrades them.**

---

## Probe classes run this pass (§2 — the guard on my own blind spot)

1. **Combinatorial-cell sweep on a configuration seam** — enumerate every combination of two independent
   override inputs, find the cell no gate occupies. *(→ F1, the whole finding.)*
2. **Justification-vs-caller measurement** — take a contract's stated reason for permitting something and
   grep the tree for a caller that actually exercises it. *(→ F1's structural reason; the cited gates set
   both vars.)*
3. **Error-residue consumption** — where a function returns a value *and* an error, probe whether callers
   consume the value on the error path, and whether the refusal is announced. *(→ F1.)*
4. **Correction-sweep completeness** — when a change log retracts a claim, grep the *whole unit* for the
   retracted string. *(→ F2.)*
5. **Generalised-scanner escape** — take a textual gate's property (`cd <token>` names something that
   exists) and re-run it generalised (every path-shaped literal in every output line). *(→ Q4 cleared.)*
6. **Diff-scope verification** — measure an acceptance obligation stated as a reading. *(→ Q4 obligation 1
   cleared.)*
7. **Unreachability challenge** — take each tripwire marked "unreachable" and try to run it anyway.
   *(→ F4, and two tripwires upgraded from deferred to RUN.)*
8. **§4b justification-chain tracing** — trace each landed unit back to a `docs/00` invariant. *(→ F3.)*

**Not run this pass, named so the gap is visible not silent:** no concurrency/race probing on the run-dir
seam (two superd instances writing `flight.jsonl`/`served` simultaneously — F1 establishes they *can* share
a dir; what happens when they do is unmeasured); no filesystem-permission probing of the run dir
(`MkdirAll(…, 0o755)` with `token` at `0o600` inside — judged low value on a single-operator box, but
untested); no fuzzing of `Resolve` against exotic paths beyond the gated space case.

---

## Cleared this pass (recorded so the next prover does not re-run them blind)

- **C1 — Q4's textual gates have no additional stale-instruction escape.** Every path-shaped literal in
  every output-producing line of `scripts/run.sh` was extracted and existence-checked. Only
  `scripts/run-stop.sh` (exists) is an instruction; the two `docs/01` hits are **citations in comments**
  (`run.sh:31`, `:88`), not instructions. G-Q4-a's `cd`-keyed scanner misses nothing else *today* — its
  stated interpolation limit (`cd "${root}/app"`) remains real but unexercised.
- **C2 — Q4 acceptance obligation 1 holds by measurement, not reading.** `git diff bb7a1a8~1 bb7a1a8 --
  scripts/run.sh` is exactly the two deleted `printf` lines at `:213-214`. The final banner block and the
  step-7b serve probe at `:177-203` are byte-untouched.
- **C3 — the shipped LaunchAgent cannot reach F1.** The committed plist carries neither override key
  (G-SRES-g holds), so production superd derives both values and never enters the moot-refusal path.
- **C4 — `Resolve`'s fail-closed ordering is genuinely fail-closed in the no-override case.** With both
  vars unset outside a bundle, `loadConfig` returns before `main`'s `MkdirAll`; no run dir is created.
  Re-measured independently of G-SRES-d.
- **C5 — the run dir the bundled path derives is correct.** `Resolve` on a bundle-shaped exec path yields
  `<home>/Library/Application Support/superConductor/run` and the nested
  `Contents/MacOS/scd.app/Contents/MacOS/scd` target, refusing when the nested helper is absent. The
  *cross-language* agreement with `Anchors.swift` remains broken — that is `24BUNDLE-P1`, unchanged by this
  pass, and F2 is only about the comment that still claims otherwise.

---

## Honest statement of this pass's limits

Four findings from the eight probe classes above: **one MEDIUM behavioural (F1, measured by execution)**, two
LOW hygiene/observability (F2, F4), one OPERATOR-lane §4b question (F3). This is a claim about *these probe
classes*, not a claim that Q3 or Q4 is sound. Q3's supervision, spawn-target and override behaviour survived
every probe I wrote — F1 is a gap in the *fourth configuration cell*, not a defect in what the unit set out
to do.

The pass upgraded **two tripwires from deferred to RUN** (seal-fails-closed on real SE, tier-launder LIVE),
which is the most load-bearing thing here after F1: the project believed it was blind on the seal and is not.
