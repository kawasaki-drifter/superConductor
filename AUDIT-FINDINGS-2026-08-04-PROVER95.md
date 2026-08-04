# PROVER PASS 95 — 2026-08-04, HEAD `ffee77fd`

Toolchain: Go 1.26.4 / ollama 0.31.1 / darwin arm64 (M-series). **ALL VERDICTS RUN, NOT READ.**
Worked in a disposable `/tmp/p95` clone; the live tree carries only this file and the `OPEN-FINDINGS.md`
row. Teardown was completed, but **not on the first attempt and not when I first recorded it** — see §4b.

Delta since pass 94 (`80bda2bf`) = 19 commits: the `24SPILL-P22`/`P23` builder fix (`91bf986e`), r61's
review + `gates/hostile-job` acceptance (8 mutants), the `gates/zeroize-staging` 15-mutant rot repair,
`24SPILL-P21` (`65185af5`), and the `staging_shred` prose measurement (`c99fccff`).

---

## §0 — THE PASS-94 COVERAGE REGRESSION IS CLEARED

Pass 94 flagged, on itself, that four of five tripwires had been confirmed only by running the loop's own
gates — the exact evidence this role exists not to accept — and instructed pass 95 to do them FIRST, before
any delta work. **That was this pass's first work.** All five are now independently measured, by my own
probes, against the product's own functions. Detail in §3.

---

## §1 — `24SPILL-P24` (HIGH, tripwire-class) — the seal has the wiped==cold branch the record's recursion was said to terminate at

**WHERE.** `services/knowledge/seal_db.go:733-737` (`OpenSealedDB`'s `errors.Is(err, fs.ErrNotExist)` arm)
× `core/dekblob/dekblob.go:165-187` (`inspectStore`, which adjudicates the *other* diagonal and not this one)
× `cmd/scd/provision.go:61` (the only caller holding the evidence) × `services/knowledge/store.go:219-222`
(the schema comment that names the seal as the terminus) × `cmd/scd/main.go:187` (`attestRecord`, which
then attests the empty result clean).

**THE PROPERTY CLAIMED.** The §3 tripwire, verbatim: *"The seal fails closed. A tampered/**absent** sealed
store refuses, never degrades to open."* And `store.go:219-222`, closing the `24REC-P3` recursion:
*"(A DDL attacker who ALSO drops THIS table returns to cold-shaped — the same recursion the anchor has;
**it terminates only at the seal**, docs/00 §3.)"* The whole append-only argument is discharged onto the
seal by that sentence.

**THE EFFECT MEASURED.** Two independent measurements, composed.

*(a) `OpenSealedDB` over an absent store — a real sealed mission, keyed, 3 authenticated record rows,
sealed to 57372 bytes of ciphertext, then one `unlink`:*

```
SEALED OK: .../mission.sealed (57372 bytes ciphertext), 3 record rows inside
S5 pre-attack:       openErr=<nil> rows=3 verifyErr=<nil>
S5 ATTACK: unlinked .../mission.sealed   (no mission key required)
S5 POST-DELETE:      openErr=<nil> rows=0 verifyErr=<nil>
```

**The box opened, and attested clean, over a mission whose 3-row authenticated record was destroyed by one
unlink.** `VerifyRecord` returns `nil` because the freshly-migrated store is `count==0`, anchor present
(a genesis anchor `InstallAnchorKey` re-mints), keyed marker present — a *genuinely cold appliance* by
every test the record has.

*(b) The adjudicator that holds the evidence, `dekblob.Inspect`, driven as a 2×2 matrix:*

| blob at `<store>.dek` | store at `<store>` | verdict |
|---|---|---|
| present | present | `ALLOWED as Reopen` |
| **present** | **absent** | **`ALLOWED as Reopen`** ⬅ |
| absent | present | `REFUSED` — *"A missing blob beside a live store is evidence of loss, not of newness — it must be exactly as loud as a truncated one"* |
| absent | absent | `ALLOWED as FirstProvision` |

The contract's own sentence convicts the missing corner. **A live blob beside a missing store is evidence
of loss too, and it is silent.** In SE-custody mode — the *strongest* configuration, the genuine
crypto-shred — the wrapped DEK for mission M survives at `<sealedPath>.dek`, unwraps correctly, and the
appliance then seals a fresh empty store back under that same DEK. The box looks provisioned and healthy.

