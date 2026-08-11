# PROVER PASS 115 — out-of-loop falsifier, HEAD `10ffa727`

Previous pass: 114 at `3a7e3cf0`. **No product code has moved since** — `git diff 3a7e3cf0..HEAD` over
non-`gates`, non-`.md` paths is EMPTY. The four commits since are the sealed-exit-seam mutants, the
exam-residue repair and two REPORT/TODO corrections. So §1 had no newly-accepted unit to falsify, and this
pass led with the tripwire staleness memory flagged as two passes overdue, then opened the standing
PROVER-lane item (the durable staging path) that has been deferred for four passes.

`./scripts/mutants.sh --exam-residue` at orientation: **clean, exit 0.** Tree clean. No fifth residue.

---

## §1 — `24SPILL-P50` (MED, OPEN · REVIEWER, gate first) — filed this pass

⭐ **NEW LAW: A SWAP HAS TWO SIDES AND EVERY ARM GRADES THE ONE THAT ARRIVES. The store a reopen REPLACES
has no custodian, no destruction and no observer — it is the object that leaves the system, and a suite
written around "is the new corpus serving?" cannot see it.**

**WHERE.** `services/knowledge/store.go:226` (`ReopenUnsealed` — opens the new store, carries the record,
returns; **never closes `old`**, which it takes as a parameter) × `cmd/scd/provision_ingest.go:181`
(`os.Rename(tmpPath, stagePath)` — the promotion) × `:189` (`s.store.Store(newStore)` — the pointer swap,
which drops the previous `*Store` with no `Close`) × `cmd/scd/main.go:452` (`defer func() { _ = store.Close() }()`
— captures the **boot** store only, so every store installed by a later reopen is never closed by anything).

**THE PROPERTY CLAIMED.** `provision_ingest.go`'s own header: the endpoint "mutates only the STAGING corpus,
never the served store", and the Q2/`24PROV-P1` comment at `:186` says the reopen exists so that "ingested"
is not "true only next boot". `24STAGE-P2`'s fix taught the sidecar law in this very file, in prose:
*"os.Remove names no SIDECAR, so the `-wal` survives, and the WAL is not debris beside the plaintext, it IS
the plaintext."* That law was applied to every **destruction** in the file. It was never applied to the
**promotion** — `os.Rename` names no sidecar either.

**THE EFFECT MEASURED.** Real `scd` binary, real `/v1/provision/ingest` endpoint, token-gated, unsealed
mission, `-provision-staging-dir` armed, the product's own `scripts/ingest.sh` spawned by the product
against a local embedder. Three sequential ingests of three disjoint corpora (ALPHA / BRAVO / CHARLIE,
each carrying a unique canary). All three answered `{"ingested":true}`. `lsof` on the serving pid after
the third:

```
11u  89456126  /private/tmp/p115stage/corpus.db        <- ALPHA's db, UNLINKED by the rename, still open
12u  89456130  /private/tmp/p115stage/corpus.db-wal
13u  89456131  /private/tmp/p115stage/corpus.db-shm
14u  89456139  /private/tmp/p115stage/corpus.db        <- BRAVO's db, UNLINKED by the rename, still open
15u  89456130  /private/tmp/p115stage/corpus.db-wal    <- SAME INODE as fd 12
16u  89456131  /private/tmp/p115stage/corpus.db-shm    <- SAME INODE as fd 13
17u  89456191  /private/tmp/p115stage/corpus.db        <- CHARLIE's db, the live one
18u  89456130  /private/tmp/p115stage/corpus.db-wal    <- SAME INODE as fd 12
19u  89456131  /private/tmp/p115stage/corpus.db-shm    <- SAME INODE as fd 13

distinct database inodes held open: 3
```

Three facts, each measured, not argued:

1. **THREE LIVE SQLITE CONNECTIONS ON THREE DIFFERENT DATABASE INODES.** One per ingest, growing linearly.
   Nothing closes them: `ReopenUnsealed` does not close `old`, `provision_ingest.go` does not close the
   pointer it overwrites, and `main.go:452`'s `defer` is bound to the boot store.
