# CONTRACT — the crypto-shred's FOURTH half: the mission's PROMOTED STAGING corpus

**Authored by the reviewer, 2026-07-29, BEFORE any implementation exists.** OPEN-FINDINGS `24STAGE-P1`
(HIGH, prover pass 37) and `24STAGE-P2` (MED, same pass). Nothing here restates `docs/`; it references it.
It is the third in a line — `gates/zeroize-shred` (the composition), `gates/zeroize-plaintext` (the third
half), this (the fourth) — and it does not re-argue `gates/zeroize-shred/CONTRACT.md` §2, which is why the
observation goes in a package the gates can import rather than in a `main` closure.

---

## 1. The defect this unit exists for

`24ZERO-P3` finished with a crypto-shred that is a **complete and correct composition over three halves**.
The prover's pass 37 confirmed all three work. Then it asked a different question — *is three all of them?*

`cmd/scd/provision_ingest.go:49` names `<staging>/corpus.db`; `:66` `os.Rename`s the ingested corpus onto
it. **That is mission plaintext promoted to DURABLE storage.** No half names it, nothing at boot sweeps it,
and `provisionStagingDir` occurs in exactly one function in the whole product.

**MEASURED (prover pass 37, RUN, real `OpenSealed` + real hdiutil RAM scratch):**

| what was run | result |
|---|---|
| a `ReopenCorpus` that takes one of its six fail-closed exits | `err = knowledge: reopen: … file is not a database (26)`, `store=false` |
| the staging corpus, after that failure | `<staging>/corpus.db readable=true canary=true (4156 bytes)` |
| the full composition, all three halves | **`cryptoshred.Shred(...) = <nil>`, `Survived=[]`** → `200 {"zeroized":true}` |
| the canary, after the zeroize the operator was told succeeded | **still readable at the staging path** |
| CONTROL, same run: the mission scratch `/Volumes/sc-prover37-fa5fef1b` | **gone — the third half worked perfectly** |

**This is not a broken half. It is a missing one**, and the distinction is the whole finding: every one of
`24ZERO-P3`'s thirteen mutants perturbs some half's `Destroy`/`Gone`/report, and **a missing half is not a
mutable line.** A contract that enumerates N things to destroy needs a separate check that N is the whole
extension of "mission plaintext" — nothing in this repo had one.

`docs/00` §3, verbatim: *"the single SE-wrapped DEK seals BOTH stores (provisioned corpus + append-only
record) … so **one zeroize renders the whole workspace unrecoverable**."*

### And the same directory leaks a second way (`24STAGE-P2`)

`provision_ingest.go` cleans the separate ingestion program's temp corpus with `_ = os.Remove(tmpPath)` at
**three** call sites (`:53`, `:60`, `:67`). **MEASURED:** a sqlite writer in `ingestion/corpus.py`'s exact
shape, `SIGKILL`ed mid-transaction, then the product's own cleanup applied verbatim — survivors on durable
storage: **`corpus.db.staging-wal` 1330792 bytes, `canary_hits=476`, mode `-rw-r--r--`**, and
`corpus.db.staging-shm` 32768 bytes, with the mission's document text recoverable by `strings`.

Three defects in one line: the **sidecars** are not named, the main file is unlinked **without the
overwrite** `shredFile` exists to do, and the **error is discarded** so a total failure is silent.

**Why the 24ZERO-P3 sweep did not reach it, and this is the reusable part:** that round's rule was *"find
the destructions that return `void` and give them an error."* **`os.Remove` already returns one.** It passes
a shape test looking for void returns while discarding the value at the call site — and `A04`, the project's
own swallowed-error detector, greps only `justfile`, `.pre-commit-config.yaml` and `scripts/`, so the
identical antipattern written in Go is outside its scan domain entirely.

**Honest bound, carried from the rows and not softened:** `24STAGE-P1` needs `--provision-staging-dir` AND
`--mission-key-file` together, which is not what `scripts/run.sh` launches today — so it is LATENT on the
`just run` box. It is the Phase-4 posture `docs/01` §4 and `docs/07` §3 specify, and
`gates/provision-reopen/g_reopen_store_sealed_test.go:63-75` already boots `scd` with both flags together.
`24STAGE-P2` needs the writer to die DURING `corpus.write` — every `IngestError` in `ingestion/ingest.py`
is raised before it, so an ordinary refused ingest writes nothing and leaks nothing.

