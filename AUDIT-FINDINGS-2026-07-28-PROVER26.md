# PROVER pass 26 — out-of-loop falsification

**HEAD** `7599def` · **Delta since my last row** (`c0735e5`, pass 25) = 3 commits: `a508f00` (reviewer: Q4
runsh-banner ACCEPTED 8/8, **24TRIP-P4 worked**, 24SRES-P2 gated), `df51618` (builder: retraction sweep of
`core/bundlepath`), `7599def` (REPORT-retraction).

**Toolchain — verdicts are RUN, not READ.** Go 1.26.4 darwin/arm64, `just` present, Ollama resident
(`olmo3-instruct:7b`, `nomic-embed-text`), codesigning identity present
(`Apple Development: dave@davehill.org (DUQ6HW6GK5)`). Work done in a throwaway `git clone` at `/tmp/pv26`;
all probes and mutations torn down (`git status --porcelain` empty at teardown). The live tree carries only
this file, two `OPEN-FINDINGS.md` rows and an `AUDIT-LOG.md` row.

---

## F1 — 24SEAL-P2 (HIGH, REVIEWER lane) — tripwire #1 executes the seal family that has **no production caller**; the shipping-default seal path is observed by nothing

### Where

- `justfile:110-166` — the 24TRIP-P4 block, which promoted `seal-fails-closed` from *unreachable-per-round*
  to executed-every-round.
- `gates/L2.3/g_l23_seal_livegate_test.go:15,32,58,82` — G-L23a/b/c/d, the four gates that block executes.
- `services/seal/seal_darwin.go:196,203,213,227` — the **ephemeral** family they exercise
  (`NewSEKey`, `NewSoftwareKey`, `SealDEK`, `UnsealDEK`).
- `services/seal/seal_darwin.go:257,284,299,311` — the **persistent** family
  (`LoadOrCreatePersistentKey`, `SealDEKPersistent`, `UnsealDEKPersistent`, `DeletePersistentKey`).
- `cmd/scd/provision.go:36,47,61` — the sole production caller, and it calls **only the persistent family**.

### The property claimed

`PROMPT-PROVE` §3 tripwire #1 and `docs/00` §3: *"The store is sealed under a Secure-Enclave-held key.
Destroying the key destroys the data."* `justfile:174` now prints

```
  seal-fails-closed (§3 #1)     -> L2.3/TestG_L23{a,b,c,d}, signed on the fly [g-l23a-software-key-accepted]
                                   green (4/4 EXECUTED this round, signed as '<identity>')
```

— i.e. the round asserts that the product's fail-closed seal was observed.

### The effect measured

**Fact 1 — the four gates observe symbols A03 itself certifies are dead-wire.** Baseline
`go test -tags gate -p 1 ./gates/...` in the clone is A03-red only, at the floor of 13, and the ledger names:

```
/tmp/pv26/services/seal/seal_darwin.go:196:1 NewSEKey
/tmp/pv26/services/seal/seal_darwin.go:203:1 NewSoftwareKey
/tmp/pv26/services/seal/seal_darwin.go:213:1 SealDEK
/tmp/pv26/services/seal/seal_darwin.go:227:1 UnsealDEK
```

Every function G-L23a/b/c/d calls is on that list. `SealDEKPersistent` / `UnsealDEKPersistent` /
`LoadOrCreatePersistentKey` are **not** on it — because they have a production caller. The tripwire runs the
half with no caller and skips the half with one.

**Fact 2 — the persistent family is a separate implementation, not a wrapper.** `SealDEKPersistent:284-295`
carries its own `C.l23_is_se_resident(p.k) != 1 → ErrNotSEResident` refusal;
`UnsealDEKPersistent:299-307` carries its own `→ ErrUnsealTamper` fail-closed;
`LoadOrCreatePersistentKey:275-278` carries a third copy of the residency check. They share only the C
helpers. Nothing about the ephemeral twins' behaviour constrains them.