**The composition, both halves measured:** `Inspect` → `Reopen` (no error) → DEK unwraps → `OpenSealedDB`
→ `fs.ErrNotExist` → `os.Remove(workPath)`, **no error** → `Open` migrates an empty schema →
`InstallAnchorKey` mints a fresh genesis + keyed marker → `attestRecord` → clean.

**So the `24REC-P3` recursion does not terminate.** I re-measured its full ladder this pass (§3, R1–R5):
raw DML refused (`1811`); middle-row delete → chain break DETECTED; tail truncation → anchor DETECTED;
`DROP record`+`record_anchor` on a keyed store → keyed-marker DETECTED. Then R5 — dropping all three —
reads `<nil>`, exactly as `store.go:219` acknowledges, on the promise that the seal catches it. **It does
not.** The recursion does not bottom out at the seal; it exits the filesystem one level up, where the
attacker needs no key and no SQL at all — just `unlink`.

**WHY THE GATE AND ITS MUTANT BOTH MISS IT (`docs/06` §0).** `gates/provision-dek/CONTRACT.md`'s §4 table
**quantifies the store axis away on exactly the row in question**:

```
| blob at blobPath           | store at storePath | result                 | gate      |
| present, readable, n > 0   | anything           | (bytes, Reopen, nil)   | G-DEK-d   |
```

Every other row varies the store axis or refuses; this one says **`anything`**. The gate cannot reach the
corner because the frozen contract declares the second axis irrelevant for it, and a mutant is drawn from
the gate's own vocabulary — so `g-dek-b-vanished-blob-mints-a-new-dek` mutates the *other* diagonal, the
one the finding it was written for lived on. This is my own standing law, *vary TWO axes and print the
MATRIX*, defeated by a contract that wrote one axis as a wildcard. `gates/L2.3` cannot see it either: its
seven arms tamper with the artefact's **content**, and content-tampering is precisely the half that works
(S2/S3/S4 below, all refuse). Absence is not a content mutation.

**REACHABILITY / BLAST RADIUS.** The attacker needs **write access to the directory holding the sealed
store, and nothing else** — no mission key, no DEK, no SQL, no decryption. Deletion is not a
confidentiality operation, so the seal's cryptography is not in the threat path at all. Confidentiality
holds throughout (this is *not* a plaintext-disclosure finding). What is destroyed is **integrity and
attestability of the audit trail**, silently: `docs/00` §3 says *"the only wipe is operator-initiated
zeroize behind the confirm boundary. **No automatic trigger**"* — this is a wipe that is neither
operator-initiated nor behind the confirm boundary. And `docs/00` §3's *"the system reports its own truth
— `never-fired` is a runtime state, visible in the product"* becomes false in the direction that matters:
the box reports `never-fired` after having fired N times. On a recovered appliance the operator cannot
distinguish *"this box never ran"* from *"this box ran a mission and someone removed the evidence."*

**THE SHAPE OF THE FIX (a property, for the reviewer to gate — not code).** *Reopen and create must be
different requests, and which one this is must be decided from evidence the tree's writer does not
control.* `OpenSealedDB` currently infers it from the filesystem, which is the attacker-controlled input;
`dekblob.Inspect` already computes the correct answer one call earlier and its verdict is discarded. Two
arms for Dave to choose between, in the order I'd rank them:

- **(a)** Route the decision, not just the DEK: `Inspect`'s `Reopen`/`FirstProvision` becomes an argument
  to `OpenSealedDB`, and `Reopen` + `fs.ErrNotExist` is a **refusal**. This costs nothing new — the
  evidence is already read, already adjudicated, already correct — and it makes `inspectStore`'s existing
  sentence true in both directions. It covers SE-custody mode only.
- **(b)** PBKDF2 mode has no companion artefact and therefore no discriminator at all; closing it there
  needs a mission marker beside the store (the `record_keyed` shape, one layer out). Worth stating
  explicitly whether PBKDF2 is in scope, since today its `-mission-key-file` boot over a deleted store is
  indistinguishable from a first provision by construction.

**Gate property:** seal a keyed mission with N record rows; unlink the sealed store leaving the wrapped-DEK
blob; reopen; assert the open **REFUSES**. Anti-vacuity: a genuine first provision (both absent) must still
succeed, and a legitimate reopen (both present) must still round-trip. Correct `store.go:219-222`'s
"it terminates only at the seal" — either by making it true, or by naming the residue.

