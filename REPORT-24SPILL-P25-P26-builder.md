# REPORT — `24SPILL-P25` (`gates/seal-checkpoint`) + `24SPILL-P26` (`G-ABS-e`)

**Round:** builder pass gated by `REVIEW-r63-accept-seal-absence-gate-24SPILL-P25-P26.md` §6, from
`41279387`. **Nothing under `gates/` was written, edited or moved.**

---

## 1. THE STATE

| unit | at `41279387` | now |
|---|---|---|
| `gates/seal-checkpoint` | `G-CHK-a` **RED** (`rows=0 verifyErr=<nil>`, 57372 B), `-b`/`-c`/`-d` green | **4/4 green** |
| `gates/seal-absence` | `G-ABS-e` **RED**, `G-ABS-a`…`-d` green | **5/5 green** |
| tree-wide, one serial `-p 1` invocation | 65 ok / 3 FAIL | **67 ok / 1 FAIL** |
| mutant rot, tree-wide `--verify-applies`, clean `/tmp` clone, one unit per invocation | 0 | **0** |

The single remaining FAIL is `gates/antipattern` — **A03 LEDGER SIZE: 14, unmoved**, the committed
deliberate red.

```
$ go test -tags gate -p 1 -count=1 -timeout 120m ./gates/...        # 68 units, ONE invocation (H-b60-12)
ok    superconductor/gates/seal-checkpoint   18.448s
ok    superconductor/gates/seal-absence      39.565s
ok    superconductor/gates/D0               297.085s
ok    superconductor/gates/record-wiring     22.636s
ok    superconductor/gates/provision-dek      0.300s
FAIL  superconductor/gates/antipattern        0.437s   A03 LEDGER SIZE: 14
   ok=67  FAIL=1  (68 units)
```

`gates/record-wiring` is green beside a green `gates/seal-checkpoint`. **Stated exactly:** the record-append-only
tripwire was filed DEFEATED because a destruction on the scratch was sealed and reopened SILENTLY. It is no
longer silent — the box refuses and says what was lost. The destruction itself is still not PREVENTED, and
prevention at the storage layer is impossible by `record_chain.go`'s own opening paragraph; detection is the
design, and what `24SPILL-P25` measured was that the detection had a hole one layer in.

## 2. `24SPILL-P25` — WHAT WAS BUILT, AND THE ONE DECISION THAT DECIDES EVERYTHING

### 2.1 THE NAIVE READING OF `CONTRACT.md` §3.3 IS A NO-OP, AND IT IS MEASURED

§3.3 asks for the checkpoint to be *"captured inside the same `Seal` that writes the ciphertext"*. **Taken
literally that is a one-line fix that changes nothing**, and it is what a reader of the contract reaches for
first. `Seal` runs after `Store.Close()`; the only thing it can read at that moment is `work.db` — **the
file the attacker just rewrote**. A count taken from it records `0` over a dropped record, agrees with the
`0` the reopen finds, and greens the gate.

⭐ **A CHECKPOINT DERIVED FROM THE ATTACKER'S OWN ARTEFACT IS NOT A CHECKPOINT.**

I did not reason this, I built it and ran it (scratch patch, reverted, not committed):

```
$ # the naive form: capture the record's extent from the WORKING DB before the seal
--- FAIL: TestGChkA_ASealOverADroppedRecordDoesNotReopenClean (4.37s)
    SETUP: the mission sealed NORMALLY over the attacked scratch — 57409 bytes of ciphertext
    G-CHK-a FAILED (24SPILL-P25): ... openErr=<nil> rows=0 verifyErr=<nil>
```

§3.3's load-bearing clause is its second one — *"from the store's own authenticated state, so that a
scratch-writer cannot make the two disagree"*. On this box the only state a scratch writer cannot reach is
**this process's memory**.

### 2.2 THE MECHANISM

- **`Store.mark` (`store.go`)** — a `(count, tail)` high-water mark, guarded by `appendMu` beside
  `attested`, advanced **only** by a committed `Append` and **only** from `nextSeq`/`rowHash`: the values
  that transaction DERIVED from the anchor's attested pre-state and then signed. Never a second look at the
  table. That is `24REC-P6`'s own rule — *the count that gets signed must be derived from the count that was
  CHECKED* — applied one artefact along, and it is what makes the mark say what the record REACHED rather
  than what the table currently SAYS.
