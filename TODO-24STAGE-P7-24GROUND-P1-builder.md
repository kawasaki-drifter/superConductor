# TODO — `24STAGE-P7` (HIGH) + `24GROUND-P1` (MED)

**Builder pass, 2026-07-30. Base `a7afd283` (`REVIEW-24STAGE-P6-accept.md`).** §9 of that review names what is
owed, in order, and this file is that order.

| # | row | gate | state at HEAD | contract |
|---|---|---|---|---|
| 1 | `24STAGE-P7` HIGH | `G-STG-o` | **RED, right reason, measured below** | `gates/zeroize-staging/CONTRACT.md` §12 obligation 11 |
| 2 | `24GROUND-P1` MED | `G-L3.3e` | **RED** | `gates/L3/CONTRACT.md` §L3.3 amendment, obligation L3.3-5 |

Mutants for both are the reviewer's, at their acceptance. Nothing is owed from me there.

---

## 0. RED confirmed at HEAD, and it is worse than the contract's headline

```
$ go test -tags gate -count=1 -run TestG_STG_o ./gates/zeroize-staging/
--- FAIL: .../a_directory_swapped_after_the_scan_does_not_redirect_the_overwrite (0.09s)
    G-STG-o FAILED (24STAGE-P7): the destruction DESTROYED the operator's file at
    …/002/operator/inner.txt (open …: no such file or directory)
```

**Note the verb: `no such file or directory`.** The operator's file was not merely overwritten — it was
overwritten *and then UNLINKED*. That is because **`shredFile` re-derives the pathname THREE times**, not once:

| # | site | what it re-resolves |
|---|---|---|
| 1 | `os.OpenFile(path, O_WRONLY\|destructionOpenFlags, 0)` — `seal_db.go:100` | the object the OVERWRITE writes |
| 2 | `os.Remove(path)` — `seal_db.go:165` | the directory entry the UNLINK removes |
| 3 | `os.Lstat(path)` — `seal_db.go:171` | **the ORACLE that decides the verdict** |

Obligation 11 is stated about "the object the destruction WRITES". **It has to hold at all three**, and (3) is
the one that matters most: a mechanism that fixed only the open would leave the *oracle* reading a foreign
object and answering `nil` about it. That is the finding one rotation on, and it is the reason mechanism (1) of
§12 — `(st_dev, st_ino)` compared at the destruction's own `fstat` — **is not sufficient on its own**: the
`fstat` proves what is being written and says nothing about what is being unlinked or stat'd afterwards.

---

## 1. MECHANISM — the pinned root (`os.Root`) + the classified identity. BOTH.

§12 names two sound mechanisms and mandates neither. **I am building (2), the stronger one, in the form the
standard library already provides**, and adding (1) on top of it because they answer different questions.

### 1a. `os.Root` is `openat(dirfd, component, …)`-per-component, in the stdlib

`os.OpenRoot(root)` (Go 1.24+, we are on 1.26.4) returns a handle **pinned by a file descriptor** to the
directory, and every operation through it resolves the relative path **one component at a time**, refusing any
component that escapes. MEASURED on this box against G-STG-o's exact fixture (`/tmp/rootprobe`):

```
pre-swap  OpenFile("zsub/inner.txt", O_WRONLY|O_NOFOLLOW|O_NONBLOCK) -> <nil>, ino=29192541 nlink=1
  ** os.Rename(zsub, zsub.moved); os.Symlink(<outside>, zsub) **
POST-swap OpenFile -> openat zsub/inner.txt: path escapes from parent
POST-swap Remove   -> removeat zsub/inner.txt: path escapes from parent
POST-swap Lstat    -> statat   zsub/inner.txt: path escapes from parent
operator file now: "OPERATOR NOTES"          <- UNTOUCHED
after os.Rename(root, root+".gone"): OpenFile via the handle still works -> <nil>
```

