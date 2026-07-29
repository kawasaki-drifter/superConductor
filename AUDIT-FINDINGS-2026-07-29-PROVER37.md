# PROVER pass 37 — out-of-loop falsification

**HEAD audited:** `24a39f6` (delta from pass 36's `0b463b8` = the 24ZERO-P3 acceptance + the builder's
`declaredIndex` #23 obs line).
**Unit accepted since last pass:** `gates/zeroize-plaintext` — the crypto-shred's THIRD half
(`SealedStore.ShredHalf`), 13/13 mutants RED, `G-PT-a … G-PT-i`.
**Toolchain:** Go 1.26.4, macOS 25.5.0 (M5). All verdicts **RUN**, in a throwaway `git clone` at
`/tmp/prover37`; probes torn down; the live tree carries only this file and the `OPEN-FINDINGS.md` rows.

---

## 0. What the unit claims, and where I dug

`cmd/scd/main.go:239-245` calls itself *"the COMPLETE crypto-shred, as ONE composition over THREE halves"*:
the SE wrapping key, the wrapped-DEK blob, and the mission's working plaintext. `core/cryptoshred` composes
them honestly — every half attempted, each observed independently, `nil` returned **iff** every half was
observed gone. The gates drive all of that, and I confirmed by control probe that the third half genuinely
works (below).

The composition is sound. **The SET is not.** §1 of `PROMPT-PROVE` says the seam between two units is owned
and gated by neither; the seam here is *"which durable homes does the mission's plaintext actually have,
and which of them does a half name?"* — a question `core/cryptoshred` cannot ask (it is handed the halves)
and `gates/zeroize-plaintext` does not ask (its CONTRACT never uses the words *staging* or *corpus*; I
grepped it).

The answer, measured: **there is a fourth home, on durable storage, that no half names.**

---

## 1. 24STAGE-P1 (HIGH) — the provisioned corpus's plaintext staging file survives a `Shred` that returns `nil`

### Where

- `cmd/scd/provision_ingest.go:49` — `stagePath := filepath.Join(s.provisionStagingDir, "corpus.db")`
- `cmd/scd/provision_ingest.go:66` — `os.Rename(tmpPath, stagePath)` **promotes** it: mission content, in
  the clear, on durable storage
- `cmd/scd/main.go:172-193` — the sealed reopen closure. `ShredCorpusFile(stagingCorpusPath)` at **:188** is
  the *only* thing in the product that destroys it, and it is reached **only past `if st == nil { return
  nil, rerr }` at :175**
- `services/knowledge/sealed_open.go:60-118` — `ReopenCorpus` has **six** early exits that return
  `nil, err`: unreadable corpus (:63), empty corpus (:68), staging write (:89), `Open` (:94),
  `InstallAnchorKey` (:103), `carryRecord` (:112)
- `cmd/scd/main.go:243-245` × `services/knowledge/sealed_open.go:280-305` — the three-half composition and
  `ShredHalf`. `Gone` observes `WorkPath()`'s working set **and** the scratch mount. Neither is the staging
  dir.

### The property claimed

`docs/00-PRODUCT.md` §3: *"**Scope is total under one key** … the single SE-wrapped DEK seals BOTH stores
(provisioned corpus + append-only record) and the loadout refs, so **one zeroize renders the whole
workspace unrecoverable**."*
`cmd/scd/main.go:239` restates it as *"the COMPLETE crypto-shred"*.

### The effect measured

Probe: `cmd/scd`'s sealed reopen closure (`main.go:172-193`) and its zeroize composition
(`main.go:243-245`) replicated **verbatim in shape** against a real `OpenSealed` mission with a real
hdiutil RAM scratch. A promoted staging corpus carries the canary
`PROVER37-MISSION-CANARY-a1b2c3d4-DO-NOT-LEAK`. The reopen is made to take one of its six fail-closed
exits (`Open`).

```
P1: scratch = /Volumes/sc-prover37-fa5fef1b
P1 MEASURED reopen: store=false err=knowledge: reopen: open reopened working store:
      knowledge: schema "/Volumes/sc-prover37-fa5fef1b/work.reopen.db": file is not a database (26)
P1 MEASURED after failed reopen: staging corpus …/staging/corpus.db readable=true canary=true (4156 bytes)
P1 MEASURED Shred over the THREE-half composition = <nil>   (Survived=[])
P1 MEASURED after zeroize: staging corpus readable=true canary=true (4156 bytes)
P1 CONTROL: scratch /Volumes/sc-prover37-fa5fef1b is gone — the third half worked
```

`cryptoshred.Shred(...) = <nil>` → `/v1/operator/zeroize` answers **`200 {"zeroized":true}`** →
`handleProvisionIngest` had already answered **500** *"ingest staged but the served store could not be
reopened"* — and the mission's corpus is sitting in the clear at `<staging>/corpus.db`. The **CONTROL line
is the point**: the third half did its job perfectly. This is not a broken half. It is a missing one.

**Reach — the staging corpus is on durable disk, unshredded, on every one of these:**

1. any of `ReopenCorpus`'s six fail-closed exits (500 to the operator, corpus promoted and durable);
2. `ShredCorpusFile` itself failing (`main.go:188` — the case the 24ZERO-P3 fix added a *report* for, but
   no *remedy*: the operator's only remedy is zeroize, and zeroize does not cover it);
3. process death, power loss or capture in the window between the `os.Rename` promote (:66) and the shred
   (:188);
4. **nothing at boot ever sweeps it** — `provisionStagingDir` appears in exactly one function in the whole
   product (`grep -rn provisionStagingDir cmd/ services/`: `main.go:83/97/161`, `provision_ingest.go:30/49`
   — declaration, flag, wiring, and the handler. No boot sweep, no `Close`, no zeroize).

**Deployment reachability:** requires `--provision-staging-dir` **and** `--mission-key-file`. That pair is
not what `scripts/run.sh` launches today (it ingests straight to `.run/store.db` unsealed and passes
neither), so this is **latent on the `just run` box** — but it is exactly the Phase-4 posture `docs/01` §4
names (*"provision while briefly online, then run dark"*), it is what `docs/07` §3 specifies, and
`gates/provision-reopen/g_reopen_store_sealed_test.go:63-75` boots scd with **both flags together**. It is
a supported, gated deployment posture, not a hypothetical.

### Why the gate and its mutants both missed it

`docs/06` §0 — **the unit was scoped to the composition, not to the extension of "mission plaintext."**
`gates/zeroize-plaintext/CONTRACT.md` is a rigorous document about whether the third half *observes*
correctly; the strings `staging` and `corpus` do not appear in it. Every one of the 13 mutants perturbs a
half's `Destroy`/`Gone`/report — none can express *"a home of the plaintext has no half at all,"* because a
mutant mutates what is there. **A missing half is not a mutable line.** And the seam is a two-unit join
(`cmd/scd` owns the staging lifecycle, `services/knowledge` owns the shred) compared by nothing.

### Fix shape — properties, for the reviewer to gate

1. **The shred's scope is the extension of "mission plaintext", not a fixed list of three.** Every durable
   path the product writes mission content to is a half of the same composition, or is provably destroyed
   before the composition runs.
2. **A promoted staging corpus is destroyed on *every* exit of the reopen, not only the committed one** —
   the six `nil, err` exits are precisely where it survives today.
3. **Gateable by effect:** with a sealed mission + a staging dir, drive a reopen that fails, fire the
   composition, and assert the canary is unreadable at the staging path. *"The reopen fails before
   `ShredCorpusFile`"* is the mutant that must go RED.
4. **Secondary, docs/00-anchored (LOW on its own, listed so it is not lost):** `docs/00` §3 names *"the
   loadout refs"* as sealed under the same key. `cmd/scd/main.go:98/161` and
   `provision_refresh_dark.go:35-47` keep the loadout manifest as a plaintext JSON file on durable disk,
   never sealed and never a shred half. Either it is in scope and becomes one, or `docs/00` §3's sentence
   should stop naming it. Not measured for content sensitivity — it is model names + digests, not mission
   content.

---

## 2. 24STAGE-P2 (MED) — the plaintext staging temp is cleaned with a bare `os.Remove`: no overwrite, no sidecars, error discarded

### Where

- `cmd/scd/provision_ingest.go:52` — `tmpPath := stagePath + ".staging"`, where the separate ingestion
  program writes the mission's corpus
- `:53`, `:60`, `:67` — **three** call sites, all `_ = os.Remove(tmpPath)`
- against `services/knowledge/seal_db.go:103` — `ShredCorpusFile`, which the project **exports for exactly
  this caller**: *"the exported form of `shredDBFiles` for a caller OUTSIDE this package that must destroy a
  plaintext corpus file it is done with"*
- and `seal_db.go:32-38` — *"a bare `os.Remove` unlinks but the bytes survive until overwritten"*

### The property claimed

The unit just accepted (`24ZERO-P3`) exists because destructions of mission plaintext returned nothing and
so could not be observed. `seal_db.go:105-113` states the sidecar rule in the product's own voice:
*"sqlite writes pages to a rollback journal or WAL, so shredding only the main file leaves recoverable
plaintext in the sidecar — the crypto-shred hole this closes."*

**This is that hole, one file over, on all three call sites, and the 24ZERO-P3 sweep did not reach it.**

### The effect measured

A sqlite writer in `ingestion/corpus.py`'s exact shape (`journal_mode=WAL`, one `BEGIN`, `INSERT`s of
document text) is `SIGKILL`ed mid-transaction — the ingest.sh crash / power-loss / operator-`^C` case. Then
the product's own cleanup is applied **verbatim** (`os.Remove(tmpPath)`):

```
--- after SIGKILL mid-transaction ---
-rw-r--r--  4096      corpus.db.staging          canary_hits=0
-rw-r--r--  32768     corpus.db.staging-shm      canary_hits=0
-rw-r--r--  1330792   corpus.db.staging-wal      canary_hits=476
--- apply provision_ingest.go:53/60 cleanup VERBATIM: _ = os.Remove(tmpPath) ---
--- survivors on DURABLE storage ---
-rw-r--r--  32768     corpus.db.staging-shm      canary_hits=0
-rw-r--r--  1330792   corpus.db.staging-wal      canary_hits=476
--- readable mission plaintext in the survivor ---
s67PROVER37-MISSION-DOC-CANARY classified paragraph 678C
s66PROVER37-MISSION-DOC-CANARY classified paragraph 668B
s65PROVER37-MISSION-DOC-CANARY classified paragraph 658A
```

**1.33 MB of the mission's document text, 476 canary hits, on durable storage, mode `0644`, surviving the
product's own cleanup.** Three separate defects in one line: (a) the sidecars are not named; (b) the main
file is unlinked without the overwrite `shredFile` exists to do; (c) the error is discarded, so even a
total failure is silent.

**Honest bound / what I could NOT show:** `ingestion/ingest.py` raises **every** fail-closed refusal
*before* `corpus.write` (lines 52/110/117/132/159/180 all precede :182), so an ordinary **refused** ingest
writes nothing to `tmpPath` and there is nothing to leak. The leak needs the writer to die *during*
`corpus.write` — crash, `^C`, ENOSPC, power loss — which on a field appliance is the case the RAM scratch
was chosen for in the first place. Mode `0644` is the same class as the open `24SCRATCH-P1`, here on
**durable** storage rather than the `noowners` scratch.

### Why the gate and its mutants both missed it

The 24ZERO-P3 sweep was *"find the destructions that return void and give them an error"* — and
`os.Remove` **already returns an error**. It passes the shape test the round was looking for while
discarding the value, and `A04` (which greps for `|| true`) scans only justfile/pre-commit/scripts, so a Go
`_ =` swallow is invisible to it. No gate owns `provision_ingest.go`'s cleanup.

### Fix shape — properties

1. **Every destruction of a plaintext corpus file goes through the one function that overwrites, covers the
   sidecars, and reports** — `ShredCorpusFile`, which already exists and is already exported for this.
2. **Its error is not discarded on the ingest path** — a staging temp that could not be destroyed is at
   minimum logged, on the same principle `main.go:188` already applies to the promoted file.
3. **Gateable by effect:** leave a `<tmp>-wal` containing a canary beside the staging temp, run the
   cleanup, assert the canary is unrecoverable. *"Cleanup downgraded to `os.Remove` of the main file"* is
   the mutant that must go RED.

---

## 3. 24MUT-P5 (LOW, evidence defect) — the *other* count of the NO-RUNNABLE-MUTANT markings is stale, and it undercounts the tripwires my last two passes proved defective

### Where

`justfile:424` and `justfile:427` — the two sentences that summarise `just tripwire`'s teeth:

```
424:  The six names above marked NO RUNNABLE MUTANT are the tripwire teeth of this LIVE block that do
427:  them. (One more sits in the deterministic block above, marked PROSE ONLY: g-l22h-verify-noop,
```

### The property claimed

`justfile:426-427` states the marking's whole purpose: *"The marking is what stops the hardware day
discovering that \[the teeth do not exist] at the moment it needs them."* The summary is therefore the
operator-facing count of *how much of the tripwire set has no runnable mutant*.

### The effect measured

`just tripwire` in the clone, exit **0**, GREEN. `grep -c "NO RUNNABLE MUTANT"` over its output = **11**.

- **LIVE block (`:424`, "six"): CORRECT.** Six names on five lines — `g-prov-a-hollow-200`,
  `g-prov-a-promote-on-failure`, `g-prov-b-refresh-nonatomic`, `g-prov-c-dark-invents-lockout`,
  `g-oprt-b-engage-noop`, `g-oprt-b-engage-skips-gatematch`. This is the count the builder corrected at
  `c127005` (seven → six).
- **Deterministic block (`:427`, "One more"): WRONG.** **Five** lines carry the marking, not one:
  `record-tamper-EVIDENT (DDL)` (`g-l22h-verify-noop`, PROSE ONLY — the one the prose names),
  `injection-tag-at-ingest`, `antipattern-live-set` (three names: `a01`, `a02`, `a05`),
  `zeroize-crypto-shred (canary)`, and `seal-orphan-scratch-swept`. **Seven teeth on five lines against a
  claimed one.**

Total unmutated teeth: **13, summarised as 7.**

**Why it matters more than a typo:** the four undercounted deterministic lines include
`zeroize-crypto-shred (canary)` = `G-L23e`, the subject of the open **24CANARY-P1** (its "whole-volume"
scan walks a `t.TempDir()`), and `seal-orphan-scratch-swept` = `G-L23g`, the subject of the open
**24SWEEP-P1** (its sweep unmounts but never detaches; its own fixture is one of the leak sources). Both
are tripwires I proved defective in pass 36, and both are marked "no runnable mutant" on their own line
while the summary tells the reader there is one such line and it is a different one.

### Why the gate and its mutants both missed it

Identical to the defect the builder recorded at `24a39f6`, one sentence over: `G0.8` gates the per-line
markings **bidirectionally**, and nothing gates the prose that *counts* them. The builder's obs pass fixed
the LIVE count and did not look at the parenthetical three lines below it — which is the honest shape of a
by-hand fix to an ungated invariant.

### Fix shape — property

The summary is **produced by the observation**, not written beside it: `just tripwire` already counts the
tests it ran per line (24TRIP-P6): it should count its own `NO RUNNABLE MUTANT` markings the same way, per
block, so no hand-maintained number can go stale. Same principle the target already applies to executed
counts, applied to marking counts. *"A marking added without touching the summary"* is the mutant that must
go RED.

---

## 4. Cleared — what I probed and could NOT break

- **C1 — the third half itself.** Control probe in the same run as §1: after the composition,
  `/Volumes/sc-prover37-fa5fef1b` is gone (`ENOENT`) and `Shred` correctly returns `nil` for the halves it
  was given. `SealedStore.detachScratch` → `ramscratch_darwin.go:45` uses `hdiutil detach -force`, the call
  that actually releases the device. **The mission's own teardown is correct** — it is the *orphan sweep*
  (`24SWEEP-P1`, still OPEN) that downgrades to `diskutil unmount`.
- **C2 — `.staging` sidecars across the promote rename, clean path.** Hypothesis: `os.Rename` moves only
  the main file, orphaning `corpus.db.staging-wal`. **FALSE, measured:** `ingestion/corpus.py:137`'s
  `wal_checkpoint(TRUNCATE)` + `conn.close()` removes both sidecars *before* the rename.
  `mid: [corpus.db.staging, -shm, -wal] → after close: [corpus.db.staging] → after rename: [corpus.db]`.
  The clean success path is sound.
- **C3 — the ordinary fail-closed ingest refusal.** Every `IngestError` in `ingestion/ingest.py` is raised
  before `corpus.write` (:182), so a refused ingest leaves nothing behind. §2's leak is a *crash* window,
  not a refusal window, and I have said so above rather than overstating it.
- **C4 — `ReopenCorpus`'s stale-sidecar hygiene.** `cleanStage()` (`sealed_open.go:82-88`) removes
  `""/-wal/-shm/-journal` over the working stage path on every failure exit. That path is correct; it is
  the *staging dir on durable disk* that has no equivalent.

---

## 5. Standing tripwires (`PROMPT-PROVE` §3)

| tripwire | this pass | note |
|---|---|---|
| The seal fails closed | **RE-PROVEN, RUN** | `gates/L2.3`, `gates/provision-reopen` green in the full `just gates` run |
| The sandbox denies network | **RE-PROVEN, RUN** | `gates/L1.2` green; and re-measured directly in pass 35 (`NETWORK DENIED → PermissionError`). **It does not deny READ — `24SBOX-P1`, HIGH, OPEN, un-actioned 5 rounds** |
| Provenance never launders | **RE-PROVEN, RUN** | `gates/verbs-substance`, `gates/L3/*` green |
| The record is append-only | **RE-PROVEN, RUN** | `gates/L2.2` + the `g22g` DML tripwire green |
| No unauthenticated file read on loopback | **RE-PROVEN, RUN** | `gates/wire`, `gates/L4/*` green |

`just gates` in the clone: **exit 1, RED in exactly ONE place — `A03 = 14`**, the expected
governance-precedes-consumer ledger (`grounding.Validate`/`CanCiteAs`, `prompts.Names`, `agent.NewTool`,
`Unspotlight`, `MakeOrphanScratchForTest`, `plugin.Load`/`NewManifest`, and the six-symbol ephemeral seal
family). Every other gate dir `ok`, including `zeroize-plaintext` (7.307s) and `zeroize-shred`.
`just tripwire`: **exit 0, deterministic subset GREEN**, every line printing its own observed count.

**Standing re-measurement of `24SWEEP-P1`'s residue (pass 36 finding, still OPEN):**
`hdiutil info | grep -c "ram://"` = **359** before my gate run, **363** after it, `/Volumes/sc-*` mounted =
**0** before, **1** after. Trend across four measurements in ~30 hours: **345 → 349 → 359 → 363.** Every one
is an unmounted-but-attached RAM device the product or its fixtures created, and pass 36 recovered a
2026-07-26 canary from one by unprivileged `diskutil mount`. The accumulation is not slowing.

**And a single `just gates` run left a MOUNTED scratch behind**, which is the *opposite* leak:

```
/Volumes/sc-g-l23j-gate-probe-07af3539/
  -rw-r--r--   4096  work.db
  -rw-r--r--  32768  work.db-shm
  -rw-r--r--  98912  work.db-wal      # `CREATE TABLE record (…)` readable in the clear
```

Mode `0644` on all three — a live re-confirmation of the open **24SCRATCH-P1** (first-provision files are
world-readable; the `0600` reopen arm is an accident), now observed as the *steady-state residue of running
the suite*, not only inside a probe. No new row; recorded so the trend is visible.

---

## 6. Probe classes run this pass (`PROMPT-PROVE` §2 — the guard on my own blind spot)

1. **Scope-of-composition** *(new class)* — given a composition that calls itself COMPLETE over N halves,
   enumerate every durable home of the thing it destroys and ask which halves name them. → **24STAGE-P1**.
2. **Fail-closed-residue** *(new class)* — for each early exit of a fail-closed path, ask what stays on
   durable storage that the success path would have destroyed. Six exits in `ReopenCorpus`. → 24STAGE-P1.
3. **Crash-window** *(new class)* — `SIGKILL` the writer mid-transaction, then apply the product's *own*
   cleanup verbatim and grep the survivors for the canary. → **24STAGE-P2**.
4. **Defect-class recurrence** — take the class the accepted unit just closed and sweep the tree for the
   same shape at call sites the round did not touch. → the three `_ = os.Remove(tmpPath)` sites, and
   (for the round's *other* defect, the stale hand-maintained count) `justfile:427`. → **24MUT-P5**.
5. **docs/00 scope comparison** — the shred's actual extension vs `docs/00` §3's stated extension
   (*"whole workspace … and the loadout refs"*). → 24STAGE-P1 item 4.
6. **Control probe** — prove the accepted unit genuinely works in the same run, so the finding cannot be a
   vacuous artefact of a broken fixture. → C1.
7. **Negative probes, recorded** — sidecar-rename (C2), refusal-window (C3), stale-stage hygiene (C4).
8. **Standing tripwire re-measurement** — §4, incl. the `ram://` trend.

**Not run this pass, and why:** no `§4b` full intent pass (last was `24INTENT-Q2`; the `docs/00` §3 read
above was scoped to the shred). No LIVE-model probes (needs Ollama + loadout). No Secure-Enclave probes
(`-se-custody` needs a signed bundle) — both **unreachable-by-prover**, as in passes 32-36.

---

## 7. Honest statement of what this pass does and does not claim

There is **no OPEN finding against `core/cryptoshred` or `SealedStore.ShredHalf` from the classes run this
pass** — the composition and the third half are, as far as I could drive them, correct, and C1 says so from
the same run that produced §1. 24STAGE-P1 and 24STAGE-P2 are about the **set of halves** and the *other*
places mission plaintext lands, which are properties of `cmd/scd`'s wiring and of the `docs/00` §3 sentence
it is discharging, and which no gate in the tree currently owns. 24MUT-P5 is an evidence defect, not a
runtime one.

This is a claim about the probes listed in §6, not about the code.
