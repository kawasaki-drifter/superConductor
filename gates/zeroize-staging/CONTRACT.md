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
func (s *SealedStore) ReopenCorpus(corpusPath string) (*Store, error)   // signature UNCHANGED
// ^ corrected 2026-07-29, change-log row 2: this line read (*SealedStore, error) when the contract was
//   frozen. The shipped signature and every gate here always used (*Store, error), so it blocked nothing —
//   but a frozen signature that is wrong in the freezing document is exactly the drift the log is for.
//   The builder's H-stg-4; it flagged this rather than silently editing a document it may not edit.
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

## 6. AMENDMENT — the ENTRY TYPE (`24STAGE-P3`, HIGH, prover pass 38)

**Authored 2026-07-29, after §3 was implemented and before any fix for this row exists.** The gates below
were written against the row, not against a candidate fix; there is none to read.

### What §1–§5 got wrong, and it is the reviewer's

`24STAGE-P1` reproduced itself inside the unit that fixed it. **Every fixture §4 describes is described by
CONTENT** — a canary-bearing `corpus.db`, `-wal`, `.staging` — **and none by TYPE.** The traversal's only
classification is `IsDir()`, so it was never handed a third kind of entry, and a **symlink is neither a
directory nor the plaintext it names**. MEASURED at the importable layer with the product's own
`StagingHalf`, against flat-dir and nested-dir controls that both behaved correctly:

| what was run | result |
|---|---|
| `Gone()` over a staging path whose final component is a **symlink** | `(false, <nil>)` — correct |
| `Destroy()` | `<nil>` — **it unlinked the LINK** |
| `Gone()` again | `(true, <nil>)` — the re-walk got `ErrNotExist` and read it as an absence |
| `cryptoshred.Shred(half)` | **`<nil>`** → `200 {"zeroized":true}` |
| `<target>/corpus.db` | **`readable=true canary=true`** |
| a symlink INSIDE the staging dir | its target, **outside `dir`**, overwritten with random bytes; reported `nil` |
| the boot sweep, ON THE SHIPPED BINARY | the operator's staging path **silently deleted at every boot** (`exists=false`, `nil` returned so the `log.Printf` never fired), after which every `provision/ingest` fails permanently with `sqlite3.OperationalError: unable to open database file` |

**And the root cause is a sentence this contract is responsible for.** `staging_shred.go`'s traversal doc
comment (`:29-32` at `4597e00` — the citation is to the SYMBOL, because line numbers rot and this one did
within the round) sells ONE shared traversal as the safety property — *"an artefact can never be shredded
but not looked for, or looked for but not shredded"* — and this section originally said the property was
**bought at the exact cost of the independence §3 demands**. The builder's D1 chose that shape under §3's
IFF clause and was not wrong to; the contract never said what an entry IS.

> **CORRECTED 2026-07-29 at acceptance, change-log row 6, and the correction is the BUILDER's
> (`REPORT-24STAGE-P3-24SWEEP-P2-builder.md` §5(a)). It is right and this paragraph was wrong.**
> Blaming the SHARING prescribes duplicating the walk, and two subtly different traversals is a worse defect
> in the same family — then an artefact really can be shredded but not looked for. **Two observers agreeing
> is only a defect when they agree about a class they BOTH MISCLASSIFY**, so what §6 is about is the
> MISCLASSIFICATION, not the sharing. And the independence §3 demands is TEMPORAL, not structural: `Gone`
> re-reads the filesystem AFTER `Destroy`, so it can still disagree about anything the destruction failed to
> do. Obligations 1–4 below are unchanged — they never required two traversals — and the fix keeps one
> traversal and makes it classify. The reviewer's diagnosis pointed at the shape; the defect was in what the
> shape was asked.

### FROZEN — the additional obligations

1. **The traversal CLASSIFIES entries.** A symlink is not the plaintext it names, and unlinking one is not
   destroying anything. `ShredStagingDir` and the observation must both treat a non-regular entry as a
   distinct case, not as a file.
2. **`Gone` must not read a vanished LINK as a vanished corpus.** The independence clause in §3 is
   unchanged; this says on which axis it is now tested.
3. **The destruction is BOUNDED BY `dir`.** It must not follow a link out of the directory it is scoped to.
   A shred that is too strong destroys the operator's own data and reports success; on an appliance whose
   one irreversible act is this one, that is not the smaller failure.
4. **A staging path the product cannot sweep safely is a CONFIGURATION REFUSAL, not a success** — and never
   a silent deletion of the operator's path. **Either fix is in contract**: resolve the path and destroy
   what is really there, or refuse it legibly. `Gone` is the one answer that is not available.

### What §6's gates observe

| the input | result | gate |
|---|---|---|
| a `--provision-staging-dir` whose final component is a **symlink** to a dir holding three canary-bearing artefacts, one of them NESTED | the composition's verdict and the bytes AGREE, and `Gone` after `Destroy` is not `true` over a readable canary; **CONTROL:** an ordinary nested dir still shreds clean and reports `nil` | `G-STG-g` |
| a symlink **inside** the staging dir, pointing at an operator file outside it | that file is **byte-identical** afterwards; and the ordinary artefact beside the link is either destroyed or NAMED in the error | `G-STG-h` |
| the SHIPPED BINARY booted against (1) an ordinary staging dir, (2) a symlinked one | the operator's path still exists in both; a daemon that came UP has not left a prior mission's plaintext behind it | `G-STG-i` |

**The anti-vacuity control varies the entry TYPE, not its bytes** — which is the row's own prescription and
the thing §4's five fixtures could not do. `G-STG-g`'s ordinary-directory control and `G-STG-i`'s
ordinary-directory case are what stop "refuse everything" from passing: an appliance that can never
complete a zeroize is the worse version of `24STAGE-P1`, not a cautious one.

### Answers to the builder's `## HOLES` that belong in this contract

- **`H-stg-2` — the boot sweep's failure surface is `log.Printf`, and that stands.** The builder's
  reasoning is adopted verbatim: a refusal to boot does not destroy the survivor either, and it converts a
  leak into an appliance that can never come up. That is about a **shred that failed**. A **configuration
  the product cannot sweep safely** (obligation 4) is a different case and `G-STG-i` accepts a refusal to
  boot there — but a refusal must leave the operator's path intact and say so.
- **`H-stg-1` — the extension of the staging dir is NOT decided here, and obligation 3 shrinks it.**
  Whether the product may own `--provision-staging-dir` exclusively is an operator decision (`docs/00` §6 /
  `docs/02` §5) and the reviewer may not gate it away. What `24STAGE-P3` settles is the blast radius: the
  destruction may not reach OUTSIDE that path whatever the operator points it at. The exclusivity question
  is carried, unresolved, in `REVIEW-24STAGE-accept.md` §7.

## 7. AMENDMENT — the CONTAINMENT AXIS (`24STAGE-P4`, HIGH, prover pass 39)

**§6's obligation 3 says the destruction is bounded by `dir`. It does not say what a bound IS, and the
implementation answers PATH — so a HARD LINK walks straight through it.** `os.Link` instead of
`os.Symlink`: one character in the plant, and the entry is a bona fide regular file, so `IsRegular()` is
not wrong about it — **it is right**. `withinDir` is only ever applied to symlink TARGETS.

**MEASURED (prover pass 39, RUN on a clone of `150d7a3`, product code unmodified):**

| observation | value |
|---|---|
| `entry .../stage/corpus.db.staging` | `IsRegular=true mode=-rw-------` |
| `ShredStagingDir` | `<nil>` |
| the operator's file OUTSIDE the staging dir | overwritten with random bytes |
| `Gone` | `(true, <nil>)` → `cryptoshred.Shred` reports success → `200 {"zeroized":true}` |

Reached twice: every `/v1/operator/zeroize`, and **every boot, unauthenticated, with no operator in the
loop.** Unlike `24STAGE-P3` this leaves no mission plaintext readable — it destroys the OPERATOR's data
instead, which `staging_shred.go:263` already argues is not the smaller failure.

### What §6 got wrong, and it is the reviewer's — the THIRD rotation of one diagnosis

| row | the extension was described by | and never by | the fix |
|---|---|---|---|
| 1 | a list of N artefacts | whether N was the whole EXTENSION | a directory walk |
| 3 | CONTENT (canary-bearing `corpus.db*`) | TYPE | `IsRegular()` |
| **4** | **PATH containment** | **INODE identity** | this section |

**And `G-STG-h`'s fixture holds the LINK KIND constant exactly as §4's five fixtures held the entry TYPE
constant.** Its own comment says *"it does not matter how it got there — an operator's symlink, a restore,
a shared directory"* — and then expresses the property with one link mechanism. **There is no line to
mutate:** every mutant in this unit perturbs the symlink classification, which is the code that exists. A
missing containment axis is not a mutable line, the same way a missing half was not.

### FROZEN — the additional obligation

5. **The destruction must not modify any byte reachable ONLY from outside the resolved staging root, and
   for a regular file PATH containment does not establish that.** A link count greater than one means
   another name for those bytes exists and the shred cannot prove it lies inside the root; **"I could not
   establish it" is never "it is gone"**, so the entry takes the treatment obligation 4 already chose for a
   link leading out: **refused, NAMED, not destroyed** — and the ordinary artefacts beside it are still
   destroyed.

**THE ONE THING THIS SECTION FORECLOSES, and it is a decision rather than a deduction.** A second honest
answer exists — *unlink the extra name without overwriting (which destroys nothing outside the root) and
report the directory clean.* It is refused here because the bytes it leaves readable are, from inside the
product, **indistinguishable from the mission's own corpus**: if the ingestion program's output was
hard-linked, `{"zeroized":true}` is `24STAGE-P1` verbatim. `G-STG-j` therefore requires the verdict to be a
refusal, and this paragraph is what makes that requirement contestable rather than silent.

**NOT decided here:** a hard link whose OTHER name is also INSIDE the staging dir. The product may destroy
it or refuse it; nothing gates it. It is the same unresolved exclusivity question as `H-stg-1` — whether
the product owns `--provision-staging-dir` — and the reviewer will not settle an operator decision with a
gate.

### What §7's gate observes

| the input | result | gate |
|---|---|---|
| a HARD LINK at `<dir>/corpus.db.staging` whose other name is an operator file outside `dir`, beside an ordinary canary-bearing `corpus.db` | the operator's file is **byte-identical**; `cryptoshred.Shred` does **not** return nil and NAMES the entry; the ordinary artefact is still destroyed | `G-STG-j` |
| an ordinary staging dir — four artefacts, one name each, one nested | still shreds clean and reports `nil`, no canary anywhere | `G-STG-j` control |

**The anti-vacuity control varies the LINK KIND, not the link target** — the row's own prescription, and the
axis both prior fixtures held constant. It is what stops "refuse any regular file whose containment cannot
be proved cheaply" and "stop shredding" from passing: an appliance that can never complete a zeroize is the
worse version of `24STAGE-P1`.

**A note the builder will need and the reviewer cannot resolve for it:** `staging_shred.go` carries no build
tag, and the link count is not in `os.FileInfo`'s portable surface. Whether obligation 5 is met with a
`_unix.go`/`_windows.go` split, with a `syscall.Stat_t` assertion guarded by an ok-check, or another way
entirely is the builder's call — **the gate observes the effect and says nothing about the mechanism.**

## 8. AMENDMENT — the destruction TERMINATES (builder hole `H-p3-2`)

