# PROVER PASS 96 — out-of-loop falsifier

**HEAD audited:** `2c917f7b` (product measurements taken at `fc3b4842`; see the operator note on HEAD below).
**Delta since pass 95 (`2804337b`):** r62's gate work (`gates/seal-absence`, `G-DEK-i`, `REVIEW-r62`) and the
builder's fix of `24SPILL-P24` (`63f3a6f4` → `fc3b4842`), plus one committed temp mutant (`2c917f7b`).
**Toolchain:** go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, real `sandbox-exec`, real `hdiutil` RAM
scratch. Throwaway clone `/tmp/p96`, torn down. **ALL VERDICTS RUN, NOT READ.**

**2 FINDINGS: `24SPILL-P25` (HIGH, tripwire-class), `24SPILL-P26` (MED).**

⭐ **THE LAW: A DISCHARGE CORRECTED IS STILL A DISCHARGE.** Pass 95 filed `24SPILL-P24` because one sentence
in `store.go` discharged the record's whole DDL recursion onto a branch that did not hold it — *"it
terminates only at the seal, `docs/00` §3"*. The builder deleted that sentence and replaced it with a longer,
better-argued one that **discharges the same recursion onto the same branch**, and this pass measured the
replacement false in two processes with stock `/usr/bin/sqlite3`. The correction was made *at* the sentence.
Nobody went and asked the seal.

---

## §1 `24SPILL-P25` (HIGH, tripwire-class) — THE SEAL IS AN ENCODER, NOT A CHECKPOINT

**Where.** `services/knowledge/store.go:225-236` (the comment added **this round**),
`services/knowledge/seal_db.go:764-812` (`Seal`), against `docs/00` §3 and the record-append-only tripwire.

**The property claimed** — written into `store.go` by this round's fix, verbatim:

