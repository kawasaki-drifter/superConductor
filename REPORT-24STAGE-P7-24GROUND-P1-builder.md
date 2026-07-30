# REPORT — `24STAGE-P7` + `24GROUND-P1` BUILT, and `24SBOX-P1` with them (`just tripwire` is GREEN)

**Builder pass, 2026-07-30. Base `a7afd283` (`REVIEW-24STAGE-P6-accept.md`). Every number here was RUN on this
box and is quoted verbatim.**

| commit | what |
|---|---|
| `f8c7ddec` | `TODO-24STAGE-P7-24GROUND-P1-builder.md` — the plan, and the measurement that chose the mechanism |
| `c726748c` | **`24STAGE-P7`** (HIGH) — the pinned root + the classified identity |
| `1e090847` | **`24GROUND-P1`** (MED) — a citation must be an identifier, one predicate |
| `922930b5` | **`24SBOX-P1`** (HIGH, open ten rounds) — the compute sandbox's READ is scoped by enforcement |

§9 of the review owed me the first two. I took the third because its gate `G1.2j` now EXECUTES and was
gate-first RED, because it is the row `H-r7-1` names as the thing keeping `just tripwire` red, and because
`BUILD-QUEUE.md` names *"tripwires green"* in the loop's exit state. `L1.2` is not NOT-QUEUED.

---

## 1. State — every command, run on this box

```
$ go test -tags gate -count=1 -run TestG_STG_o ./gates/zeroize-staging/   -> ok  (5/5 consecutive; clean -race)
$ go test -tags gate -count=1 ./gates/zeroize-staging/                    -> ok  15/15 (G-STG-a..o)
$ go test -tags gate -count=1 ./gates/zeroize-plaintext/                  -> ok
$ go test -tags gate -count=1 -run TestGL33e ./gates/L3/l33/              -> ok  (3 finding arms + control)
$ go test -tags gate -count=1 ./gates/L3/... ./gates/SPINE/...            -> ok  5/5 + 6/6
$ go test -tags 'gate livegate' -count=1 ./gates/L1.2/                    -> ok  10/10, G1.2j 5 targets probed
$ go test -count=1 -p 1 ./...                                            -> ok  (every product package)
$ just gates    -> 50 ok / 1 FAIL      (was 48 ok / 3 FAIL)
      FAIL gates/antipattern   A03 = 14, item-for-item the recorded ledger (expected RED, docs/04 #11/#12)
$ just tripwire -> exit 0, deterministic subset GREEN     <- WAS RED (H-r7-1); this is the change
$ just mutants  -> RED: 27 rotted, 6 units. ALL MINE, all diagnosed in §5. The reviewer's to re-author.
```

**A03 is 14 and unchanged item-for-item.** Neither new exported symbol joined it: `grounding.Citable` is
called from `answer.go`, `report.go` and `Validate`; `grounding.CitableID` from `verbs.go` and `Citable`.

---

## 2. `24STAGE-P7` — obligation 11, and the pathname was re-derived THREE times

`G-STG-o` was RED at HEAD for the right reason, and the measurement said more than the contract's headline:
the operator's file came back `no such file or directory` — **overwritten AND UNLINKED**. Because `shredFile`
re-derived the pathname at three sites, not one:

| # | site | what it re-resolved |
|---|---|---|
| 1 | `os.OpenFile(path, …)` | the object the OVERWRITE writes |
| 2 | `os.Remove(path)` | the directory entry the UNLINK removes |
| 3 | `os.Lstat(path)` | **THE ORACLE that decides the verdict** |

**(3) is why §12's mechanism (1) is not sufficient alone**, and it is the argument for what I built: an `fstat`
identity comparison proves what is being *written* and says nothing about what is unlinked or stat'd
afterwards. A fix that closed only the open would leave the oracle stat'ing a foreign object and answering
`nil` about it — *"the mission's plaintext is gone"* on the strength of a stat of somebody else's file.

### The mechanism: BOTH halves, and neither replaces the other

