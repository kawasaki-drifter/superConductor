# CENSUS — TRACKB-SEAL Session 1: every durable write outside the seal

**Session:** SESSION-TRACKB-SEAL.md Session 1, Step 1. **Mode:** ATTENDED (docs/03 §7 — the loop is retired).
**Property under census (docs/00 §1/§3):** *every mission-derived byte on the durable volume is either INSIDE
the seal or is never durably written — and a completed zeroize reaches everything that is.*

**Tripwire green before the first commit of this session:** `just tripwire` — deterministic subset GREEN, every
index line printed its own observed count.

---

## 1. Method — the perimeter is the LINKER's, not a list

The session brief names three members and then says *don't trust this list*. So the perimeter was derived, not
recalled, and it was derived the way `r51` requires (**the perimeter comes from the linker, not the import
list**):

```
go list -deps ./cmd/scd ./cmd/superd | grep '^superconductor/'   →  25 packages
```

No build tags, because **the shipped default is what's tested** (docs/03 §5) — so `verbs_prod.go` and
`compute_prod.go` are IN, which they would not be under `-tags gate`. The 25 package directories are the whole
census domain; `gates/`, `archive/`, `spikes/`, `eval/`, `packaging/`, `provisioning/` and `_test.go` are
outside it because the linker says so, not because I chose to skip them.

The write-surface sweep over exactly those 25 directories:

```
os.Create | os.OpenFile | os.WriteFile | os.Rename | os.MkdirTemp | os.CreateTemp
| artefact.OpenAppend | sql.Open                                    →  32 code sites
exec.Command | exec.CommandContext                                  →  12 sites, 3 of which are writers
```

**Platform selection was checked, not assumed:** `go list -f '{{.GoFiles}}' ./services/knowledge` reports
`ramscratch_darwin.go` only — `ramscratch_other.go`'s durable `os.MkdirTemp` fallback is `//go:build !darwin`
and is **not linked on the shipped platform**.

**The durable volume was measured, not assumed:**

```
df .          →  /dev/disk3s5  /System/Volumes/Data
df $TMPDIR    →  /dev/disk3s5  /System/Volumes/Data     ← the SAME device
```

`$TMPDIR` is not a scratch tier. It is the durable volume, carrying the sealed store, under a different name.
That single measurement is what makes §4 below a finding rather than a tidiness note.

## 2. Reconciliation against the ledger's three

| Ledger member | Status | Evidence |
|---|---|---|
| **staging corpus** (STAGE-P1) | **CONFIRMED LIVE — line moved** | The brief says `main.go:175`. At HEAD the early return is **`cmd/scd/main.go:370`**: `if st == nil { return nil, rerr }`, sitting **above** `knowledge.ShredCorpusFile(stagePath)` at `:384`. `provision_ingest.go:204` turns that into a 500 with `<staging>/corpus.db` — a **promoted, complete, plaintext** mission corpus — left on durable storage. `provision_ingest.go:56` is now `:53`/`:56`; the writer is the Python pipeline, not Go. |
| **operation log** (SPILL-P1) | **CONFIRMED FIXED — confirmed by reading, as the brief directs** | `provision_ingest.go:140` wraps the pipeline's whole `CombinedOutput` in `opaque.Wrap` before it reaches `log.Printf`. The child's output is **captured** (`cmd.CombinedOutput()`), not inherited, so `ingest.py`'s stderr never reaches fd 2 directly. |
| **second logger** (SPILL-P6) | **PARTIALLY FIXED — the named site is closed; the CHANNEL is not ruled** | The only `slog` in the entire linked perimeter is `services/guard/content.go:97/103`. Both its call sites (`:118`, `:129`) are now safe *at the value*: every error `content_ollama.go` composes out of the host's reply carries an `opaque.Ref` (`guardHostError`, `hostFailure`, `transportFailure`), so **every** renderer gets the withheld form. **But the channel it fed is `.run/target.log`, and that channel has 81 other `log.*` writers.** See §5. |

**Verdict on the list:** all three are real; one is live, one is closed, one is closed *at the site named* and
open *as a channel*. And the census found a member the list does not contain — §4.

## 3. The 32 write sites, ruled

Two legal end-states (Step 2): **(a) SEALED** — inside the seal, reached by zeroize; **(b) ELIMINATED** — never
durably written, or not mission-derived.

### (a) SEALED — ciphertext under the DEK, destroyed by zeroize

| Site | What |
|---|---|
| `services/knowledge/seal_db.go:764` | the sealed store, ciphertext |
| `services/seal/sealedstore.go:61`, `:69` | `<name>.db` / `<name>.db-wal`, ciphertext |
| `core/dekblob/dekblob.go:225` | the wrapped DEK blob — destroyed by `keyHalves` |