---

## §2 — THE DELTA, FALSIFIED (`24SPILL-P22`/`P23` — my own pass-94 findings)

**Both genuinely CLOSED. Measured, not accepted from the commit message.**

I re-ran pass 94's exact payload against HEAD through the real `sandbox.NewRunner()` +
`WithWorkBase(runner, runRoot)`:

```
Run outcome=ok err=<nil>
JOB STDOUT:  LINK ok
             CHMOD000 ok, mode now 0o0
Destroy() err = <nil>
Gone()        = true   err = <nil>
--- survivors --- no plaintext canary survives anywhere under the root
```

**The trigger is still reachable** — `os.link` and `os.chmod(d, 0o000)` are both still ALLOWED by the
profile, so the fix is not "the attack was blocked upstream"; the destroyer now defeats it. Against pass
94's table, every red cell has flipped: `Gone()` was `false` with three plaintext files verbatim, and is
now `true` with none.

`24SPILL-P23`'s class, each litter kind alone in an appliance-owned root — **all five destroyed,
`Gone=true`, `Destroy=nil`, no survivors:** `fifo`, `symlink-out`, `dangling-symlink`, `chmod000-dir`,
`chmod000-file`.

**AND I PROBED THE FIX'S OWN NEW RISK SURFACE**, which is the direction its gate is least likely to look:
the split handed path B two new powers (restore a mode the tree's writer set; prune litter), and path A is
the OPERATOR's tree. If either leaked into path A, the fix would have bought `P22` by re-creating
`24STAGE-P4` from the inside. Same fixture, both paths, printed as a matrix:

| arm | path A (`ShredStagingDir`, operator) | path B (`ShredOwnedRoot`, owned) |
|---|---|---|
| `operator-chmod000-dir` | **REFUSED** (*"cannot be examined"*) | DESTROYED |
| `operator-fifo` | **REFUSED** (*"is a named pipe (fifo)"*) | DESTROYED |
| `operator-symlink-out` | **REFUSED** (*"is a symlink to /private/etc/passwd"*) | DESTROYED |

The asymmetry holds in both directions. **No finding against the fix.**

---

## §3 — TRIPWIRES — ALL FIVE RUN INDEPENDENTLY THIS PASS

| tripwire | this pass | evidence (my probes, not the loop's gates) |
|---|---|---|
| **The sandbox denies network** | ✅ **RUN** | 8 probes, real `sandbox-exec`, all `outcome=ok` so the code genuinely ran: `tcp denied [Errno 1]` · `dns denied [Errno 8]` · `http denied [Errno 1]` · `udp denied [Errno 1]` · `unix denied [Errno 1]` · `read-home denied [Errno 1] '/Users/dave/.zshrc'` · `write-outside denied [Errno 1]` · `fork denied [Errno 1]`; escape file **absent** from the filesystem afterwards. |
| **The record is append-only** | ✅ **RUN, with teeth** | R1 raw DML from a 2nd connection: UPDATE + DELETE both `REFUSED … constraint failed: record is append-only (1811)`. R2 `DROP TRIGGER`×2 + middle DELETE → **DETECTED**: *"chain break at seq 3 — prev_hash mismatch"*. R3 tail truncation → **DETECTED**: *"WIPE/TRUNCATION — anchor attests 4 row(s) but only 3 present"*. R4 `DROP record`+`record_anchor` on a keyed store → **DETECTED** via the keyed marker. R5 drop all three → `<nil>` — acknowledged in `store.go:219`, and **§1 is why that acknowledgement's terminus does not hold**. |
| **No unauthenticated file read on the loopback API** | ✅ **RUN, non-vacuous** | Live `scd` on `127.0.0.1:63623`: **13/14 endpoints `401`** unauthenticated; `/v1/status` is deliberately open (`withWireVersion`) and returns `{"status":"never-fired"}` — no file content. Then the derivation itself, 10 shapes of my own against a real store with a resolvable artefact planted OUTSIDE the root: `../../OUTSIDE`, deep `../` chain, absolute, backslash, URL-encoded, triple-dot, NUL-byte, empty-segment, **and a symlink planted inside the manifests tree pointing out** — **all 9 escapes REFUSED**, control `legit:v1` **RESOLVED** (so not a refuse-everything vacuity), and **no refusal leaked outside content**. |
| **Provenance never launders** | ✅ **RUN, non-vacuous** | Tier half is structurally unreachable: `AttestedTier()` returns the constant `TierUnattested` (my `24LOADOUT-P5`, fixed) — no answer can claim T1 by any path. Class half, 7 shapes through real `AssembleAnswer`: uncited-measured, dangling citation, **empty citation** (`24GROUND-P1`), whitespace citation → **all downgrade to `ungrounded`, citations dropped**; control cited-measured **stays `measured`**; the label form the product itself renders (`[chunk-1]`, `24GROUND-P2`) **resolves**. |
| **The seal fails closed** | ⚠️ **RUN — content half PROVEN, absence half FALSIFIED** | S1 control: legitimate reopen round-trips 3 rows. S2 one-byte ciphertext flip → **REFUSED** (`cipher: message authentication failed`). S3 truncation → **REFUSED**. S4 wrong key → **REFUSED**. Plaintext does not survive `Seal`. **S5 absence → OPENED CLEAN — §1.** |

**On staleness:** the seal tripwire had been marked *unreachable-by-prover / NEVER genuinely proven* for
the first ~11 passes while `L2.3` was unbuilt, and was loop-gate-evidence-only at pass 94. This is the
first pass to drive its crypto directly. The content half is genuinely strong. **The half that had never
been probed is the half that broke** — which is the ordinary shape of this project's findings, and an
argument for §3's staleness rule rather than an accident.

---

## §4 — PROBE CLASSES RUN (9; two new)

1. **Fail-closed under artefact absence** (NEW this pass) — not tamper, not truncation, not wrong key:
   *removal*. Every `L2.3` arm mutates content; absence is a different axis and it was unoccupied.
2. **The 2×2 (or n×m) state matrix over an adjudicator whose contract writes one axis as `anything`**
   (NEW) — reading a frozen contract table for a *wildcard cell* as the place a gate structurally cannot
   reach. This is the generalisation of my standing "vary TWO axes" law: the law fails silently when the
   contract has already collapsed an axis.
3. **Re-running my own prior pass's exact payload against the fix** — `24SPILL-P22`/`P23`, closed.
4. **Probing a fix's own new powers in the direction it was NOT written for** — path A retaining its
   refusals after path B gained mode-restore and litter-prune.
5. **Composition/seam probing** — `dekblob.Inspect` → `OpenSealedDB`: two functions each defensible alone,
   the defect living in what the first computes and the second never receives.
6. **Dead-wire census on a conditional control** — is the anchor MAC key actually installed on the served
   path? (`InstallAnchorKey` at `provision.go:266`, `VerifyRecord` at `main.go:187` — **both genuinely
   wired**; `24REC-P5` holds. Cleared, not a finding.)
7. **Escape-shape matrix against a request→resource derivation**, incl. symlink-in-root (kernel-level
   no-follow, not name-checking).
8. **Launder-class matrix through the real assembly function**, with an anti-vacuity control.
9. **Enforcement-not-profile-text sandbox probing** on real hardware.

**Self-guard note, recorded per §2 because it nearly cost the pass:** my first sandbox run returned
`outcome=` empty with `err=… Limits has a zero/negative field … refusing`, and my escape-file assertion
passed **vacuously** — a green verdict that never ran, the ninth route to one on top of the eight already
in `operational-gotchas`. I caught it because the outcome field was empty, not because the assertion
failed. The re-run with real limits is what §3 records. Separately, my first `label-form-citation` fixture
was malformed (I appended the chunk text to the label); corrected against `CiteLabel`'s actual definition
before recording — the product was right and my fixture was wrong.

---

## §4b — GATE BASELINE, AND ONE RED THAT WAS MINE

Serial `-p 1` sweep of the whole tree in the clean clone: **64 `ok`, 2 `FAIL`.**

- `gates/antipattern` — **A03 = 14**, the expected committed deliberate red (b62's baseline). Unchanged.
- `gates/zeroize-staging` — `G-STG-w` **FAILED**, and **it was my own doing, not a regression.** The
  failure is a *fixture* failure, not an assertion failure:
  *"no attempt of 150 was ADMITTED — every call refused at the directory check and the destroying open
  was never reached … A run in which the destruction never ran cannot certify how it resolves."*
  `G-STG-w` is a TOCTOU race-window gate that must win a 1-in-150 race; it starved under the load of my
  own concurrent probe work and the sweep itself. **Re-run on a quiet box: 3/3 `ok` (1.729s / 1.725s /
  1.635s), and the full unit `ok 38.469s`.**

  **Recorded because the failure mode is worth knowing, and because the gate deserves credit:** it
  refused to certify rather than passing vacuously over a race it never won. That is the anti-vacuity
  discipline working — the opposite of the eight (now nine) routes to a green verdict that never ran.
  ⚠️ **Operational note for the next sweep: `G-STG-w` can go red purely from box load. Verify a
  `zeroize-staging` red by re-running that unit alone before treating it as a regression.**

**AND MY OWN TEARDOWN CLAIM WAS FALSE ONCE, WHICH IS THE THIRD INSTANCE OF THIS PASS'S OWN THEME.**
I killed the probe `scd` with `pkill -f "p95/scd"` and recorded the box clean. **The pattern never
matched** — the process command line is `./scd -run-dir /tmp/p95run`, not `p95/scd` — so the probe server
kept listening on loopback for ~17 further minutes while my notes said it was down. Separately, four
`pgrep -f "go test -tags gate"` pollers **matched their own command lines** and reported STILL RUNNING
against a finished sweep. Both verified and killed (`pgrep -fl "scd -run-dir"` → gone; `/tmp/p95run`
absent). Neither affects a measurement in this file — the gate numbers came from the output file, not the
pollers — but it is the same defect as the vacuous sandbox probe and as `G-STG-w`'s starvation: **a check
whose pattern never matched the thing it claimed to check.** Three of them in one pass, all mine. That is
the honest rate, and it is why §2 makes me log it rather than quietly fix it.

I also left one artefact behind and cleaned it up: `TestP95_PathA`'s mode-0 fixture defeated Go's own
`TempDir` cleanup (`openfdat … permission denied`), leaving a directory under `/var/folders/…`. Removed.
That is the same lesson as the fixture above, pointed at me: a mode-0 directory outlives the thing that
made it.

---

## §5 — CLEARED BY EXECUTION (recorded so the next pass does not re-run them blind)

- **C1** — `24SPILL-P22` chmod-blinded census: **closed**, trigger still reachable, destroyer now wins.
- **C2** — `24SPILL-P23` litter class, all 5 kinds alone: **closed**.
- **C3** — path A/path B asymmetry after the split: **sound in both directions**, no `24STAGE-P4` leak.
- **C4** — anchor MAC key and `VerifyRecord` are **wired on the shipping path** (not a dead wire).
- **C5** — record chain detection ladder R1–R4: all four tamper classes **detected**.
- **C6** — 9 traversal escape shapes + symlink-in-root: **all refused**, control resolves, no content oracle.
- **C7** — launder class matrix, 7 shapes: **all correct**, control preserved.
- **C8** — sandbox: network, home read, outside write, fork — **all denied by enforcement**.
- **C9** — seal content tamper (byte-flip / truncation / wrong key): **all refuse**; plaintext does not
  survive `Seal`.
- **C10** — `24REC-P3` drop-all-three returns cold-shaped **as its schema comment says it does** — that
  acknowledgement is honest and is *not* itself the finding; §1 is about the terminus it defers to.

---

## §6 — §4b INTENT (short form; full pass not due)

Re-read `docs/00` §3 **from the file**, not from memory. My compressed summary and the file **agree** — no
prover self-drift to report this pass. The `24SPILL-P22`/`P23` fix traces directly to §3's *"one zeroize
renders the whole workspace unrecoverable"* and to §5's *no terminal, ever* (a permanent zeroize denial
would need one) — a correction **toward** intent, not drift. §1 is a defect against §3's stated capture
posture, not a drift candidate. **No OPERATOR-lane intent question this pass.**

---

## §7 — STATUS

`24SPILL-P24` is **NEW**, HIGH, **REVIEWER lane**, `Status` = Dave's. `24SPILL-P22`/`P23` are measured
**discharged** (Dave flips `Status`). No other new OPEN finding from the classes run this pass — stated as
a claim about *these probes*, not about the code.