**(a) THE PIN.** `scanStagingDir` takes `os.OpenRoot(root)` **before it walks**, and `destructionTarget` routes
all three sites through it. `os.Root` (Go 1.24+; we are on 1.26.4) is component-by-component `openat` off a
held dirfd — §12's mechanism (2), in the standard library. Measured against `G-STG-o`'s own fixture:

```
pre-swap  OpenFile("zsub/inner.txt", O_WRONLY|O_NOFOLLOW|O_NONBLOCK) -> <nil>, ino=29192541 nlink=1
  ** os.Rename(zsub, zsub.moved); os.Symlink(<outside>, zsub) **
POST-swap OpenFile -> openat zsub/inner.txt: path escapes from parent
POST-swap Remove   -> removeat zsub/inner.txt: path escapes from parent
POST-swap Lstat    -> statat   zsub/inner.txt: path escapes from parent
operator file: UNTOUCHED.   after os.Rename(root, …): the handle still works.
```

**All three re-derivations closed by one mechanism**, which is why this is the shape to build rather than three
separate patches. Five further semantics were measured because each is load-bearing and none is safe to assume:

| measured | why it matters |
|---|---|
| the escape refusal is **NOT `fs.ErrNotExist`** | an escape must never read as an ABSENCE — that is 24STAGE-P3 obligation 2, and it is how `nil` would be claimed. `shredFile`'s ErrNotExist branch is now SOUND rather than conventional |
| `Root.Lstat` does not follow a final symlink | the oracle stays an oracle about the DIRECTORY ENTRY |
| `Root.Remove` on a symlink removes the LINK, target byte-identical | the `prunable` loop's whole safety property survives the move |
| `Root.OpenFile` on a fifo under `O_NONBLOCK` → ENXIO | `openFoundNothingWritable` still bites, so `G-PT-l`/`G-STG-k` are unaffected |
| `Root.Stat(".")` works | obligation 10's `st_dev` bound is now read off the PINNED descriptor instead of a second `os.Lstat` of the pathname |

**(b) THE CLASSIFIED IDENTITY.** `(st_dev, st_ino)` recorded per admitted entry, re-proved on the descriptor
the overwrite will write. **This is not belt-and-braces and §3 is the measurement that says so:** `os.Root`
resolves in-root symlinks *itself*, so by the time it issues the final `openat` the name is the target's and
**`O_NOFOLLOW` is a NO-OP through it** — measured, an in-root symlink opened cleanly with the flag set. It also
closes the reviewer's §9 note that `descriptorRefusal` has no `st_dev` check: the identity is the pair.

Obligation 11 does not repeal 3, 5, 10 or 12 — `identityRefusal` runs first because it is the narrowest claim,
and the other three still have to hold about the object it identified.

### `H-p7-1` — THE IDENTITY HALF IS UNGATED, and I measured which half `G-STG-o` sees

**This is the highest-value item in this report.** I deleted each half in turn and re-ran:

| arm | `G-STG-o` | builder's identity tests |
|---|---|---|
| pin removed (identity only) | **GREEN** | 1 of 2 fails (on which decision refused, not on safety) |
| identity removed (pin only) | **GREEN** | **both fail** |
| both present | GREEN | pass |

**`G-STG-o` is satisfied by EITHER half alone.** That is correct and deliberate — §12 says the gate observes the
outcome and the mechanism is mine. But it means the identity half has **no observer**, and with the pin alone
the product is not merely obligation-11-noncompliant, it is *worse than that*:

```
pin only: shredClassified returns <nil> over a classified name that became a symlink to ANOTHER
          in-root artefact — i.e. it FOLLOWED the link and destroyed the target's bytes.
```

That is **24STAGE-P3's own defect — "a name is not the plaintext it names" — resurfacing INSIDE the root, at
the exact site where `O_NOFOLLOW` is believed to stand and is a no-op.** A future round that "simplifies" the
identity check away as redundant-with-the-pin gets a green gate and that behaviour. I cannot gate it; the
builder's tests in `services/knowledge/staging_shred_identity_test.go` name it and do not count.

### `H-p7-2` — the classification traversal is still path-based, deliberately

