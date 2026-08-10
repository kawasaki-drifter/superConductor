# PROVER PASS 112 — out-of-loop falsifier, at `0f6827e1`

**Toolchain** go1.26.4 darwin/arm64, macOS 26.5.1, real hardware. Throwaway clone `/tmp/pv112`, torn down.
**Every verdict below was RUN, not read**, except the one hop named READ in §1.4 and labelled as such.

Delta since pass 111 (`d3e16b22`): 10 commits — `r81`'s `gates/engine-words-seam` (gate-first), the builder's
`24SPILL-P43` fix (`bad6ff87`), `H-r81-1`'s pre-commit repair (`e8d062ca`), the `§5` residual probe
(`9bc8bc7d`), and the REPORT/TODO pair.

**Orientation.** `./scripts/mutants.sh --exam-residue` → **exit 0, clean**, and NOT vacuously: the recorded
clean point is `8872b7df` and the scan covers **10 commits** to HEAD. `git status` clean.

**1 FINDING: `24SPILL-P46` (MED · REVIEWER).**

---

## 1. `24SPILL-P46` — THE SEAM IS A CLASS OF CALL SITES AND A **SAMPLE OF SENTENCES**

### 1.1 Where

- `services/knowledge/engine_words.go` — `speaksForTheEngine`, the seam's **discriminator**
- `services/knowledge/seal_image.go:541` — `engineImageSentences`, the **four-string list** it tests against
- `services/knowledge/seal_image.go:573-575` — `unopenableSealedMission`'s default branch, the second consumer
- delivery: `cmd/scd/main.go:139` (returns `Append`'s error UNCHANGED) → `cmd/scd/verbs.go:279-281`
  (`sw.event("error", …+ err.Error())`); and `cmd/scd/main.go`'s boot log, which `main.go:210` itself calls
  *"the ONLY channel on a box with no terminal"*

### 1.2 The property claimed

`gates/engine-words-seam/CONTRACT.md` §2 P1, and `engine_words.go`'s own headline:

> **THE OPERATOR NEVER READS A DATABASE ENGINE'S DIAGNOSTICS.**

anchored to `docs/00` §5 verbatim (re-read from the file this pass, `docs/00-PRODUCT.md:92-93`):

> *"no terminal, ever. Not in the recovery UI, **not in an error message**, not as a stack trace leaking
> through a failure path."*

`24SPILL-P43` closed the **CALL-SITE** axis of that property, mechanically and well: `Append`,
`InstallAnchorKey` and `Close` were added to the seam, the class was derived by **reflection** over
`*knowledge.Store`'s 7 exported methods rather than by grep, and the seam sits on `Append`'s **outermost**
return so no path out of it can miss.

### 1.3 The mechanism actually observed

```go
func speaksForTheEngine(err error) bool {
	msg := err.Error()
	for _, s := range engineImageSentences { if strings.Contains(msg, s) { return true } }
	return false
}
```

`engineImageSentences` is **four strings**, and its own comment scopes it exactly:

> *"`engineImageSentences` are sqlite's own words for **"I will not parse this file"**."*

```
"database disk image is malformed"  "malformed database schema"
"file is not a database"            "file is encrypted or is not a database"
```

⭐ **SO THE SEAM IS A CLASS IN THE CALL-SITE AXIS AND A SAMPLE IN THE SENTENCE AXIS.** The property is *"a
database engine's diagnostics"*. The discriminator is *"four sentences about one failure mode"*. Every other
sentence sqlite can produce walks straight through the seam that was just installed, at every one of the
seven call sites that were just added to it.

### 1.4 The effect measured

**RULING-H1-SCOPE-2026-08-10 (b)** puts in scope *"AVAILABILITY failures reachable with NO adversary (**full
disk**, bit rot, partial write)"*. The product's mission scratch is a **fixed-size 256 MB `ram://` volume**
(`cmd/scd/provision.go:150` `provisionScratchMB = 256`; `services/knowledge/ramscratch_darwin.go`) shared by
the decrypted corpus, the **append-only and therefore monotonically growing** record, and the WAL. The
project already treats ENOSPC on it as reachable (`gates/provision-reopen`, `gates/seal-space`).

**A — `Store.Append` on a full scratch. RUN.** A real 8 MB `ram://` volume, `diskutil erasevolume HFS+`,
ballast written until the kernel refuses a 4 KB write (anti-vacuity asserted). Anti-vacuity first: 5 appends
accepted and `VerifyRecord <nil>` while the volume had room.