---

## 2. Where the decisions go

The staging directory's lifecycle lives in `cmd/scd`, which nothing can import; the shred lives in
`services/knowledge`, which everything can. That two-unit seam, compared by nothing, is the second reason
the finding survived (the first being that a missing half is not mutable). So the DESTRUCTION and the
OBSERVATION both go in `services/knowledge`, and what lands in `main` is a call site.

**A design decision, recorded so it can be contested.** The alternative shape — have `ReopenCorpus` destroy
its input on every exit — is *also* required below, but it is not sufficient on its own and must not be the
only fix: the promote happens before the reopen is ever called, so process death between the two leaves the
corpus with no destroyer at all. The half is what makes the zeroize whole; the reopen obligation closes the
window in between. **Both, or the finding is only half closed.**

---

## 3. FROZEN — `services/knowledge`

```go
// ShredStagingDir destroys every mission-plaintext artefact under the provisioning staging directory:
// the promoted corpus, any partially-written temp corpus the separate ingestion program left behind,
// and EVERY sqlite sidecar of each (-wal, -shm, -journal). Destruction is shredFile's — overwrite,
// then unlink — not a bare os.Remove.
//
// Its error is never discarded: it names every path that was still there afterwards. It returns nil IF
// AND ONLY IF nothing carrying mission content remains anywhere under dir. A dir that does not exist is
// nil (nothing is there, which is the question being asked); a dir that cannot be read is an error,
// because "I could not look" is never "it is gone".
func ShredStagingDir(dir string) error

// StagingHalf returns the provisioning staging directory as the crypto-shred's FOURTH half.
//
//	Name    "provisioned staging corpus"  — operator-facing, verbatim, in the 500 body
//	Destroy ShredStagingDir(dir)
//	Gone    an INDEPENDENT observation    — nothing carrying mission content remains under dir.
//	                                        It must not consult, cache or be derived from what the
//	                                        destruction returned; it must be able to DISAGREE.
func StagingHalf(dir string) cryptoshred.Half
```

### And one amendment to an already-frozen signature

```go
// ReopenCorpus additionally destroys the plaintext corpus at corpusPath on EVERY exit — the committed
// one and all six fail-closed refusals — via ShredCorpusFile. That file is mission plaintext the caller
// promoted onto durable storage; a refusal that leaves it readable is the fail-closed path leaking the
// thing the seal exists for. The shred's failure does not mask the reopen's error: a reopen that
// succeeded and could not shred its input returns the shred error; a reopen that failed returns its own
// error, with the shred failure joined to it.
func (s *SealedStore) ReopenCorpus(corpusPath string) (*SealedStore, error)   // signature UNCHANGED
```

**This changes behaviour, not shape, and the cost is stated rather than discovered later:** a corrupt
staging corpus is destroyed instead of being left for the operator to inspect. That is the correct trade on
an appliance whose threat model is capture (`docs/00` §1) — the alternative is readable mission plaintext
surviving a refusal — but it IS a trade, and if an operator ever needs a failed ingest preserved, the place
to record that is here and not in a quiet exception.

### The caller obligations this contract also freezes

**`cmd/scd/main.go`.** `shredEffect`'s composition gains `knowledge.StagingHalf(provisionStagingDir)` as a
fourth half whenever a staging dir is configured. A configured staging dir with no half is the finding.

**`cmd/scd/main.go`, at boot.** Before a mission is provisioned, the staging dir is swept —
`ShredStagingDir`, error reported, not `_ = `. Today nothing sweeps it, so a corpus promoted by a run that
died before its reopen survives across restarts indefinitely.

**`cmd/scd/provision_ingest.go`.** The three `_ = os.Remove(tmpPath)` become `ShredCorpusFile(tmpPath)`
with the error handled. `os.Remove` names no sidecar, performs no overwrite, and discarding its value is
`24STAGE-P2` in one character.

---

## 4. What these gates observe