`filepath.Walk` over pathnames remains the classifier: every entry-type obligation (3, 4, 10) depends on its
`os.Lstat` semantics, and `Root.FS()` would not report a symlink AS a symlink. A concurrent mutator can still
fool the *walk* into classifying an object outside the root; what it cannot do is cause a destruction there,
because the identity captured is of the object it was fooled by and that object is not reachable through the
pin. Recorded in the code, not repaired.

### `H-p7-3` — ABA on inode reuse: the directory half is closed, the file half is not

§12 names ABA as mechanism (1)'s residual and says a fixture is not reachable unprivileged. The pin closes the
**directory** half structurally (the dirfd pins the inode, so a swapped directory can never present as the
classified one). The file half remains: within the pinned directory, a file replaced by another with a reused
`(dev, ino)`. Recorded, not repaired.

### `H-p7-4` — RETRACTED in the product, per the reviewer's §7.1

Both comments carrying the false closure are struck in place with the measurement beside them:
`staging_links_unix.go` (*"the race obligation 12 exists to close"*) and `seal_db.go` (*"no window between the
object being CLASSIFIED and the same object being written"*). These are PRODUCT comments and mine to fix;
`docs/04` #5 is a self-check reading a comment describing behaviour the code does not have.

### `H-p7-5` — the `prunable` loop went through the pin too, and the comment says what it does NOT prove

§12 leaves it ungated and calls it *"smaller, real"*. The machinery was already there, so leaving it
path-based would be knowingly shipping half a bound. **`pruneClassified`'s `Lstat`-then-`Remove` is NOT atomic
and its comment says so out loud** — the bound is the pin; the identity comparison turns a silent removal of
an unclassified entry into a named refusal. Saying otherwise in a comment is how `24STAGE-P7` survived a round.

---

## 3. `24GROUND-P1` — obligation L3.3-5, and the rule now has ONE home

`answer.go:57` was `if known[cite]`, and `known[""]` is `true`. The obligation is frozen on the class decision
and **holds there alone**; what I changed is *where the rule lives*, because the contract's own diagnosis is
that it shipped as informal copies per consumer.

- **`api/grounding`** gains `CitableID(id)` = `strings.TrimSpace(id) != ""` and `Citable(id, known)` =
  identifier **and** known. `TrimSpace`, not `id != ""` — the contract is right that the latter is *"not wrong;
  short"*. It does **not** police an id's FORM: a staged corpus the sanctioned ingester did not write may use
  any non-blank scheme, and inventing a format rule is architecture `docs/` does not pin.
- **`answer.go`** — the frozen site.
- **`report.go`** — the same defect at the sibling, through the same map, with a **worse** outcome (§3.1).
- **`Validate`/`firstDangling`** — so the S.2 algebra and the assembler cannot disagree about what a citation
  is. The audit `Reason` now distinguishes *"not in the known-set"* (points the operator at retrieval) from
  *"not an identifier"* (points them at the corpus). **Checked by grep BEFORE the change** that no
  `gates/SPINE/s2` fixture plants a blank citation.
- **`cmd/scd/verbs.go`'s KnownSet builder** — defence in depth the contract calls *"welcome and not required"*.

### 3.1 `H-g1-1` — REPORT is where this defect is worst, and nothing gates it there

ANSWER downgrades an ungroundable claim with its **text intact**. REPORT does not: a line with no surviving
citation becomes the literal `UNKNOWN`. So an ill-formed citation surviving `known[cite]` there does not
mis-class a line — **it buys the drafted text the right to STATE ITSELF as a cited fact**, which `docs/00` §2
calls the worst failure this platform can have, reached by a citation that never left `known`. `G-L3.3e` is
sited on ANSWER by a recorded reviewer choice and does not reach it. My own tests in
`services/agent/report_citation_test.go` observe it and do not count. **Suggested as an owed gate.**

### 3.2 `H-g1-2` — the `[<id>]` label is the product's own invitation to cite

At the KnownSet builder the line that matters is not `known[c.ID] = true`, it is the one after it:
`fmt.Fprintf(&ctxText, "[%s] %s\n", c.ID, …)`. An empty id is not merely *citable* — it is offered to the model
as `[] <text>`, **a citation the appliance suggested itself.** So the chunk is dropped ENTIRELY rather than
having its id withheld, on the same reasoning that keeps a Tainted chunk out of the context (24INJ-P1). Not
gated; observed by `cmd/scd/verbs_knownset_test.go`.

### 3.3 NOT DONE, with the argument

- **Wiring `CanCiteAs` — declined.** §9 flags it as *"an observation, not an instruction."*
  `CanCiteAs(src, dst envelope.Class)` is a predicate over **provenance CLASSES**; L3.3-5 is a predicate over
  **IDENTIFIERS**. Making the identifier rule live inside it would be a name that lies, and the A03 row is the
  intended governance-precedes-consumer ledger, not something to green.
- **The store read boundary (`store.go:392` hands out an empty-id chunk) — declined.** Named in the contract
  as a real, deliberately ungated residual belonging to `services/knowledge`. **`H-g1-3`: it is still true**,
  and every consumer other than `AssembleAnswer`/`AssembleReport` still decides for itself what to do with it.

---

## 4. `24SBOX-P1` — read scoped by enforcement, and four things that took measuring

`buildProfile` emitted `(allow file-read*)` under the comment *"Read is not the threat model; WRITE and
NETWORK are."* That sentence was false about the product it ships in. The fix is an allow-list: interpreter
system roots + `corpusDir` + `scratchDir` + the private work dir holding the script. **`/Users`, `/Volumes` and
`/private/var/folders` are ABSENT, and that absence is the fix** — measured, the interpreter starts and runs
with all three denied.

Four things are recorded in the code because none is guessable, and each cost me a wrong turn:

1. **`/usr/bin/python3` is a SHIM**, not the interpreter. It resolves the developer dir at every invocation,
   stats Xcode's `Info.plist`, and tries to **WRITE** an `xcrun` cache into `$TMPDIR` — so a sandbox tight
   enough to contain reads cannot run it. `NewRunner` now resolves the real interpreter ONCE, outside the
   sandbox, and **fails closed** if it cannot. That is also strictly better containment: no `xcrun` machinery
   — a resolver that reads configuration and writes caches — runs inside the jail at all.
2. **Seatbelt matches the path the process PRESENTS**, so `/etc/x` and `/private/etc/x` are two strings for one
   file. Measured: the shim failed on `/var/select/developer_dir` with `/private` allowed and `/var` not. Both
   spellings are named — the same discipline the existing write allowance already used for scratch.
3. **Ancestor metadata.** Resolving `/a/b/c` makes the kernel look at `/a` and `/a/b`, and a subpath allowance
   on the leaf does not cover them — `realpath` on the interpreter's own directory failed EPERM with that
   directory allowed and its ancestors not.
4. **`file-map-executable` and `file-test-existence`, not `file-read*` alone.** A dylib is LOADED by mapping,
   and dyld aborts before stderr exists if the map is denied. That presents as a **silent SIGABRT with an
   empty stderr**, which is what made this fiddly and is why it is written down rather than left as a list of
   magic strings.

Also closed the row's **Secondary** item: the `Runner` doc comment claimed *"analysis may read the store"*,
which was never true of the shipped product (`runDirs` hands over an empty temp dir, and its own comment says
so) — and that claim was the justification the blanket allowance rested on.

### `H-sbox-1` — the honest residual, recorded in the code

The system roots are **trees**. Mission-key material an operator puts under `/Library` or `/opt` is still
readable by a compute job. `G1.2j` deliberately does not gate system paths, for the reason it records — *"the
boundary between 'interpreter system path' and 'the operator's box' is not one this gate can draw honestly"*.
`interpreterSystemRoots` is where the product draws it, named in one place so it is contestable rather than
scattered. **A tighter list is possible and I could not establish one that boots the interpreter**: I measured
`/usr`, `/dev` and the resolved interpreter tree alone as insufficient, with the failure being an unlabelled
SIGABRT each time.

### `H-sbox-2` — `resolveInterpreter` runs the interpreter at construction

`NewRunner` now execs `/usr/bin/python3 -c "import sys; print(sys.executable)"`. It is outside the sandbox, at
construction, once, and it fails closed — but it is a new failure mode on the boot path (`cmd/scd`), and a box
whose `python3` shim is broken now refuses to construct a Runner where before it constructed one that would
have failed at first use. I judge fail-closed-earlier to be the right direction; recording it because it is a
behaviour change nothing asked for.

### `H-sbox-3` — `24SCRATCH-P1` (MED) is now the remaining half of this radius

`24SCRATCH-P1`'s reach is *"any local process … including the compute sandbox (see 24SBOX-P1, which measured
exactly this read)"*. The sandbox no longer supplies that execution, so the row's severity argument is
weakened — **but not closed**: the first-provision `work.db-wal` is still `0644` on a `noowners` volume. Not
mine this round (ungated), flagged because its own justification now reads differently.