- **`Seal` (`seal_db.go`)** frames the mark ahead of the DB image and encrypts both together.
- **`OpenSealedDB`** splits the header off at the decrypt and writes only the DB image to the working path.
- **`checkSealedRecord` (`sealed_open.go`)** compares the attested mark against `recordExtent` — the
  record's own answer — and refuses on any disagreement. It runs **before `InstallAnchorKey`**, which is
  the call that mints a fresh genesis anchor and `record_keyed` marker on an empty store: i.e. the call
  that LAUNDERS a destroyed record into a genuinely-cold appliance (`24REC-P3`). Asking afterwards would be
  asking after the evidence had been rewritten.
- The mark a mission continues from is the **CHECKED** value, so the chain of custody across seal cycles is
  unbroken and every link was compared.

### 2.3 WHERE THE EVIDENCE LIVES — A HEADER INSIDE THE CIPHERTEXT, NOT A FILE BESIDE IT

`CONTRACT.md` §3.2 blesses either and says the reviewer does not choose. Three reasons, none of them taste:

1. **It cannot be deleted.** The `.mission` commitment's own disclosed residual (`H-r62-2`) is that a writer
   who can delete the store can delete a companion beside it. A checkpoint in a companion inherits that
   residual and is **strictly worse off than the commitment is**: the commitment's residual costs the
   attacker a second delete to reach a state that is at least honestly cold, whereas here the sealed store
   is still PRESENT and opens fine — so one `rm` of the companion bypasses the whole fix. Under the GCM tag,
   altering it is a content tamper, and `gates/L2.3`'s seven arms already refuse every one of those.