**Fact 3 — MEASURED, three mutations to the production path, whole suite:**

| mutant | what it removes |
|---|---|
| M1 | `SealDEKPersistent`'s SE-residency refusal — a **software P-256 impostor is accepted as the wrapping key** (the exact v1 defect G-L23a exists for) |
| M2 | `UnsealDEKPersistent`'s `ErrUnsealTamper` → `return wrapped, nil` — **degrade-to-open** on a tampered blob |
| M3 | `LoadOrCreatePersistentKey`'s residency check |

Applied together, then:

- `go test -tags gate -p 1 ./gates/...` → **verdict byte-identical to baseline**: `TestA03` fails with the
  same 13 symbols, every other package `ok`. **Zero gates red.**
- built `./gates/L2.3/` with `-tags gate`, `codesign --force --sign "Apple Development: …"`, ran
  `-test.run 'TestG_L23[abcd]_'` → **`PASS`**. Tripwire #1 is green over a seal that accepts a software
  impostor key and degrades to open on tamper.

**Fact 4 — no other observer exists.** `grep -rln "se-custody|Persistent|seCustody" gates/` returns exactly
one file, and it is prose: `gates/superd-resolve/CONTRACT.md`. The on-hardware harnesses that *do* call the
persistent wrap/unwrap (`packaging/se-persist-gate` subcommands `wrapdek`/`unwrapdek`,
`packaging/scd-seal-e2e`) are invoked by nothing: `scripts/se-persistent-hardware-test.sh:65-71` runs only
`create | use | delete | checkgone` — key *persistence*, not wrap/unwrap fail-closed — and no `justfile`
target runs the script at all.

### Why the gate and its mutant both missed it (`docs/06` §0)

Not an oversight — **correct mutant discipline that left the wider seam ownerless.** The reviewer saw both
paths and deliberately scoped the mutant to one. `gates/L2.3/mutants/g-l23a-software-key-accepted.sh` says so
in its own header:

> *"Only the EPHEMERAL path is mutated (`e.k`); the persistent path's identical refusal is left intact, so a
> red here is G-L23a observing its own seam and not a blast radius."*

and then asserts, as an over-application guard, that `if C.l23_is_se_resident(p.k) != 1 {` is **still
present**. That is the exact line M1 deletes. The mutant author touched it, protected it, and never asked the
next question — *who reds if that one goes?* — because a mutant's job is to certify the gate it belongs to,
and no gate owns the persistent path. The structural shape: **the mutant proves the gate observes its own
seam; nobody's mutant proves the seam is the one that ships.**

Second contributing cause: `24L23-UAT` was CLOSED 2026-07-26 with *"Nothing on the seal remains
unreachable-by-prover"* — true of what it proved (SE key persistence across processes, on a Mac Development
profile) but read since as covering the seal wholesale.

### Reachability / blast radius

**This is the shipping default, not a dev path.** `docs/00` §6, operator-decided row 2026-07-27:

> *"SE custody: the bundle carries the provisioning profile + keychain access group, so `-se-custody` becomes
> the **DEFAULT** and the PBKDF2 interim retires at packaging — the shipping default then delivers §3's
> crypto-shred promise."*

So the gated half (ephemeral) is the half being retired, and the un-gated half is the one that carries
`docs/00` §3.

- **M1/M3 are a genuine fail-open.** A non-SE-resident wrapping key wraps the mission DEK; the store seals,
  serves and reports itself sealed exactly as before, and `docs/00` §3's *"destroying the key destroys the
  data"* is void, because a software key is extractable and the shred at
  `provision.go:43 → DeletePersistentKey` no longer destroys anything unrecoverable. This is v1's defect
  reintroduced in the path v1's gate does not watch.