---

## 5. `just mutants` — 27 ROTTED, ALL MINE, and every one is a stale ANCHOR rather than a lost property

The reviewer measured **zero rot tree-wide** at `a7afd28`. All 27 are mine. **The runner's own words are the
rule I followed: *"this is the reviewer's file (docs/03-METHOD.md §3); the builder reports it and does not
repair it."*** They are loud, not silent — the count and over-application guards the reviewer added are what
made them fail rather than mutate the wrong line, which is `REVIEW-24STAGE-P6-accept.md` §3.1 working.

| # | cause | stale anchor | rotted |
|---|---|---|---|
| **A** | `shredFile`'s body became `shredTarget`; `path` → `t.display`, and the open/unlink/lstat moved into `destructionTarget` methods | `descriptorRefusal(path, fi)` · `overwriteInfeasible(path, fi)` · `os.Remove(path)` · `os.Lstat(path)` · `os.OpenFile(path, os.O_WRONLY\|destructionOpenFlags, 0)` · `…, path, readlinkForOperator(path))` | **12** — `g-pt-a`, `g-pt-j`×3, `g-pt-k`×3, `g-pt-l`, `g-stg-j`×2, `g-stg-l`×2 |
| **B** | the classified sets carry a struct, not a string | `sc.plaintext = append(sc.plaintext, p)` · `sc.prunable = append(sc.prunable, p)` · `sc.classifyLink(root, p)` · `if err := shredFile(p); err != nil {` | **10** — `g-stg-a`, `g-stg-b`×2, `g-stg-d`, `g-stg-g`, `g-stg-h`, `g-stg-i`, `g-stg-k`, `g-stg-n`×2 |
| **C** | the citation rule moved into one predicate | `if known[cite] {` · `if !known[id] {` | **4** — `gvsub-b`, `g-l34b`, `g-s2b`, `g-s2e` |
| **D** | the write allow-list construction was rewritten | `add(scratchDir)` | **1** — `g12b-widen-write` |