2. **It adds no artefact to the run directory.** `24SPILL-P26` — the other row of this round — is a boot
   brick bought by ONE `create` at a name the boot path consults, and `G-ABS-e` plants junk on every name it
   finds there. A new sidecar would be a new brick surface, bought in the same commit as the fix for the last
   one. (Measured: `G-ABS-e`'s discovered artefact list is unchanged — `[address pids store.db.mission
   token]`.)
3. `docs/01` §7 — at rest the store is ONE FILE. A second one was a cost already paid once.

### 2.4 `CONTRACT.md` §6 OBLIGATION 1 — WHAT THE BOX DOES WHEN THE CHECK FAILS AT BOOT

**IT REFUSES.** P1 permits either that or a store whose record reports the loss. Two reasons:

- `docs/00` §3: *"a tampered or ABSENT sealed store refuses, never degrades to open"* — a record destroyed
  under the seal is the tampered case, one layer in.
- **The delivery.** A refusal from `OpenSealed` returns through `provisionSealedStore`'s fail-closed path and
  stops the boot serving, which `G-ABS-d` drives end to end against the shipped binary. The other branch
  would have to be PUBLISHED by `recordFault`, the two audit surfaces and the three verbs — and `H-r63-1`
  records that **nothing in this exam covers that publication**, because the loop has no engine to get a
  record row into a boot-level fixture. ⭐ *A verdict computed is not a verdict published*; choosing the
  branch whose delivery is already gated is choosing the one this exam can hold. **Its residual is `H-1`
  below: no arm drives a boot at which THIS refusal fires.**

### 2.5 `CONTRACT.md` §6 OBLIGATION 2 — THE OPERATOR ACT, CARRIED OUT AND MEASURED

`recordLossRefusal` names it: **remove the sealed store AND remove `<store>.mission`** — to start a NEW
mission at this path. It does not promise to recover the rows; nothing can. What it recovers is the truth
that they existed.

Nothing in `gates/seal-checkpoint` reads that message, so I graded it with **`G-ABS-e`'s own rule** (a
recovery verb and the path in the same sentence) and **`G-ABS-e`'s own verdict** (carry the act out, require
the box back) — `TestARecordLossRefusalNamesAnActThatBringsTheBoxBack`. It also measures that **half the act
is not the act**: removing only the sealed store leaves the commitment and still refuses (that is
`absentStoreRefusal`, correctly), so a message naming one artefact would have been a recovery sentence that
does not recover.

## 3. `24SPILL-P26` — EVERY REFUSAL ON THE BOOT PATH NAMES THE ACT THAT CLEARS IT

`commitmentRecoveryRoute` is appended to **all four** of `missionWasSealedHere`'s non-absence returns
(Lstat-unexaminable, unreadable-through, does-not-decrypt, wrong-sentinel).

**THE REFUSAL IS NOT REPEALED.** `CONTRACT.md` §2 chose fail-closed and it is right; the prover said so and
so does the gate. What was missing is §6's obligation applied to every return instead of one of them.

**Why the act is honest here** — and this is the only thing that makes it worth printing: every caller is
`OpenSealedDB`'s `fs.ErrNotExist` arm, so **the sealed store is already absent**. There is no mission at this
path to reopen, nothing is recovered by leaving the entry alone, and the commitment carries one bit and no
mission content. The message also gives the operator the other branch — *if you did NOT expect this path to
be empty, take the box out of service* — because the honest act depends on an intent only they have.

**I did not take the replace-silently option** the prover left open for the reviewer (*"refuse-vs-report-and-
replace is a real design question this pass does not answer"*). Replacing would hand an attacker who deletes
the sealed store AND corrupts the commitment exactly the cold boot `24SPILL-P24` exists to refuse — a
strictly weaker product. **The choice is argued, not settled by a commit; it is the reviewer's to overturn.**

**Graded across the whole class, because the gate reaches one member of it.** `G-ABS-e` plants 96 random
bytes, which lands on the Decrypt branch. `TestEveryCommitmentRefusalNamesAnActThatClearsIt` drives all
five shapes — 96 junk bytes, a 0-byte file, a directory, a dangling symlink, and a commitment that OPENS
under this mission's key but carries another sentinel (a state no attacker can manufacture, so no
boot-level fixture will ever reach it). ⭐ *A fix at one site is a hypothesis about a class.* **Measured
failing 5/5 against the pre-fix file, then passing 5/5.**

## 4. THE COMMANDS

```sh
go test -tags gate -count=1 ./gates/seal-checkpoint/            # 4/4
go test -tags gate -count=1 ./gates/seal-absence/               # 5/5
go test -tags gate -p 1 -count=1 -timeout 120m ./gates/...      # 67 ok / 1 FAIL (antipattern A03=14)
go test -count=1 ./services/... ./core/... ./api/... ./cmd/...  # all ok
# rot, in a clean /tmp clone of the committed tree, ONE UNIT PER INVOCATION:
for d in $(find gates -type d -name mutants | sed 's|/mutants$||'); do sh scripts/mutants.sh --verify-applies "$d"; done
```

## 5. WHAT I WAS RIGHT ABOUT, AND HAD TO MEASURE TWICE — THE ROT

**I rotted two frozen mutants and it took two measurements to stop.** `gates/bounded-read`'s `g-br-c` and
`g-br-g` both self-check an **exact line count** of `OpenSealed`'s teardown idiom. My new refusal is a fifth
exit and used the same spelling ⇒ both reported **ROTTED**. I renamed the local — and they reported ROTTED
**again**, because the comment I wrote explaining the collision **quoted the idiom**, and `grep -c` counts
LINES: prose about a grep target is a grep target. `H-r10-1`'s COUNT COLLISION class, twice in one edit.

**HANDBACK, and it is the load-bearing part of this section:** the rename keeps both mutants applying, and
it makes their count mean *"exits spelled that way"* rather than *"exits that tear down"*. `OpenSealed` now
has **five refusal exits, four of which join a teardown**, and those self-checks can no longer see the
difference. ⭐ *It is the over-apply self-check that rots, not the mutation* — **the repair is to measure the
property (every non-panic exit joins `detachOnFailure`), never to re-point the count.** That is the
reviewer's file and I have not touched it.

## 6. HOLES

- **`H-b64-1` — NO ARM DRIVES A BOOT AT WHICH THE RECORD-LOSS REFUSAL FIRES.** §2.4 chose the refusal
  because `G-ABS-d` already gates that *a refusal from `OpenSealed` stops the boot serving*. That
  inheritance is **structural** — the same return value through the same fail-closed caller — and it is
  **not driven for this refusal**, for `H-r63-1`'s mechanical reason: a boot-level fixture cannot get a
  record row in without an engine. If the boot path ever grows a branch that treats some `OpenSealed`
  errors differently from others, this fix's delivery goes dark and `G-ABS-d` stays green. **Livegate,
  hardware-bound, alongside `H-r63-1`.**
- **`H-b64-2` — A ROLLBACK IS INVISIBLE, AND IT IS THE SHAPE THIS FIX INVITES.** An attacker who keeps an
  OLDER ciphertext of the same mission and puts it back presents a checkpoint that agrees with its own DB
  image. Nothing here sees it; `CONTRACT.md` §5 does not name it (it names TOCTOU, non-record tables and
  forgery). It is not what `24SPILL-P25` measured, and it is the natural next rung: the commitment is
  rewritten at every seal and carries no generation, so there is no monotonic counter anywhere at rest.
  **Named, not gated, and not claimed closed.**
- **`H-b64-3` — `CONTRACT.md` §5's TOCTOU residual DOES NOT APPLY TO THIS SHAPE, and I think the contract is
  wrong about its own scope in the safe direction.** §5 says *"a writer who alters the scratch between the
  checkpoint's capture and the encrypt beats any checkpoint captured from a separate read"* and that no arm
  can tell a capture inside the window from one merely near it. **That is true of a checkpoint READ FROM THE
  SCRATCH, which is the shape §3.3's naive reading produces and which §2.1 measures as a no-op.** This
  checkpoint is not read from the scratch at all, so a scratch write at ANY time before the `ReadFile` is
  DETECTED rather than missed, and a write after it is not in the ciphertext. **This is a claim about this
  implementation, not about the contract**, and it is the reviewer's to check rather than mine to assert —
  but it means the §5 residual as written is not live at HEAD.
- **`H-b64-4` — EVERY NON-RECORD TABLE IS STILL WIDE OPEN, and the same two-process attack reaches them.**
  `CONTRACT.md` §5 scopes this unit to the record and says so. **Stated as scope and not as a measurement —
  I did not run this attack:** the checkpoint attests `(count, tail)` OF THE RECORD and nothing else, so by
  construction a scratch writer who drops `corpus_chunk` instead meets no comparison at all, and the record
  checkpoint agrees perfectly while the corpus arrives empty. **The mechanism generalises** — a
  digest of the corpus in the same header — **and I did not build it**, because it is out of contract and
  because the corpus's own high-water mark is not maintained by any writer in the serving process (the
  corpus is written by ingestion, out of process). Naming the cost: today `docs/00` §2's grounding rests on
  a corpus with no at-rest attestation of its extent.
- **`H-b64-5` — A `Seal` WITH NO MARK BOUND SEALS ANYWAY AND ONLY REPORTS.** If a served store never binds a
  high-water mark, `Seal` writes a headerless ciphertext, joins an error saying so, and the next reopen reads
  it as a pre-fix store. Refusing there would leave the mission's plaintext unsealed AND unshredded on the
  scratch, which is a worse answer to a wiring fault than sealing and saying so — but the failure mode is
  **a silent loss of the property behind a reported error**, and nothing gates it. Unreachable today (every
  `OpenSealed` binds, and `checkSealedRecord` adopts unconditionally on success), which is exactly the kind
  of "unreachable today" this project has been wrong about twice.
- **`H-b64-6` — `ReopenCorpus`'s accepted race had to be closed to avoid manufacturing `24SPILL-P26`.**
  `carryRecord` is documented best-effort — *"a row appended concurrently during the carry may be missed"*.
  With a mark that outlives the swap, that accepted edge stops being a lost row and becomes **a refusal on
  the next boot, over a race the product itself lost, with no operator act behind it**. I took the old
  store's `appendMu` across the carry and the mark read, so the two describe the same moment. **This is a
  behaviour change inside `ReopenCorpus` that `24SPILL-P25` did not ask for**, `gates/provision-reopen` is
  green over it and has no arm that varies concurrency, and it is stated here rather than left to be found.
- **`H-b64-7` — THE UPGRADE PATH IS REACHABLE BY NO GATE.** Every fixture in the exam seals with the CURRENT
  binary, so no arm can produce a headerless sealed store. That reading — *no magic ⇒ no checkpoint* — is
  the one an attacker would want, and it is safe only because manufacturing a headerless ciphertext requires
  the mission key. It is driven by a builder test (`TestAStoreSealedBeforeThisCommitStillOpens`) and by
  nothing that counts. **If the reviewer wants it gated, the arm has to compose a ciphertext, which means a
  gate that imports `Encrypt`.**
- **`H-b64-8` — the two `gates/bounded-read` self-checks are now weaker than their author intended.** §5.
  **Reviewer lane.**

## 7. `GATES.md` / `CONTRACT.md` — WHAT I THINK IS WRONG

One item, and it is `H-b64-3`: `gates/seal-checkpoint/CONTRACT.md` §5's TOCTOU paragraph describes a
residual that belongs to the checkpoint shape the contract's own §3.3 invites and that this fix does not
have. I am not asking for an amendment — the paragraph is conservative and being conservative in that
direction costs nothing — only recording that it does not describe HEAD.

Everything else in both contracts held. In particular §2's P2 and P3 were not decoration: **P2 (`G-CHK-c`)
is the arm that would have caught the cheapest wrong fix**, and the reason I never wrote it is that the
contract said in advance what it would cost.
