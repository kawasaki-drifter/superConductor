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

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-07-29 | Contract authored; `ShredStagingDir` and `StagingHalf` frozen before implementation, and `ReopenCorpus`'s destroy-on-every-exit obligation added to an already-frozen signature (behaviour, not shape). | OPEN-FINDINGS `24STAGE-P1` (HIGH) + `24STAGE-P2` (MED), prover pass 37. **The lesson this unit exists to install, and it is a reviewer defect: a CONTRACT that enumerates N things to destroy needs a separate check that N is the whole extension of the thing it is destroying.** `gates/zeroize-shred` and `gates/zeroize-plaintext` are both complete and correct against their own texts, and their texts were short by one half. Thirteen mutants all perturbed halves that existed. |
| 2 | 2026-07-29 | §3's `ReopenCorpus` prose corrected from `(*SealedStore, error)` to `(*Store, error)`. Prose only — the shipped signature and every gate always used `(*Store, error)`, so nothing was blocked. | The builder's `H-stg-4`, and it was right to flag it rather than silently fix a document it may not edit. A frozen signature that is wrong in the freezing document is the drift this change log exists for; recorded rather than corrected in place with no trace. |
| 3 | 2026-07-29 | **§6 added: the ENTRY TYPE.** Four further obligations frozen (classify entries · a vanished link is not a vanished corpus · the destruction is bounded by `dir` · an unsweepable path is a refusal, not a deletion) and three gates authored RED against them — `G-STG-g`, `G-STG-h`, `G-STG-i`. | OPEN-FINDINGS `24STAGE-P3` (HIGH), prover pass 38. **A reviewer defect, and the same one as row 1 rotated ninety degrees:** row 1 learned that a contract enumerating N things to destroy needs a check that N is the whole extension. This contract then described its whole extension by CONTENT and never once by TYPE, so the unit built to stop a missing half shipped with a missing entry class. §4's five fixtures hold the entry type constant, and the implementation's own stated safety property — one traversal shared by destruction and observation — is exactly what makes the two agree on a wrong answer. |
| 4 | 2026-07-29 | `G-STG-b`'s unshreddable artefact renamed `locked` → `aa-locked` (gate amended at acceptance, `docs/03` §4). | **The mutant pass found this gate half vacuous and it is the reviewer's.** `filepath.Walk` is lexical, so `locked/` was visited AFTER every `corpus.db*`; the mutant *"abort on the first artefact you cannot destroy"* therefore aborted last and `G-STG-b` STAYED GREEN over it (measured: `g-stg-b-the-sweep-stops-at-the-first-survivor` reported VACUOUS on the first pass). Named to sort first, all six artefacts survive the mutant and the gate reds. The gate's *"it did not abandon the rest"* half was unfalsifiable until this rename. |
| 5 | 2026-07-29 | **§7 added: the CONTAINMENT AXIS.** One further obligation frozen (the destruction must not modify a byte reachable only from outside the resolved root; for a regular file, path containment does not establish that) and `G-STG-j` authored RED against it, with an anti-vacuity control that varies the LINK KIND. The one alternative fix it forecloses — unlink the extra name and report clean — is named in §7 with the argument, not left implicit. | OPEN-FINDINGS `24STAGE-P4` (HIGH), prover pass 39. **A reviewer defect, and the third rotation of rows 1 and 3:** row 1 checked the extension was whole, row 3 described it by TYPE and not only CONTENT, and §6's own fix then described containment by PATH and never by INODE. `IsRegular()` is RIGHT about a hard link — the classification is not what is missing. `G-STG-h`'s fixture holds the LINK KIND constant exactly as §4's five fixtures held the entry TYPE constant, and its own comment claims the mechanism does not matter while expressing the property with one mechanism. **There was no line to mutate:** all eleven of this unit's certified mutants perturb code that exists. |
| 6 | 2026-07-29 | **§6's DIAGNOSIS corrected** (obligations unchanged): the defect is the shared MISCLASSIFICATION, not the sharing, and the independence §3 demands is TEMPORAL rather than structural. The stale `staging_shred.go:29-32` citation is now to the symbol. | **The BUILDER's correction and it is right** (`REPORT-24STAGE-P3-24SWEEP-P2-builder.md` §5(a), and §5(d) for the citation). §6 said one shared traversal *"is exactly what makes the two agree on a WRONG answer"*, which taken literally prescribes duplicating the walk — and two subtly different traversals is a worse defect in the same family, because then an artefact really can be shredded but not looked for. `Gone` re-reads the filesystem AFTER `Destroy`, so it can still disagree about anything the destruction failed to do. A reviewer diagnosis that pointed at the shape instead of at what the shape was asked. |
| 7 | 2026-07-29 | **§8 added: the destruction TERMINATES.** Obligation 6 frozen and `G-STG-k` authored **GREEN**, with its mutant (`!info.IsDir()`, the same word `g-stg-h` restores) certified RED. | Builder hole **`H-p3-2`**. The 24STAGE-P3 fix removed an unbounded hang from `/v1/operator/zeroize` and from the boot path as a SIDE EFFECT of obligation 1; the builder measured it (>4s, unbounded, on a fifo with no reader), said nothing gated it, and could not gate it itself. A property nothing observes is a property the next fix may trade away without knowing it — and `docs/03` §4 permits adding a gate at acceptance exactly when the acceptance exposes a hole in the protocol. |