**All THREE re-derivations are closed by one mechanism**, which is exactly why this is the shape to build. And
four further semantics were measured because each one is load-bearing and none of them is documented in a way I
would trust without running it:

| measured | why it matters |
|---|---|
| the escape error is **NOT `fs.ErrNotExist`** (`IsNotExist=false`) | an escape must never read as an ABSENCE — that is 24STAGE-P3 obligation 2, and it is how `nil` would be claimed |
| `Root.Lstat` does **not** follow a final symlink (`mode=Lrwxr-xr-x`) | the oracle stays an oracle about the DIRECTORY ENTRY (`seal_db.go:169`) |
| `Root.Remove` on a symlink removes **the link**, target byte-identical | the `prunable` loop's whole safety property survives the move |
| `Root.OpenFile` on a fifo under `O_NONBLOCK` -> **ENXIO** | `openFoundNothingWritable` still bites, so `G-PT-l`/`G-STG-k` are unaffected |
| `Root.Stat(".")` works | the `st_dev` bound can be read off the PINNED descriptor instead of a second `os.Lstat` of the path |

**AND ONE GAP, MEASURED, WHICH IS WHY MECHANISM (1) IS NOT OPTIONAL:** `os.Root` resolves in-root symlinks
*itself*, so by the time it issues the final `openat` the name is the link's TARGET — **`O_NOFOLLOW` is a no-op
through it** (measured: an in-root symlink opened cleanly *with* `O_NOFOLLOW` set). Obligation 11 of
`gates/zeroize-plaintext/CONTRACT.md` §6 must therefore be carried at this call site by something else.

### 1b. The classified identity `(st_dev, st_ino)`, decided on the DESCRIPTOR

The scan records what it classified; `shredFile` compares its own `f.Stat()` against it and refuses on any
mismatch. This is §12's mechanism (1), and it answers the two questions `os.Root` does not:

- **the final component swapped for something else INSIDE the root** — an escape-proof descent permits it, and
  obligation 11 says the object written must be *the object classified*, not merely *an object in the root*;
- **the `O_NOFOLLOW` gap above** — a final component that became an in-root symlink is followed by `os.Root`,
  and the target's inode is not the classified inode, so it is refused.

It also closes the reviewer's §9 note that **`descriptorRefusal` has no `st_dev` check at all** — the identity
is the pair, so the device is compared on the descriptor at the one site that has something to compare against.

### 1c. What this leaves open, stated before it is built

- **ABA on inode reuse** — §12 names it as the residual of mechanism (1) and says a fixture is not reachable
  unprivileged. `os.Root` closes the *directory* half of it (the dirfd pins the inode, so a swapped directory
  can never present as the classified one); the file half remains and is recorded, not repaired.
- **The classification traversal is still `filepath.Walk` over PATHS.** It can therefore be pointed at the
  wrong tree. It cannot cause a destruction there: the identity it captured is of the object it was fooled by,
  and that object is not reachable through the pinned root, so the destruction refuses. Residual for HOLES.
- **`ShredCorpusFile` keeps the path-based route**, and §12's own "does NOT observe" section is why: that entry
  point performs no traversal, so there is no classification for a re-derived pathname to contradict.

---

## 2. WORK ITEMS — `24STAGE-P7`, in dependency order

- [ ] **P7-1. `inodeOf` in the platform seam** (`staging_links_unix.go` / `staging_links_other.go`), beside
      `deviceOf`, reading the same `*syscall.Stat_t`. `!unix` answers `(0,false)` — the same posture
      `hardLinkCount` and `deviceOf` already carry, with the same frozen consequence (`H-p6-5`, §7).
- [ ] **P7-2. `objectIdentity` + `identityOf`** in `staging_shred.go` (untagged): the pair, composed from
      `deviceOf` + `inodeOf`, with `ok` false if either is unreadable. **A regular file whose identity cannot be
      established is a REFUSAL, not a destruction** — obligation 5's sentence, unchanged.