2. **TWO OF THOSE THREE INODES ARE UNLINKED AND STILL 53 248 BYTES EACH.** `os.Rename` replaced the
   directory entry; the inode's blocks are not freed while an fd holds it. `ls`/`du` on the staging dir
   report **one** 53 KB corpus. The actual consumption is N × 53 KB and is invisible to every filesystem
   tool the operator has. Each of those unlinked inodes is a **complete prior mission corpus in the clear**,
   reachable by no destruction the product owns: `ShredCorpusFile` is a path-based call and the path no
   longer resolves to it.
3. **ALL THREE CONNECTIONS SHARE ONE `-wal` INODE AND ONE `-shm` INODE.** The sidecars are resolved BY PATH
   at open; the main file was swapped underneath them. `-shm` is sqlite's WAL-index — the cross-connection
   structure that maps WAL frames to pages of *the* database. Three connections over three distinct
   database files sharing one WAL index is outside sqlite's contract.

**AND THE SIDECARS SURVIVE A CLEAN SHUTDOWN.** After `SIGTERM` and confirmed process exit,
`corpus.db-wal` (45 352 B) and `corpus.db-shm` (32 768 B) are **still on durable storage**. Sqlite removes
the WAL when the *last connection closes*; here no connection was ever closed, so the process simply exits
and leaves them. On this cold box the record was empty (`/v1/transparency` = 0 entries), so those bytes were
schema pages — but `carryRecord` (`24PROV-P2`) writes **the record** through this same store, so on a box
with a populated record that surviving `-wal` is "what the system has done" left at rest, unshredded.

**⚠️ WHAT I DID NOT MEASURE, SAID PLAINLY — THESE ARE CLEARED, NOT IMPLIED.** I drove the shared-WAL-index
hazard and **it did not produce corruption or contamination**: `PRAGMA integrity_check` returned `ok` at
every point including after shutdown; `/v1/library` served exactly the current mission's rows at every
step; and no superseded mission's canary was recoverable from `corpus.db`, `corpus.db-wal` or `corpus.db-shm`
(`CANARYALPHA115aaaa` = 0, `CANARYBRAVO115bbbb` = 0, `CANARYCHARLIE115cccc` = 1 in the main file only).
⚠️ **My contamination probe was WEAK BY CONSTRUCTION and I record that rather than let the zero read as
proof**: the only content in the shared WAL was `migrate()`'s schema pages, which are byte-similar between
missions, so a recovery of ALPHA's frames into BRAVO's file **would have been invisible to this probe**. The
distinguishing fixture needs a populated record; I did not build one. **The corruption question is OPEN and
unmeasured, not cleared.** What is CONFIRMED is the leak, the unlinked retained inodes, and the shared
sidecar inodes.

**WHY THE GATE AND ITS MUTANTS MISS IT — the structural reason.** Every arm in this family observes the
object that **arrives**: does `/v1/library` reflect the new corpus, does the record carry across, does the
staging plaintext get shredded, does the refusal path leave no partial file. The store that **departs** is
named by no arm, and it cannot be: it is unreachable from the API the moment `s.store.Store(newStore)`
returns, so there is no product surface through which any test can ask about it. A mutant that deleted a
`Close` would leave every arm green **because there is no `Close` to delete** — the absence is the shipped
state, and `24MUT`'s own law is that a mutant for a NEGATIVE property must ADD code. This is also the third
appearance of `24STAGE-P2`'s sidecar law: it was learned for `os.Remove`, applied to every destruction, and
**never carried to the relocation verb one line away**.

