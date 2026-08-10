# PROVER PASS 107 — out-of-loop falsification at `e8e53942`

**Unit under audit:** `gates/seal-image` and `gates/record-custody`, both **accepted at REVIEW r76**
(`ead8f7ef`, 5/5 and 4/4 red mutants), with the product fix at `8693f157`
(`REPORT-24SPILL-P35-P36-P37-builder.md`). Also the builder's dry pass r76 (`e8e53942`).

**Everything below was RUN.** Probe sources: `services/knowledge/prover107_seal_space_probe_test.go`,
`services/knowledge/prover107_tripwires_test.go`, `services/sandbox/prover107_t2_test.go` — written in a
disposable `/tmp` clone and **torn down**; the live tree carries only this file and the `OPEN-FINDINGS` rows.
The end-to-end half was run against a **built `cmd/scd` binary** on a real fixed-size RAM-backed HFS+ volume,
created exactly the way `ramscratch_darwin.go` creates the product's own scratch.

---

## §1 `24SPILL-P39` — **A FULL VOLUME DESTROYS THE MISSION, AND THE BOX EXITS 0 WITHOUT A WORD**

### Where

| # | site | what it is |
|---|---|---|
| (a) | `services/knowledge/seal_db.go:1038` | `os.WriteFile(s.sealedPath, ct, 0o600)` — **truncate-then-write** over the operator's only artefact |
| (b) | `services/knowledge/sealed_open.go:549-553` | `serr := s.sealed.Seal(); derr := s.detachScratch()` — the teardown is now **unconditional**, and `Seal` has **five early returns** that fire *before* (a) lands anything |
| (c) | `cmd/scd/main.go:417` | `defer func() { _ = sealed.Close() }()` — **the one production shutdown of a sealed mission discards the verdict** |
| (d) | `services/knowledge/seal_db.go` (`OpenSealedDB` decrypt path) | a **present but zero-length** artefact is diagnosed as *"wrong or destroyed key"* |

`Seal`'s five early returns: `seal_db.go:943` (`os.ReadFile`), `:1007` (`encodeCorpusEnvelope`), `:1032`
(`encodeSealEnvelope`), `:1036` (`Encrypt`), `:1039` (`os.WriteFile(sealedPath)`).

### The property claimed

`gates/seal-image` §2 P3: *"after `Close` returns — error or `<nil>` — no volume holds the mission's text"*,
and `Seal`'s own comment, quoted in the builder's report and in `seal_image.go`'s header:

> every failure "is reported AFTER the mission has been made safe: the ciphertext has landed, the commitment
> has been published and the plaintext has been shredded."

⭐ **THAT SENTENCE IS TRUE OF THE SIX JOINED ERRORS AT THE BOTTOM OF `Seal` AND FALSE OF ITS FIVE EARLY
RETURNS.** On those five paths nothing has landed, nothing has been published and nothing has been shredded —
and since `8693f157` the teardown runs anyway.

### The effect measured

**(1) Library level, on the product's own route** (`TestProver107C1_TheCiphertextWriteFails`). A 16 MB
RAM-backed volume holds the sealed artefact. Session 1 provisions a 200-chunk corpus and seals **clean**
(artefact `385215` bytes). Session 2 opens it, appends 2 500 record rows through `SealedStore.Append`, and the
volume fills — **no attacker, no second process, no key, nothing tampered**:

```
BEFORE Close: scratch /Volumes/sc-p107-c1-067763ab holds
              [work.db=10514432  work.db-shm=32768  work.db-wal=4144752]
SealedStore.Close() returned: write /Volumes/p107-c1-979743b4/store.db: no space left on device
THE SEALED ARTEFACT IS NOW 0 BYTES (it was 385215)
THE SCRATCH IS DETACHED: stat /Volumes/sc-p107-c1-067763ab: no such file or directory
VERDICT: THE MISSION DOES NOT COME BACK:
         knowledge: open sealed db: cannot decrypt sealed store (wrong or destroyed key): ciphertext too short
```