**Verified per category, not asserted: every mutant's SUBJECT still exists and every intent is still
expressible.** `destructionOpenFlags` is still the one constant `g-pt-k-follows` mutates; `descriptorRefusal`
is still consulted where `g-stg-j-refusal` checks; `firstDangling` still has the branch `g-s2b` drops; the
write allow-list still has the line `g12b` widens. **What is stale is the guard's copy of a neighbouring
product line, not the mutation's target** — and in category A most failures are the *over-application
post-checks* firing, i.e. the mutation lands and the guard's expectation of the untouched neighbour is what
moved.

**`H-p7-6` — I did NOT contort the product to preserve anchors, and this is the decision to contest if any.**
Roughly 8 of the 27 could have been saved by keeping a local variable literally named `path` inside
`shredTarget`. I declined: `destructionTarget` exists precisely because *a pathname is not the object*, and
reintroducing `path` there would restore the confusion the type was built to prevent. My own recorded law cuts
this way — *a mutant's ANCHOR is a copy of a product line, so an amendment ROTS it by construction; GUARD THE
DIFF fixes the guard, never the anchor* — and optimising product naming for anchor stability is the inverse
error. If the reviewer disagrees, the cheap fix is theirs and I will not have hidden the trade.

**Owed at acceptance, not gaps:** mutants for `G-STG-o`, `G-L3.3e` and `G1.2j`. All three were gate-first RED,
and a mutant is only evidence against a gate that was GREEN without it.

---

## 6. What I think is wrong in the frozen documents