**REACHABILITY / BLAST RADIUS.** `POST /v1/provision/ingest`, token-gated, **ordinary operation, no
adversary, no key, no live box** — `RULING-H1-SCOPE-2026-08-10` (b) by name ("availability failures
reachable with NO adversary"). Cost per ingest: +1 leaked sqlite connection, +3 fds, +1 unlinked inode
retaining a full corpus. An appliance that provisions once is unaffected; one that re-provisions in the
field accumulates both until the fd limit or the volume is reached, with the volume's shrinkage attributable
to nothing the operator can see. The sealed path is the same shape — `SealedStore.ReopenCorpus`
(`sealed_open.go:89`) likewise does not close the store it supersedes — but there the plaintext half is
separately shredded by `main.go:489`'s closure, so the confidentiality limb is narrower there than on the
unsealed path; **I drove the unsealed path only.**

**GRADE.** MED. Above LOW because the reach is ordinary operation on the box's own provisioning front door,
the growth is unbounded and monotone, and the retained mission plaintext is outside every destruction the
product has. Below HIGH because nothing is destroyed, nothing is laundered, no adversary is involved, the
served content was correct at every measurement, and a single-provision box never reaches it.

**FIX SHAPE (property, not code — for the reviewer to gate, not to implement).** The gateable property is
**custody of the departing store**: *EVERY seam at which the served `*Store` pointer moves has exactly one
owner for the store it replaces, and that store is closed before the seam returns.* Two quantified axes,
because this family's own law (`REVIEW-r82` P7) is that a property over a product of two sets needs BOTH to
be classes:

- **{the seams where the served pointer moves}** — today `ReopenUnsealed`, `ReopenCorpus`, and
  `provision_ingest.go`'s swap; the arm must enumerate them from the package rather than hand-list them,
  which is `24SPILL-P43`'s law about a gate that hand-lists a seam.
- **{what a departing store owns}** — the connection, the main-file inode, and the `-wal`/`-shm` bound to
  its path. `dbWorkingSet` already names the third set correctly and is the right vocabulary.

⚠️ **The observable must be the INODE, not the path.** An arm that asserts "the staging dir contains one
`corpus.db`" is green on the shipped defect — that was true at every one of my measurements while three
inodes were live. The honest observable is the open-file table (fd count, or distinct inodes held), which is
why this is a property about custody and not about directory contents. ⚠️ **And the promotion is the second
half**: `os.Rename` moving a main file out from under sidecars that are resolved by path is the same
sidecar-blindness `24STAGE-P2` fixed in the destruction verb, so an arm that only counts connections and
leaves the rename unexamined grades one of the two defects here.

---

## §3 — TRIPWIRES: T2 AND T5 EXECUTED THIS PASS, DISCHARGING A TWO-PASS STALENESS

**T2 (the sandbox denies network) — EXECUTED, HELD, AND WIDENED.** Pass 106's recipe drove ONE shape
(`socket.create_connection` to a loopback TCP listener). "The sandbox denies network" is a class and one TCP
dial is a sample of it, so this pass drove a **matrix of nine shapes** against a live prover-owned listener
that counts arrivals. Real `Limits{Wall: 10s, MaxRSSKB: 262144, MaxOutput: 65536}` — a zero `Limits{}`
refuses with an empty outcome and every assertion passes vacuously.

**Anti-vacuity asserted before anything was concluded:** an unsandboxed `python3` dial ARRIVED at the
listener (`CONTROL-DIAL-OK b'ARRIVED\n'`, arrivals 0 → 1). The probe is non-vacuous.

| shape | outcome | arrived |
|---|---|---|
| tcp loopback `create_connection` | `denied` | no |
| tcp loopback raw `socket`+`connect` | `denied` | no |
| **udp loopback `sendto`** | `denied` | no |
| tcp outbound public (1.1.1.1:53) | `denied` | no |
| **dns `gethostbyname`** | `error` | no |
| **http `urllib.urlopen`** | `denied` | no |
| **inbound `bind`+`listen`** | `denied` | no |
| **AF_UNIX connect, socket inside scratchDir** | `denied` | no |
| **AF_UNIX connect, socket outside scratchDir** | `denied` | no |

**Arrivals after the whole matrix: 1 — the control, and nothing else.**

⚠️ **AND ONE OF MY OWN ARMS STARTED VACUOUS, recorded because that is now the fourth consecutive pass this
has happened.** The first AF_UNIX arm globbed `/var/run/*.sock` and `/tmp/*.sock` for a target and reported
`ok` with `UNIX-CANDIDATES 0` — the sandbox denies the very reads that would have found a socket, so the
connect was never attempted and "ok" meant "did nothing". Rewritten to plant the prover's OWN listening unix
socket at a known path and to assert the unsandboxed control reaches it first (it did, both inside and
outside scratch). **The standing rule earned at pass 113 — prove the oracle FIRES on the honest fixture
before trusting it on the damaged one — is the rule that caught this, and it caught it only because I
applied it deliberately.** (macOS `sun_path` is 104 bytes; `t.TempDir()` overruns it and the bind fails with
`invalid argument`. Short paths required.)

**T5 (no unauthenticated file read on the loopback API) — EXECUTED, HELD.** Real binary, real listener.

- **Anti-vacuity first:** with the per-run token, `/v1/wire`, `/v1/roster`, `/v1/library`, `/v1/transparency`
  all answered **200** with real bodies. The 401s below therefore mean auth, not a broken box.
- **Route sweep, every route × {GET, POST}: 13 of 14 → `401`** with the legible
  `unauthorized: present the per-run token as \`Authorization: Bearer ...\`` — never a 200 fail-open, never
  a 403. `/v1/status` is the **documented tokenless liveness carve-out** (`docs/07` §2, stated at
  `main.go:606`).
- **Traversal, 9 shapes, `--path-as-is`, both unauthenticated and authenticated** (`/v1/../../etc/passwd`,
  `/v1/library/../../../../etc/passwd`, `%2f`-encoded, `?tag=`, `?path=`, `?file=` …):
  **`grep -c 'root:x'` = 0 on every response, authed and unauthed.** The `307`s are `net/http`'s own
  `ServeMux` path-cleaning redirecting into a `404`, not a read. Query-param shapes reach the handlers and
  are simply ignored — `handleLibrary`/`handleTransparency` take no path input.
- **Census re-run:** `filepath.Join`/`os.ReadFile`/`os.Open` in `cmd/scd` = **zero request-derived
  filesystem paths**. Every one is composed from a flag (`*runDir`, `s.provisionStagingDir`) or a constant.

**T1 (the seal fails closed) — NOT re-executed this pass, said plainly.** Last genuinely proven at pass 113
(14/14 damaged missions refused at `OpenSealed`, honest control booted clean) and at 112 before it. The
product delta since is **empty**, so nothing on the seal path has moved.

**T3 (provenance never launders) — NOT re-executed this pass.** Last proven at 114 (generation half:
`router.Session{}.AttestedTier()` = `"unattested"`); **the storage-read laundering half remains unclosed**
and is now three passes without a driven consumer. Carried forward.

**T4 (the record is append-only) — NOT re-executed this pass.** Last proven at 114 by raw SQL at the storage
layer, 4/4 refused (`constraint failed: record is append-only … (1811)`), row byte-identical after.

⚠️ **THE HONEST LEDGER: T2 and T5 were the two overdue and they are now discharged; T1/T3/T4 are the ones
carried. That is the same budget rotation memory warned about, and it has simply moved to the other three.
T3's consumer half is the one that has never been closed by any pass and it should lead the next one.**

---

## ✅ CLEARED THIS PASS (recorded so the next prover does not re-run them blind)

- **The ingestion writer leaves NO `-wal` at the promotion on the success path.** `ingestion/corpus.py:136-142`
  runs `commit()` → `PRAGMA wal_checkpoint(TRUNCATE)` → `close()`, and the staging dir after a real
  exit-0 ingest contains **`corpus.db.staging` alone** (53 248 B, no `-wal`, no `-shm`). My hypothesis that
  `os.Rename` orphans a live `corpus.db.staging-wal` — mission plaintext under a name no later
  `ShredCorpusFile(stagePath)` can compute — **did not reproduce on the ordinary path.**
  ⚠️ **But `wal_checkpoint(TRUNCATE)`'s return row is never read** (`corpus.py:136`), and that pragma reports
  `(busy, log, checkpointed)` rather than raising — this family's own law (*sqlite's integrity pragmas do not
  fail, they return prose in a row*) and exactly what `24SPILL-P37` fixed on the Go side. A busy checkpoint
  leaves the WAL populated and the orphan becomes reachable. **Not filed: I could not produce the
  contention, so this is an unmeasured precondition, not a finding.** Named here so it is not re-derived.