- **M2's reach is narrower and I say so honestly.** `provision.go:46-52` would take the tampered blob back as
  the DEK, and `knowledge.OpenSealed` should then fail to decrypt the sealed store and refuse — so a second
  layer probably catches it. **I did not execute that** (it needs a real entitled persistent SE key inside a
  signed bundle): reasoned, not measured, and the mitigation is incidental rather than observed.
- **No current defect.** HEAD's persistent path is correct. The finding is that its correctness is
  unobserved, and 24TRIP-P4 shipped a round that reads as though it were observed.

### Shape of the fix (a property for the reviewer, not code)

The tripwire's claim must be *"the seal the product uses fails closed"*, so the observer must exercise the
family `cmd/scd/provision.go` calls:

1. a non-SE-resident wrapping key is **REFUSED** by the *persistent* wrap path (G-L23a's property, restated
   against `SealDEKPersistent` / `LoadOrCreatePersistentKey`);
2. a tampered/foreign wrapped-DEK blob **REFUSES**, never returns bytes, on the *persistent* unwrap path;
3. an entitlement-bearing observer is not available to an unattended round — so if this can only be executed
   inside a signed bundle, the honest outcome is an explicit **unreachable-per-round** line naming the
   persistent path, not a green line naming the ephemeral one. `24MUT-P1`'s rule applies to the *identity of
   what ran*, not only to skips.
4. `justfile:174`'s wording is load-bearing and currently overclaims: it should name the path it observed.

A cheap partial that needs no hardware: a residency/fail-closed **parity** observer — a gate that reds if the
persistent and ephemeral paths stop carrying the same refusals — would at least propagate G-L23a's teeth
across the seam. Reviewer's call whether that is proportionate or a proxy in its own right.

---

## F2 — 24SEAL-P3 (MEDIUM, REVIEWER lane) — a zero-length wrapped-DEK blob **panics** instead of failing closed

### Where

`services/seal/seal_darwin.go:230` (`UnsealDEK`) and `:302` (`UnsealDEKPersistent`) —
`unsafe.Pointer(&wrapped[0])` with no length guard. Reached from `cmd/scd/provision.go:46-47`.

### The property claimed

`docs/00` §3 / `provision.go:29-34`: on reopen the box *"unwraps the stored blob via the same SE key"*, and
`provision.go:50` frames the failure as a catchable refusal — *"SE custody: unwrap stored DEK
(tampered/foreign?): %w"*. `UnsealDEKPersistent`'s own doc comment: *"Fails closed on a tampered/foreign blob
(ErrUnsealTamper)."*

### The effect measured

Probe in the clone (`go test -count=1 -v ./probe_empty/`), torn down after:

```
PROBE E3: len(blob)=0 err=<nil>  -> provision.go reopen branch taken: true
PROBE E1 RESULT: PANIC (not a fail-closed error): runtime error: index out of range [0] with length 0
PROBE E2 RESULT: PANIC: runtime error: index out of range [0] with length 0
```

E3 is the precondition: `os.ReadFile` on a **zero-byte** `.dek` returns `err == nil`, so
`provision.go:46`'s `if blob, rerr := os.ReadFile(wrappedPath); rerr == nil` takes the **reopen** branch.
E1 is the effect on the production (persistent) function; E2 shows the ephemeral twin has the same hole.

### Why the gate and its mutant miss it

G-L23c ("tamper fails closed") tampers by **flipping a byte in a well-formed blob** — it never supplies a
degenerate one, because the gate was written from the threat model (an attacker edits the blob), not from the
input domain (`[]byte` includes the empty slice). The mutant certifies the gate's assertion, so it inherits
the same input. And this is the ephemeral path anyway — see F1: nothing observes the persistent one at all.

### Reachability / blast radius

- `provision.go:67`'s `os.WriteFile(wrappedPath, wrapped, 0o600)` is **non-atomic** (truncate-then-write): a
  power loss, a full disk or a SIGKILL between truncate and write leaves a zero-byte `.dek` beside the sealed
  store. Next boot, `scd` panics.
