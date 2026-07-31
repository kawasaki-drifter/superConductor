# REPORT — `24SEC-3` built. G-STOREn green, and the six mutant casualties were predicted before the edit.

*Builder round 25, at `9d7cbff9`..`6b1085f4`. The gate is the reviewer's `G-STOREn`, authored gate-first at
acceptance of `24SEC-2` (`REVIEW-24SEC-2-accept.md` §4). My plan and its predictions are
`TODO-24SEC-3-builder.md`, committed **before** the code.*

---

## 1. What I built

**Fix property, the reviewer's words:** *a named blob must be read from an OBJECT inside the store's blob
directory, not merely from a NAME that spells one* — containment must survive **resolution**, not only
**construction**.

`blobPath` was never the defect. `24SEC-2` made the derived name provably spotless, and the finding's
fixture proves it: `blobs/sha256-` + 64 hex passes `validateDigest`, passes the containment check, and is
still followed straight out of the root. The defect is that **two different acts then resolve that name**,
and both were credulous.

| site | act | before | after |
|---|---|---|---|
| `Available` | presence oracle, per routing decision, **holds no descriptor** | `os.Stat` — follows | `statBlob`: `os.Lstat` + the entry must BE a regular file |
| `verifyBlob` | the load-time act, **opens and streams** | `artefact.OpenRegular` | `artefact.OpenRegularNoFollow` — the kernel refuses at the open |

Four files: `core/artefact/open.go`, `open_unix.go`, `open_other.go`,
`services/inference/ollama_store.go`.

### The three decisions inside that, each of which could have gone the other way

**(a) `O_NOFOLLOW` is an opt-in sibling, NOT a widening of `entryTypeOpenFlags`.** `open_unix.go` already
carries a recorded decision against putting it in the shared flag, and that conclusion is still right: three
of the nine sites are boot-path reads where *"an operator's symlinked loadout or pubkey is their own
configuration"*. A content-addressed blob is the opposite case — its name is computed from its own bytes by
the appliance, so a link at that name is a claim the store never made. `OpenRegularNoFollow` therefore
routes through **the same `openDecided`**: BR-3/BR-7's one home for the entry-type decision is untouched,
and only one bit in the direction of travel differs — chosen by the caller exactly as `OpenRegular` and
`OpenAppend` already choose theirs. A caller that opened the file itself to get that bit would be
**`g-br-h`'s own defect wearing a security fix's clothes**.

**(b) The two sites are NOT collapsed into one check, and that is the point rather than a compromise.** An
`lstat`-then-open in `verifyBlob` would be check-then-use on a NAME — two questions about possibly two
objects. That is `24STAGE-P6`/`-P9` and the whole subject of `gates/zeroize-staging`'s identity-halves gate.
Each act asks the kernel **once**, in the form its own syscall allows. The *rule* is stated once; the
*asking* is per-act by necessity, and the asymmetry is written down where each half lives.

**(c) `Available` stats and does not open.** It is frozen as presence-and-parse, consulted per routing
decision over an artefact that may name hundreds of MLX/NVFP4 shards; opening each one to learn what it is
would answer a question nobody asked at a cost `docs/01` §2.3 refuses. `os.Lstat` is one syscall, exactly as
`os.Stat` was.

## 2. The gate, and every command I ran

Baseline **before** any edit — measured, not assumed:

```
$ go test -tags gate -count=1 -run 'TestGStoreN' ./gates/STORE/
--- FAIL: TestGStoreN_ASymlinkedBlobIsNotReadThroughToOutsideTheRoot
  :147 Available("olmo3-symlinked-mismatched")==true
  :156 VerifyArtefact refusal DISCLOSED the canary's sha256 (…6045d06c…)
  :171 Available("olmo3-symlinked-matched")==true
  :174 VerifyArtefact("olmo3-symlinked-matched") returned NIL
```

After:

```
$ go build ./... && go vet ./services/inference/ ./core/artefact/      # clean
$ go test -tags gate -count=1 -p 1 ./gates/STORE/ ./gates/bounded-read/ ./gates/loadverify/
ok  superconductor/gates/STORE          0.571s
ok  superconductor/gates/bounded-read   6.636s
ok  superconductor/gates/loadverify     0.603s
$ go test -count=1 ./...                                              # no failures
```

**`just gates` on a CLEAN tree at `6b1085f4`: 52 ok / 1 FAIL, A03 = 14, 0 skips, tree clean after the
run.** The one FAIL is `gates/antipattern`, the standing governance-precedes-consumer ledger at its expected
14 — I verified `OpenRegularNoFollow` is **not** among the 14, because it has a production caller.

**That is byte-for-byte the reviewer's own pre-`G-STOREn` baseline** (`REVIEW-24SEC-2-accept.md` §1: *"52 ok
/ 1 FAIL, A03 = 14, 0 skips"*). The single-package delta the reviewer introduced as the intended gate-first
RED is now closed, and nothing else moved.

## 3. Proving the checks bite — six entry kinds at a well-formed blob path

I do not trust a green I have not tried to break. A throwaway probe (written, run, deleted — it is not a
gate and does not count) planted each kind at `blobs/sha256-<64 hex>` and drove the **shipped** entry
points:

| planted at the blob's name | `Available` | `VerifyArtefact` |
|---|---|---|
| **symlink to a canary OUTSIDE the root** | `false` | refused: *"cannot be hashed: open …: too many levels of symbolic links"* |
| **symlink to a sibling INSIDE the blob dir** | `false` | refused, same |
| **directory** | `false` *(was `true`)* | refused by the one home's entry-type branch |
| **named pipe** | `false` | refused by the one home's entry-type branch |
| **hard link to the canary** | `true` | `nil` |
| **ordinary regular file** | `true` | `nil` |

Two things worth stating plainly. **The symlink refusal happens at the OPEN**, so nothing was read — the
canary's digest cannot appear in the refusal because it was never computed, which is the difference between
this and the fail-closed-after-reading the row was filed over. And **the hard link is ADMITTED**, exactly as
`REVIEW-24SEC-2-accept.md` §4 ruled it must be: it is a real directory entry in the blob directory, so it
does not violate this row's fix property, and *"asserting refusal would make G-STOREn unpassable by any
sound fix."* I have not built armour over it.

## 4. The mutant casualties — PREDICTED IN THE PLAN, THEN MEASURED

`TODO-24SEC-3-builder.md` §4 was committed before the code and named **six** rots, in **two** units, each
by name, each with the anchor it would lose. `builder r23`'s correction was applied *as* a prediction this
time rather than one step too late: the prediction was scoped **tree-wide**, not to the unit's own
`mutants/`.

Measured, `--verify-applies` over **every** unit with a `mutants/` directory, clean tree, tree clean after:

| predicted | measured |
|---|---|
| `g-br-h`, `g-br-i`, `g-br-j`, `g-br-f` (bounded-read) | **ROTTED** — all four |
| `gstoreh`, `gstored` (STORE) | **ROTTED** — both |
| every other unit unaffected | **all still apply** — D0 63, L1.1 9, L1.2 10, L1.3 9, L2.1 8, L2.2 15, L2.3 19, L2.4 17, L2.5 5, L2.6 4, L5 5, antipattern 1, compute 5, guard-output 14, heal 6, **loadverify 5**, operator 5, operator-runtime 1, provision-dek 10, provision-reopen 7, retraction 7, runsh-banner 8, superd 5, superd-deploy 6, superd-resolve 10, verb-cite 3, verb-injection 4, verbs 3, verbs-substance 9, wire 6, worthalook 3, zeroize-plaintext 22, zeroize-shred 12, zeroize-staging 34 |

**Six predicted, six measured, the same six, in the same two units. No surprises in either direction.**
Every one is the LOUD kind — a pre-check or an over-application check that prints and exits 1 — not the
silent kind only `--verify-applies` can see. **These are the reviewer's files and I have not touched them**
(`docs/03` §3); the runner says so itself in its own refusal text.