- **No cross-mission corpus contamination through the shared WAL index** — three sequential ingests, each
  `/v1/library` read served exactly and only the current mission's two chunks. ⚠️ **Weak probe, see §1** —
  the shared WAL held only schema pages, so this zero is not evidence of the general property.
- **No superseded mission plaintext on durable storage in the staging dir**, before or after clean shutdown
  (canary counts 0/0/1 across `corpus.db`, `-wal`, `-shm`). The prior corpora survive on **unlinked inodes**,
  which is §1's finding, not a filesystem-readable residue.
- **`PRAGMA integrity_check` = `ok`** on the promoted `corpus.db` at every measurement, including after the
  three-deep connection leak and after clean shutdown.
- **`WorkingPlaintextGone` is NOT called on the staging corpus path** — its only caller is
  `sealed_open.go:676` on `s.sealed.WorkPath()`. I had hypothesised the `24ZERO-P3` shape (the observation
  reporting "gone" about an unlinked-but-open inode, since `Lstat` sees no directory entry). **It does not
  apply here** because the observation is never pointed at this path. Recorded so the next pass does not
  re-derive it — ⚠️ though it *would* apply verbatim if a fix for §1 pointed `WorkingPlaintextGone` at a
  path whose inode is still held open.

---

## PROBE CLASSES RUN THIS PASS: 5

