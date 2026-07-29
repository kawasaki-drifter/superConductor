# PROVER pass 38 — out-of-loop falsification

**HEAD audited:** `4597e00` (delta since pass 37's `24a39f6` = the reviewer round `81393b3`…`66741d8` +
the builder's 24STAGE-P1/P2 build `b570c01`…`4597e00`).
**Box:** macOS 25.5.0 (M5), Go 1.26.4, Ollama UP (`nomic-embed-text`, `olmo3-instruct:7b`).
**Method:** throwaway `git clone` at `/tmp/prover38`. Every verdict below was RUN, not read. Probes torn
down; the live tree carries only this file and the ledger rows.

---

## 0. Suite state, re-measured at this HEAD

| target | result |
|---|---|
| `just gates` | RED in **two** places: `A03 = 14` (the expected governance-precedes-consumer ledger) and **`gates/L2.3` `TestG_L23q_SweepReleasesTheDevice`** — the reviewer's new 24SWEEP-P1 gate, honestly RED at HEAD because the finding is unbuilt. Every other gate dir `ok`, incl. `zeroize-staging` 8.976s (6/6) and `provision-reopen` 7.911s. |
| `just tripwire` | exit 0; ten deterministic tripwires reported green. **One of those ten is false — see §3.** |
| `just mutants` | RED. `zeroize-staging`'s six gates have no recorded mutant (expected — the reviewer writes them at acceptance), plus the pre-existing backlog: `G12j`, `G-L22h`×5, `G-L23`×10, `GS1f`, `GS6d/e`, `guard-output`×9, `operator-runtime`×4, `provision`×3. |

**The accepted unit works on the path it was built for.** Control probe, real sealed `scd` + real ingestion
program + real operator grant, end to end:

```
STEP 1  scd up, sealed, staging=/tmp/p38-run/staging
STEP 2  ingest -> 200 {"ingested":true,"staging":"/tmp/p38-run/staging/corpus.db"}
STEP 3  canary sites while LIVE:
        HIT /Volumes/sc-p38-682b2189/work.reopen.db     hits=2  (the RAM scratch — correct)
STEP 4  ZEROIZE -> 200 {"zeroized":true}
STEP 5  canary sites AFTER the box said that:
        (nothing under any durable root the box touches)
```

`ReopenCorpus`'s destroy-on-every-exit leaves the staging dir **empty immediately after a successful
ingest** — the pass-37 leak is closed on the committed path. `ShredCorpusFile` on a non-existent
`tmpPath` correctly returns nil, so a first-ever ingest on a fresh box still succeeds (the fail-closed
refusal the builder added at `provision_ingest.go:74` does not brick provisioning). Both cleared by
execution.

**Three new OPEN findings, two of them HIGH.** None is a broken half; two are the same shape as the row
this round fixed — *the destruction's stated extension is not its real one* — one directory over and one
device layer down.

---

## 1. `24STAGE-P3` (HIGH) — the fourth half destroys and observes THROUGH symlinks, so a symlinked staging path is reported shredded while the corpus is readable at its target

**Where.** `services/knowledge/staging_shred.go:58` (`filepath.Walk` + `info.IsDir()` — the only
classification the traversal makes) × `:68` (`found = append(found, p)` — a symlink is an artefact) ×
`:107` (`shredFile(p)` — overwrite-then-unlink, applied to the link) × `:129` (`stagingPlaintextGone`
calls the **same** `stagingArtefacts`) × `cmd/scd/main.go:119-125` (the new BOOT SWEEP) ×
`cmd/scd/main.go:276` (the fourth half in the composition) × `gates/zeroize-staging/CONTRACT.md` §3
(*"`Gone` … must not consult, cache or be derived from whatever the destruction returned, and it must be
able to DISAGREE"*).

**The property claimed.** `staging_shred.go:34-39`, verbatim: *"IT ENUMERATES THE DIRECTORY RATHER THAN A
LIST OF NAMES, and that is the point of this unit … the extension of 'mission plaintext under the staging
dir' is taken to be the extension of 'the staging dir'."* And `:117-122`: the observation *"must be able
to DISAGREE"* with the destruction.

**The effect measured** (importable layer, `probe38c`, the product's own `StagingHalf` and
`cryptoshred.Shred`):

```
A. CONTROL — flat staging dir, the shape gates/zeroize-staging feeds it:
   Gone(before)=(false,<nil>)  Destroy()=<nil>  Gone(after)=(true,<nil>)  Shred=<nil>
   ground truth: no canary reachable through /tmp/p38c/flat            <- correct

B. a subdirectory (the unit's own stated reason for Walk over ReadDir):
   Gone(before)=(false,<nil>)  Destroy()=<nil>  Gone(after)=(true,<nil>)  Shred=<nil>
   ground truth: no canary reachable                                    <- correct

C. --provision-staging-dir is a SYMLINK to the real staging directory:
   Gone(before)=(false,<nil>)  Destroy()=<nil>  Gone(after)=(true,<nil>)  Shred=<nil>
   AFTER the zeroize above, at the REAL path /tmp/p38c/real-staging/corpus.db:
        readable=true  canary=true                                      <- FALSE {"zeroized":true}

D. staging dir holds a symlink pointing OUT of it:
   Destroy()=<nil>  Shred=<nil>
   the symlink's TARGET /tmp/p38c/outside/operator-notes.txt:
        readable=true content=",h\x11^l\xfa\x9c\xdc6\xdce\x1e\x8e\xbb\x17'…"   <- OVERWRITTEN
```

Case **C** is `24STAGE-P1` reproduced by the unit that fixes it: `Shred` returns `<nil>`, `Survived` is
empty, `/v1/operator/zeroize` answers `200 {"zeroized":true}`, and the mission's corpus is readable. The
mechanism: `filepath.Walk` lstats the root, sees a symlink (not a dir), hands it to the walk function as
a single artefact; `shredFile` unlinks **the link**; `stagingArtefacts` is then called again by
`stagingPlaintextGone`, gets `ErrNotExist` on the link, and returns `(nil, nil)` → *gone*.

Case **D** is the same root cause pointing outward: `shredFile` follows the link and **overwrites the
target with random bytes**, outside the directory the function is scoped to, and reports `nil`.

**And at the product level** (`probe38d`, the shipped `scd` binary, `--provision-staging-dir` = a symlink
to a data directory — the ordinary way a fixed config path is pointed at storage):

```
SETUP   --provision-staging-dir /tmp/p38d-run/staging -> /tmp/p38d-run/data-volume/staging
STEP 1  after the BOOT SWEEP: /tmp/p38d-run/staging exists=false
STEP 2  ingest -> 422 ingest refused (fail-closed): sqlite3.OperationalError: unable to open database file
STEP 3  ZEROIZE -> 200 {"zeroized":true}
```

The boot sweep the builder added this round **silently deletes the operator's staging path on every
boot** — `ShredStagingDir` returns `nil`, so the `log.Printf` guard never fires and nothing is said — after
which **every `provision/ingest` fails permanently**, and the operator-facing refusal blames the ingestion
pipeline's sqlite layer. The appliance is bricked for provisioning by a config shape it never rejected,
and the error points at the wrong subsystem.

**Why the gate and its mutant both missed it** (`docs/06` §0). Two structural reasons, and the second is
the interesting one:

1. **Every fixture is a flat directory of regular files.** `gates/zeroize-staging/CONTRACT.md` §4's six
   rows describe artefacts by *content* (`corpus.db` + `-wal` + `.staging` + `-wal`, each carrying a
   canary), never by *type*. The traversal's only classification is `IsDir()`; nothing ever hands it a
   third kind of entry, so the branch that would fail was never taken.
2. **The unit's stated safety property is what makes the two observers agree on the wrong answer.**
   `staging_shred.go:29-32` presents the shared traversal as the guarantee — *"the ONE traversal used by
   BOTH the destruction and the observation … an artefact can never be shredded but not looked for, or
   looked for but not shredded."* It buys that at the cost of the independence `CONTRACT.md` §3 demands:
   `Gone` cannot DISAGREE with `Destroy` about a *class of entry both misclassify*, because both ask the
   same function the same question. This is `pass 36`'s lesson recurring inside the unit written after
   it — *one proxy, three observers, no mutant* — with the proxy now shared **by design**.

**Reachability / blast radius.** No attacker needed: an operator-supplied flag value whose final
component is a symlink. Requires the Phase-4 posture (`--provision-staging-dir` + `--mission-key-file`),
the same bound `24STAGE-P1` carries — latent on the `just run` box, live on the posture `docs/01` §4 /
`docs/07` §3 specify and `gates/provision-reopen` boots. Three distinct consequences, in descending
likelihood: provisioning silently bricked at every boot (measured on the shipped binary); an operator
file outside the staging dir destroyed by the boot sweep (measured); a false `{"zeroized":true}` over
readable mission plaintext (measured at the importable layer — needs the link to exist at zeroize time,
which on a real box means created after the boot that would have eaten it).

**Fix property (for the reviewer to gate — not code).**
- The traversal must **classify** each entry, not merely test `IsDir()`. A symlink is not the plaintext it
  names: unlinking it must never be counted as destroying anything, and `Gone` must never read the
  disappearance of a link as the disappearance of a corpus.
- The destruction's reach must not exceed the directory it is scoped to. Overwriting a file outside
  `dir` because something inside `dir` pointed at it is the opposite of the property.
- **The observation must be able to disagree with the destruction about the SHAPE of the tree, not only
  its contents.** A gate proving `Gone` can disagree must feed it an entry class the destruction
  mishandles — which means the anti-vacuity control has to vary the *type* of entry, not just its bytes.
- The boot sweep must not silently alter an operator-supplied path: a sweep that removes the staging
  directory itself is a configuration refusal, not a success.

---

## 2. `24SWEEP-P2` (HIGH) — the orphan sweep enumerates MOUNT POINTS, so an attached-but-unmounted scratch is invisible to it forever; the verb-only fix `G-L23q` prescribes does not reach it

**Where.** `services/knowledge/scratch_sweep_darwin.go:22` (`filepath.Glob("/Volumes/sc-*")` — the
enumeration) × `:29` (`diskutil unmount force` — the release, `24SWEEP-P1`) ×
`services/knowledge/sealed_open.go:193-199` (the only caller; its `errs` are explicitly discarded —
`_ = e // caller's logger wires here`) × `gates/L2.3/g_l23q_device_released_test.go:105` (the gated
property: *"after `SweepOrphanedScratch` reports a volume detached, that volume's device is no longer
attached"*).

**The property claimed.** `scratch_sweep_darwin.go:12-15`: *"force-detaches **every** RAM-backed
working-DB volume left over from a prior mission … any `/Volumes/sc-*` that exists at startup CANNOT
belong to a live mission; it is an orphan … whose plaintext working WAL would otherwise sit mounted until
reboot."*

**The effect measured** (`probe38b` — a real RAM scratch, the product's own release verb, then the
**product's own** `SweepOrphanedScratch`):

```
STEP 1  scratch /dev/disk382 mounted at /Volumes/sc-p38b-orphan, canary written
STEP 2  product's release verb `diskutil unmount force` -> err=<nil>
        mount point /Volumes/sc-p38b-orphan is GONE   (the oracle the whole chain reads)
        device /dev/disk382 still attached: true
STEP 3  PRODUCT SweepOrphanedScratch() -> detached=[/Volumes/sc-p38-0f0b5a91] errs=[]
        did the sweep see our orphan? false
STEP 4  unprivileged remount -> <nil> (Volume sc-p38b-orphan on /dev/disk382 mounted)
        canary readable after the product's sweep: true
        content="mission working WAL PROVER38B-ORPHAN-CANARY-4c9e21"
```

**This is a different half from `24SWEEP-P1`.** That row is about the RELEASE verb, and `G-L23q`'s
failure message prescribes the remedy in one line: *"`diskutil unmount force` releases the MOUNT POINT;
`hdiutil detach -force` releases the DEVICE."* **A builder who swaps the verb passes `G-L23q` and changes
nothing here**, because the sweep still only ever looks at `/Volumes/sc-*`. An orphan that is already
unmounted — by the sweep's own current verb, by a gate's fixture teardown, by Finder, by any other tool —
is not merely released badly, it is **never seen again, on this boot or any future one**. Today's sweep
is the ratchet that manufactures exactly that state.

**In the wild, re-measured this pass:** **372** attached `ram://` devices on this box (345 at pass 36 →
363 at pass 37 → 372 now), **none of them mounted**, therefore none of them reachable by any future
sweep. Stated honestly: that 372 was read **after** this pass's own `just gates` run in the clone, and
roughly ten of the increment are that run's `sc-g-l23j-gate-probe-*` / `sc-orphan-fixture-*` pairs
(`/dev/disk360`–`383` are visibly alternating fixtures) — which is not noise to be netted out, it **is**
the accumulation mechanism: one suite run on a developer box leaks about ten permanently-unreachable
devices, and a fielded box leaks one per crashed mission. Sampled: `/dev/disk381` remounted
**unprivileged** at 20:37 — volume
`sc-p38-0f0b5a91`, a mission scratch from a probe daemon killed four minutes earlier, holding
`work.reopen.db`, `-shm`, `-wal` at `0600`, and `strings` returned the mission canary verbatim
(`PROVER38CANARY8F3A1D`, `PROVER38CANARY8F3A1D-B`). A `scd` booted in between ran
`SweepOrphanedScratch` as part of `OpenSealed` and the plaintext survived it.

**Why the gate and its mutant both missed it.** `G-L23q`'s fixture (`MakeOrphanScratchForTest`) creates a
**mounted** orphan and discards its cleanup, so the enumeration is never the thing under test — the gate
starts *after* the only step that fails. The finding is not in a branch the gate takes badly; it is in an
input class the gate never constructs. Same shape as `24STAGE-P3` above and as `24STAGE-P1` itself: **a
destruction is gated on the things it finds, never on whether finding them is the whole extension.**

**Reachability / blast radius.** Every crashed, killed or power-cut mission on every fielded box, plus
every orphan any previous sweep already converted. `docs/00` §1 makes capture-with-power-maintained a
design input, and an attached RAM device survives exactly that. Unprivileged recovery, one `diskutil
mount`.

**Fix property (for the reviewer to gate — not code).** The sweep's **enumeration** must be over the
same object its release verb acts on: RAM-backed devices, discovered from the device layer
(`hdiutil info`), not from `/Volumes`. A gate proving it must construct an orphan that is **attached and
unmounted before the sweep runs** — the state the product's own current behaviour produces — and prove
the sweep both finds and releases it. Second, `sealed_open.go:193-199` currently drops the sweep's error
list on the floor with a comment saying a caller will wire a logger; nothing does. A sweep that cannot
report a stuck orphan is `24ZERO-P2`'s shape in the one place that runs on every boot.

---

## 3. `24TRIP-P4` (MED) — `just tripwire` reports `seal-orphan-scratch-swept … green (1/1 EXECUTED this round)` over a property two rounds of measurement have falsified

**Where.** `justfile`'s deterministic tripwire block, the line
`seal-orphan-scratch-swept -> ./gates/L2.3/ TestG_L23g_OrphanScratchSwept [NO RUNNABLE MUTANT — 24MUT-P3]
green (1/1 EXECUTED this round)` × `gates/L2.3/g_l23g_orphan_sweep_test.go` (the referent, which reads
`os.Stat(/Volumes/…)`) × `gates/L2.3/g_l23q_device_released_test.go` (the gate that reds on the same
property, added this round).

**Measured this pass:** `just tripwire` exits 0 and prints that line as green, in the same clone where
`just gates` reds `TestG_L23q_SweepReleasesTheDevice` with *"the mount point is gone — but `/dev/disk381`
is STILL ATTACHED, still carrying the mission's decrypted plaintext. Unprivileged recovery: YES."*

The tripwire's **referent was never re-pointed** when its property was falsified. `G-L23g` observes the
mount-point proxy pass 36 showed to be the wrong oracle; the reviewer's correct response was to author a
new gate rather than re-aim the tripwire, so the round's own tripwire report now asserts green over a
property that is false at the same HEAD, by the project's own measurement. The tripwire also still
carries `NO RUNNABLE MUTANT — 24MUT-P3`, so nothing certifies it either.

This is the `24TRIP` family's own subject — *the tripwire declaration is a name, and a name can outlive
its referent's meaning* — recurring at the one place designed to catch it.

**Fix property.** When a gate is authored because an existing gate's oracle was falsified, the tripwire
line naming the old gate must move to the new one, or the round's report is a lie with a timestamp.
Whatever check enforces the tripwire index (`G0.9`/`G0.11`) needs a rule that a tripwire's referent
cannot be a test whose property has an open finding against it.

---

## 4. `24SBOX-P2` (MED, evidence) — the only observer of the HIGH row `24SBOX-P1` is a gate that no target runs

**Where.** `gates/L1.2/g12j_read_contained_test.go:1` (`//go:build livegate` — note: **not**
`gate && livegate`) × `justfile` `gates` recipe (`go test -tags gate …`, which cannot build it) ×
`justfile`'s live-tripwire block (eight entries; read-containment is not one of them; the listed sandbox
tripwire is `sandbox-denies-network → TestG12a`) × `gates/L1.2/mutants/` (seventeen files, none for
`g12j`).

`G1.2j` appears **nowhere in the repository outside its own file** — not in the justfile, not in `docs/`,
not in `gates/D0`'s tripwire index. `just mutants` sees it only to report `MISSING mutants for:
TestG12j_ReadContainedByEnforcement`; nothing anywhere **executes** it, so no round learns whether the
property holds.

**Measured** (run by hand, 2.37s, no LIVE model needed):

```
--- FAIL: TestG12j_ReadContainedByEnforcement (2.37s)
  the sandboxed job READ sibling-of-corpus-and-scratch … canary present=true
  the sandboxed job READ operator HOME at /Users/dave/.sc-g12j-canary-63692 … canary present=true
  the sandboxed job READ MOUNTED MISSION SCRATCH at /Volumes/sc-orphan-fixture-7e026123/work.db-wal … true
  … the canary … reached Result.Stdout, which is emitted as the `computed` answer.
```

So the gate is real, non-vacuous and honestly RED — `24SBOX-P1` (HIGH, OPEN, un-actioned **six** rounds)
is confirmed live at this HEAD by execution, including the mission-scratch read. The defect being
recorded here is not the gate; it is that the project's per-round evidence would be identical whether the
sandbox contained reads or not.

The asymmetry is the tell: `24SWEEP-P1`'s gate reds `just gates` every round and is impossible to ignore;
`24SBOX-P1`'s gate reds nothing, ever. Two HIGH rows of the same age, one visible per round and one
invisible, decided by a build tag.

**Fix property.** Read-containment belongs in the declared tripwire set with an exact run line, the way
`sandbox-denies-network` is, so that a round which does not execute it says **UNREACHABLE** rather than
saying nothing. (Prover note: `docs/06`/`PROMPT-PROVE` §3's tripwire list names *"the sandbox denies
network"*. On the evidence of `G1.2j` it should name read-containment too — the sandbox is the
`computed` verb's whole boundary, and reads out of it reach the operator as an answer.)

---

## 5. `24TERM-P1` (LOW) — `provision/ingest` returns a Python exception class and absolute filesystem paths to the operator

**Where.** `cmd/scd/provision_ingest.go:104` (`http.Error(w, "ingest refused (fail-closed): "+
lastLine(string(out)), 422)` — `out` is the ingestion program's `CombinedOutput`, whose last line is the
Python traceback's exception line) × the new 500 bodies at `:76`, `:98`, `:114`, `:151`, each
interpolating `serr.Error()` (absolute staging paths) × `docs/00` §5.

**Measured**, verbatim from the wire in `probe38d`:
`422 ingest refused (fail-closed): sqlite3.OperationalError: unable to open database file`, with the full
`Traceback (most recent call last): … /private/tmp/prover38/ingestion/corpus.py, line 101, in write` in
`scd.log`.

`docs/00` §5: *"**Corollary, and it is a hard rule:** no terminal, ever. Not in the recovery UI, **not in
an error message**, not as a stack trace leaking through a failure path."* The project already treats this
as governed for the COMPUTE path — `gates/L1.2/mutants/g12h-leak-traceback.sh` exists precisely to red a
raw traceback reaching `Result.Notice`. The ingest seam has no equivalent.

**Relationship to `24BUNDLE-P2` (MED, OPEN):** that row covers the **Swift** consumer — *"`App.swift:64`
stringifies every error into the UI including `WireError.http(Int, String)` whose payload is the raw
server body."* This is the **producer** half, and a builder discharging `24BUNDLE-P2` in Swift would not
touch it. Filed separately for that reason; if the operator prefers, fold it into `24BUNDLE-P2` as a
second site.

**Fix property.** An operator-facing refusal body carries a state the operator can act on. The
subprocess's stderr, the exception class and absolute filesystem paths belong in the log, not the
response.

---

## 6. Cleared — recorded so the next prover does not re-run them blind

- **The fourth half on its own path.** Flat staging dir, canary in `corpus.db` + `-wal`: destroyed,
  `Gone` agrees, ground-truth walk finds nothing. Control for §1.
- **Nested artefacts.** A canary one subdirectory down is found and destroyed — `filepath.Walk` over
  `ReadDir` does what the unit says it does, for directories.
- **`ReopenCorpus`'s destroy-on-every-exit.** Measured on the committed path: the staging dir is empty
  seconds after a successful ingest. Pass 37's leak is closed on that path.
- **`ShredCorpusFile` on a non-existent `tmpPath`.** Returns nil; the new fail-closed refusal at
  `provision_ingest.go:74` does not brick a first-ever ingest. (Worth stating: this was the obvious way
  for that fix to be catastrophic and it is not.)
- **The full end-to-end canary hunt.** Real sealed mission → real ingestion program → real signed zeroize
  → walk of the probe tree, `/tmp`, `$TMPDIR`, `~/.ollama/logs`, `/Volumes`, `/private/var/tmp` for
  anything written during the run: **no mission plaintext survives on the happy path**, on durable storage
  or in any log.
- **The resident embedder as a fifth home.** Mission text is POSTed to Ollama during ingest. Probed with
  a canary through `/api/embed`: `~/.ollama/` contains **no** copy — the server logs GIN request lines,
  not bodies. Not a durable home.
- **`ingestion/`'s own temp files.** No `tempfile`, `TemporaryDirectory`, `mkstemp` or `/tmp` write
  anywhere in `ingestion/`; the pipeline writes only the store path it is handed. `24STAGE-P2`'s
  survivors are its sqlite sidecars, which the fix now covers.
- **`scd`'s own log as a plaintext home.** No mission content reached `scd.log` in any probe.
- **The unreadable-staging-dir direction.** `stagingArtefacts` returns artefacts **alongside** the error
  and `stagingPlaintextGone` maps any error to `(false, err)` — *"I cannot tell" is never "it is gone"* is
  implemented as written.

---

## 7. Standing tripwires (§3)

| tripwire | verdict this pass |
|---|---|
| The seal fails closed | **HOLDS** — `TestG_L23[cdefm]` green by execution (2.895s). |
| The sandbox denies **network** | **HOLDS** — `TestG12a_NetworkDeniedByEnforcement` green by enforcement on real hardware. |
| The sandbox contains **reads** | **FALSIFIED** — `24SBOX-P1`, measured RED this pass (§4), open six rounds. Not currently a declared tripwire; §4 argues it should be. |
| Provenance never launders | **HOLDS** — `TestG12g_SandboxProvenanceIsComputedOnly` green, executed. |
| The record is append-only | **HOLDS** — `gates/L2.2` green. |
| No unauthenticated file read on the loopback API | **HOLDS** — `TestGStoreI_TraversalTagFailsClosed` green, executed. |
| *"One zeroize renders the whole workspace unrecoverable"* (`docs/00` §3) | **FALSIFIED, three ways at this HEAD**: `24SWEEP-P1` (open, now gated RED), **`24SWEEP-P2`** (§2, new), **`24STAGE-P3`** (§1, new). |

Unreachable-by-prover this pass, unchanged: LIVE-model tier behaviour, Secure-Enclave custody
(`-se-custody` needs the signed bundle), and everything behind `24BUNDLE-P1`.

---

## 8. Probe classes run

`entry-type vs entry-content` (**new** — vary the *kind* of filesystem object a traversal meets, not its
bytes) · `enumeration vs release` (**new** — separate "what does it find" from "what does it do with what
it found") · scope-of-composition (does the fix's own extension hold one level out) · end-to-end canary
hunt across every durable root · control probe (the same measurement on the path that works) · in-the-wild
residue re-measurement · target-reachability audit (which gates any target actually executes) ·
declaration-vs-referent (does the tripwire name still mean what it meant) · `docs/00` clause comparison ·
nine negative probes (§6).

**Not run:** the full §4b intent pass was performed as a self-check only (`docs/00` re-read from the file
first; my working summary of the intent matched it — no self-drift to record, and no drift candidate in
this delta: the fourth half reaches `docs/00` §3 directly, in one link). LIVE-model and Secure-Enclave
probes remain **unreachable-by-prover**.

**Probe teardown.** `/tmp/prover38`, `/tmp/p38-run`, `/tmp/p38c`, `/tmp/p38d-run` removed. Every RAM
device this pass's **probes** created was detached with `hdiutil detach -force` and verified gone
(`probe38b`'s `/dev/disk382` in-run, the mission scratches `sc-p38-*` afterwards — final count 373, i.e.
the probes' own devices are all released). The devices this pass's **gate suite run** leaked
(`sc-g-l23j-gate-probe-*`, `sc-orphan-fixture-*`) were deliberately left in place along with the
pre-existing residue: they are `24SWEEP-P2`'s evidence, and detaching them by hand would erase the one
artefact that shows the rate.