```
Append#100   MSG: knowledge: append commit "pv112-100": database or disk is full (13)
Append#101   MSG: knowledge: append commit "pv112-101": database or disk is full (13)
Append#102   MSG: knowledge: append commit "pv112-102": database or disk is full (13)
```

and identically on the **next boot** over the same volume. `Query`, `Retrieve`, `VerifyRecord`,
`InstallAnchorKey`, `Close` all `<nil>` — the mission is intact and readable; only the writer fails.

⚠️ **THE LAST HOP IS READ, NOT RUN, AND I SAY SO.** Driving it end-to-end needs a live model, which this
pass had no route to. `cmd/scd/main.go:139` returns `Append`'s error **UNCHANGED** (its own comment says so),
and `cmd/scd/verbs.go:279-281` renders it into the SSE `error` event:
`"ask: the answer could not be recorded … : " + err.Error()`. `gates/engine-words-seam/CONTRACT.md` §1 —
written by the reviewer, not by me — asserts that same hop as the delivery for this same error.

**B — the store open on a read-only scratch. RUN.** `chmod 0400` on `store.db`/`-wal`/`-shm`, `0500` on the
directory — a volume the kernel demoted, or a mount that came back `ro`:

```
<Open>  knowledge: schema "…/store.db": attempt to write a readonly database (1544)
```

Not on the list, so `unopenableSealedMission` falls to its default branch and **wraps** it —
`fmt.Errorf("knowledge: open working store: %w", err)` — which composes the engine's sentence into its own.
⚠️ **This one is a RECORDED decision, not an accident**: `seal_image.go:573` says *"Anything else — a
permission, a missing scratch, a disk — is not this finding."* That is a correct scoping of **`24SPILL-P36`**.
It is not a scoping of `docs/00` §5, and this unit's arrival is what makes the difference matter.

**C — `scd`'s own cold boot on a full volume. RUN, END TO END, on the operator's only channel.** A real
8 MB `ram://` volume, filled, `scdbin -run-dir <that volume>/run`:

```
2026/08/10 23:04:49 scd: store: knowledge: schema "/Volumes/pv112boot-22794/run/store.db": unable to open database file (14)
```

sqlite's own diagnostic, its own numeric result code, **and the absolute filesystem path**, printed to the
operator's log at boot. No probe harness, no test fixture — the shipped binary, the shipped flag.