### (b) ELIMINATED — never durably written

| Site | Why |
|---|---|
| `services/knowledge/seal_db.go:729` | `work.db` on the RAM scratch. `sealed_open.go:298` **refuses to proceed** unless `scratchIsRAMBacked` — the elimination is enforced, not asserted. |
| `services/knowledge/sealed_open.go:169` | the reopen's fresh working file, same RAM scratch (`filepath.Dir(oldWork)`). |
| `services/knowledge/ramscratch_other.go:18` | `//go:build !darwin` — **not linked** on the shipped platform (verified via `go list`). |
| `services/knowledge/scratch_testseam.go:31` | RAM-scratch orphan fixture. |
| `services/knowledge/staging_links_*.go:48/61/92`, `seal_db.go:260` | not writers of new content — these are the **destruction** path's `O_WRONLY` overwrite opens. |

### (b) ELIMINATED — durable, but the bytes are not mission-derived

| Site | What | Why it is outside the perimeter |
|---|---|---|
| `cmd/scd/main.go:346`, `:526`, `:708` | `.run/token`, `.run/address`, `.run/pids` | appliance runtime state; identical in shape on a blank box |
| `core/capability/capability.go:205/208` | `.run/status.ledger` | build id + **capability names** — a closed product vocabulary (`persist()` marshals `{Build, Exercised[]}` and nothing else) |
| `cmd/superd/main.go:175`, `:333`, `:645/649` | `.run/superd-boot.log`, `.run/flight.jsonl`, `.run/served` | supervisor lifecycle: playbook IDs, RFC3339 timestamps, slot names. superd never touches corpus content. |
| `cmd/scd/provision_refresh_dark.go:37/47` | the signed loadout manifest | model provenance, not mission data |
| `core/artefact/open.go:115` | the shared opener — **not a writer**, it is every named writer's implementation |

### DEFECT — durable, outside the seal, mission-derived

| Site | Ruling |
|---|---|
| `cmd/scd/main.go:370` + `provision_ingest.go:165` | **STAGE-P1**, §2 above. Step 2 owes the fix. |
| `services/sandbox/sandbox.go:149/160/164` + `cmd/scd/compute.go:243/247` | **NEW — §4 below.** |

### The three child processes (writers this tree cannot grep)

| Spawn | Writes | Ruling |
|---|---|---|
| `provision_ingest.go:83` → `/bin/bash scripts/ingest.sh` → `python3 -m ingestion.ingest` | `<staging>/corpus.db.staging` + sqlite `-wal`/`-shm` via `ingestion/corpus.py:101` | **covered** — `ShredCorpusFile` names the sidecars and overwrites (24STAGE-P2); output captured, not inherited |
| `sandbox.go:168` → `sandbox-exec … python3 job.py` | `scratchDir` and `work/` under `$TMPDIR` | **DEFECT — §4** |
| `superd/main.go:478` → `scd`, with `c.Stdout, c.Stderr = s.diag` (`:504`) | `.run/target.log` | **the durable channel — §5** |

## 4. The census earning its keep: COMPUTE writes mission-derived plaintext to the durable volume

**Not in the ledger's list, and not in any prior SPILL sweep.** A `24SPILL`-family member, not a new distinct
defect: same property, same volume, a writer nobody enumerated — which is precisely the shape the brief says
the census exists to find.

**MEASURED, not reasoned.** Driving the real production `services/sandbox` runner through
`gates/L1.2 TestG12d_TimeoutKillsRunaway` (`-tags livegate`) and observing the filesystem *during* the run:

```
/var/folders/…/T/l12run-<rand>/
  -rw------- job.py       27 B   ← the model-generated analysis code, verbatim plaintext
  -rw------- profile.sb  7602 B
df →  /dev/disk3s5  /System/Volumes/Data      ← the same device as .run and the sealed store
```

Three compounding reasons this is state (a)-failing, not merely untidy:

1. **`os.RemoveAll` is an unlink, not an overwrite.** It is the exact defect 24STAGE-P2 was about
   (`os.Remove` "performs no OVERWRITE, so the bytes of the main file outlive the unlink"), at a path no
   sweep has ever named. `ShredCorpusFile` — the one function in this product that overwrites, covers
   sidecars and reports — is not called anywhere on this path.
2. **It is not reached at all on the abnormal path.** `sandbox.go:153`'s `defer os.RemoveAll(work)` and
   `compute.go:252`'s `cleanup` both need a normal return. A SIGKILL, a panic, or a `log.Fatalf` elsewhere in
   the process leaves the generated code and the job's scratch output on disk indefinitely — the same
   "survived every subsequent restart" condition that made STAGE-P1 a finding.