**(2) THE DIFFERENTIAL THAT MAKES (b) ATTRIBUTABLE TO THIS ROUND.** The same probe with
`SealedStore.Close` restored to its **pre-`8693f157`** shape (`if serr := Seal(); serr != nil { return serr }`,
verified verbatim against `git show 92d35671:services/knowledge/sealed_open.go:517-530`), everything else
identical:

```
SealedStore.Close() returned: write /Volumes/p107-c1-c6ad453d/store.db: no space left on device
THE SEALED ARTEFACT IS NOW 0 BYTES (it was 385215)
the scratch survives, holding [work.db=10694656]        ← 10.7 MB OF THE OPERATOR'S MISSION, STILL THERE
```

⭐ **BEFORE r76 THE LAST COPY SURVIVED ON A MOUNTED VOLUME. AFTER r76 IT DOES NOT.** The change was made to
satisfy §2 P3 and it does — P3 is a one-directional property (*did plaintext survive?*) and nothing in the
unit asks the other direction (*did the mission survive?*).

**(3) End-to-end, on the shipped binary.** `go build ./cmd/scd`; `-run-dir` on a 16 MB RAM volume;
`-mission-key-file`; `-mission-id p107e2e`. The mission provisions and serves; the volume is filled while it
runs; `SIGTERM`:

```
2026/08/10 07:34:49 scd: mission "p107e2e" provisioned — store SEALED at rest (24WIRE-P1)
2026/08/10 07:34:49 scd: serving app API at http://127.0.0.1:54574 (wire wire-v1-sha256:47744ed6…, pid 60793)
SCD EXIT CODE: 0
=== artefact ===
-rw-------  1 dave  staff   0 Aug 10 07:34 store.db
```

🚨 **NOT ONE WORD, AND EXIT CODE 0.** The seal's sentence, `walFoldIn.report`'s sentence,
`certifySealedImage`'s sentence, `recordLossRefusal`, the corpus attestation's and the commitment's — all six
composed correctly and all six assigned to `_`.

**(4) The operator's morning.** Same binary, same volume, space freed, boot again:

```
2026/08/10 07:35:09 scd: provision sealed store (mission "p107e2e"): open sealed store (fail-closed, no
  unsealed fallback): knowledge: open sealed db: cannot decrypt sealed store (wrong or destroyed key):
  ciphertext too short
SCD EXIT CODE: 1
```

⭐ **THE BOX ACCUSES THE KEY.** Nothing was wrong with the key. `docs/00` §3, *"The system reports its own
truth"* — the same law `G-IMG-d` was built on (*a reader is not a writer*), one artefact over.

**(5) AND THE PRESENT-BUT-EMPTY ARTEFACT IS DIAGNOSED *WORSE* THAN A REMOVED ONE**, measured in one run
(`TestProver107T1`, both cases carry the same `store.db.mission` commitment beside them):

| state of the artefact | what the operator is told |
|---|---|
| **removed** | the full `absentStoreRefusal`: *"is ABSENT, and the mission commitment … says a mission WAS sealed at this path. REFUSING …"* + WHAT THIS MEANS + RECOVERY |
| **present, 0 bytes** | `cannot decrypt sealed store (wrong or destroyed key): ciphertext too short` |

`24SPILL-P24`'s whole point is that the commitment beside the store lets the box tell *"this box never ran"*
from *"someone removed the evidence"*. The commitment is **present and correct** in the zero-length case and
is never consulted, because the decrypt fails first.

### 🚨 THE TREE ALREADY LEARNED (a)'s LESSON — FOR THE SMALLER ARTEFACT

`cmd/scd/provision.go:124`, in this repository, unchanged this round:

> `dekblob.Create`, never `os.WriteFile`: **the old call was truncate-then-write, so a partial write left a
> short blob a later boot reads as a real one**, and it would overwrite an existing blob if anything ever
> routed here by mistake. Create refuses an existing blob in the kernel and publishes the new one whole or
> not at all.

`core/dekblob/dekblob.go:255` is a temp-then-`os.Link` publisher written for exactly this hazard. It was
applied to the **wrapped DEK** and not to **the mission**. ⭐ **A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A
CLASS** (`docs/04`), and the class here is *"artefacts whose truncation destroys a mission"* — of which the
sealed store is the largest member.