- Under the capture scenario `docs/00` §3 addresses, an adversary with filesystem access can truncate the
  file to force the panic.
- **Bounded, and no fail-open**: the box does not serve either way. The defect is that it *crashes* rather
  than *refuses* — an operator sees a Go runtime panic instead of `provision.go:50`'s legible
  "tampered/foreign?" refusal, and `docs/04`'s fail-closed-and-LOUD posture wants the second. Graded MEDIUM
  rather than HIGH for that reason; graded above LOW because the trigger is a plain crash-during-write, not
  an exotic attack.

### Shape of the fix

Property: **the unwrap path refuses every malformed blob — including the empty one — with a catchable error,
and never panics**; and the wrapped-DEK blob is written atomically (temp + `rename`) so a partial write cannot
be mistaken for a real blob. Gateable without hardware: the length guard is pure Go and reds before any C
call. Reviewer decides whether the atomic-write half is the same unit or a separate one.

---

## Cleared this pass (recorded so the next prover does not re-run them blind)

- **C1 — `just tripwire` 24TRIP-P4 mechanism is sound.** The three-state classification works as designed and
  was exercised for real: the screen was **LOCKED** during this pass, and the target correctly printed
  `UNREACHABLE-THIS-ROUND (signed, but the screen is LOCKED — the SEP will not issue a key…)`. Verified by
  hand at the same moment: G-L23a **PASS** (needs no SE), G-L23b/c/d **SKIP** with
  `l23seal: SE unavailable`. The pass-25 fix does what it says.
- **C2 — `seal_ran` is not inflatable by subtests.** I probed the `grep -c -- '--- PASS'` counter for the
  classic vacuity (subtest PASS lines padding the count to ≥4 while fewer top-level tests ran):
  `grep -n "t.Run" gates/L2.3/g_l23_seal_livegate_test.go` → **no subtests**. The counter is honest, and the
  `--- SKIP` branch is checked *before* it, so a partial skip cannot reach the count.
- **C3 — the deterministic zeroize-canary and orphan-sweep lines are really executed.** `justfile:66-69`
  runs `TestG_L23e_ZeroizeCanaryScan|TestG_L23g_OrphanScratchSwept` and folds the rc into `det`. The banner
  claim "moved UP: they are executed every round now" is TRUE, not prose.
- **C4 — the retraction sweep's three REPLACEMENT claims are true.** A claim written in the same commit as a
  retraction is the highest-risk claim in a repo, so I measured all three rather than reading them:
  `bundlepath.go:100` now asserts *"the same argv shape `scripts/run.sh:151` uses to launch scd — `scd
  --run-dir <dir>`"* → `scripts/run.sh:151` is literally
  `"${root}/.run/scd" --run-dir "${root}/.run" …` ✓; `bundlepath.go:61` asserts *"the shell ships
  `ENABLE_APP_SANDBOX = YES`"* → `superConductor.xcodeproj/project.pbxproj:463,496` = `YES` (321,532 = `NO`,
  the non-shell targets) ✓; the `scripts/run.sh` override retraction at `:55` is consistent with
  `grep -rn -- "--run-dir" scripts/` finding no superd launch ✓.
- **C5 — §3 append-only, no-unauthenticated-read, computed-launder, injection-tag, no-fake-controls, and
  record-survives-reopen (unsealed AND sealed)**: all GREEN by execution, `just tripwire` deterministic
  subset, this pass, in the clone. `G-REOPEN-e` reported `green (observed this round)` — hdiutil present.
- **C6 — §3 sandbox-denies-network**: `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement
  ./gates/L1.2/` → **ok**, LIVE, executed this pass.
- **C7 — §3 provenance-never-launders (tier)**: `SC_LOADOUT=provisioning/loadout.json go test -tags 'gate
  livegate' -run 'TestG13e|TestG13b' ./gates/L1.3/` → **ok** (3.4s), LIVE against the resident model,
  executed this pass. (GOTCHA re-confirmed: the clone needs `provisioning/loadout.json` copied in — it is
  uncommitted; without it G13e fails with a *"refuses to invent this"* message that is **not** a tripwire
  regression.)