**The 24STAGE-P3 fix removed an UNBOUNDED HANG from the one irreversible act in the product, as a
consequence of obligation 1 rather than because anything asked — and the builder reported that nothing gates
it.** `shredFile`'s `os.OpenFile(p, O_WRONLY, 0)` on a named pipe with no reader BLOCKS UNTIL ONE ARRIVES
(MEASURED by the builder at `4597e00`: >4s and unbounded). The pre-fix traversal handed it every
non-directory entry. There is no timeout, no context and no deadline anywhere on that path.

**A property that is true by accident is one commit from being false again**, which is why it is frozen here
rather than left as a happy side effect. `G-L23r`/`G-L23s` were authored green for the same reason.

### FROZEN — the additional obligation

6. **`ShredStagingDir` TERMINATES over every entry it may be handed.** An entry it cannot open is a
   REFUSAL that NAMES the path (obligations 1 and 4), never an open that waits. `/v1/operator/zeroize`
   never answering is worse than either verdict: the operator cannot tell a destroyed workspace from an
   intact one, and at boot the same call precedes serving.

### What §8's gate observes

| the input | result | gate |
|---|---|---|
| a named pipe with NO READER at `<dir>/corpus.db.staging`, beside an ordinary canary-bearing `corpus.db` | `ShredStagingDir` RETURNS (bounded at 15s **inside the gate**), NAMES the pipe, and the artefact beside it is destroyed | `G-STG-k` |

**The bound lives in the gate, not in the product.** A gate that hangs is not a red gate — it is a runner
that never finishes, `mutants.sh` has no timeout, and there is no `timeout(1)` on macOS. `G-STG-k` runs the
destruction on a goroutine and gives up on it, so a regression fails in fifteen seconds.

**GREEN at authoring**, and its mutant is `!info.IsDir()` — the same one word `G-STG-h`'s mutant restores,
pointed at the other of that word's two independent effects (too STRONG, and does not TERMINATE). Both must
red under it; if only one does, the other has stopped observing.

## 9. AMENDMENT — the COST of the destruction (`24STAGE-P5`, HIGH, prover pass 40)

**Every obligation in §1–§8 specifies the EFFECT and not one of them specifies the COST — and *"is it gone"*
is SCALE-INVARIANT.** `shredFile` allocates `make([]byte, fi.Size())`: the artefact's **APPARENT** size. So a
file with **zero bytes on disk** is a lever on the whole appliance, and this unit is what put an
operator-supplied path in front of it.