### Why the gate and its mutants both miss it — the structural reason (`docs/06` §0)

1. 🚨 **§2 P3 IS ONE-DIRECTIONAL AND THE FIX IS AIMED AT THAT DIRECTION.** Every arm asks *did plaintext
   survive*. The unconditional detach is the cheapest possible yes. **No arm asks whether the mission
   survived**, and `gates/seal-image` §2 P2's *"the pair (the seal said nothing, the next boot refuses)"* is
   written about an **unparseable image**, not about an **unwritten** one.
2. 🚨 **NO ARM IN THE TREE HAS EVER MADE A WRITE FAIL.** Every fixture writes to `t.TempDir()` on a host with
   free space. The five early returns are unreachable by construction in every gate, which is `24GROUND-P4`'s
   shape — **the arms and the attack agree** — arriving at the *storage* rather than at the schema.
3. **A MUTANT CANNOT EXPRESS IT.** The defect of (a) is that `os.WriteFile` is **not** a two-phase publish;
   the defect of (b) is an `if` that was **deleted**. A statement absent cannot be mutated. This is the
   twelfth consecutive instance in this family.
4. 🚨 **AND (c) IS OUT OF SCOPE BY EVERY CONTRACT'S OWN WORDS.** `gates/seal-image` §5 and
   `gates/record-custody` §5 both carry `H-r72-1` — *"the delivery of a verdict through `cmd/scd` is a
   separate hole with a separate row"*. Six rounds of sentence-craft (`-P24`, `-P25`, `-P27`, `-P28`, `-P36`,
   `-P37`) have been declared library-level, and the one line that consumes all of them has never been in any
   unit's scope. ⭐ **A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED** (`24REC-P4`) — at the last call site.

⚠️ **THIS IS NOT `24OPLOG-P1`.** That row is about `log.Printf` output reaching `/dev/null` under `superd`.
This is upstream of it: **nothing is put into the channel at all.** Fixing `24OPLOG-P1` in full leaves
`_ = sealed.Close()` exactly as silent.

### Reachability and blast radius

- **NO ADVERSARY.** A full volume. `provisionScratchMB = 256` and the artefact lives wherever `-run-dir`
  points; an appliance that has been running unattended is the design (`docs/00` §1).
- The same five early returns are reachable by any I/O error on the sealed path: a read-only remount, a
  disconnected external volume, EIO, a permissions change.
- **Blast radius is the whole mission** — the corpus, the authenticated record, the generation, the
  commitment. Both copies are destroyed in one `Close`: (a) takes the artefact, (b) takes the plaintext.
- (c) widens it: **every** honest-failure sentence this family ships is unreachable in production, including
  the two `24SPILL-P36`/`-P37` sentences accepted last round.

### The shape of the fix — as properties, not code

- **(P-a) THE SEAL PUBLISHES WHOLE OR NOT AT ALL.** The operator's existing artefact must not be destroyed
  before its replacement is known to be complete on the same volume. `core/dekblob.Create` is the shipped
  precedent and its comment is the argument.
- **(P-b) A `Seal` THAT NEVER WROTE MUST NOT COST THE OPERATOR THE PLAINTEXT.** The teardown may be
  unconditional on a *reported* seal (which has landed the ciphertext); it must not be unconditional on a
  seal that **returned early**. §2 P3 and this are both satisfiable — the discriminator is whether the
  ciphertext landed, and `Seal` knows it. ⚠️ A fix that answers this by reverting `8693f157`'s change
  re-opens the plaintext-survival hole; the gate must red **both** directions.
- **(P-c) THE SHUTDOWN VERDICT MUST REACH THE OPERATOR.** `_ = sealed.Close()` at `cmd/scd/main.go:417`.
  Whatever channel is chosen, an appliance that lost a mission must not exit 0.
- **(P-d) A PRESENT-BUT-UNREADABLE ARTEFACT MUST BE DIAGNOSED AT LEAST AS WELL AS AN ABSENT ONE.** The
  commitment is beside it and is not consulted. *"wrong or destroyed key"* names an act the operator did not
  perform.