3. **No zeroize half names `$TMPDIR`.** `cmd/scd/main.go:443–456` composes exactly four halves: `keyHalves`
   (SE key + wrapped DEK), `sealed.ShredHalf()` (the RAM scratch), and `knowledge.StagingHalf()`. A
   completed, honest zeroize answers `{"zeroized":true}` and leaves these bytes byte-intact — verbatim the
   sentence 24SPILL-P1 and 24STAGE-P1 were each written about.

`corpusDir` (`scd-compute-corpus-*`) reads empty today (the cold-state hole `H-compute-corpus`), so it is a
**latent** third leg: it is the designed home for an exported corpus, and it is on the same volume with the
same cleanup.

## 5. The durable channel is not ruled by SPILL-P6's fix

`.run/target.log` is `cmd/superd/main.go:264`'s `artefact.OpenAppend(<runDir>/target.log, 0o644)` handed to
the child as **fd 1 and fd 2** at `:504`. It therefore receives every byte scd writes to stdout/stderr — 81
`log.*` call sites plus anything the runtime prints. Sub-census of the sites that touch mission-derived values:

| Site | Ruling |
|---|---|
| `verbs.go:469` (withheld chunk id + reason) | **withheld** — `opaque.Wrap` on both |
| `provision_ingest.go:140` (pipeline output) | **withheld** — `opaque.Wrap` on the whole |
| `guard/content.go:118/129` via `content_ollama.go` | **withheld at the value** — every error carries an `opaque.Ref`, so future renderers inherit it |
| `verbs_prod.go:161`, `:170` — `Retrieve` errors | **ELIMINATED, with a named dependency.** Every `Chunk` field is `string` except `Locator`, which scans through `intCell` (a `sql.Scanner`). That satisfies the `24SPILL-P8` class rule — *a scan destination on the corpus read path must be a `string` or a `sql.Scanner`* — and `gates/scan-destination` `G-CELL-a` measures it against the real driver every exam run. |

**Two candidates this census surfaces and does NOT yet rule** (recorded, not asserted — the law is *measure the
mutation, never reason it*, and neither has been measured):

- **`record_chain.go:208` and `:576` scan the RECORD into `*int64`.** `seq` and `timeNS` are `int64`
  destinations — **off G-CELL-a's stated safe side**. `G-CELL-a`'s fix was applied to the *corpus* read path
  (`store.go`); the *record* read path was not swept. Both errors propagate to `log.Printf` on this channel.
  Mitigating: the poisoned cell in `seq`/`time_unix_ns` would be attacker-planted text, not mission text — so
  the disclosure may be real while the *mission* disclosure is not. **Owed: a measurement.**
- **`record_chain.go` scans the record's `data` column into `*[]byte`.** `data` **is** mission-derived (it is
  what the appliance has done). The product's own rule clears `string` and `sql.Scanner` — it does not clear
  `*[]byte`. Whether `database/sql` composes a cell into an error for a `*[]byte` destination is a question
  about stdlib code paths, and 24SPILL-P8's lesson is that this class has **at least two composers on
  different paths** and the old rule was measurably too narrow. **Owed: a measurement.**

## 6. One configuration boundary, stated so it is not read as an omission

With `-mission-key-file` empty the box runs the declared **honest COLD state** (`main.go:336`): the store at
`.run/store.db` is unsealed, and `ReopenUnsealed` serves an ingested corpus from durable storage in the clear
**by design**. That is not a defect against this property — an unsealed mission has no seal to be inside — but
it means Session 1's exit criteria are only meaningful against the sealed configuration, which is the shipped
default per docs/00's 2026-07-27 vehicle row (`-se-custody` becomes the default at packaging).

## 7. What Step 2 and Step 3 owe

1. **STAGE-P1** — move the shred so no `reopenStore` outcome skips it; prove by driving `st == nil`.
2. **COMPUTE/`$TMPDIR`** (§4) — rule to (a) or (b): either the sandbox job dir and compute scratch move onto
   the RAM-backed scratch, or their teardown goes through `ShredCorpusFile`/`cryptoshred` **and** a half is
   added to the zeroize composition. Unconditional teardown, since the abnormal path is the one that leaks.
3. **SPILL-P6 as a channel** (§5) — the two record-path candidates measured and ruled.
4. **The standing detector** (Step 3) — and note it is the only thing in this document that would have caught
   §4 without a human reading 32 call sites. The source census found it because someone went looking for
   `os.MkdirTemp`; the effect detector finds writer N+1 without knowing its name.