- [ ] **P7-3. `stagingScan` carries the pinned root and the classified identities.**
      `plaintext []string` -> `[]classifiedEntry{path, rel, id}`, same for `prunable`; new field `root *os.Root`
      opened by `scanStagingDir` **before the walk**, plus `release()`. `rootDev` read from `root.Stat(".")`.
      Blocks P7-4/5/6.
- [ ] **P7-4. `shredFile` takes the scope it must name the object through.** `shredFile(path)` keeps its
      signature and meaning for the five `ShredCorpusFile` sites; the staging loop calls a form that carries
      `(*os.Root, rel, want objectIdentity)`. All three re-derivations (open / remove / lstat) go through the
      handle when there is one.
- [ ] **P7-5. `identityRefusal` in `seal_db.go`**, decided on `f.Stat()`, **returning BEFORE the unlink** — the
      treatment obligations 4, 5, 8, 10 and 12 already chose, and `shredFile`'s own stated rule ("an entry this
      destruction may not overwrite is one it may not unlink").
- [ ] **P7-6. The root-scoped open failure is a refusal, not a cause.** In the staging scope, an open that
      fails for any reason other than `fs.ErrNotExist` means *the classified object could not be reached
      through the identity the traversal captured* -> refuse, NAME it, return before the unlink. **CHECK
      `G-STG-b` still passes** (its artefact is `0o444` in a `0o555` dir, so the open fails `EACCES` and the
      gate requires a non-nil error naming the path — it does not require the unlink to be attempted).
- [ ] **P7-7. The `prunable` loop goes through the handle too** (`root.Remove(rel)`), with the link's identity
      confirmed by `root.Lstat(rel)` first. §12 leaves this ungated and calls it "smaller, real"; the machinery
      is already here and leaving it path-based would be knowingly shipping half a bound.
- [ ] **P7-8. RETRACT the two product comments the reviewer's §7.1 named.**
      `staging_links_unix.go:32-33` ("the race obligation 12 exists to close") and `seal_db.go:185-189`
      ("there is no window between the object being classified and the same object being written") both carry
      the false closure. They are PRODUCT comments, mine to fix — and `docs/04` #5 is a self-check reading a
      comment that describes a behaviour the code does not have.
- [ ] **P7-9. My own product test** that mutates the tree mid-destruction, proving the check BITES before I
      trust its green (`services/knowledge/*_test.go`, does not count as a gate).
- [ ] **P7-10. Run the FULL both-unit suites + `-race`.** `G-STG-a..o`, `G-PT-a..l`, and every
      `services/knowledge` test.

## 3. WORK ITEMS — `24GROUND-P1`

The obligation is sited on the CLASS DECISION and "must hold alone". `answer.go:57` is
`if known[cite] { kept = append(kept, cite) }` — membership, and nothing else.

- [ ] **G-1. ONE predicate, in `api/grounding`.** The contract's own complaint is that "the rule ships as two
      informal copies at `answer.go:68` and `grounding.go:74`". `Citable(id, known)` = *it is an IDENTIFIER*
      **and** *it is KNOWN*, with `CitableID(id)` = `strings.TrimSpace(id) != ""` — which is arm 3's shape
      (`" "`, `"\t"`, `"\n"`, `"  \t "`), not `if cite != ""`, which the contract names as "not wrong; short".
- [ ] **G-2. `answer.go` uses it.** The `len(kept) == 0` downgrade then fires, so the claim lands `Ungrounded`
      with its text intact and the ill-formed entry NOT emitted — which is also what keeps
      `grounding.Validate(a.Claims, known)` empty, the invariant `answer.go`'s header calls load-bearing.
- [ ] **G-3. `Validate`/`firstDangling` use it**, so the algebra and the assembler cannot disagree about what a
      citation is. **CHECKED: no `gates/SPINE/s2` fixture cites a blank or whitespace id**, so this tightening
      cannot red a frozen SPINE gate — verified by grep before writing it, not after.