- ⚠️ **AND THE GATE MUST MAKE A WRITE FAIL.** No arm in this tree ever has. A fixture on a real fixed-size
  volume is the mechanism the whole finding is invisible without — this pass used `hdiutil attach ram://` and
  `diskutil erasevolume HFS+`, i.e. `ramscratch_darwin.go`'s own two commands.

---

## §2 `24SPILL-P40` — **THE CERTIFICATION NEEDS A SECOND FULL COPY OF THE MISSION, ON A FIXED-SIZE SCRATCH**

### Where

`services/knowledge/seal_image.go:231` (`certifySealedImage` → `os.WriteFile(workPath+"-sealcheck", pt, 0o600)`)
× `:170` (`foldWalIntoImage` → `VACUUM INTO workPath+"-recovered"`) × `cmd/scd/provision.go:150`
(`provisionScratchMB = 256`, a **fixed-size RAM disk**).

### The property claimed

`gates/seal-image` §2 P5: *"an honest mission is not punished."* The builder recorded the **confidentiality**
half of this trade in `REPORT §5(5)` (*"new mission plaintext at rest for the length of one parse"*) and took
it knowingly. **The capacity half is not recorded anywhere.**

### The effect measured (`TestProver107C2`, 32 MB scratch, corpus promoted through `ReopenCorpus`)

```
 4000 chunks: working DB= 5603328 B (16.7% of the volume)  free=26107904 B   Close() => <nil>
12000 chunks: working DB=16683008 B (49.7% of the volume)  free=13070336 B
   Close() => the image about to be sealed could not be certified:
              write /Volumes/sc-…/work.reopen.db-sealcheck: no space left on device
20000 chunks: the mission cannot even be PROMOTED — "database or disk is full (13) (24SPILL-P30)"
              (pre-existing scratch sizing, not this round's; recorded so it is not rediscovered)
```

⭐ **AT 49.7 % OF ITS OWN VOLUME, AN HONEST MISSION WITH NOTHING WRONG WITH IT REPORTS A FAILURE AT EVERY
SHUTDOWN.** The seal itself completes and the mission comes back (`Retrieve => 5 chunks`, next boot clean) —
`ierr` is joined after the ciphertext lands, exactly as designed. So this is a **false accusation and a
halved capacity**, not data loss.

Scaled to the shipped constant: the usable fraction of the 256 MB scratch is now **≤ ~50 %**, and **≤ ~33 %**
whenever the `24SPILL-P37` recovery limb fires (`-recovered` is a third full copy). `docs/01` §7's
*"thousands to low-tens-of-thousands of chunks"* is the bound that makes this **latent rather than live** at
1 KB/chunk — 20 000 chunks measured at ~16.7 MB, so 256 MB is not close today. It is one loadout-size decision
away, and nothing in the tree states the ratio.

### Why the gate and its mutants miss it

- **EVERY FIXTURE IN THE UNIT USES A 64 MB SCRATCH AND A 1–3 ROW CORPUS.** The ratio the defect lives in is
  never approached. `gates/seal-image` §2 P5's honest mission is honest in *behaviour*; nobody made it
  **large**.
- The sentence the operator gets carries `no space left on device` and the internal `-sealcheck` temp path —
  `docs/00` §5's *"not in an error message"* is at least adjacent, and no arm grades the published string
  (§5, four contracts running).

### The shape of the fix

- **(P-a) THE SEAL'S PEAK SPACE REQUIREMENT MUST BE A STATED, TESTED RATIO OF THE SCRATCH** — or the
  certification must not need a second copy. sqlite can be handed bytes without a file:
  `?mode=ro&immutable=1` over a path is what forces the copy; a serialized-in-memory open (or certifying the
  recovered file that `VACUUM INTO` already wrote) removes it.
- **(P-b) AN HONEST MISSION TOO LARGE TO CERTIFY MUST BE TOLD SOMETHING TRUE**, and *"could not be certified:
  no space left on device"* is a fact about the appliance's own sizing, not about the image.
- ⚠️ **AND THE ARM IS A RATIO, NOT A SIZE.** A gate that pins 256 MB re-rots the moment the constant moves.