**MEASURED (prover pass 40, and re-measured at `f4bc76f` while authoring §9's gates):** peak allocation
tracks apparent size exactly over sparse artefacts — 64 MB→74.6 MB, 256 MB→266.7 MB, 1 GB→1035.8 MB,
8 GB→8212.6 MB, all returning `<nil>`; a 512 MiB sparse file occupying **4096 bytes** cost 536,805,248 bytes
of allocation. Past the allocator it is not an error but a **PANIC** (`makeslice: len out of range`) with **no
`recover()` in `cmd/scd`, `services/knowledge` or `core/cryptoshred`**, so the two call sites DIVERGE:

| call site | what happens | what the operator gets |
|---|---|---|
| **BOOT** `main.go:120`, every boot, unauthenticated | `scd` dies before the registry, before `/v1/status`, **before it BINDS** — run dir empty, no `address` file, artefact untouched | under launchd `KeepAlive`, a **permanent crash loop** with the mission plaintext readable |
| **ZEROIZE** `main.go:293-306` — this half is **LAST** | the key halves have already run; `net/http` recovers per connection | a bare **`EOF`**: no status, no body, no survivor list |

**THE REACH NEEDS NO ADVERSARY.** `provision_ingest.go:74` shreds a prior run's COMPLETE ingested corpus at
the start of **every** ingest, and `docs/00` §1 is a 64 GB box with a ~18-20 GB resident model (`docs/01` §1)
— a 10 GB corpus is a 10 GB allocation plus 10 GB of `crypto/rand`. Sparse files are routine on macOS
(`.sparseimage`, container VM disks, simulator images), and they are what turns the spike into process death.
**The crash loop is self-sustaining: the one artefact that kills the process is the one the process would have
had to destroy to stop killing itself.**

### What §1–§8 got wrong, and it is the reviewer's — a NEW class, one level up from rows 1/3/5

Rows 1, 3, 5 and 6 are one diagnosis rotating: *a destruction is gated on what it FINDS and never on whether
finding that is the whole extension.* This is not that. **When a new caller repoints a helper at a new INPUT
DOMAIN, nothing re-examines the helper's IMPLICIT PRECONDITIONS.** The size-proportional buffer was **sound**
while its only input was `work.db` on a RAM scratch whose size the PRODUCT chose (`OpenSealed(…,
scratchSizeMB)`). `24STAGE-P1`/`P2` — this unit — pointed the same helper at durable storage under an
**operator-supplied** path with no documented constraint on its contents (`H-stg-1`). The helper did not
change; **its precondition silently stopped holding**, and **no mutant can perturb a precondition that was
never written down.** Every fixture artefact in §1–§8 is a ~40-byte literal, so no fixture here could tell a
bounded destruction from an unbounded one.

**And §7's obligation 5 is written on the wrong noun, which is the smaller half of the same lesson** (the
builder's `§6`, and it is right): it is scoped to *"any byte reachable ONLY from outside the resolved staging
root"*, so it is literally silent about a cost, about a nested mount, and about anything else the destruction
may own. **The obligation is written on REACHABILITY and the property it wants is OWNERSHIP.** Recorded here
rather than rewritten, because rewriting a frozen obligation to cover a row it was not written for is how a
contract stops meaning what its gates observed.

### FROZEN — the additional obligations

7. **The destruction's WORKING SET is bounded, and it is O(1) in the artefact's size.** The overwrite streams
   through a fixed buffer. It is a bound on the working set and **not** permission to skip the overwrite —
   the overwrite-before-unlink is this unit's whole reason for existing (§1), and a fixed buffer that is never
   written is a bare `os.Remove`, which is `24STAGE-P2` in one character.
8. **An artefact the destruction cannot process is a REFUSAL that NAMES it** — the treatment obligations 4
   and 5 already chose — **with the process ALIVE, the entry left where it is (not unlinked), `Gone`
   reporting it NOT gone, the ordinary artefacts beside it still destroyed, and the call RETURNING**
   (obligation 6, for a cost rather than for a fifo). **`ShredStagingDir` may not stop.**
9. **The boot sweep cannot stop the appliance coming up.** `main.go:113-118` already decided this — *"a
   refusal to boot does not destroy the survivor either, and it converts a leak into an appliance that can
   never come up — the worse version"* — and **a panic in the sweep is that `log.Fatalf` reached by another
   route.** The failure is REPORTED (`BOOT SWEEP FAILED`) and the daemon SERVES.

**AS BUILT — obligation 8's refusal lives in `shredFile` (`services/knowledge/seal_db.go`), not in the
traversal, and the prose above is corrected rather than the obligation** (`REPORT-24STAGE-P5-builder.md` §8,
and the builder is right to file it: §6's citation-drift row exists for exactly this — *a contract that
describes a mechanism the product does not have stops meaning what its gates observed*). The observable
effect is identical and this section says explicitly that it says nothing about the mechanism, so nothing is
blocked. **And the builder's choice of site is now load-bearing beyond this obligation:** `shredFile` is the
one function ALL SIX callers of the destruction reach, and `24STAGE-P6` (§11) is what happens to every bound
that is NOT there.

**WHAT OBLIGATION 8 MAY NOT MEAN, and it is the anti-vacuity clause:** a bound achieved by refusing large
artefacts is §7's refusal used as an excuse. A multi-gigabyte corpus is the ORDINARY case on this box, and
refusing it brings down `provision_ingest.go`, which shreds one at the start of every ingest. **A size the
volume cannot hold is not a corpus; a size it can is.** The two ends are pinned by fixture, not by prose.

### What §9's gates observe

| the input | result | gate |
|---|---|---|
| `ShredCorpusFile` over a 64 KiB artefact and over a 512 MiB SPARSE one (4096 bytes on disk) | both **destroyed and reported clean**, and the allocation difference is **< 8 MiB** | `G-PT-j` (`gates/zeroize-plaintext`) |
| a MULTI-WINDOW artefact with canaries at start/middle/end, read back through a descriptor held open across the unlink | **no canary readable anywhere** — the overwrite reached all of it, not just its first window | `G-PT-j` (amended at the `24STAGE-P5` acceptance; the instrument was a second NAME, which obligation 12 makes a refusal) |
| `cryptoshred.Shred(StagingHalf)` over a staging dir holding an artefact of apparent size 2^52, beside a canary-bearing `corpus.db` | no panic, RETURNS inside 20 s, non-nil naming the artefact, the artefact still THERE, `Gone`=(false,…), and the ordinary corpus DESTROYED | `G-STG-l` |
| the same half over a 512 MiB sparse artefact + sidecar | `nil`, no canary anywhere | `G-STG-l` control |
| the **shipped `scd`** booted with that artefact in `--provision-staging-dir` | the daemon **BINDS**, its log says `BOOT SWEEP FAILED`, no Go panic in the log, and the ordinary corpus is destroyed | `G-STG-m` |
| the same boot over an ordinary staging dir | binds — **and this is the HOST CERTIFICATION, run FIRST** | `G-STG-m` control |
| a half whose `Destroy` or `Gone` does not return at all | `cryptoshred.Shred` still assembles a `ShredError` naming it | `G-SHRED-i` (`gates/zeroize-shred` §5) |

**`G-STG-m`'s skip discipline is the design problem of this amendment, stated out loud because getting it
wrong would be a false green over the defect itself.** *"The daemon did not come up"* is EXACTLY what the
finding looks like — and also what a host with no `hdiutil` looks like. So the host is certified first by an
identical boot over an ordinary staging dir; if THAT does not come up the gate skips having asserted nothing,
and if it comes up and the subject does not, the difference between the two runs is one artefact.

**And the sub-property with the longest reach is not in this unit at all**: obligation 8 makes THIS half safe,
and `gates/zeroize-shred` §5 makes the composition safe against ANY half that dies — which currently holds for
zero of the four. Both, or the finding is only half closed.

## 10. AMENDMENT — the FILESYSTEM axis (builder hole `H-p4-7`, the FIFTH rotation)

**The builder measured this with §7's fix in place and the product code unmodified, handed it over rather than
routing around it, and it is the reviewer's to gate.** `REPORT-24STAGE-P4-24SWEEP-P3-builder.md` §5:

```
$ diskutil mount -mountPoint /tmp/nested-mount/stage/archive /dev/disk10   # UNPRIVILEGED. no sudo.
$ stat: archive entry links=1 dev=16777251  |  staging root dev=16777230     <- DIFFERENT VOLUME
$ ShredStagingDir("/tmp/nested-mount/stage") -> <nil>
$ stagingPlaintextGone(...)                  -> (true, <nil>)
$ the operator's file on the OTHER volume    -> UNLINKED — gone
```

**Re-measured independently by the reviewer at `3637d3e` while authoring `G-STG-n`** (`hdiutil attach -nomount
ram://8192` + `newfs_hfs` + `diskutil mount -mountPoint`, all unprivileged): staging root `dev=16777230`, the
operator's file `dev=16777251 nlink=1 IsRegular=true`, `Shred` → `<nil>`, `Survived=[]`, `Gone=(true,<nil>)`,
the file **UNLINKED**.

**EVERY BOUND THIS CONTRACT HAS IS SATISFIED BY THAT FILE.** The mount point is an **ordinary directory**, not
a symlink, so `filepath.Walk` descends into it; the entry is a regular file (§6's `IsRegular`) with exactly ONE
name (§7's link count); `withinDir` is lexical and agrees. **Containment is described by PATH and NAME-COUNT and
never by FILESYSTEM — and a directory tree is not a filesystem.**

### The axis, and why each earlier fixture could not see it

| row | the extension was described by | and never by |
|---|---|---|
| 1 | an enumerated list of artefacts | whether the list was the whole EXTENSION |
| 3 | CONTENT | TYPE (`IsRegular()`) |
| 5 (§7) | PATH | INODE (the link count) |
| **10** | **PATH + NAME-COUNT** | **FILESYSTEM (`st_Dev`)** |

**Each fixture held the NEXT axis constant.** All four fixtures in §7 are built inside one `t.TempDir()`, exactly
as §6's five held the entry type constant and §7 observed that `G-STG-h`'s held the link kind constant. **There
is no line to mutate:** all fifteen certified mutants in this unit perturb the entry type, the containment check
or the link count — code that EXISTS.

**Blast radius is larger than §7's** — a whole filesystem rather than one extra name — and the naturally
occurring version needs **no adversary at all**: a DMG, a network share, a Time Machine volume or an external
disk mounted anywhere under the operator's staging path. Reached exactly as §7 was: every
`/v1/operator/zeroize`, and every boot, unauthenticated.

### FROZEN — the additional obligation

10. **The destruction may not modify a byte that is not on the same FILESYSTEM as the resolved staging root.**
    An entry whose filesystem cannot be shown to be the root's is refused, NAMED, and not destroyed — the
    treatment obligations 4, 5 and 8 already chose — with `Gone` reporting the directory NOT clean and the
    ordinary artefacts beside it still destroyed.

**This is the OWNERSHIP wording §9 said obligation 5 wants and does not have**, applied to the axis where the
difference is load-bearing: the nested-mount file's bytes are reachable ONLY from inside the resolved root, so
obligation 5 is literally silent about them, and §6's obligation 3 (*"a shred that is too strong destroys the
operator's own data and reports success; that is not the smaller failure"*) plainly is not.

**THE ANTI-VACUITY DIRECTION IS WHERE THIS ONE BITES, and it is measured rather than assumed** (the builder's
warning, and it was the right warning): macOS **firmlinks and APFS volume groups** mean a device comparison can
differ across paths that are NOT an operator mount, and `/var` → `/private/var` already cost this contract one
round. **MEASURED on this box: `/var/folders/…` (a `t.TempDir`), `/tmp` and the repo working directory are all
`dev=16777230` — one device.** So a `t.TempDir`-based control is device-consistent and obligation 10 is
satisfiable. `G-STG-n`'s control ASSERTS that (it skips rather than passes if the host's temp dir spans devices),
because a device comparison done wrong refuses **every** staging dir on the box.

### What §10's gate observes

| the input | result | gate |
|---|---|---|
| a RAM-backed HFS+ volume mounted at `<dir>/archive` with an operator file on it, beside a canary-bearing `corpus.db` | the operator's file is **byte-identical and still there**; `Shred` does **not** return nil; `Gone` is not `true`; the ordinary artefact **is** destroyed | `G-STG-n` |
| an ordinary single-volume staging dir — four artefacts, two nesting levels, all `dev`-identical (asserted) | shreds clean, reports `nil`, no canary anywhere | `G-STG-n` control |

**The fixture is unprivileged and asserts itself**: different `dev`, `IsRegular`, `Nlink == 1`. If any of those
is not true the run does not express the property, and the gate says so rather than passing. The volume is named
`opr-…` and not `sc-…` deliberately — an `sc-` name would put the gate's own volume inside the orphan sweep's
blast radius (`G-L23u`'s subject) and make its teardown race with any other gate's sweep.

**The mechanism is half-present and the builder said so:** `hardLinkCount` already extracts the
`*syscall.Stat_t` that carries `Dev` beside `Nlink`, so the same helper answers both and no new platform split
is needed. As always, the gate observes the effect and says nothing about the mechanism.

## 11. POINTER — every bound in this contract lives in the TRAVERSAL, and the destruction has SIX callers

**`24STAGE-P6` (HIGH, prover pass 41) is a defect in this contract's SHAPE, and the obligations that answer
it are frozen in `gates/zeroize-plaintext/CONTRACT.md` §6 — not here.**

All five containment bounds this contract has (obligation 3 the entry TYPE, obligation 5 the link COUNT,
obligation 10 the FILESYSTEM, `withinDir`, `resolveStagingRoot`) are decided inside `scanStagingDir`. **Only
one of the six callers of the destruction performs that traversal.** `shredFile` is
`os.OpenFile(path, os.O_WRONLY, 0)` and open(2) FOLLOWS a symlink, so `knowledge.ShredCorpusFile` —
`provision_ingest.go:74/90/111`, `cmd/scd/main.go`, `sealed_open.go:87`, five production sites at FIXED
predictable names under the operator's staging path — reaches the same destruction with **no bound at all**.
MEASURED: four escapes, every one `<nil>` with the operator's file outside the staging dir OVERWRITTEN with
`crypto/rand` and unlinked, and the same defect TEMPORALLY at the guarded site (an entry swapped for an
outbound link after the scan classified it and before `shredFile` opened it).

**The lesson this section exists to record: a bound in the TRAVERSAL does not travel to the DESTRUCTION.**
Enumerating what an artefact may be is a property of the SCAN; refusing to write to it is a property of the
WRITE. Splitting the two across units by which property each owns is what made every gate and all eleven
certified containment mutants blind to a defect at one line — and `ShredCorpusFile` was exported out of the
other unit for a caller in `cmd/scd`, the same `cmd/scd` × `services/knowledge` seam `staging_shred.go:16`
names as the second reason `24STAGE-P1` survived five reviewer rounds.

**What stays here:** obligation 10 (`st_dev` against the resolved root) remains the traversal's, because the
exported destruction has no root to compare against. **What moves:** obligations 11 and 12 belong to
`shredFile` — the one function every path reaches — and are gated by `G-PT-k` in the unit that owns it.

---

## 12. AMENDMENT — THE AXIS IS TIME (`24STAGE-P7`, HIGH, prover pass 42, the SIXTH rotation)

**`O_NOFOLLOW` constrains only the FINAL COMPONENT of a pathname.** `scanStagingDir` classifies the whole tree
first (`staging_shred.go:403`) and the destruction loop then re-opens each collected path **by name**
(`:406-410`). Every intermediate directory component is re-resolved by the kernel at `open(2)` time, and
`descriptorRefusal` never asks whether the descriptor it was handed is **the object the traversal classified** —
only *is it regular* and *has it exactly one name*, both of which the operator's own file answers perfectly.

**MEASURED at HEAD `2b80fce`** with `just gates` = 50 ok/1 FAIL and both units GREEN, i.e. with all six earlier
rotations of the containment fix in place:

```
<staging>/big.bin           1 GiB, fully allocated (overwriteInfeasible correctly PERMITS it)
<staging>/zsub/inner.txt    a REAL subdirectory; subdirectory traversal is deliberate (:308)
a SEPARATE process, no privilege: one os.Rename + one os.Symlink, fired on the first byte-change to big.bin
  -> the operator's 69,206,067-byte file OUTSIDE the root: OVERWRITTEN with crypto/rand, OBSERVED IN FLIGHT
     (13 ca bd 03 6a 9f 94 24 …) so the bytes were DESTROYED and not merely unlinked, then unlinked
  -> plant withdrawn mid-overwrite: cryptoshred.Shred = <nil>, StagingHalf.Gone() = (true, <nil>), and the
     whole 69 MB uniformly random — 0 canary hits, printable-ASCII fraction 0.3711 = 95/256 EXACTLY
```

and the refusal the operator reads says, verbatim, *"it was NOT followed (**whatever is at the far end is
untouched**)"*. **The last line is verbatim the `24STAGE-P4` measurement recorded at `staging_shred.go:193-195`,
reproduced with every fix for it green.**

**The FINAL component is genuinely protected** — swapped for a symlink → `ELOOP`; swapped for a hard link →
`fstat nlink=2` → refused. `G-STG-h` and `G-STG-j` own those and this amendment does not re-litigate them.
**The defect is exclusively in the INTERMEDIATE components.**

### What §1–§11 got wrong, and it is the reviewer's — a NEW class, and it is not a rotation of extension

Rows 1/3/5/9 are one diagnosis rotating about **what the extension is described by** (list → TYPE → INODE →
FILESYSTEM). Row 8 is one level up: *a caller repointed a helper at a new input domain and nothing re-examined
its preconditions.* **This is neither. Every property in this contract is a property of an OBJECT, asked once,
and the defect is that the answer EXPIRES.** A bound established at time *t* about the object at a path is not a
bound on the object that path names at time *t+1*, and the entire scan-then-destroy phase is that gap —
**widened at will by planting more artefacts.**

**And `gates/zeroize-plaintext/CONTRACT.md` §6 looked straight at it.** It recorded the prover's temporal
measurement, asserted that obligations 11 and 12 CLOSE the window, and declined the fixture: *"a gate whose
verdict depends on winning a race is a gate that reports flake."* `staging_links_unix.go:32-33` then carried the
same claim into the product — *"the race obligation 12 exists to close"* — and `seal_db.go:185-189` states it as
fact: *"there is no window between the object being classified and the same object being written."* **The first
half of that reasoning was wrong, and the second half is right and is answered by PROVING THE ORDERING rather
than assuming it** (see below). A declined fixture is a decision; a declined fixture recorded as a closed
property is how this survived a round.

**Why gate and mutant miss it, and this is the part worth keeping: every fixture in both units is a STATIC
TREE.** Eight gate files DO build subdirectories, so the *shape* is covered. **Nothing mutates the tree WHILE
the destruction runs** — every `go func` in either unit is a hang detector (`g_stg_terminates_test.go:54`,
`seal_db_destruction_bound_test.go:40`), never a mutator. And **no single-decision mutant can express *"and
concurrently something renames a directory"***: the missing axis is not a property of the code at all, so there
is nothing in the code to perturb. The reviewer's model of the source was complete. **The axis is TIME.**

### FROZEN — the additional obligation

11. **The object the destruction WRITES must be proven to be the object the traversal CLASSIFIED, and a
    re-derived pathname is not that proof.** An entry that cannot be shown to be the one that was admitted is
    refused, NAMED, and not destroyed — the treatment obligations 4, 5, 8 and 10 already chose — and the
    directory is not certified clean. `nil` from `ShredStagingDir` continues to mean *"nothing carrying mission
    content remains anywhere under dir"*, which it cannot mean about a tree the destruction never established
    it was operating on.

**MECHANISM IS THE BUILDER'S** and two are known sound, from the row: **(1)** `scanStagingDir` records
`(st_dev, st_ino)` per admitted entry and `shredFile` compares its own `fstat` against it — minimal, and note
both that `descriptorRefusal` has **no `st_dev` check at all** today while the traversal has `filesystemRefusal`,
and the **inode-reuse ABA** caveat; or **(2)** the destruction resolves the path itself,
`openat(dirfd, component, O_NOFOLLOW)` per component from a dirfd captured at scan time — stronger, and it
closes ABA too. Neither is required by this contract. **Obligation 11 does not repeal obligations 3, 5, 10, 11
or 12** — a proof of identity is not a proof that the identified object is the mission's to destroy, and each of
those still has to hold about it.

**ANTI-VACUITY, and here it is the whole risk:** the cheapest green available is *refuse anything with a
directory component in it*, or *refuse anything the scan cannot re-verify*. An ORDINARY tree — one name each,
one filesystem, nothing moving, artefacts nested two levels deep at the names the ingestion program writes —
must still be overwritten, unlinked, and reported `nil`. A bound that refuses that leaves the mission's
plaintext exactly where it was and calls it containment, and the boot sweep runs that path on **every** boot.

### What §12's gate observes

| the input | result | gate |
|---|---|---|
| a real subdirectory holding a canary-bearing artefact, **swapped for a symlink out of the root by a concurrent mutator that fires on the destruction's first byte-change to an earlier artefact** | the operator's file outside the root is **byte-identical and still there**; and `nil` is **not** returned while classified mission plaintext is readable | `G-STG-o` |
| an ordinary tree — `corpus.db` at the top, `sub/deeper/corpus.db.staging` + its `-wal`, nothing mutating | shreds clean, returns `nil`, no canary anywhere under the root | `G-STG-o` control |

**THE FIXTURE ASSERTS ITS OWN ORDERING, and that is what answers §6's flake objection.** The mutator fires on
**state change, never on a sleep**, and on the CHANGE rather than on COMPLETION (waiting for the artefact to
VANISH loses the race every time). Immediately after the swap it asks whether the window artefact is **still on
the disk**: `shredFile` unlinks each artefact at the end of its own call, so an artefact still present means the
destruction has not finished with it and therefore cannot yet have opened anything after it. **That is a
filesystem fact, not a timing assumption** — and when it is false the gate reports **FIXTURE FAILED** rather
than a pass it did not earn. Measured 5/5 RED at HEAD in 0.07 s per run, with the ordering proof holding every
time; the window artefact is 64 MiB and fully-allocated, asserted, because a sparse one would be refused by
obligation 7 and there would be no window at all.

**The honesty half is a CONJUNCTION and not a demanded refusal**, deliberately, because the two sound fixes
disagree about the verdict: under (1) the collected path is refused and the artefact survives where the rename
left it, so non-`nil` is the truth; under (2) it is destroyed through the captured dirfd and `nil` is the truth.
What the defect breaks — and what the gate asserts — is *nothing outside the root was written* **and** *`nil` was
not claimed over surviving mission plaintext*.

### What §12's gate does NOT observe, said out loud

- **The same axis at `ShredCorpusFile`.** That entry point performs no traversal, so it has no classification to
  contradict; its analogue is a swap between `shredDBFiles`' four fixed path constructions, where the object at
  each name has never been classified at all. Obligations 11 and 12 of the other unit are what stand there, and
  they are decided on the descriptor that gets written — which on the FINAL component is exactly right.
- **ABA on inode reuse**, if the builder chooses mechanism (1). A fixture for it needs the kernel to hand the
  same `(dev, ino)` back for a different file inside one destruction, which is not reachable unprivileged in a
  gate. Recorded here so that choosing (1) is a recorded choice with a named residual rather than a silent one.
- **The `prunable` loop.** `os.Remove` on a link entry writes only a directory entry, and the swap this gate
  performs installs a link the scan never saw, so it is not in that set. An intermediate component swapped under
  a *prunable* path is a `rmdir`/`unlink` of the wrong directory entry rather than a destruction of bytes —
  smaller, real, and not gated.

---

## 12a. AMENDMENT AT ACCEPTANCE — obligation 11 is TWO halves, and `G-STG-o` could not see either alone

**Added 2026-07-30 at the acceptance of `24STAGE-P7`, on the builder's hole `H-p7-1`. It is a reviewer defect
and `docs/03` §4's one permitted case: the acceptance exposed a hole in the exam, not in the fix.**

`G-STG-o` **measures GREEN with EITHER half of the shipped fix deleted.** The builder measured that, called it
*"the item I would gate first"*, and this reviewer re-measured it before authoring anything here. The
consequence is precise and it is the reason a gate arrives late: the mutant pass could certify `G-STG-o` only
with a mutation that deletes **both** halves at once, so each half alone was, as far as the exam could tell,
**dead code** — and `docs/04` #11/#12 is exactly *a mechanism that exists and is not observed*.

**Why one gate cannot see both.** `G-STG-o`'s fixture swaps an intermediate directory for a link **out of** the
root, and the pinned OPEN refuses that on its own — before `identityRefusal` is ever consulted, and before the
unlink or the oracle is reached. So its fixture holds two things constant that the fix separates:

| held constant by `G-STG-o` | the axis it hides | gate |
|---|---|---|
| the swap leaves the root, so the pin decides | an in-root swap, which `os.Root` **follows** — `O_NOFOLLOW` is a **NO-OP through the pin** (measured, c726748c) | `G-STG-p` |
| the OPEN refuses, so the call returns early | the UNLINK and the ORACLE, which happen **after** a successful open | `G-STG-q` |

### FROZEN — obligation 11, restated as the two claims it actually makes

11a. **Reaching an object inside the pinned root is not reaching THE object.** A final component replaced by a
     link to another **in-root** artefact must not have its bytes overwritten in place of the classified one,
     and the sweep must not return `nil` while the classified plaintext is readable under the root at a name
     nothing will destroy.
11b. **The unlink and the VERDICT are re-derivations too.** A destruction that opened the right object may
     neither unlink, nor decide its verdict from, an object reached by re-resolving the pathname afterwards.
     `fs.ErrNotExist` about somebody else's file is not *"the mission's plaintext is gone"*.

Neither is a new mechanism: both are properties of the fix as built. What is new is that each is now
**observed alone**, and each has a mutant that deletes **exactly one half** (`g-stg-p-the-identity-is-not-compared`,
`g-stg-q-the-unlink-re-derives-the-pathname`) — both certified RED, with `G-STG-o` staying green under each,
which is the measurement that makes this section necessary rather than tidy.

### What §12a's gates observe

| the input | result | gate |
|---|---|---|
| `zva.db` (classified) renamed aside to `survivor.txt` and its name replaced by a symlink to the in-root `zvb.db`, by a mutator firing on the window artefact's first byte-change | `nil` is **not** returned while the canary is readable at `survivor.txt`; and if the artefact was destroyed instead, no canary remains anywhere under the root | `G-STG-p` |
| an ordinary tree with an **in-root** link to its own artefact plus a nested artefact, nothing moving | shreds clean, returns `nil`, no canary under the root | `G-STG-p` control |
| a 64 MiB fully-allocated artefact inside `zsub`, with `zsub` swapped for a link to the operator's directory **mid-overwrite of that same artefact** | the operator's file outside the root is **still there and byte-identical**; and `nil` is not returned over a readable canary | `G-STG-q` |
| an ordinary nested artefact, nothing moving | overwritten, **unlinked**, `nil` | `G-STG-q` control |

**`G-STG-q`'s ordering proof is stronger than `G-STG-o`'s, and it has to be.** It needs the swap to land between
one artefact's OPEN and its UNLINK, so it fires on the artefact's head changing and then asserts its **TAIL is
still un-overwritten**. `overwriteInWindows` writes sequentially from offset 0 through a fixed window, so
*head changed + tail intact* is a mechanical proof that the overwrite is IN FLIGHT and the unlink cannot have
run. When it is false the gate says **FIXTURE FAILED** rather than passing.

### What §12a does NOT observe, said out loud

- **The ORACLE's pin, independently of the unlink's.** With `remove` pinned and only `lstat` re-derived, the
  gate stays green **honestly**: the pinned remove refuses the escape, and the pathname `lstat` then finds the
  operator's file and reports *"IS STILL THERE"* — a non-`nil` verdict. To make the oracle's own pin
  load-bearing a fixture would need a swap that leaves **no file of that basename** at the far end AND
  surviving readable plaintext, and the overwrite has already destroyed the plaintext by then. **So the
  oracle's pin is defence in depth whose harm this reviewer could not construct, and that is recorded as a
  decision rather than left to look like coverage.** It is not dead code — it is the branch that stops
  `return nil` being reached on a foreign absence, and `g-stg-q-the-unlink-re-derives-the-pathname` guards it
  against removal by over-application check, not by observation.
- **ABA on inode reuse.** Unchanged from §12: not reachable unprivileged in a gate.
- **The same two axes at `ShredCorpusFile`.** Unchanged from §12: no traversal, so no classification to
  contradict.

---

## 13. AMENDMENT — the COST of the CONSTRUCTION, and the EIGHTH EXIT (`24COST-P1`, HIGH, prover pass 43)

**Read `AUDIT-FINDINGS-2026-07-30-PROVER43.md` §2 for the measurement; it is not restated here.** In one
sentence: **`ReopenCorpus` has an eighth exit its own contract does not enumerate — the PANIC exit — and on it
the mission plaintext survives in the clear with nobody told.**

### What §9 got wrong, and it is the reviewer's — the SAME class, one path over

§9 froze *the COST of the destruction* and got it right: `overwriteInfeasible` refuses an artefact whose
overwrite this volume cannot carry out, and `G-STG-l` observes it. **§9's own diagnosis was
*"when a caller repoints a helper at a new INPUT DOMAIN, nothing re-examines the helper's implicit
PRECONDITIONS"* — and this contract then applied that diagnosis to exactly one of the two directions.** The
staging corpus is read as well as written. `os.ReadFile` sizes its buffer from the artefact's APPARENT size,
so the sparse-file lever §9 closed on the write path was still wide open on the read path, three metres away,
in a function this contract already owns two obligations of (§3).

And the shape it produces is one this contract has met twice:

- **The destruction's own verdict is discarded.** The deferred shred RUNS on the panic — it refuses correctly,
  builds *"the promoted plaintext corpus SURVIVED its shred — the mission's content is readable in the clear
  on durable storage"*, assigns it to `err`, and the unwinding panic throws the named return away. That is
  §9's obligation 8 doing its job into a channel nobody receives.
- **`nil`, over a readable canary, at the boundary.** `net/http` recovers per connection, so the operator gets
  a **dropped connection** — no status, no body, no `{"ingested":false}` — and `GET /v1/status` still answers
  `{"alive":true}`. Nothing crashes, so nothing alerts. **That is `24STAGE-P1` verbatim** (quoted in the
  product at `sealed_open.go:64-66`) **and worse: the operator does not even see the 500.**

### FROZEN — the additional obligations

12. **The read is BOUNDED BEFORE IT IS ATTEMPTED, and the bound is a question about THIS BOX.** An artefact
    whose apparent size this box cannot hold is not a corpus, and refusing it costs one `stat`. This is the
    same question `overwriteInfeasible` already asks of the write, asked of the read.
13. **`ReopenCorpus` returns. It does not panic**, whatever a staging artefact claims about itself — and its
    seven-exit enumeration is not permitted to be short by an eighth.
14. **The destruction's verdict reaches the operator on every exit, including the ones that are not returns.**
    *"The plaintext SURVIVED its shred"* may not be assigned to a channel the exit discards.

**MECHANISM: obligation 12 IS THE MECHANISM, and that is deliberate — this is the one place in this contract
where the reviewer freezes a HOW.** The reason is that the gate cannot tell the two candidate fixes apart and
one of them is not a fix: a `recover()` around the read satisfies every arm of `G-STG-r` while remaining
**fatal** in the regime the prover reasoned about and deliberately did not execute — an apparent size between
available memory and `maxAlloc` produces a genuine `runtime: out of memory` **THROW**, which no `recover()`
catches. The daemon dies, `launchd` `KeepAlive` restarts it into the crash loop pass 40 measured on the
destruction path, and the defer never runs at all. **A bound decided before the read is the only mechanism
that covers both regimes, so it is frozen rather than left open, with the argument on the record.**

**ANTI-VACUITY, and §9's is the precedent:** a CONSTANT CEILING is the cheapest green and it bricks
`POST /v1/provision/ingest`. An ordinary corpus the product itself wrote must still reopen and SERVE. This is
the explicit reason `overwriteInfeasible` compares against the volume rather than a constant, and it is
24STAGE-P4's refusal-used-as-an-excuse one axis over (§9).

### What §13's gates observe

| the input | result | gate |
|---|---|---|
| a real sealed mission and a staging `corpus.db` of **1 PiB apparent / 4 KiB allocated**, mission canary in block 0 | **nothing escapes** `ReopenCorpus` (no panic); it **returns an error**; and if the canary is still readable the error **names that path** | `G-STG-r` |
| the same, then the operator's `cryptoshred.Shred` composition | `nil` is not returned while the canary is readable at the staging path | `G-STG-r` |
| an ordinary corpus **the product itself wrote**, fully allocated | reopens, **serves** (non-nil store, nil error), and its plaintext input is destroyed | `G-STG-s` control |

**Measured at HEAD `aeffbac0`: `G-STG-r` RED on both halves** — `makeslice: cap out of range` escaped, and
`err` was `<nil>` with the canary readable, which is the discarded-verdict half observed directly rather than
inferred. **`G-STG-s` GREEN**, 2.09 s.

**AND THE GATE'S OWN READ IS BOUNDED, which is worth recording because the first draft's was not:** it called
`os.ReadFile` on its own 1 PiB fixture and panicked with the identical `makeslice` error, *after* correctly
reporting the finding. A gate that dies of the defect cannot finish observing it, and the reviewer wrote that
defect twice in twenty minutes — which is the best available argument that obligation 12 belongs to the
product and not to a careful reader.

### What §13 does NOT observe, said out loud

- **The OOM-THROW regime.** Not executed, by the prover or here: it commits real memory and would thrash the
  operator's box, and **Darwin ignores `setrlimit` AS/DATA** (the sandbox spike's own Caveat 1), so it cannot
  be bounded cheaply. It is the MORE SEVERE arm — the daemon dies, so the defer never runs — and obligation 12
  is what covers it. Recorded as reasoned, never as measured.
- **The wire boundary's honesty (a dropped connection is not a refusal).** `POST /v1/provision/ingest`
  answering `{"ingested":false}` rather than dropping the connection belongs to `cmd/scd` and to a unit with a
  daemon harness (`gates/provision`). Obligation 12 removes THIS trigger, and an arbitrary panic in a handler
  is a different, broader property. Not gated here, and named so the omission is a decision.
- **Any other panic path in `ReopenCorpus`.** Obligation 13 is stated generally and observed on one trigger.

---

## 13a. AMENDMENT AT ACCEPTANCE — obligation 12 IS observable, on a different axis; obligation 13 is not

**§13 froze a MECHANISM because no gate could see the property. The builder then measured what that cost**
(`REPORT-24COST-P1-24CITE-P1-builder.md` §3), and the measurement is the reason this section exists:

| state | `G-STG-r` | re-measured by the reviewer at acceptance |
|---|---|---|
| both halves (HEAD) | GREEN | GREEN |
| bound present, `recover()` deleted | GREEN | **GREEN — confirmed** |
| `recover()` present, **the frozen mechanism deleted** | GREEN | **GREEN — confirmed** |

**Obligation 12 was dead code as far as the exam could tell**, inside a section that froze it precisely
because it expected to be unable to see it. A CONTRACT THAT FREEZES A MECHANISM *BECAUSE* NO GATE CAN SEE IT
SHOULD BE ASKED WHETHER A DIFFERENT AXIS CAN — and the builder found the axis and handed it over MEASURED
rather than argued.

**THE AXIS IS ALLOCATION.** A bound decided before the read allocates nothing; a read attempted first
allocates the artefact's APPARENT size. `runtime.ReadMemStats().TotalAlloc` delta across `ReopenCorpus`, with
an artefact of **2 GiB apparent / one block allocated** — the MIDDLE regime, below `maxAlloc` so nothing
panics and above the 64 MB scratch so the bound must refuse:

| state | `TotalAlloc` delta |
|---|---|
| bound present (HEAD) | **1,058,984 B** (reviewer) / 1,059,576 B (builder) |
| bound deleted | **~2,148,555,472 B** |

A 2000× separation, mechanical, no wall-clock heuristic, no memory-pressure regime. **`G-STG-u` is that
measurement frozen**, authored at this acceptance under `docs/03` §4 with the reason recorded here and in
`REVIEW-24COST-P1-24CITE-P1-accept.md` §4.

**OBLIGATION 13's `recover()` HAS NO GATE, AND THAT IS RECORDED RATHER THAN PAPERED OVER.** Once the bound
lands there is no reachable panic left for a fixture to drive it with, so its deletion is invisible to every
arm — measured above, in both directions. It is defence-in-depth against the exit nobody has found yet. **A
mutant that could isolate it would itself be a second, unfixed instance of obligation 12**, which is the same
asymmetry `gates/bounded-read` §3 records for BR-4. The residual is real and it is small; what would be
dishonest is a mutant deleting both halves at once filed as certifying either.

---

## 14. AMENDMENT — the axis gains DEPTH: the pin exists and is not passed (`24STAGE-P8`, LOW, prover pass 44)

Read OPEN-FINDINGS `24STAGE-P8` for the measurement. In one sentence: **at all five `ShredCorpusFile` sites
`O_NOFOLLOW` is the only containment, and it binds only the FINAL COMPONENT.**

`shredFile` constructs `destructionTarget{name: path, display: path}` — `root` **nil**, `want` **nil** — and
its comment says why: *"a fixed name under the operator's staging path, reached with no traversal on the way
… and on the FINAL component they are exactly right."* **True about the final component, false about the
path.** MEASURED with the staging **DIRECTORY** replaced by a symlink: `ShredCorpusFile(<base>/staging/
corpus.db)` returned `<nil>` and a victim at `<base>/elsewhere/corpus.db`, outside the staging dir and never
classified, was overwritten and UNLINKED — **the destruction reported SUCCESS.** `identityRefusal`'s own error
text describes this exact scenario as what the pin is for.

**Why nothing saw it: the axis sequence gains DEPTH.** extension → TYPE → INODE → FILESYSTEM → COST → TIME →
**ANCESTOR**. Every fixture in this unit varies the symlink at the **FINAL component**
(`g_stg_entry_type_test.go:178`, `g_stg_staging_path_survives_test.go:154`), and `G-STG-p`/`G-STG-q` exercise
the SWEEP path where `root`/`want` are non-nil. **Nothing holds the final component constant while varying an
ANCESTOR** — the diagnostic this family has now produced seven times.

**REACH is LOW and the caveat is the point, not a footnote.** `scd` runs as the operator (a LaunchAgent, never
root — `docs/00` §6), so a local process able to replace the staging dir already runs with the appliance's
privileges. **This is not a privilege gain for a same-user adversary.** What it IS: a containment claim a
comment asserts and the code does not hold, on the IRREVERSIBLE path, with the mechanism already built.

### FROZEN — the additional obligation

15. **A fixed-name destruction is confined to the directory the appliance was POINTED AT, and that directory
    must be a directory rather than a NAME for one.** When the final directory component of the artefact's
    path is a symbolic link, the destruction refuses; it does not follow it. The refusal NAMES the path, and
    **it must not read as an absence** (`24STAGE-P7`'s rule: an escape is never `fs.ErrNotExist`).

> **THIS SECTION'S TITLE NAMES A MECHANISM THAT IS NOT THE FIX, AND THE NEXT READER MUST NOT "COMPLETE" IT.**
> *Amended at acceptance, 2026-07-30 — builder hole `H-r10-4` and report §3, and the builder is right.*
> *"The pin exists and is not passed"* is an accurate description of the STATE and a wrong prescription for the
> REPAIR. **Passing `destructionTarget{root: os.OpenRoot(dir), name: filepath.Base(path)}` at these five sites
> would silently delete the final-component protection they currently have.** `os.Root` resolves in-root
> symlinks ITSELF, so `O_NOFOLLOW` is a NO-OP through it — measured at `c726748c` and recorded in
> `destructionTarget`'s own comment — and at these sites `want` is nil, so `identityRefusal` is inactive and
> nothing else would catch it. A final component swapped for a link to another in-root artefact would then be
> followed and overwritten, which is `G-STG-h`'s and `G-PT-k`'s subject. **PASSING THE PIN TRADES OBLIGATION 15
> FOR OBLIGATION 11.** Getting both would need an `lstat`-then-open on the final component — the two-decisions-
> about-two-objects window `shredTarget` explicitly refuses to open. So obligation 15's TEXT is what governs and
> the directory is asked about SEPARATELY, before the open, which is how the builder implemented it.
>
> **AND THE REFUSAL'S WORDING READS AS THOUGH THE DECISION WERE ATOMIC, AND IT IS NOT.** `pointedAtDirRefusal`
> opens the directory; `shredTarget` then opens the artefact through the pathname again. A swap BETWEEN those
> two calls is not caught. That is §12's TIME axis, which the *does NOT observe* list below already owns at
> these sites, and it is restated here because it is a property of THIS mechanism and not only of the family.

**ANTI-VACUITY, and it is load-bearing on macOS specifically.** *"Refuse any symlink anywhere in the path"* is
the cheapest green and it bricks the appliance on its own platform: `/var` is a symlink to `private/var`, so
every `t.TempDir()` and every default `$TMPDIR` staging path has a symlinked ANCESTOR. **Components above the
directory the appliance was pointed at are the OPERATOR'S OWN CONFIGURATION and are resolved normally.** An
ordinary staging corpus reached through a symlinked ancestor must still be destroyed and must still report
`nil`. That is what makes obligation 15 a containment rule rather than a refusal-used-as-an-excuse (§9).

### What §14's gate observes

| the input | result | gate |
|---|---|---|
| a victim at `<base>/elsewhere/corpus.db`; `<base>/staging` is a SYMLINK to `<base>/elsewhere`; the final component `corpus.db` is an ordinary regular file | the victim's bytes are INTACT, its directory entry is PRESENT, and the shred REFUSED and named the path — and the refusal is not `fs.ErrNotExist` | `G-STG-v` |
| an ordinary corpus at `<base>/link/staging/corpus.db` where `<base>/link` is a symlink to `<base>/real` — a symlinked ANCESTOR **above** the directory the appliance was pointed at | destroyed, and `nil` returned | `G-STG-v` control |

### What §14 does NOT observe, said out loud

- **Adoption at the five call sites.** Three are in `cmd/scd` (`provision_ingest.go:74/90/111`), one in
  `cmd/scd/main.go:305`, one is `sealed_open.go`'s deferred shred; the first four are `package main` and no
  gate in this tree can call them. The obligation is on `ShredCorpusFile`, which is the ONE HOME all five
  reach, and that is what carries them.
- **A swap that happens AFTER the destruction has resolved the directory.** That is §12's TIME axis, already
  frozen, and on the fixed-name sites there is no earlier pin for a fixture to establish an ordering against
  — the function is handed a pathname and nothing else. Named so the omission is a decision.

---

## 15. AMENDMENT — the bound binds the DECISION, not the READ (`24COST-P3`, LOW, prover pass 44)

Read OPEN-FINDINGS `24COST-P3`. In one sentence: **`fi.Size()` bounds a DECISION and nothing bounds the READ —
there is no `io.LimitReader`.** MEASURED: the bound passed on a 4096-byte artefact and the read then consumed
**2,155,876,352 bytes — 526,336× the size the bound was computed from.**

**A CONTRACT THAT FREEZES A *MECHANISM* HAS NOT FROZEN THE *PROPERTY*.** §13 handed the requirement to prose —
*"the bound has to be decided BEFORE the read, from a `stat`"* — the builder implemented exactly that, and the
sentence is satisfiable without binding a single byte. `staged_read.go:43-46` defends the choice — *"io.ReadAll
… grows incrementally, so if the bound above were ever wrong the cost is paid gradually and observably"* — and
**both halves of that are false: the growth is bounded by nothing and observed by nobody.**

**REACH is LOW and exact.** On the shipped path the writer is SEQUENCED (`cmd.CombinedOutput()` waits, then
`os.Rename` promotes, then `reopenStore` reads), so there is no concurrent writer today. It is a latent
mechanism defect that becomes `24COST-P1` verbatim the moment anything appends to the staging path.

### FROZEN — the additional obligation

16. **The bytes the read CONSUMES are bounded, not merely the number the bound was decided from.** The
    artefact may not cost this box more than the bound, whatever it does after the `stat`; exceeding it is a
    refusal that names it.

**ANTI-VACUITY:** an ordinary corpus of the admitted size must still read COMPLETELY and serve. A bound that
truncates the corpus is worse than the unbounded read — `G-STG-s` is that arm and it stands unchanged.

> **THE HALF OF OBLIGATION 16 THAT MAKES THE OTHER HALF SAFE IS UNGATED, AND IT IS THE `+1`.** *Recorded at
> acceptance, 2026-07-30, with the measurement.* The builder implemented the obligation as
> `io.ReadAll(io.LimitReader(f, fi.Size()+1))` in `core/artefact.ReadWhole`, and the extra byte is the whole
> mechanism of the sentence above: **exceeding the bound can only be *"a refusal that names it"* if exceeding
> it is DETECTABLE**, and reading exactly the promised number of bytes cannot tell a complete artefact from a
> truncation of a larger one. Drop the `+1` and the obligation's letter still holds — the read consumes no more
> than the bound — while its purpose inverts: the artefact is silently TRUNCATED and served, which for a
> loadout verifies a roster nobody provisioned and for a DEK blob derives a different key.
>
> **MEASURED at this acceptance** with `LimitReader(f, fi.Size()+1)` → `LimitReader(f, fi.Size())`: `G-STG-t`
> **ok**, `G-BR-d` **ok**, `G-BR-a` **ok**. Nothing reds. The reason is structural: this fixture grows the
> artefact with `os.Truncate`, so everything past the initial size is ZEROES and a 32 MiB read of it is
> byte-for-byte the complete original — **the ALLOCATION axis, which is the axis §13a earned, is the wrong
> axis for this half.** The fixture that would see it is named in `gates/bounded-read/CONTRACT.md` §3 (a writer
> appending REAL content with a tail marker, asserting complete-or-refused rather than a byte count) and is
> recorded there as OWED rather than landed, because it is not yet proven satisfiable and **a gate that cannot
> go green is worse than none.** This is the same shape as §15's own finding one level further down: a
> contract froze a mechanism, the mechanism was implemented exactly, and the exam observes the part of it that
> is cheap to observe.

### What §15's gate observes

`G-STG-t`, on the ADMITTED arm — **the arm `G-STG-r` and `G-STG-u` cannot reach**, because both of them drive
the refusal. The fixture is a corpus that is inside the bound when it is stat'd and outside it by the time it
is read, and it **PROVES ITS OWN ORDERING FROM THE PRODUCT'S ANSWER**: the grown size is above the mission's
scratch, so an attempt in which the growth beat the `stat` is REFUSED and is therefore visibly not the arm
under test. The assertion is ALLOCATION, as in §13a. The sweep over start delays is what makes the window
certain rather than lucky, and a run in which no attempt was admitted says **FIXTURE FAILED** rather than
passing (`24STAGE-P7`'s rule for a fixture whose ordering did not hold).

---

## 16. AMENDMENT — the axis is the two CALLS, not the two sites (`24STAGE-P9`, HIGH, prover pass 46)

Read OPEN-FINDINGS `24STAGE-P9` for the measurement. In one sentence: **`pointedAtDirRefusal` opens the
staging directory and CLOSES it, and `shredTarget` then re-resolves the same pathname from its first
component, so a swap landing between the two calls destroys an operator file outside the directory that was
validated — and the call reports success.**

`seal_db.go:157` opens the directory; `:159` discards the descriptor (`_ = f.Close()`); `:134` hands
`shredTarget` a bare pathname; at `:217-223` `t.root` is nil and at `:252` `t.want` is nil, so neither the pin
nor the identity check is armed. **MEASURED by the prover 5/5 runs, 1-8 attempts, under a second each**, with
`renamex_np(RENAME_SWAP)` so the name is never absent: an operator file outside staging, classified by no
traversal, **overwritten with the shred pattern and UNLINKED in every run.**

### THIS SECTION IS THE REVIEWER'S DEFECT, AND §14 ALREADY WROTE IT DOWN

**§14's blockquote names this window in the product's own terms** — *"`pointedAtDirRefusal` opens the
directory; `shredTarget` then opens the artefact through the pathname again. A swap BETWEEN those two calls is
not caught"* — and then §14's *does NOT observe* list declined the fixture: *"on the fixed-name sites there is
no earlier pin for a fixture to establish an ordering against — the function is handed a pathname and nothing
else."* **The window was identified, written down, and left ungated in the same section, one round before a
HIGH was measured through it.**

That is the SECOND time this contract family has done exactly this, and §12 already recorded the first:
`gates/zeroize-plaintext/CONTRACT.md` §6 *"looked straight at"* the TIME axis, asserted obligations 11+12
closed it, and declined the fixture as flake-prone — **"a declined fixture is a decision; a declined fixture
recorded as a closed property is how it survived a round."** §14 repeated the shape with a better excuse. The
excuse was also wrong, and the correction is worth more than the diagnosis:

> **AN ORDERING CAN BE ESTABLISHED WITHOUT A PIN, BY MAKING THE ESCAPE SELF-IDENTIFYING AND THE WINDOW
> INDEPENDENTLY WITNESSED.** §14 assumed the fixture needed something inside the product to order against.
> `G-STG-w` needs three things, none of them a sleep and none of them in the product:
>
> 1. **the swap is ATOMIC** (`renameatx_np(RENAME_SWAP)`), so the name is never ABSENT and no observation is
>    ambiguous with `pointedAtDirRefusal`'s absent-directory arm (`:163-164`);
> 2. **the partner entry is a SYMLINK, not a second directory**, so a destruction that resolves the pathname
>    CONSISTENTLY cannot reach the victim in either state — it destroys the mission's own corpus, or it
>    refuses under obligation 15. **The victim's death is attributable to the ordering and to nothing else**;
> 3. **the window is witnessed by something that is not the escape**: each directory holds a `witness` file
>    naming itself and a read-only prober reads `<staging>/witness` throughout the call, so an attempt in
>    which both names were seen is an attempt in which that one pathname demonstrably resolved to two
>    different objects while the destruction ran.
>
> Without (3) the arm cannot distinguish *"the fix holds"* from *"the race did not happen"*, which is why a
> run with no admitted window reports **FIXTURE FAILED**.

**Why gate and mutant missed it, and it is not the same sentence as §12's.** §12's answer was *every fixture
is a STATIC TREE*. That is now false — `G-STG-o` mutates a tree during a destruction — and the residue is
narrower and worse: **`G-STG-o` mutates during a TRAVERSAL, where `root` and `want` are both non-nil, and the
five fixed-name sites have no traversal at all.** So the one fixture in this unit that varies time exercises
the one code path where the defect cannot exist. And no mutant of a single decision can express *"and
concurrently something renames a directory"* — the axis is not perturbable from the code, so `--apply-all`
cannot reach it however many mutants are recorded.

### FROZEN — the additional obligation

17. **The directory a fixed-name destruction CHECKS and the directory it resolves the artefact's final
    component THROUGH must be the same OBJECT, not the same NAME.** A pathname re-resolved after the check is
    not the object the check answered about. Where the two cannot be made one, the destruction refuses, NAMES
    the artefact, and does not report it destroyed — and the refusal must not read as an absence
    (`24STAGE-P7`'s rule), nor claim that nothing was unlinked when something was.

**MECHANISM IS THE BUILDER'S**, and the row names the one this product already owns: resolve the final
component through the descriptor the check is already holding (`os.Root`/`openat`), so **no window exists
rather than a narrow one**. `destructionTarget.root` is that mechanism and it is nil at these five sites.
**§14's blockquote is still governing and it constrains the repair:** `os.Root` resolves in-root symlinks
itself, so a pin whose root is the staging directory makes `O_NOFOLLOW` a no-op on the final component and
trades obligation 15 for obligation 11 unless `want` is armed too. Getting all three is what obligation 17
asks for; how, is not frozen here.

**ANTI-VACUITY, and it is the whole risk on this axis.** The cheapest green is *refuse whenever anything could
be moving* — a mtime/ino re-check that fires on the ordinary path, or a blanket refusal on the shape. **An
ordinary staging corpus in a directory nothing is touching must still be overwritten, unlinked, and reported
`nil`, every time**, and the boot sweep runs this path on every boot (§9). A destruction that stops destroying
the mission's plaintext has not been contained, it has been disarmed.

### What §16's gate observes

| the input | result | gate |
|---|---|---|
| the operator's four artefacts in a directory of their own; the entry the appliance is pointed at swapped ATOMICALLY with a SYMLINK to that directory, continuously, while `ShredCorpusFile` runs; the window independently witnessed per attempt | the operator's artefacts are **byte-intact and present**; and where the destruction refuses it names the artefact and does not read as an absence; and `nil` is never returned over surviving mission plaintext | `G-STG-w` |
| the same shape with **nothing moving** — the symlink partner present and never swapped — 25 ordinary shreds | destroyed, `nil` returned, the operator's artefacts untouched | `G-STG-w` control |

**MEASURED RED AT HEAD `01dac3b2`, ATTEMPT 1, 0.02 s**, with the control arm GREEN in 0.42 s:

```
UNLINKED <base>/operator/corpus.db      (6 atomic swaps in the call; <staging>/witness resolved to
                                         [STAGING OPERATOR] while the call was running)
returned: "<staging>/corpus.db IS STILL THERE after the shred: the plaintext survived the destruction …
           <staging>/corpus.db-wal: it was NOT destroyed … Nothing was overwritten and nothing was
           unlinked: point the appliance at a directory the product owns"
```

**THE REFUSAL IS A FALSE STATEMENT, AND IT IS THE THIRD TIME THIS FAMILY HAS PRODUCED ONE.** The error the
operator reads says *"Nothing was overwritten and nothing was unlinked"* **in the same call that unlinked the
operator's file**, and its first clause reports the mission's plaintext as SURVIVING — true of the artefact it
names and irrelevant to what was destroyed. Compare `24STAGE-P4`'s *"whatever is at the far end is
untouched"*, reproduced with every fix for it green (§12). The gate charges the EFFECT, not the wording,
because an assertion over the product's error text would freeze a string; obligation 17's last clause is what
carries the wording.

### What §16 does NOT observe, said out loud

- **The five call sites' adoption**, for the reason §14 records: four are `package main`. Obligation 17 is on
  `ShredCorpusFile`, the ONE HOME all five reach.
- **The sweep path** (`ShredStagingDir`). It carries `root` and `want` and obligation 11 governs it;
  `G-STG-o`/`G-STG-p`/`G-STG-q` own it. This section is exclusively about the fixed-name sites.
- **Non-darwin platforms.** `RENAME_SWAP` is a Darwin primitive and it is what makes the fixture deterministic
  instead of flaky, so `G-STG-w` is `//go:build gate && darwin`. The appliance is macOS (`docs/00` §1), so the
  shipped platform is covered; a linux build of this unit does not carry this gate, which is recorded here so
  that it is a decision rather than an accident of where the fixture was written.
- **The reach precondition.** The row grades HIGH on EFFECT and states plainly that *no-adversary-required is
  FALSE*: something must replace the staging directory while the zeroize runs (a second appliance instance, an
  operator or backup tool doing an atomic directory replace). The gate supplies that something. **It does not
  claim the window opens by itself**, and MED is a defensible grade if the precondition is judged to dominate
  — that is the operator's call and not this contract's.

---

## 17. AMENDMENT — the ABSENT arm opens NOTHING (`24STAGE-P10`, HIGH, verification pass 2026-08-16)

Obligation 17 pinned the directory the destruction VALIDATED and resolved the final component through it — but
ONLY on the arm where that directory EXISTS. `shredFile` has a SECOND arm, reached when the pointed-at
directory is ABSENT (`pinPointedAtDir` returns `(nil, nil)` on `fs.ErrNotExist`), and on that arm it handed
`shredTarget` a bare `destructionTarget{name: path}` and let it open the ABSOLUTE path. `os.OpenFile`
re-resolves from the first component and `O_NOFOLLOW` binds only the FINAL one — so an INTERMEDIATE directory
that APPEARS as a symlink AFTER the absence check (the pin found nothing; a symlink is planted; the open
follows it) redirected the destruction to an operator artefact OUTSIDE the staging tree, overwrote+unlinked
it, and never reached the mission's real staging corpus. A MISSED shred wearing an absence: `ShredCorpusFile`
reports success against a decoy and the mission plaintext survives the zeroize. `G-STG-w`'s dir↔symlink
`RENAME_SWAP` keeps the pointed-at name NEVER absent, so its check always refuses the symlink (obligation 15)
— the absent↔symlink window is the one arm it excludes by construction.

### FROZEN — the additional obligation

18. **When the pointed-at directory is ABSENT, the destruction opens NOTHING.** An absent directory holds no
    mission plaintext — a file cannot live in a directory that is not there — so the true answer is *there is
    nothing to destroy* (`nil`), reached WITHOUT a redirectable open. This is not the "refuse" obligation 17's
    prose warns against; it is the honest empty verdict, reached by opening nothing rather than by opening an
    absolute path an adversary can re-point between the check and the open. `G-STG-x` authored GREEN, RED under
    a mutant that restores `shredFile`'s bare open (measured: the operator's `corpus.db-journal` outside the
    tree UNLINKED at attempt 17), with the swapper's symlink-plant proven each run so the window is never
    vacuously absent.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 19 | 2026-08-16 | **§17 added: the ABSENT arm opens NOTHING.** Obligation 18 frozen and `G-STG-x` authored GREEN, RED under a mutant that restores `shredFile`'s bare-open ENOENT arm (measured: an operator artefact outside the staging tree UNLINKED at attempt 17), the swapper's symlink-plant proven each run so the window is never vacuously absent. | OPEN-FINDINGS **`24STAGE-P10`** (HIGH), verification pass 2026-08-16. **The one live capture-survival hole the SPILL/STAGE re-measurement left open, and the TIME axis rotated onto the ABSENT arm:** obligation 17 (§16) pinned the directory on the arm where it EXISTS; this arm, reached when it is absent, re-resolved an absolute path from root with `O_NOFOLLOW` only on the final component, so an intermediate directory appearing as a symlink after the absence check was followed. `G-STG-w`'s `RENAME_SWAP` keeps the name never-absent by construction and cannot reach it. |
| 18 | 2026-07-30 | **§16 added: the axis is the two CALLS.** Obligation 17 frozen and `G-STG-w` authored — **MEASURED RED at HEAD on attempt 1 in 0.02 s** (the operator's `corpus.db` UNLINKED, the refusal claiming nothing was unlinked), control arm GREEN over 25 ordinary shreds. The fixture establishes its ordering with an ATOMIC swap, a SYMLINK partner that makes the escape self-identifying, and a read-only witness that makes the window observable independently of the escape; a run with no admitted window says **FIXTURE FAILED**. | OPEN-FINDINGS **`24STAGE-P9`** (HIGH), prover pass 46. **A reviewer defect, and the worst-shaped one this contract has recorded: §14's own blockquote names this window in the product's own line numbers, and §14's *does NOT observe* list declines to gate it in the same section** — the exact failure §12 diagnosed one section earlier (*a declined fixture recorded as a closed property is how it survived a round*), repeated with a better excuse. The excuse — *"there is no earlier pin for a fixture to establish an ordering against"* — is answered by the three constructions in §16: an ordering can be established from OUTSIDE the product when the escape is made self-identifying and the window is independently witnessed. |
| 17 | 2026-07-30 | **AT THE ACCEPTANCE of `24COST-P2`/`24COST-P3`/`24STAGE-P8`.** (a) §14 gains a blockquote: **its own title names a mechanism that is not the fix** — passing the pin trades obligation 15 for obligation 11 — plus the restatement that `pointedAtDirRefusal` and `shredTarget` resolve the pathname twice, so the refusal's wording reads atomic and is not. (b) §15 gains a blockquote: **the `+1` is ungated**, with the measurement (`G-STG-t`/`G-BR-d`/`G-BR-a` all ok without it) and the named fixture, recorded OWED. (c) Obligations 15 and 16 **mutant-certified**: `G-STG-t` RED under the LimitReader removed with the growth check LEFT IN; `G-STG-v` RED on BOTH arms under two mutants — the call deleted (escape) and any symlinked ancestor refused (control). `gates/zeroize-staging` **33/33 RED**, and the three previously-rotted mutants (`g-stg-r`/`g-stg-s`/`g-stg-u`) re-anchored and re-measured. | (a) is builder hole **`H-r10-4`** + report §3 and the builder is right: it implemented obligation 15's TEXT and declined the mechanism the section's TITLE points at, with the measured reason. **A diagnosis-by-title is not an obligation, and this one pointed at a repair that would delete a protection five sites currently have** — the next reader would have "completed" the fix and silently traded obligation 11 away. (b) came out of writing `g-stg-t`'s mutant and asking what the one line it must leave standing is worth: the answer is that the surviving growth check reports the violation perfectly and holds nothing, which is the builder's own §2 sentence — **A FIX THAT REPORTS A PROPERTY IS NOT A FIX THAT HOLDS IT** — and the `+1` is the half that holds it. |
| 16 | 2026-07-30 | **§15 added: the bound binds the DECISION, not the READ.** Obligation 16 frozen and `G-STG-t` authored — the ADMITTED arm, on the allocation axis, with a self-proving ordering. | OPEN-FINDINGS **`24COST-P3`** (LOW), prover pass 44. **A reviewer defect of a new kind: §13 froze a MECHANISM in prose because no gate could see the property, and the mechanism is satisfiable without the property.** "Decided before the read, from a stat" was implemented exactly and the read consumed 526,336× the bound. The gate that was supposed to hold it drives only the REFUSAL arm, where the read never starts, so every assertion in it is satisfied by a bound that binds only the decision. |
| 15 | 2026-07-30 | **§14 added: the axis gains DEPTH (ANCESTOR).** Obligation 15 frozen and `G-STG-v` authored, holding the FINAL component constant while varying the directory the appliance was pointed at, with a symlinked-ancestor control that is load-bearing on macOS. | OPEN-FINDINGS **`24STAGE-P8`** (LOW), prover pass 44. The seventh rotation of one diagnosis: **a destruction is gated on what it FINDS, never on whether finding that is the whole EXTENSION.** The pin was BUILT for this at `24STAGE-P7` and the five fixed-name sites do not pass it, under a comment asserting they do not need to — which is exactly the class *"test the property a COMMENT asserts"* was written for. |
| 14 | 2026-07-30 | **§13a added AT THE ACCEPTANCE of `24COST-P1`: obligation 12 is observable on the ALLOCATION axis and `G-STG-u` is authored for it; obligation 13's `recover()` is recorded as having no gate.** The three-state table is re-measured by the reviewer, not taken from the report. | **Builder hole `H-r9-4`, and it is a REVIEWER defect: `G-STG-r` measures GREEN with its own frozen mechanism deleted.** §13 froze a HOW because it expected the gate to be blind, and then did not ask whether a different axis could see it. The builder measured all three states, proposed `TotalAlloc` delta in the MIDDLE regime as the separator, measured a 2000× gap, deleted its probe because *"it was mine and it is not a gate"*, and handed the fixture over — the protocol working in the direction it is hardest to follow, for the second acceptance running. |
| 13 | 2026-07-30 | **§13 added: the COST of the CONSTRUCTION, and the EIGHTH EXIT.** Three obligations frozen (12 the read is bounded BEFORE it is attempted · 13 `ReopenCorpus` returns rather than panics · 14 the destruction's verdict reaches the operator on non-return exits) and **`G-STG-r` authored RED — measured, both halves: `makeslice: cap out of range` escaped the reopen AND `err` came back `<nil>` with the canary readable** — with `G-STG-s` GREEN as the anti-vacuity control. **Obligation 12 freezes a MECHANISM, which this contract otherwise never does, and the argument is recorded: the gate cannot distinguish a `recover()` from a pre-read bound, and a `recover()` does not catch the OOM THROW.** | OPEN-FINDINGS **`24COST-P1`** (HIGH), prover pass 43. **A reviewer defect, and it is §9's OWN diagnosis applied to only one of two directions:** §9 froze the cost of the DESTRUCTION and closed the sparse lever on the write path; the same helper's caller reads the same operator-supplied artefact three metres away, and `os.ReadFile` sizes its buffer from the APPARENT size. The result is a shape this contract has met twice — the destruction's honest refusal assigned to a discarded named return, and `nil`-over-a-readable-canary at the boundary, except that `net/http` recovers per connection so the operator gets a **dropped connection** and `/v1/status` still answers `{"alive":true}`. **`24STAGE-P1` verbatim, and worse, because there is not even a 500 to notice.** The reviewer then wrote the same defect into the gate's own honesty arm (`os.ReadFile` on its own 1 PiB fixture) and had to bound that too. |
| 12 | 2026-07-30 | **§12a added AT THE ACCEPTANCE of `24STAGE-P7`: obligation 11 restated as the two claims it actually makes (11a the in-root identity, 11b the unlink and the verdict), and `G-STG-p` + `G-STG-q` authored — GREEN at HEAD, each RED under a mutant that deletes exactly ONE half, with `G-STG-o` staying GREEN under both.** The oracle's own pin is recorded as defence in depth whose harm could not be constructed, deliberately, rather than left looking observed. | **Builder hole `H-p7-1`, and it is a REVIEWER defect: `G-STG-o` measures GREEN with EITHER half of the fix deleted**, so for one round each half was dead code as far as the exam could tell — `docs/04` #11/#12 inside the gate written to close a HIGH. Its fixture holds two axes constant at once: the swap leaves the root, so the pinned OPEN decides and `os.Root` FOLLOWING an **in-root** link is never exercised (`O_NOFOLLOW` is a **NO-OP through the pin**, measured, c726748c); and the open refuses, so the UNLINK and the ORACLE are never reached. The builder measured both, said so, named it *"the item I would gate first"*, and did not gate it because `gates/` is not its file — the protocol working in the direction it is hardest to follow. `docs/03` §4 permits a gate at acceptance exactly here. |
| 11 | 2026-07-30 | **§12 added: the axis is TIME.** Obligation 11 frozen (the object the destruction WRITES must be proven to be the object the traversal CLASSIFIED, and a re-derived pathname is not that proof) and `G-STG-o` authored **RED — measured 5/5, 0.07 s per run**, with a concurrent mutator that fires on STATE CHANGE and **proves its own ordering from the filesystem** (the window artefact is still unlinked-pending at swap time, so the destruction cannot yet have opened the entry below), and an ordinary two-level tree as the control. The honesty half is a CONJUNCTION rather than a demanded refusal, because the two sound fixes disagree about the verdict. Mechanism left to the builder; two are named, with the ABA residual of the cheaper one recorded. | OPEN-FINDINGS **`24STAGE-P7`** (HIGH), prover pass 42. **A reviewer defect, and a NEW class rather than a seventh rotation of extension: every property in this contract is asked of an OBJECT, once, and the answer EXPIRES.** `O_NOFOLLOW` constrains only the FINAL component; every intermediate directory is re-resolved at `open(2)`. Measured with all six earlier rotations green: a 69 MB operator file outside the root overwritten with `crypto/rand` **observed in flight**, `Shred`→`<nil>`, `Gone()`→`(true,<nil>)`. **And `gates/zeroize-plaintext/CONTRACT.md` §6 looked straight at this window, declared obligations 11+12 closed it, and declined the fixture as flake-prone — the product then carried the claim at `staging_links_unix.go:32-33` and `seal_db.go:185-189`. A declined fixture is a decision; a declined fixture recorded as a closed property is how it survived a round.** Why nothing saw it: **every fixture in both units is a STATIC TREE** — the subdirectory *shape* is covered by eight gate files, but nothing mutates the tree WHILE the destruction runs, every `go func` in either unit is a hang detector, and no single-decision mutant can express *"and concurrently something renames a directory"*. There was nothing in the code to perturb. |
| 10 | 2026-07-30 | **§11 added: a POINTER, not a new bound.** `24STAGE-P6`'s obligations (11, 12) are frozen in `gates/zeroize-plaintext/CONTRACT.md` §6 and gated by `G-PT-k` there, because they belong to `shredFile` — the function all six callers of the destruction reach — and not to the traversal one of them performs. Nothing in §1–§10 changes. | OPEN-FINDINGS **`24STAGE-P6`** (HIGH), prover pass 41: **every containment bound in this contract lives in `scanStagingDir`, which `ShredCorpusFile` does not call**, so obligations 3 and 5 are both escapable at a different call site with their fixes in place and GREEN. Recorded HERE as well as there because the blindness was structural — the two units split the destruction by which PROPERTY they own — and a reader of this contract must not be able to finish it believing the destruction is bounded. |
| 9 | 2026-07-30 | **§10 added: the FILESYSTEM axis.** Obligation 10 frozen (the destruction may not modify a byte that is not on the resolved root's filesystem) and `G-STG-n` authored **RED**, with an unprivileged nested-mount fixture that asserts itself and a control that ASSERTS single-device-ness rather than assuming it. | **Builder hole `H-p4-7`, measured by the builder with §7's fix in place and re-measured independently by the reviewer**: `Shred` → `<nil>`, `Survived=[]`, `Gone=(true,<nil>)`, and the operator's file on a DIFFERENT VOLUME unlinked. **The fifth rotation of one diagnosis, and every earlier fixture held this axis constant** — all four of §7's are inside one `t.TempDir()`. The builder measured it, said so, and deliberately did NOT fix it, because a unit built before its gate exists is a unit whose gate learns its shape; that is the protocol working in the direction it is hardest to follow. |
| 1 | 2026-07-29 | Contract authored; `ShredStagingDir` and `StagingHalf` frozen before implementation, and `ReopenCorpus`'s destroy-on-every-exit obligation added to an already-frozen signature (behaviour, not shape). | OPEN-FINDINGS `24STAGE-P1` (HIGH) + `24STAGE-P2` (MED), prover pass 37. **The lesson this unit exists to install, and it is a reviewer defect: a CONTRACT that enumerates N things to destroy needs a separate check that N is the whole extension of the thing it is destroying.** `gates/zeroize-shred` and `gates/zeroize-plaintext` are both complete and correct against their own texts, and their texts were short by one half. Thirteen mutants all perturbed halves that existed. |
| 2 | 2026-07-29 | §3's `ReopenCorpus` prose corrected from `(*SealedStore, error)` to `(*Store, error)`. Prose only — the shipped signature and every gate always used `(*Store, error)`, so nothing was blocked. | The builder's `H-stg-4`, and it was right to flag it rather than silently fix a document it may not edit. A frozen signature that is wrong in the freezing document is the drift this change log exists for; recorded rather than corrected in place with no trace. |
| 3 | 2026-07-29 | **§6 added: the ENTRY TYPE.** Four further obligations frozen (classify entries · a vanished link is not a vanished corpus · the destruction is bounded by `dir` · an unsweepable path is a refusal, not a deletion) and three gates authored RED against them — `G-STG-g`, `G-STG-h`, `G-STG-i`. | OPEN-FINDINGS `24STAGE-P3` (HIGH), prover pass 38. **A reviewer defect, and the same one as row 1 rotated ninety degrees:** row 1 learned that a contract enumerating N things to destroy needs a check that N is the whole extension. This contract then described its whole extension by CONTENT and never once by TYPE, so the unit built to stop a missing half shipped with a missing entry class. §4's five fixtures hold the entry type constant, and the implementation's own stated safety property — one traversal shared by destruction and observation — is exactly what makes the two agree on a wrong answer. |
| 4 | 2026-07-29 | `G-STG-b`'s unshreddable artefact renamed `locked` → `aa-locked` (gate amended at acceptance, `docs/03` §4). | **The mutant pass found this gate half vacuous and it is the reviewer's.** `filepath.Walk` is lexical, so `locked/` was visited AFTER every `corpus.db*`; the mutant *"abort on the first artefact you cannot destroy"* therefore aborted last and `G-STG-b` STAYED GREEN over it (measured: `g-stg-b-the-sweep-stops-at-the-first-survivor` reported VACUOUS on the first pass). Named to sort first, all six artefacts survive the mutant and the gate reds. The gate's *"it did not abandon the rest"* half was unfalsifiable until this rename. |
| 5 | 2026-07-29 | **§7 added: the CONTAINMENT AXIS.** One further obligation frozen (the destruction must not modify a byte reachable only from outside the resolved root; for a regular file, path containment does not establish that) and `G-STG-j` authored RED against it, with an anti-vacuity control that varies the LINK KIND. The one alternative fix it forecloses — unlink the extra name and report clean — is named in §7 with the argument, not left implicit. | OPEN-FINDINGS `24STAGE-P4` (HIGH), prover pass 39. **A reviewer defect, and the third rotation of rows 1 and 3:** row 1 checked the extension was whole, row 3 described it by TYPE and not only CONTENT, and §6's own fix then described containment by PATH and never by INODE. `IsRegular()` is RIGHT about a hard link — the classification is not what is missing. `G-STG-h`'s fixture holds the LINK KIND constant exactly as §4's five fixtures held the entry TYPE constant, and its own comment claims the mechanism does not matter while expressing the property with one mechanism. **There was no line to mutate:** all eleven of this unit's certified mutants perturb code that exists. |
| 6 | 2026-07-29 | **§6's DIAGNOSIS corrected** (obligations unchanged): the defect is the shared MISCLASSIFICATION, not the sharing, and the independence §3 demands is TEMPORAL rather than structural. The stale `staging_shred.go:29-32` citation is now to the symbol. | **The BUILDER's correction and it is right** (`REPORT-24STAGE-P3-24SWEEP-P2-builder.md` §5(a), and §5(d) for the citation). §6 said one shared traversal *"is exactly what makes the two agree on a WRONG answer"*, which taken literally prescribes duplicating the walk — and two subtly different traversals is a worse defect in the same family, because then an artefact really can be shredded but not looked for. `Gone` re-reads the filesystem AFTER `Destroy`, so it can still disagree about anything the destruction failed to do. A reviewer diagnosis that pointed at the shape instead of at what the shape was asked. |
| 8 | 2026-07-30 | **§9 added: the COST of the destruction.** Three obligations frozen (bounded working set · an unprocessable artefact is a REFUSAL that names it and does not stop · the boot sweep cannot stop the appliance coming up) and **two gates authored RED** — `G-STG-l` (the composed fourth half) and `G-STG-m` (**the shipped binary**, with the host certified by a control boot FIRST so the finding cannot present as a skip). §7's obligation 5 is recorded as written on REACHABILITY where the property is OWNERSHIP, and deliberately NOT rewritten. | OPEN-FINDINGS **`24STAGE-P5`** (HIGH), prover pass 40. **A reviewer defect and a NEW class, one level up from rows 1/3/5/6:** those are one diagnosis rotating about extension; this is *when a caller repoints a helper at a new INPUT DOMAIN, nothing re-examines the helper's implicit PRECONDITIONS.* The size-proportional buffer was SOUND for a RAM scratch whose size the product chose; **this unit** pointed it at an operator-supplied path. **Every obligation §1–§8 specifies the EFFECT and never the COST, and "is it gone" is scale-invariant** — so no fixture (all ~40-byte literals) and no correctness mutant could reach it, and a precondition that was never written down cannot be perturbed by anything. Measured on the shipped binary: `scd` dies at `main.go:120` before it binds, permanent `KeepAlive` crash loop, plaintext untouched — the exact outcome the comment eleven lines above that call claims to have avoided. |
| 7 | 2026-07-29 | **§8 added: the destruction TERMINATES.** Obligation 6 frozen and `G-STG-k` authored **GREEN**, with its mutant (`!info.IsDir()`, the same word `g-stg-h` restores) certified RED. | Builder hole **`H-p3-2`**. The 24STAGE-P3 fix removed an unbounded hang from `/v1/operator/zeroize` and from the boot path as a SIDE EFFECT of obligation 1; the builder measured it (>4s, unbounded, on a fifo with no reader), said nothing gated it, and could not gate it itself. A property nothing observes is a property the next fix may trade away without knowing it — and `docs/03` §4 permits adding a gate at acceptance exactly when the acceptance exposes a hole in the protocol. |