### The survivors were a design choice, and the count is why

`builder r21`'s law is *guard BESIDE the mutated line, not INSTEAD of it*. `Available`'s size guard is kept
**byte-identical**:

```go
		if err != nil || info.Size() == 0 {
			return false
		}
```

Folding `!info.Mode().IsRegular()` into that line would have been one fewer function and **four** casualties
(`gstoreh`, `gstored`, **`gstoree`**, **`glvb`**). Splitting the kind question out into `statBlob` costs
**two**. `gstoree` and `glvb` survive and — checked, not assumed — still red **for their own reasons**:
under `gstoree`'s `if false && (…)` Go short-circuits, so the nil `FileInfo` a missing blob now returns is
never dereferenced and the mutant reds on the property rather than on a panic standing in for it.

I record the count because the choice was made on it, and because `statBlob` also happens to be the better
shape: it is the one place a future reader will look for what a blob's name is allowed to be.

## 5. Two incidents, both mine, both reported rather than found

**(a) I damaged the working tree, by exactly the mechanism the standing gotchas name.** My first tree-wide
`--verify-applies` sweep exceeded a two-minute tool timeout and was **SIGTERM'd mid-mutation**, leaving
`g22b-add-corpus-write`'s mutation applied to `services/knowledge/store.go`. The *next* sweep then measured
against that mutated tree and reported **24 rotted mutants across 8 units** — `L2.2`, `guard-output`,
`loadverify`, `zeroize-plaintext`, `zeroize-staging` and three more that have nothing to do with my change.
**Every one of those was false.** I caught it by checking `git status` before believing the number, repaired
with `git checkout -- services/knowledge/store.go`, and re-ran clean; §4's figures are from the clean run
and the tree was clean after it.

The lesson is a **narrowing** of the standing one rather than a new one. The gotcha is recorded as *don't
run the exam over a dirty tree* — a precondition. This says the same instrument will **create** that dirty
tree if it is interrupted, so the check belongs **after** every run as well as before, and *a tree-wide
sweep must be given a timeout it can finish inside* (this one needs ~6 minutes). **A rot count is not
evidence until `git status` is clean.**