---

## §3 The tripwires — **ALL FIVE EXECUTED THIS PASS, ALL FIVE HELD**

| | property | verdict | how |
|---|---|---|---|
| **T1** | the seal fails closed | **HELD** | 5 shapes: bit-flip mid-ciphertext, last byte truncated, all-zeroes, emptied, removed ⇒ all REFUSED. **Positive control first**: the untampered artefact opens and serves 3 chunks, so the refusals are attributable. |
| **T2** | the sandbox denies network | **HELD, NON-VACUOUSLY** | the prover's **own** `127.0.0.1` listener; **unsandboxed positive control ARRIVED** (`CONNECTED`, listener received `"unsandboxed-control"`); sandboxed run with **real** `Limits{Wall:20s, MaxRSSKB:512MB, MaxOutput:64KB}` ⇒ `outcome="ok"`, stdout `REFUSED: PermissionError [Errno 1] Operation not permitted`, **nothing arrived in 4 s**. Empty-outcome guard asserted (a zero `Limits{}` refusal would have passed vacuously). |
| **T3** | provenance never launders | **HELD, NON-VACUOUSLY, AT THE NEW SEAM** | driven at **`Store.Query`** — the surface `24SPILL-P35` seamed this round, not at `Retrieve` where pass 106 drove it. Forged covering index over `record` planted by a separate `/usr/bin/sqlite3` with no key. **Non-vacuity: an unseamed connection's plan is `SCAN record USING COVERING INDEX ix_p107`.** The seamed `Store.Query` served **3/3 rows `tier=T3`** with the appended body, and the plan reverted to `SCAN record`. ⭐ **`24SPILL-P35`'s FIX IS PROVER-VERIFIED AT `Store.Query`.** |
| **T4** | the record is append-only | **HELD** | `UPDATE record SET data=…`, `DELETE FROM record`, `UPDATE record SET seq=99` — all three refused by a separate process with `record is append-only (docs/02 L2.2) (19)`. `VerifyRecord` `<nil>` over the untouched record. |
| **T5** | no unauthenticated file read on the loopback API | **HELD** | against a **live `scd`**: `/v1/transparency`, `/v1/worthalook`, `/v1/ask`, `/v1/operator/zeroize`, `/v1/provision/refresh`, `/v1/provision/ingest` ⇒ **401**; `/v1/status` ⇒ 200 and returns only `{"status":"exercised"}` (the deliberate carve-out). Traversal at the router (`/../../../../etc/passwd`, `/v1/status/../../etc/passwd`, `%2e%2e` encoded) ⇒ 307-to-404 / 404, 19-byte bodies. Census of `cmd/scd`: **zero request-derived filesystem paths** — the only `filepath.Join`s are over `runRoot` and fixed names. |

---

## §4 CLEARED — what I could not break, recorded so the next pass does not re-run it blind

- **`24SPILL-P35`'s fix at `Store.Query`** — T3 above, with the planner proven to have taken the bait.
- **`certifySealedImage` certifies the bytes, not the path.** Read and confirmed: `pt` is the argument; the
  materialisation is `?mode=ro&immutable=1`; both temporaries are `dbSidecars` members. `DIRECTION B` is
  closed by construction as the builder claimed.
- **The seal's temporaries do not survive.** No `-sealcheck` or `-recovered` file was found on any scratch
  after any probe, including the runs where the certification **failed** with ENOSPC — `errors.Join(cerr,
  shredFile(check))` shreds on the failing path too, as its comment says.
- **`Seal`'s joined errors really are joined.** In every C2 run the ciphertext landed, the commitment
  published and the mission reopened despite `ierr` being non-nil.
- **The append-only triggers survive `VACUUM INTO`'s neighbourhood** — T4 was run on a live mission after the
  fix shipped.
- ⚠️ **OBSERVED, NOT FILED — `(P-e)`'s seam string is worse than "imprecise".** T3's
  `Store.CorpusIndexCustody()` returned `Seam:"the promotion of an ingested corpus"` with
  `Removed:[an index over record, optimiser statistics (sqlite_stat1)]` — a memo whose **seam names one event
  and whose removals come from another**. `gates/record-custody` §3.4/§6.3 already carries `(P-e)` as an open
  constraint and the builder said plainly it is not discharged; this is that residue with a sharper
  measurement attached, not a new row.