**6.1 — `gates/zeroize-staging/CONTRACT.md` §12's mechanism (1) is described as sufficient and is not.**
*"`scanStagingDir` records `(st_dev, st_ino)` per admitted entry and `shredFile` compares its own `fstat`
against it — minimal"* is offered as one of two independently sound fixes. It closes the OVERWRITE and leaves
the UNLINK and **the `os.Lstat` ORACLE** re-deriving the pathname. A builder who implemented (1) alone would
pass `G-STG-o` (measured, §2) and ship a destruction whose verdict is a stat of a foreign object. §12's
"does NOT observe" list is the right place for it; the reviewer's own §9 note about `descriptorRefusal`
lacking `st_dev` points at the same paragraph.

**6.2 — §12's mechanism (2) says *"stronger, and it closes ABA too"*. It closes the DIRECTORY half of ABA.**
The file half — a file replaced within the pinned directory by one with a reused `(dev, ino)` — survives both
mechanisms. Small, and worth one clause rather than an unqualified claim.

**6.3 — `gates/L3/CONTRACT.md`'s amendment is sited on ANSWER's class decision and the sibling site is not
named.** The *"Not observed, said out loud"* paragraph names the ID SPACE residual and does not name
`AssembleReport`, where the same `known` map produces a strictly worse outcome (§3.1). I think that belongs in
the same paragraph, and possibly in an arm.

**6.4 — `OPEN-FINDINGS` `24SBOX-P1`'s fix property says *"interpreter system paths + `corpusDir` +
`scratchDir` and nothing else"*, and "interpreter system paths" is not a decidable set.** What I shipped names
twelve roots. The row's own gate refuses to gate that boundary for exactly this reason. The phrase reads as
tighter than anything measurable, and `H-sbox-1` is where I recorded what I could and could not establish.

---

## HOLES

**`H-p7-1` — the identity half of `24STAGE-P7` is UNGATED, and with the pin alone the destruction FOLLOWS an
in-root link and destroys the target's bytes, returning `nil`.** §2. Measured both ways. This is the item I
would gate first.

**`H-p7-2` — the classification traversal is still `filepath.Walk` over pathnames.** §2. Cannot cause a
destruction outside the pin; can still classify the wrong tree. Recorded in the code.

**`H-p7-3` — ABA on inode reuse: file half open.** §2 / §6.2.

**`H-p7-5` — `pruneClassified`'s `Lstat`-then-`Remove` is not atomic** and says so in its own comment. The
bound is the pin.

**`H-p7-6` — 27 mutant rots, and I declined to contort the product to reduce them.** §5.

**`H-g1-1` — `AssembleReport` is where `24GROUND-P1` is worst and no gate reaches it.** §3.1.

**`H-g1-2` — the `[<id>]` context label is the product's own invitation to cite**, so an ill-formed id is
offered to the model rather than merely tolerated. §3.2. Ungated.

**`H-g1-3` — `Retrieve` still hands out an empty-id chunk** (`store.go:392`), as the contract records.

**`H-sbox-1` — `interpreterSystemRoots` is twelve trees, not "the interpreter's paths".** Mission-key material
under `/Library` or `/opt` remains readable by a compute job. I could not establish a tighter list that boots
the interpreter. §4.

**`H-sbox-2` — `NewRunner` now runs the interpreter at construction** and refuses if it cannot answer. A
behaviour change on the boot path that nothing asked for; fail-closed-earlier, and recorded rather than quiet.

**`H-sbox-3` — `24SCRATCH-P1`'s severity argument now reads differently**: it leaned on the compute sandbox
supplying local code execution, which it no longer does. The `0644` first-provision `work.db-wal` on a
`noowners` volume is untouched.

**`H-p7-7` — `just tripwire` is GREEN and that is now a claim about a LIVE gate that needs hardware.**
`G1.2j` requires real `sandbox-exec`, `/usr/bin/python3` and `hdiutil`; its declaration carries
`--skip unreachable`, so on a host without them the line prints a word that is not green rather than passing.
Worth stating because *"tripwire green"* is a convergence signal and it is now green on THIS box's
capabilities, not unconditionally.