- [ ] **G-4. `report.go:61` uses it.** Same defect, and REPORT is STRICTER: a line with no surviving citation
      becomes the literal `UNKNOWN`. A blank citation there buys a drafted line the right to state itself as
      fact. Not gated by `G-L3.3e` — but it is the same obligation at the sibling site, reached by the same
      `known` map, and the shared predicate is the whole point of G-1.
- [ ] **G-5. Defence in depth at the `KnownSet` builder** (`cmd/scd/verbs.go:331`), which the contract calls
      "welcome and not required": a chunk whose id is not an identifier is not citable, so it must not enter
      `known` **and must not be framed into the model's context either** — an id the operator cannot follow is
      not a source. Only if it reds nothing; check `gates/L3` + `gates/L2*` first.
- [ ] **G-6. NOT DOING: wiring `CanCiteAs`.** §9 flags it as "an observation, not an instruction".
      `CanCiteAs(src, dst envelope.Class)` is a predicate over **provenance CLASSES**; L3.3-5 is a predicate
      over **IDENTIFIERS**. Making the identifier rule live inside it would be a name that lies. Argued in the
      report; the A03 row stands and is not something to green (`a03-red-is-expected-ledger`).
- [ ] **G-7. NOT DOING: the store read boundary** (`store.go:392` hands out an empty-id chunk). Named in the
      contract as a real, deliberately ungated residual belonging to `services/knowledge`. Carried to HOLES.

---

## 4. Order of work

P7 first — it is the HIGH, and it is the one with a reach that runs **unauthenticated at every boot**
(`cmd/scd/main.go:135-136`). Then `24GROUND-P1`. Commit at every green.

## 5. DONE — all three rows, and a third that was not owed

Every box in §2 and §3 is built and green. `24SBOX-P1` (HIGH, open ten rounds) was taken as well, because its
gate `G1.2j` now EXECUTES and was gate-first RED, and `H-r7-1` names it as what kept `just tripwire` red.

| | |
|---|---|
| `c726748c` | `24STAGE-P7` — `G-STG-o` green, `gates/zeroize-staging` 15/15 |
| `1e090847` | `24GROUND-P1` — `G-L3.3e` green, `gates/L3` 5/5 + `gates/SPINE` 6/6 |
| `922930b5` | `24SBOX-P1` — `G1.2j` green, `gates/L1.2` 10/10, **`just tripwire` exit 0** |

`just gates` = **50 ok / 1 FAIL** (A03 = 14, item-for-item the ledger) — was 48 ok / 3 FAIL.
`just mutants` = **27 rotted, all mine, all diagnosed**; the reviewer re-authors them (`docs/03` §3).

**G-5 and G-7 resolved as decisions, not omissions:** the KnownSet builder check WAS added (nothing reds);
`CanCiteAs` was NOT wired and the store boundary was NOT touched, both argued in the report.

## HOLES

Twelve, all carried into `REPORT-24STAGE-P7-24GROUND-P1-builder.md` with the measurements. The three that
matter most:

- **`H-p7-1`** — the identity half of the `24STAGE-P7` fix is **UNGATED**. `G-STG-o` measures GREEN with it
  deleted, and with the pin alone the destruction FOLLOWS an in-root symlink and destroys the target's bytes
  while returning `nil` — 24STAGE-P3's defect resurfacing inside the root, where `O_NOFOLLOW` is believed to
  stand and is a no-op through `os.Root`. Measured both ways. **Gate this first.**
- **`H-g1-1`** — `AssembleReport` is where `24GROUND-P1` is WORST (an ill-formed citation buys a drafted line
  the right to state itself as fact, not merely a mis-class) and no gate reaches it.
- **`H-sbox-1`** — `interpreterSystemRoots` is twelve system trees, not "the interpreter's paths"; mission-key
  material under `/Library` or `/opt` stays readable by a compute job. I could not establish a tighter list
  that boots the interpreter.

Plus `H-p7-2/3/5/6/7`, `H-g1-2/3`, `H-sbox-2/3`.