**(b) That same interrupted run destroyed an uncommitted edit that was not mine.** `AUDIT-LOG.md` was
modified-not-staged when this session began; `mutants.sh`'s restore is **total and asserted** (`builder
r17`), so it reverted that file along with the mutation. **The edit is gone and I cannot recover it** — it
was never staged, and I had not read it. I am naming it because the loss is silent: the restore reports
nothing, and the file simply reads clean afterwards. This is the same class as `reviewer r24` §7.4 (`just
gates` over a dirty tree), one instrument over, and it argues that *commit first* is protecting the tree's
**other** occupants, not only your own work.

---

## HOLES

**`H-24SEC-3-1` — the recorded decision I built beside is wrong in its stated REASON, and `24SEC-3` is the
measurement of that.** `core/artefact/open_unix.go` justifies omitting `O_NOFOLLOW` from the shared flag
with *"A read has nothing to destroy."* `24SEC-3` measures that a read has something to **disclose**:
`verifyBlob` opened, read and hashed a file outside the root and printed its sha256 to the operator. The
comment collapses two different harms, and it is what a future round will read when it decides whether a
new read site needs the flag. The **conclusion** survives — the boot-path sites are genuinely the
operator's own configuration — but for a *narrower* reason than the one written down. **I added the
sibling constant beside it and a bracketed pointer, and I did not rewrite the rationale**: re-writing a
recorded decision's reasoning is a judgement about the exam's own provenance. Handing it back.

**`H-24SEC-3-2` — the residual this fix does not close, stated as a row candidate rather than as a
comment.** `O_NOFOLLOW` binds the FINAL component; `Lstat` answers about the final component. **If
`<root>/blobs` is itself a symlink — or is swapped for one between the derivation and the open — every blob
name resolves elsewhere and both new checks pass.** That is the **TIME**/ancestor axis, and the product
already owns the instrument for it one unit over: `pinnedDirOpenFlags`, `pinnedDir`, `unix.Openat`
(`24STAGE-P8`, `24STAGE-P9`, obligation 17). I did not build it because (a) no gate asks for it, (b) it
would refuse an operator's legitimately symlinked `~/.ollama/models`, which is a behaviour change nothing
authorised, and (c) `24SEC-2`'s round established that I do not get to widen the row I was handed. **The
reason this is here and not in a code comment is `24SEC-3` itself: a residual declared only in a unit-local
artefact sits in no queue and waits for nothing.** `24STAGE-P9` is the precedent for a recorded residual
becoming the next round's HIGH.

**`H-24SEC-3-3` — the symlink refusal is worded by the KERNEL, not by the appliance.** The operator sees
*"named blob sha256:… cannot be hashed: open <path>: too many levels of symbolic links"*. It is fail-closed,
it discloses nothing, and it names the path — but every other refusal in these two files says what the
appliance found in the appliance's own voice, and this one does not. Translating `ELOOP` means either an
`errors.Is` branch inside `openDecided` — whose shape `g-br-e` and `g-br-f` freeze — or a wrap at the call
site. **I did not do it**: it is a message-quality change inside the one home, the gate does not ask for it,
and it should land with its own mutant rather than ride in on this one.

**`H-24SEC-3-4` — `Available` now refuses a DIRECTORY and a FIFO at a blob path, and no gate observes
either.** Before this change, `os.Stat` on a directory planted at `blobs/sha256-<hex>` returned
`Size()>0`, so **`Available` reported `true`** while `VerifyArtefact` refused it — `docs/04` #6, and a
violation of 23STORE-F1/F2's *whatever is Available is Openable*. Requiring a regular entry closes that as a
side effect of asking the right question, and it brings the two halves into agreement (§3's table is the
measurement). It is strictly a tightening and no fixture in `gates/` asserts the old behaviour — **but
nothing asserts the new behaviour either.** That is an un-observed improvement riding on an observed one,
which is `24MUT-P10`'s shape. If the reviewer wants it observed it is an **arm on `G-STOREn`**, not a new
gate.

**`H-24SEC-3-5` — a symlink pointing INSIDE the blob directory is also refused, which is stricter than the
row's fix property and I want it noticed rather than assumed.** The property says *an object inside the
blob directory*; a link to a sibling blob is arguably that. I refuse it because the name must **be** the
blob — a content address that points at a different content address is a claim the store never made, and
admitting it would reintroduce a name/object gap in the one place the whole round is about. **The risk I
am naming: if any real provisioning path ever dedupes blobs with symlinks, this refuses a legitimate
store.** Measured: `scripts/provision-loadout.sh` writes regular files and Ollama's own store does too, so
there is no such path today. It is a behaviour I chose, not one the row directed.

**`H-24SEC-3-6` — the `!unix` platform gets HALF this fix, and which half matters.** `noFollowOpenFlag = 0`
there, so `Available`'s `Lstat` (portable) holds and `verifyBlob`'s open does not — i.e. the **presence**
oracle closes and the **content** oracle stays open, which is the half that had teeth. I extended
`open_other.go`'s existing statement of this class of hole rather than starting a second one, and I said
which half survives, because a future reader must not read `Available`'s refusal as evidence that the read
is contained. **Unverified by me: I did not cross-compile for a `!unix` target this round.**

**`H-24SEC-3-7` — `statBlob`'s refusal text is never surfaced to anyone.** `Available` returns a `bool` and
discards the error; `verifyBlob` does not call `statBlob` (it must not — §1(b)). So the message exists for
the next caller and for the reader, and today it is unreachable prose. I kept it short and did **not** add
a helper to name the entry kind, precisely because that helper would have been a second home for something
`core/artefact.kindName` already owns unexported, and duplicating it to feed a message nobody reads is the
wrong trade. **If the reviewer wants the kind named at this site, the honest fix is exporting the one that
exists** — which would rot `g-br-f`, so it is a call for the reviewer and not for me.