> INSIDE THE STORE, the ladder does terminate at the seal. A DDL attacker is writing to the working DB,
> which exists only on the RAM scratch of a running mission; at rest there is one ciphertext file and every
> content tamper of it refuses (gates/L2.3's seven arms, re-proved by the same prover pass).

And `24REC-P1`'s closure note (2026-07-26), which this inherits from:
*"The prover's silent-wipe hole is closed: a tampered trail no longer verifies clean."*

**The effect measured.** Two processes. The mission holder opens a keyed mission through the real path
(`knowledge.OpenSealed` → `InstallAnchorKey` → `Append` ×3) and waits. A **separate OS process** — stock
`/usr/bin/sqlite3` 3.51.0, no Go, no mission key, no DEK, no decryption — opens the working DB on the live
RAM scratch and drops the three record tables, recreating the schema empty. The holder then seals
**normally** (`Close()`) and reopens **normally**, exactly as `cmd/scd` does on every boot:

```
PRE-ATTACK : rows=3 verifyErr=<nil>
work db    : /Volumes/sc-extattack-b60df129/work.db  mode=-rw-r--r--  scratch-dir-mode=drwxrwxr-x (dave:staff)
ATTACK     : record/record_anchor/record_keyed dropped and recreated EMPTY  (attacker exit=0)
SEALED     : 57372 bytes ciphertext; commitment present=true
POST-BOOT  : openErr=<nil> rows=0 queryErr=<nil> verifyErr=<nil>
>>> DEGRADED TO OPEN over an INTACT sealed store and a VALID commitment.
```

`rows=0 verifyErr=<nil>` — **byte-for-byte `24SPILL-P24`'s own signature**, and 57372 B, the same ciphertext
size pass 95 measured and `G-ABS-a` reproduces. The difference is that this time **nothing was removed**: the
sealed store is present, intact, and decrypts; the new mission commitment is present and valid. The whole of
r62's and the builder's round is in place and is simply walked past.

**Why the seal cannot be the terminus.** `Seal()` is `os.WriteFile(sealedPath, Encrypt(key, plaintext))`. It
**encrypts whatever is on the scratch**; it does not verify it. So the attacker's post-attack state is
authentically sealed under the real mission key and reads as authentic forever after. The claim's second
clause — *"at rest there is one ciphertext file and every content tamper of it refuses"* — is TRUE (I
re-proved it, §3 T1) and **irrelevant**: the attacker never touches the ciphertext. They tamper before it
exists. `gates/L2.3`'s seven arms and `G-ABS-a` are all **read-side**; this is the **write side**, and
nothing in the tree drives it.

**Reachability.** The working DB is `-rw-r--r-- dave:staff` on a `drwxrwxr-x dave:staff` scratch mount — so
the attacker is any process running as the mission user, and the containing directory is group-writable by
`staff` (on macOS, effectively every local account). This is not a new attacker: `store.go:180-187`'s own
comment already names it — *"a fabricated row needs no DDL at all, only a second connection to this file"*.
It is **not** the sandboxed compute job (§3 T2 measured `WRITE=DENIED` outside the job scratch). Blast
radius: the entire authenticated audit trail of a live mission, destroyed silently, with the box afterwards
reporting `never-fired` having fired — `docs/00` §2's *"the system reports its own truth"* false in the one
direction that matters, and §3's *"the only wipe is operator-initiated zeroize behind the confirm boundary"*
breached by a wipe that is neither.

**Bounded — what the same attacker CANNOT do (measured, so the next prover does not re-run it).** Silent
**destruction** yes; silent **forgery** no. The same two-process attack with an inserted forged row:

```
POST-BOOT  : rows=1 verifyErr=record verify: row 1 hash mismatch — its contents were edited
                        (stored "deadbeef", recomputed "534e0474af65")
  SERVED ROW: id=FORGED-BY-ATTACKER tier=T1
```

The chain catches the addition. The asymmetry is the finding's exact shape: **the empty state is the one
that verifies clean**, because a recreated-empty schema plus a re-minted genesis anchor is
indistinguishable from a cold appliance — which is `24REC-P3`'s recursion, run one rung further than
`record_keyed` reaches. (Note the forged row is still *served* by `Query` while `VerifyRecord` flags it;
that Query/Verify split is prior art in the `24REC` arc and is not filed here.)

**Why the gate and its mutant both miss it (`docs/06` §0).** Every arm that touches the seal — `gates/L2.3`
×7, `G-ABS-a`, `G-ABS-d`, `gates/rest-plaintext` — authors its fixture, lets **the product** seal it from a
clean scratch, and then attacks the artefact. The axis nobody varies is **who wrote the plaintext the seal
consumed**. A mutant cannot express it either: there is no line to mutate, because the defect is the
*absence* of a check between the working DB and the ciphertext, and `Seal`'s every existing statement is
individually correct. This is the same structural blindness as `24SPILL-P22` (*"no arm varies the writer's
privileges"*) relocated from the job workspace to the mission scratch.

**Relationship to prior rows — this is not a re-file.** `24REC-P1` (CLOSED 2026-07-26) measured this class on
the **unsealed** store and its closure explicitly named the then-unbuilt L2.3 seal as *"the at-rest
backstop"*. L2.3 is now built; this pass drove the sealed, keyed, at-rest path end to end and **the backstop
does not exist in the direction it was claimed**. `24REC-P3`'s `record_keyed` marker closes drop-**both**;
drop-**all-three** returns to cold-shaped, which `store.go` acknowledges in the same paragraph and then
discharges onto the seal.

**The shape of the fix (a property, not code).** *A sealed store must carry, from outside the DB the seal
consumed, positive evidence of how far the record had got when it was sealed — so that a reopen can tell
"this mission wrote N rows" from "this mission wrote none", without asking the tables an attacker with a
second connection can recreate.* The mission commitment this round introduced is already the right kind of
artefact in the right place (sealed under the mission key, beside the store, republished at every `Seal`)
and it currently carries **one bit**; the property above needs it to carry the record's high-water mark.
Where the evidence is captured matters more than what it is: it must be read from the store's own
authenticated state *inside* the same `Seal` that writes the ciphertext, so a scratch-writer cannot make
the two disagree. Whether that is the right shape is the reviewer's call, not mine — what this pass
establishes is that **the terminus is not the seal, and saying so a second time did not make it one.**

---

## §2 `24SPILL-P26` (MED) — THE COMMITMENT'S OTHER REFUSALS NAME NO WAY OUT, AND ONE `create` IS NOW A PERMANENT BRICK

**Where.** `services/knowledge/seal_commitment.go:139-176` (`missionWasSealedHere`'s three non-absence error
returns), against `gates/seal-absence/CONTRACT.md` §6 and `docs/00` §5 (*"no terminal, ever"*).

**The property claimed.** CONTRACT §6: *"The builder's REPORT must name the route by which an operator
recovers a box in boot-3's state … not answering it is how a fail-closed becomes a brick."* The builder
discharged this beautifully for **one** of the two refusal branches: `absentStoreRefusal` ends with
`RECOVERY: … to start a NEW mission at this path, remove "<path>.mission" as well`. **I verified that route
works** (§3, boot 4 — the box came up and served). The other branch — commitment **present but not this
mission's** — has three error returns and **none of them names a route**.

**The effect measured, with the real `cmd/scd` binary, PBKDF2 custody, one run dir.** Four planted objects,
each a **single `create` by any writer of the run dir** — the exact attacker `CONTRACT.md` §1 declares
(*"write access to the directory holding the sealed store and nothing else"*) — on a **virgin** box that has
never sealed anything:

| planted at `store.db.mission` | boot result |
|---|---|
| 96 random bytes | `DID NOT SERVE (exit=1)` — *"does not open under this mission's key … tampered with"* |
| a 0-byte file | `DID NOT SERVE (exit=1)` — *"ciphertext too short"* |
| a directory | `DID NOT SERVE (exit=1)` — *"could not be read through"* |
| a dangling symlink | `DID NOT SERVE (exit=1)` — *"could not be read through"* |

**And the differential is decisive.** The same planted state, same run dir, against the binary built at
`2804337b` (pass 95's HEAD, pre-fix):

```
[E1] SERVED addr=http://127.0.0.1:65414 ; exit after SIGTERM = 0
```

**Pre-fix the box booted; post-fix it never boots again, and never will.** This is a *new attacker
capability*, and it is bought with a **create**, not the **delete** that `CONTRACT.md` §5 disclosed. §5's
residual — *"an attacker who can delete the store can generally delete a companion beside it"* — is about
the recursion going one level DOWN. This goes the other way: an adversary who can only *add* a name now has
a permanent denial of first provision where they previously had nothing.

**Two legitimate operator flows land in the same un-actionable refusal** (both measured with the real
binary):

- **Re-missioning a run dir.** `-mission-id mission-bravo` over a dir sealed as `mission-alpha` refuses while
  `store.db` is present (*"cannot decrypt sealed store"* — pre-existing and correct), so removing `store.db`
  **is** the established route. Do that, and the stale commitment refuses the new mission as *"tampered
  with"*.
- **Operator key rotation.** Same mission ID, new `-mission-key-file`, `store.db` removed: identical refusal.

**I am not saying the refusal is wrong.** Fail-closed over a path that may hold a sealed mission is right,
and the contract chose it deliberately. The defect is that **the branch a create-only adversary and two
routine operator acts all land on is the branch with no recovery sentence**, while the branch that has one
is reachable only by the rarer attack the unit was written for. On an appliance `docs/00` §5 gives no
terminal, a fail-closed boot whose message names the offending path but not the act is one inference away
from a hardware-service event.

**Why the gates miss it.** `G-ABS-c` ("a genuine first provision still works") uses a **clean** virgin path —
the gate authors the fixture and plants nothing. `G-ABS-a`/`-d` drive **deletion**, the axis the finding
named. The commitment's own presence axis takes only two values anywhere in `gates/`: *absent* and *validly
published by this mission*. The third value — **present, foreign** — appears only in
`services/knowledge/seal_commitment_test.go`'s `TestCommitmentFromAnotherMissionRefuses`, which asserts
refusal (correctly) and nothing about recoverability. That is `24SPILL-P24`'s own law one artefact over: the
value nobody drives is the value nobody looked at.

**The shape of the fix.** *Every refusal on the boot path must name the operator act that clears it, not
only the artefact that caused it* — CONTRACT §6's obligation applied to all three of
`missionWasSealedHere`'s returns, not one of `OpenSealedDB`'s two branches. Separately, and for the
reviewer to weigh: *a commitment that does not open under this mission's key on a path where **no sealed
store exists and none ever did** is evidence about a different mission, not about this one* — whether that
should refuse or should be reported-and-replaced is a real design question this pass does not answer.

---

## §3 THE TRIPWIRES — ALL FIVE RUN THIS PASS. ONE IS DEFEATED.

| # | tripwire | verdict |
|---|---|---|
| 1 | **The seal fails closed** | ✅ **GREEN, independently, at the boot level with the real binary.** Byte-flip at offset 30000 of a 57372 B store → `cipher: message authentication failed`, exit 1. Truncate to 100 B → same. Wrong key → same. Absent + commitment → refuses (§2). |
| 2 | **The sandbox denies network** | ✅ **GREEN, by enforcement, real `sandbox-exec`.** Real `Limits{Wall:30s, MaxRSSKB:256MiB, MaxOutput:64KiB}` — `outcome=ok` on every case, so **not the vacuous pass pass 95 recorded**. `TCP=DENIED` · `DNS=DENIED` · `UDP=DENIED` · `HTTP=DENIED` · `HOME=DENIED` (`~/.ssh`) · `WRITE=DENIED` (`/tmp`), escape file absent from the host filesystem. |
| 3 | **Provenance never launders** | ⚠️ **Gate-confirmed only this pass** — `gates/artefact-attestation ok 2.646s`, `gates/artefact-binding ok 2.927s`. Last independently falsified pass 91; independently re-run pass 95. Deferred here to spend the budget on the delta and on §1. Reachable, not unreachable. |
| 4 | **The record is append-only** | 🚨 **DEFEATED — see `24SPILL-P25`.** `gates/record-wiring` is **GREEN** and the property is **false**: `rows=0 verifyErr=<nil>` over an intact sealed store. Independently measured, two processes, stock `sqlite3`. |
| 5 | **No unauthenticated file read on loopback** | ✅ **GREEN, independently, against a live box.** Unauth: `/v1/ask` 401, `/v1/report` 401, `/v1/transparency` 401, `/v1/compute` 401, `/v1/operator/zeroize` 401, `/v1/status` 200 (by design). Traversal via `tag=` **with** a valid token — `../../../../etc/passwd`, percent-encoded, absolute, and `....//` — all `404`, 19 bytes, zero `root:` lines. |

**GATE BASELINE (serial `-p 1`, ONE invocation, clean clone, no concurrent probe work — `H-b60-12`):**
**65 `ok` / 2 `FAIL`.**
- `gates/antipattern` A03 = **14, unmoved** — the expected committed red.
- `gates/D0` — **RED at `2c917f7b`, GREEN at `fc3b4842` (`ok 297.085s`), measured both ways.** The red is
  entirely the committed temp mutant at HEAD (`g02h-code-half-ignores-untracked.sh`), which reds the arm it
  targets. **Not a regression.** See the operator note.
- `gates/seal-absence` **`ok 21.557s`** and `gates/provision-dek` **`ok 0.425s`** — r62's new arms pass over
  the builder's fix, and §1/§2 are both outside what they observe.

---

## §4 CLEARED — probes that failed to break something, recorded so the next prover does not re-run them blind

- **C1 — the enumeration's class.** `dekblob.State` gained a third member; a fix at one site is a hypothesis
  about a class. Census of every non-test consumer of `dekblob.{Reopen,FirstProvision,Inspect,State}`:
  **exactly one** (`cmd/scd/provision.go:62,92`), and it handles all three. The class is closed. **CLEAR.**
- **C2 — the named recovery route actually works.** `absentStoreRefusal` tells the operator to remove the
  commitment. Removed it; boot 4 **served**, sealed, and republished. A refusal that names a route nobody
  tested would be this project's own shape. **CLEAR.**
- **C3 — the anti-vacuity controls at the delivery surface.** Boot 1 (fresh) served and left 57372 B of
  `store.db` + 96 B of `store.db.mission` (both `0600`); boot 2 (untouched) served. Everything in §2 rests on
  these. **CLEAR.**
- **C4 — brick-after-zeroize.** My strongest first hypothesis: zeroize removes the store, the commitment
  survives under a destroyed key, next boot refuses forever. **REFUTED by reading the type** —
  `SealedStore.Zeroize` crypto-shreds the DEK and scrubs the working plaintext; **nothing on disk changes**,
  so the sealed store stays present and the new branch is never reached. Do not re-run.
- **C5 — silent forgery.** Bounded in §1: the chain catches an inserted row. Destruction is silent; addition
  is not.
- **C6 — the commitment's own write path.** Temp-then-rename in the same directory, `0600`, `Sync` before
  rename, dir `Sync` after, `defer os.Remove(tmp)` on every path including the successful one. Absence
  decided by `Lstat`, never by reading through (so a dangling symlink is not an absence — I planted one and
  it refused). No torn or leftover artefact found. **CLEAR.**
- **C7 — `Seal`'s new joined error.** `errors.Join(serr, cerr)` with the ciphertext written **before** the
  commitment and the plaintext shredded regardless: a commitment that fails to publish does not cost the
  mission its data, and the next boot fails closed and loud. **CLEAR.**

---

## §5 PROBE CLASSES RUN THIS PASS (8, one new)

1. ⭐ **FALSIFY THE REPLACEMENT SENTENCE, NOT ONLY THE ORIGINAL ONE (new — produced `24SPILL-P25`).** When a
   round's fix *rewrites* a claim the previous pass convicted, the new sentence inherits the old one's
   presumption of innocence and nothing re-examines it. Read the replacement as if it had always been there.
   The tell here: the correction was longer, better argued, and cited more gates than the sentence it
   replaced — and it discharged the same recursion onto the same branch.
2. **Test the property a COMMENT asserts** (the project's own law; §1 is a comment written this round).
3. **Differential boot** — the same planted state against the pre-fix and post-fix binaries, which is what
   turns "this refuses" into "this is a *new* capability" (§2).
4. **Falsify the FIX before filing anything** — C1–C7 ran first; two of them (C2, C4) killed hypotheses.
5. **Attack the WRITE side of an artefact whose gates all attack the READ side** (§1).
6. **Vary the axis the fixture's author controls** — every seal gate lets the product write the plaintext; I
   let someone else (§1). Same shape as `24SPILL-P22`, relocated.
7. **A fix at one site is a hypothesis about a CLASS** (C1).
8. **Widen the object vocabulary at a path a guard consults** — file, empty file, directory, dangling
   symlink, all four planted at the same name (§2).

**Findings rate did not fall:** 2 findings (1 HIGH tripwire-class), 1 new class, 7 cleared, over a 6-commit
delta.

**§4b coverage.** The full intent pass was **not** run (slower cadence; pass 95 ran its self-check, pass 80
ran the full pass). **Its self-check WAS run:** `docs/00` §3 and §5 re-read **from the file** before grading
anything. My compressed summary and the file **agreed** — no prover self-drift to report. Both findings are
defects against `docs/00` §3, not drift; the round they audit is a correction *toward* intent and its change
logs read that way. No OPERATOR-lane intent question this pass.

---

## §6 OPERATOR NOTES (not lanes, not findings)

1. 🚨 **HEAD `2c917f7b` is a mid-mutant-measurement state, not an acceptance point.** The commit is a
   temp mutant (`g02h-code-half-ignores-untracked.sh`) applied to `scripts/check-gates-protected.sh` and
   left committed. It reds `gates/D0` (both `G02h` and `G03c`). Measured both ways: **RED at `2c917f7b`,
   `ok 297.085s` at `fc3b4842`.** All product measurements in this file were taken at `fc3b4842`. Anyone
   running a sweep at HEAD will read that red as a regression.
2. ⚠️ **`REPORT-24SPILL-P24-builder.md` does not exist**, though `core/dekblob/dekblob.go` cites it by name
   for the `H-b63-3` design decision. Together with (1) this reads as a builder round still in flight, so
   `CONTRACT.md` §6's obligation on the REPORT is **not yet due** — I have not filed it. `24SPILL-P26` is
   about the *code's* refusal messages, which are frozen in the product, not about the missing report.
3. ⚠️ **Re-confirmed hazard (`H-r59`): `gates/D0` aborts on a STAGED-but-uncommitted file.** My first attempt
   to measure (1) used `git revert --no-commit` and the unit aborted with *"THE WORKING TREE WAS NOT
   RESTORED … it is lost source in your checkout"*. `git reset --hard HEAD~1` is the way. The unit's refusal
   was correct and legible — recorded as anti-vacuity working, not as a problem.
4. **Observation, not filed:** the mission RAM scratch is `drwxrwxr-x dave:staff` and `work.db` is
   `-rw-r--r--`. That is the reachability parameter for `24SPILL-P25` and is stated there; whether the modes
   themselves should be tightened is an operator call.

**Teardown:** `/tmp/p96`, `/tmp/p96pre`, all probe binaries, all probe run dirs and every `sc-*` scratch
volume destroyed; no probe-spawned process outlived the pass; the operator's `~` was never written; the live
tree was touched only to append this file, `OPEN-FINDINGS.md` and `AUDIT-LOG.md`.