---

## §5 Probe classes run this pass — **6, three of them new**

1. ⭐ **NEW — FALSIFY THE *WRITE*, NOT THE READ.** Every prover pass in this family so far has attacked what
   the box **reads** (a re-aimed plan, a forged schema row, a torn WAL, two bytes on a leaf). This pass asked
   what happens when the box cannot **write**. No fixture in the tree has ever made a write fail, which is
   why one `os.WriteFile` and one deleted `if` were invisible to five accepted units.
2. ⭐ **NEW — THE DIFFERENTIAL AGAINST THE PREVIOUS HEAD'S SHAPE.** Restoring the pre-fix
   `SealedStore.Close` in the disposable clone and re-running the identical probe is what converts *"this is
   bad"* into *"this round made it bad"*, and it is the only way to grade a **regression introduced by an
   accepted fix**. Generalisation: when a fix deletes a conditional, run the probe against both shapes.
3. ⭐ **NEW — THE PROPERTY'S *OTHER DIRECTION*.** §2 P3 is *"no plaintext survives"*. Its complement,
   *"the mission survives"*, is not asserted anywhere, and the cheapest satisfaction of a one-directional
   property is always the one that destroys the complement. Ask of every accepted property: **what is the
   cheapest way to make it true, and what does that cost?**
4. **THE VERDICT'S DELIVERY, AT THE LAST CALL SITE** (`law-probe-the-delivery-not-just-the-content`, applied
   to a `defer func() { _ = … }()` rather than to a log channel).
5. **THE FIXED-SIZE RESOURCE THE FIXTURE NEVER FILLS** — a ratio probe over a scaled-down but real volume,
   run at three points to find the threshold rather than assert it.
6. **RE-PROVING EVERY TRIPWIRE WITH A POSITIVE CONTROL AND A NON-VACUITY CHECK IN THE SAME RUN** (pass 106's
   class, kept: T1's untampered control, T2's unsandboxed arrival, T3's planner-took-the-bait).

**A note on my own coverage:** three of six classes are new and both findings came from classes 1–3, i.e.
from asking about *failure of the appliance's own machinery* rather than about *an attacker*. The previous
several passes were all attacker-shaped. That asymmetry is the shape of my blind spot, not evidence that the
attacker classes are exhausted.

---

## §6 §4b — NOT RE-RUN

`24INTENT-Q6` (the 2026-07-23 H1 decision vs. the live-scratch adversary) is **still un-adjudicated** and a
second operator question would not resolve the first. Neither row filed here rests on that adversary —
`24SPILL-P39` and `-P40` both have **no adversary at all** — so both route without waiting on the ruling.

---

## §7 The exact commands

```sh
# probes (in a /tmp clone of e8e53942, torn down afterwards)
go test -count=1 -run 'TestProver107C1'  -v ./services/knowledge/
go test -count=1 -run 'TestProver107C2'  -v ./services/knowledge/
go test -count=1 -run 'TestProver107T1|TestProver107T3|TestProver107T4' -v ./services/knowledge/
go test -count=1 -run 'TestProver107T2'  -v ./services/sandbox/

# the differential (b): pre-8693f157 SealedStore.Close restored, C1 re-run, then reverted
git show 92d35671:services/knowledge/sealed_open.go | sed -n '517,530p'

# end to end, on the shipped binary
go build -o /tmp/scd107 ./cmd/scd
hdiutil attach -nomount ram://32768 ; diskutil erasevolume HFS+ p107-e2e <node>
/tmp/scd107 -run-dir /Volumes/p107-e2e/.run -mission-key-file … -mission-id p107e2e
dd if=/dev/zero of=/Volumes/p107-e2e/filler …   # fill the volume while it serves
kill -TERM <pid>                                 # ⇒ silence, exit 0, store.db == 0 bytes
```

All RAM volumes detached; `git status` clean on the live tree apart from this file and `OPEN-FINDINGS.md`.