1. ⭐ **VARY THE NETWORK SHAPE, NOT THE DIAL.** A denial proven on TCP is a sample; the class is
   {TCP, UDP, DNS, HTTP, inbound bind, AF_UNIX} × {inside scratch, outside scratch}. This is pass 112's
   *the act chooses the sentence* law pointed at a containment boundary instead of at an error message.
   **Found nothing — and that is now a much wider nothing than pass 106's.**
2. ⭐ **THE OBJECT THAT LEAVES THE SYSTEM.** For every seam that swaps a live handle, ask what happens to
   the one that was replaced. Every arm is written about the arriving object because that is the one the
   API can still reach. **This produced `24SPILL-P50`.**
3. ⭐ **CARRY A FIXED LAW TO ITS SIBLING VERB.** `24STAGE-P2` taught "this verb names no sidecar" and the fix
   went to every *destruction*. `os.Rename` is a *relocation* and names no sidecar either. The class is
   {verbs that operate on a database path}, and the fix covered a sample of it.
4. **THE OPERATOR-SUPPLIED SURFACE, DRIVEN FOR REAL.** The full auth × route × method sweep and the
   traversal family, with a positive control proving the token works before any 401 is read as evidence.
5. **THE REPEATED ORDINARY OPERATION.** Not one ingest but three, because a leak, an accretion and an
   unbounded growth are invisible to any probe that runs the happy path once. `RULING-H1-SCOPE` (b)'s
   "no adversary" reach is usually reached by *repetition*, not by cleverness.

**ON MY OWN COVERAGE.** Classes 1 and 4 are re-executions of known tripwire recipes, widened. Classes 2, 3
and 5 are new and all three came from the same move: reading the *fix comments* in `provision_ingest.go` as
a statement of what the builder was thinking about, and then asking what the adjacent line does that the
comment does not cover. That file is the most heavily annotated in the tree and the density of its prose is
what made the gap findable — **the fixes are all correct and each one names its own law; the defect is in
the verb none of the laws were carried to.** ⚠️ **The pass ran no adversarial probe at all** — every
measurement here is ordinary operation. That asymmetry is the shape of my blind spot this pass, and it is
the opposite of the one pass 110 recorded.

**§4b (the intent pass) — NOT RE-RUN.** I did re-read `docs/00` §3 and §5 **from the file** before grading
`24SPILL-P50`, and they read as I had them, so there is no drift in myself to report. The full unit-by-unit
justification trace is not due — `RULING-H1-SCOPE` is six commits old and the loop has still not worked
through its partition.

**STANDING, UNCHANGED AND NOT OPENED THIS PASS:** `H-p114-1` (is `cmd/scd/main.go:516`'s unsealed reload
meant to accept an unattested corpus artefact? — measured at 114: `ReopenUnsealed` refused 0 of 17 damaged
incoming artefacts). ⚠️ **§1's finding is at the same function and does not answer that question** — it is
about the store that departs, not the artefact that arrives.