| the input | result | gate |
|---|---|---|
| a staging dir holding `corpus.db` + `-wal` + `corpus.db.staging` + `-wal`, each carrying a canary | `nil`, and a WALK of the whole dir finds zero canary bytes in any file | `G-STG-a` |
| a staging dir with an artefact that cannot be unlinked | error naming that path; it is still there; the OTHER artefacts are destroyed anyway | `G-STG-b` |
| `StagingHalf(dir).Gone` with a canary-bearing corpus present, then after `Destroy` | `(false, nil)` then `(true, nil)` | `G-STG-c` |
| **the finding, end to end at the importable layer**: a real sealed mission, a promoted staging corpus with a canary, a `ReopenCorpus` driven to FAIL, then the full composition | the composition's verdict and the canary AGREE — `nil` only if the canary is unreadable at the staging path | `G-STG-d` |
| **the boot sweep**: a canary-bearing corpus left in the staging dir by a prior run, then a real `scd` sealed boot | the canary is not readable after the daemon has come up | `G-STG-e` |
| a `ReopenCorpus` that REFUSES, at the importable layer | the input corpus is destroyed anyway | `G-STG-f` |

Row 1 is `24STAGE-P2`: it fails on the `-wal` alone, which is where the 1330792 bytes actually were, and it
searches the directory rather than reasoning about which files ought to be there (`G-L23e`'s discipline —
*"don't reason where plaintext might be; search for it"*). Row 2 is the discarded error and it also pins
that a failure on one artefact does not abandon the others — half a shred reported honestly beats no shred
reported honestly. Row 4 is `24STAGE-P1` reproduced: **the mutant that must red it is "the reopen fails
before `ShredCorpusFile`"**, which is HEAD.

### Anti-vacuity — stated, because three of these gates could be satisfied by an appliance that cannot work

- `ShredStagingDir` that always errors satisfies row 2, and `Gone` hard-wired to `false` satisfies half of
  row 3. Rows 1 and 3's second half are the controls: a healthy staging dir must shred cleanly and be
  observed clean. An appliance that can never complete a zeroize is the WORSE version of this finding.
- `ReopenCorpus` that destroys its input and then always refuses satisfies row 6. `gates/provision-reopen`
  `G-REOPEN-c`/`-e`/`-f` remain the controls for the reopen actually working; this unit does not restate
  them, and a fix that reds any of them is not a fix.

## 5. What these gates do NOT observe

- **`shredEffect`'s composition in `cmd/scd/main.go` gaining the fourth half.** `package main` cannot be
  imported. `G-STG-d` observes the layer directly beneath it — the composition over the halves, one of
  which is now the staging dir — and `G-STG-e` observes the shipped binary's BOOT behaviour end-to-end,
  which is the closest any gate in this repo gets to the wiring. Between them the un-observed residual is a
  single argument in a slice literal. **Said out loud rather than implied**, the same residual
  `gates/zeroize-shred` §4 and `gates/provision-dek` §2 carry.
- **The `ingestion/` python writer.** `24STAGE-P2`'s survivors are produced by a separate program dying
  mid-transaction; what is gated here is that the product's CLEANUP destroys what that program leaves,
  whatever state it left it in. The gate builds those survivors directly rather than killing a python
  process, so it is deterministic and does not depend on an interpreter.
- **The `0644` mode on the surviving `-wal`.** That is `24SCRATCH-P1`'s class on durable storage and it is
  a separate OPEN row. A file that is destroyed has no mode; gating both here would tie this unit's green
  to a finding it does not fix.
- **`docs/00` §3's *"the loadout refs"* clause** (`24STAGE-P1` fix property 4, LOW). `cmd/scd/main.go:98`
  and `provision_refresh_dark.go:35-47` keep the loadout manifest as plaintext JSON on durable disk, never
  sealed and never a half. Either it is in scope and becomes one, or that clause should stop naming it —
  **that is an operator decision about what `docs/00` means, not a defect the reviewer may gate away**, and
  it is recorded here so it is not lost. `docs/00` outranks this contract.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-07-29 | Contract authored; `ShredStagingDir` and `StagingHalf` frozen before implementation, and `ReopenCorpus`'s destroy-on-every-exit obligation added to an already-frozen signature (behaviour, not shape). | OPEN-FINDINGS `24STAGE-P1` (HIGH) + `24STAGE-P2` (MED), prover pass 37. **The lesson this unit exists to install, and it is a reviewer defect: a CONTRACT that enumerates N things to destroy needs a separate check that N is the whole extension of the thing it is destroying.** `gates/zeroize-shred` and `gates/zeroize-plaintext` are both complete and correct against their own texts, and their texts were short by one half. Thirteen mutants all perturbed halves that existed. |