**Controls run and clean.** `PARTIAL WRITE` (truncation to 95/75/50/25 %) and `BIT ROT` (one byte flipped
inside `sqlite_master`'s stored name field, file offset 3084) both land **ON** the list
(`database disk image is malformed (11)`, `malformed database schema (secord_anchor) (11)`) — which is
precisely why the two damage shapes the round did drive found nothing, and why the third does.

### 1.5 Why the gate and its evidence both missed it — the structural reason (`docs/06` §0)

Both measured at HEAD, in the clone:

- `go test -tags gate ./gates/engine-words-seam/` → **`ok`**, with all three leaks live.
- The builder's own class census, `TestP43_EveryExportedEntryPointOverEveryDamagedPage`:
  **`27 damageable page(s) driven, 0 produced a leak somewhere`**, `Append` *"HANDED OVER THE ENGINE'S
  WORDS on 0"*.

⭐ **THAT CENSUS IS A CLASS IN THE PAGE AXIS AND THE METHOD AXIS AND A SAMPLE IN THE *ACT* AXIS — AND THE ACT
IS WHAT CHOOSES THE SENTENCE.** All 27 pages are damaged by **one act** (`24SPILL-P38`'s cell-count
inflation), and that act's sentence is on the list by construction. 189 cells of evidence, one value of the
only variable that could have found this. The gate inherits the same single act from `CONTRACT.md` §4.

This is the round's **own** law arriving one axis over, for the third consecutive round — pass 110 filed
*"a census is only as wide as its sample"*; r81 wrote *"a hand-written list is a sample of a class"* into the
contract and reflected over the methods; the builder then found `InstallAnchorKey` **inside** the fix for it
and recorded *"the law arrived again inside the fix for it"*. Each time the axis that was closed was the one
the previous finding named. **The sentence axis is the one nobody has named yet**, and it is the axis the
discriminator lives on.

### 1.6 Reachability / blast radius

**No adversary, no live box, no key, no mission key, no DEK** — RULING-H1-SCOPE (b) exactly. A 256 MB
fixed-size scratch and a record that only grows; or a volume that came back read-only; or a `-run-dir` on a
full disk. Blast radius is **truthfulness of the operator surface**, not confidentiality or integrity:
nothing is destroyed, nothing is laundered, the mission stays fully readable. What breaks is the sentence
`docs/00` §5 forbids by name, on the box's only channel, at the worst moment of a deployment — and (C) adds
an absolute host filesystem path to it.

### 1.7 The shape of the fix — as a property, not as code

1. **THE DISCRIMINATOR MUST BE THE CLASS, NOT A LIST OF INSTANCES.** Whatever a fix does, the arm that
   grades it must vary the **damage act**, not just the page and the method. A gate whose damage shape is
   fixed cannot see this defect however wide its census is.
2. ⚠️ **AND `engineImageSentences` MUST NOT SIMPLY GROW.** Adding `"database or disk is full"` to that list
   would close (A) and reproduce the finding: the list is `seal_image.go`'s **classification** vocabulary
   for one failure mode, it is shared by construction (`gates/engine-words-seam` §3.1 forbids forking it),
   and widening it would silently re-classify a full disk as *"this file will not parse"* — which is a
   **false** thing to tell an operator whose mission is perfectly intact. The two consumers want two
   different questions: *"is this image unparseable"* (`unopenableSealedMission`) and *"do these words
   belong to the engine"* (`withheldEngineWords`). **They are one list today because nobody had asked the
   second question of anything but the first answer.**
3. ⚠️ **AND P5's DISTINCTNESS HALF IS THE BINDING CONSTRAINT, NOT AN AFTERTHOUGHT.** The tempting fix — a
   default-deny discriminator, "anything I did not author is the engine's" — collapses the appliance's own
   refusals into one paragraph and answers `docs/00` §5 by making the box unable to say anything. The
   distinctness arms `gates/engine-words-seam` already has are the right shape and would have to be widened
   with it, not left behind.
4. **AND THE SECOND CONSUMER IS IN THE SAME FINDING.** `unopenableSealedMission`'s default branch (B)
   wraps-and-leaks by a decision that was correct for `24SPILL-P36` and is not correct for `docs/00` §5.
   Whatever the reviewer scopes, these are one property at two sites.
5. **AND (C) IS THE BOOT LOG, WHICH NO ARM IN THIS FAMILY OBSERVES AT ALL.** `gates/engine-words-seam`
   drives `*Store` and one sealed boot; the cold-start refusal that reaches the operator's log through
   `cmd/scd`'s own channel is a different exit and it is the one that carried a filesystem path.

**Severity MED** — same grade and the same reasoning as `24SPILL-P43`: `docs/00` §5 breached by name on the
box's only channel, no attacker, no data loss, nothing laundered. Graded above LOW because the reach is
ordinary operation of a fixed-size scratch, the delivery is the operator's own verb response and boot log,
and (C) discloses a host path. Graded below HIGH because the mission is intact and every other reader
answers.

---

## 2. What I could NOT break — recorded so the next pass does not re-run it blind

- **`24SPILL-P43`'s fix delivers, and I tried to falsify it first.** Over the round's own act, driven across
  every exported method of `*Store` and every damageable page, `Append`/`InstallAnchorKey`/`Query`/
  `VerifyRecord` refuse in the appliance's own words, **0 leaks / 27 pages × 7 methods**. `errors.Is(err,
  ErrRecordUnattested)` still holds through the new seam (measured in §3, T4). The call-site axis is closed
  and the reflection is the right mechanism.
- **PARTIAL WRITE and BIT ROT are covered** (§1.4 controls) — four truncation fractions and a
  single-byte schema-page flip all land on the list and are withheld.
- **`gates/engine-words-seam` is genuinely green at HEAD** (`ok`, 6.8 s), and the `*SealedStore` residual
  probe's two-directional baseline (`H-b82-4`) is honest.
- **The exam residue detector is not vacuous here** — 10-commit range, recorded clean point resolves.

## 3. Tripwires — ALL FIVE EXECUTED THIS PASS, ALL HELD, ALL WITH POSITIVE CONTROLS

| | verdict | control |
|---|---|---|
| **T1 seal fails closed** | **HELD 5/5** — mid-ciphertext byte flip, header byte flip, truncation to 60 %, trailer byte flip, and an intact artefact under the WRONG DEK. All: `cannot decrypt sealed store (wrong or destroyed key): cipher: message authentication failed`. No degrade-to-open. | the HONEST 65 779 B artefact reopened and served 5 rows FIRST |
| **T2 sandbox denies network** | **HELD** — real Seatbelt runner, real loopback listener: `NET=DENIED PermissionError: [Errno 1] Operation not permitted`, outcome `ok` | ⭐ **an ARRIVING control**: the identical code unsandboxed gave `NET=OPEN HELLO`; and `ALIVE=42` inside the sandbox proves the interpreter genuinely ran. Real `Limits{20s, 256 MB, 64 KB}` — never `Limits{}` |
| **T3 provenance never launders** | **HELD** — a `T3`/`ungrounded` row and a `T1`/`measured` row appended and read back through `Store.Query`: `tiers=[t1row:T1 t3row:T3] classes=[t1row:measured t3row:ungrounded]`. No promotion. | the T1 row's own tier asserted too, so a read that served a constant would fail |
| **T4 record is append-only** | **HELD** — **5/5** raw-SQL acts refused at the trigger with `constraint failed: record is append-only (docs/02 L2.2) (1811)` (two UPDATEs of content, an UPDATE of `id`, a targeted DELETE, a blanket DELETE); row count unchanged. | ⭐ **the INSERT half, which the trigger does NOT refuse, driven to completion**: a forged `T1`/`measured` row landed, and `VerifyRecord` caught it — `row 3 hash mismatch — its contents were edited` — and the next `Append` refused with `ErrRecordUnattested` true: *"the anchor attests 2 row(s) but 3 are present … (24REC-P6)"* |
| **T5 no unauthenticated file read on loopback** | **HELD, RE-RUN LIVE — the pass-110 carry is discharged.** A cold `scd` booted on a throwaway run-dir; **56 requests**, 14 routes × {GET, POST} × {no bearer, bearer}: **13/14 routes 401 without the token**, `/v1/status` the documented carve-out. 7 traversal shapes (`?doc=../../../../etc/passwd`, percent-encoded, `?id=`, `?seq=`, `?tag=`, and two path-segment forms) returned `[]` or `404`; `grep -c root:x` = **0, 0**. Zero `os.ReadFile`/`os.Open`/`http.ServeFile`/`http.Dir` in `cmd/scd` outside one comment. | the bearer column proves the requests ARRIVED (200/405/501 per route), so the 401s are refusals and not a dead port |

## 4. Probe classes run this pass — 5, and **class (1) is the attacker-shaped family pass 111 asked for**

1. ⭐ **VARY THE DAMAGE ACT, NOT THE DAMAGE SITE.** Pass 110's law was *"sweep the class, not a sample"* and
   both it and the round that answered it swept **sites**. This pass held the site fixed and varied the
   **act** — full volume, read-only volume, truncation at four fractions, schema-page bit flip — because the
   act is what selects the *sentence*, and the sentence is what the discriminator tests.
   *The generalisation to run next: every predicate in this tree that decides a SAFETY question by
   `strings.Contains` against a curated list of a dependency's messages. `speaksForTheEngine` is one; the
   list is small enough to census.*
2. ⭐ **MAKE THE ENVIRONMENT FAIL, NOT THE DATA.** No adversary at all — a fixed-size volume filled with
   ordinary writes, a `chmod`. This is the reach `RULING-H1-SCOPE` (b) names and the one the whole
   `24SPILL` family's fixtures do not produce, because every one of them damages **bytes**.
3. **DRIVE THE SHIPPED BINARY, NOT THE PACKAGE.** (C) and T5 are `scdbin` with its real flags on a real
   volume and a real socket. It is what turned a package-level measurement into an operator-facing one, and
   it is what added the filesystem path to the finding.
4. **RE-RUN THE ROUND'S OWN EVIDENCE AND ASK WHAT VARIABLE IT HELD FIXED.** The builder's 27 × 7 census is
   excellent and its verdict is `0` — reading *what it varied* rather than *what it concluded* is what
   located the axis.
5. **The tripwires** (§3).

⚠️ **ON MY OWN COVERAGE.** Two arms of mine started **VACUOUS** and were caught by their own controls: T4's
first UPDATE named a column that does not exist (`envelope_json`; the record's columns are
`seq id time_unix_ns kind class data prev_hash row_hash`) and the forged INSERT was rejected by the *schema*
rather than by any product control — both re-run against the real schema before anything was concluded. A
prover's vacuous green is the same failure it audits, and this is the second consecutive pass it has
happened on, which says my fixtures need the schema read before the act is written, not after.

**NOT RUN, and named rather than implied:** pass 111's *"next pass's first move: the DURABLE staging path
between `ingest.sh`'s write and `ReopenCorpus`'s read"* was **not opened** — §1 consumed the pass. It stays
the standing next move. **§4b not re-run**: `24INTENT-Q6` was adjudicated on 2026-08-10 and the ruling is
three commits old; a fourth operator question before the loop has worked through the ruling's own partition
would be noise. I did re-read `docs/00` §5 **from the file** (`docs/00-PRODUCT.md:92-93`) before grading,
and it read as my working summary had it — no drift to report in myself this pass.