- **C8 — A03 is at the floor of 13**, unchanged by the three commits and unchanged by my mutations. No new
  dead-wire landed.
- **C9 — the retraction gate's negative controls are real.** `TestGRetA` runs both directions on a
  synthesized tree (flags a dirty unit, passes a clean one, does not flag the declaring change log) before it
  touches the repo. That is the anti-vacuity shape `docs/04` #3 asks for, and it is present.

## Not run this pass, and why (carried with dates, not silently dropped)

- **Seal fail-closed on real SE (G-L23b/c/d)** — **unreachable-this-round**: the console session was locked
  throughout, and the SEP refuses to issue a key while locked. Last genuinely proven **2026-07-26 on the M5**
  (`24L23-UAT`). Note this is the *ephemeral* family — per F1, the *persistent* family's fail-closed
  behaviour has **never** been proven by any gate or script, on any date.
- **Persistent-path wrap/unwrap on hardware** — needs a signed bundle with the embedded provisioning profile
  (`AJSNGY33QQ.com.superconductor.app`); an unbundled binary requesting the access group is an uncatchable
  AMFI SIGKILL. **unreachable-by-prover** in an unattended pass.
- **The Swift/L5 surface** — still zero gate coverage (`24BUNDLE-P3`, still open); not re-probed this pass,
  unchanged since `7e05552`.

## Probe classes run this pass (§2 — the guard on my own blind spot)

1. **Dead-wire / caller-tracing probe** — "which of these two near-identical APIs does production actually
   call?", cross-checked against the A03 ledger as an oracle. (This is what turned F1 from a hunch into a
   measurement, and it is a *new* class this pass: using one gate's output as evidence about another gate's
   coverage.)
2. **Twin-implementation seam probe** — where a function has a near-identical sibling, mutate the sibling.
3. **Mutation-of-the-production-path with a whole-suite verdict diff** — the decisive measurement for F1.
4. **Degenerate-input / input-domain probe** — the empty slice, the zero-byte file (F2).
5. **Non-atomic-write reachability trace** — how does a degenerate file come to exist on a real box?
6. **Counter-vacuity probe on a new harness** — can `grep -c '--- PASS'` be inflated? (C2)
7. **Replacement-claim verification** — measure the sentences a retraction commit *wrote*, not only the ones
   it deleted (C4).
8. **Tripwire re-execution + staleness dating** (C1, C5–C7) and **classification-honesty check** (did the
   locked-screen state report itself correctly?).
9. **Invoker census** — for each harness that exercises the property, who runs it? (`packaging/se-persist-gate`
   → nobody; the hardware script → only 4 of its 6 subcommands.)

**Not run, and I name them so a coverage drop is visible rather than silent:** no §4b full intent pass (ran in
FULL at pass 25 against `18301ea`; this delta is one accepted unit plus two remediations — see the note
below); no cross-language/Swift probe; no red-team grounding or injection probe; no resource/latency probe.

## §4b — not run in full this pass, with the one thing I did check

`PROMPT-PROVE` §4b is explicitly a slower cadence, and it ran in FULL last pass (pass 25, `18301ea`) with
`24INTENT-P1` still open. I did re-read `docs/00` §3 and §6 **from the file** before grading F1, and record
one self-check result: my working summary held *"`-se-custody` is the validated Track B design"* but had
compressed away that `docs/00` §6's 2026-07-27 row makes it the **shipping DEFAULT** that *"delivers §3's
crypto-shred promise"*. That is a mild drift in my own compression, corrected from the file, and it is
load-bearing — it is the difference between F1 being "an optional path is un-gated" and "the path that
carries `docs/00` §3 is un-gated". Recorded per §4b's instruction to check the prover before the units.
