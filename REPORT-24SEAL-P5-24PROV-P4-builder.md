# REPORT — builder: 24SEAL-P5, 24PROV-P4 + H-p3

**Directed by** `REVIEW-24SEAL-P5.md` §6, three items. **HEAD at start** `9e5547b`, **at end** `0cfb4b3`.
All three landed. Every red the reviewer put there on purpose is now green, and the only red left in the
exam is the standing A03 ledger at **14 rows, unchanged and re-measured**.

---

## 1. What I built

| # | item | commit |
|---|------|--------|
| 1 | `services/seal`: the loader's REOPEN branch refuses a non-SE key | `77b35c0` |
| 2 | the twentieth `obs` line + the narrowed unreachable declaration | `77b35c0` |
| 3 | `core/dekblob` + the `cmd/scd/provision.go` rewire | `bc7dad0`, `0cfb4b3` |

### 1 — 24SEAL-P5, shape 1 (the find branch), and why not the other two

`LoadOrCreatePersistentKey`'s find branch returned `&PersistentKey{k}, nil` with nothing between; the
create branch twelve lines below has carried the four-line residency refusal since the beginning. The find
branch now carries the same one. It **releases** the CFTypeRef and never deletes the keychain item —
`G-L23n`'s control asserts the refused key is still on disk, because a loader that shredded what it
disliked would be the automatic wipe `docs/00` §3 rules out.

The row permits three shapes. I took the loader-side one because the loader is what *certifies* a
`*PersistentKey`, so the type's invariant should hold at construction rather than at each use — and
because the other two are worse **here**, for a reason worth recording (§3 H-2).

Residency call sites afterwards, verified by execution: `e.k` (ephemeral wrap, `G-L23a`'s subject), `k` ×2
(loader find + create), `p.k` (persistent wrap, `G-L23m`'s subject).

### 2 — the tripwire line

Landed verbatim against `declaredIndex`, `--want 2`, **no `--teeth`** (the `g-l23n` mutant is owed at
acceptance). The parked declaration is narrowed from *"the post-create residency check inside the
persistent key LOADER"* to **"on `LoadOrCreatePersistentKey`'s MINT branch ALONE"**, with the reopen
branch named as observed and the reason stated in the printed text.

One deviation from the reviewer's prescribed formatting, forced by the gate itself — see §3 **H-1**.

### 3 — `core/dekblob` + the rewire

Built to the frozen signatures. `Inspect` returns `FirstProvision` only on positive evidence of absence
(blob absent **AND** store absent) and never returns anything satisfying `fs.ErrNotExist` for a blob that
demonstrably exists.

`Create` is temp + **`os.Link`**, not temp + `rename`, and the choice is load-bearing twice:

- `rename` **replaces** its destination silently. `link` refuses with `EEXIST` **in the kernel** rather
  than in a check this function performs, so there is no window between "it does not exist" and "I
  overwrote it".
- `link` does not follow a symlink at the destination. A **dangling symlink** at `blobPath` — named in
  the contract §1 as one of the ways the defect class is reached — reads as `ENOENT` to `Inspect` and so
  arrives at `Create` looking like a first provision. `rename` would replace it; `link` refuses. **That is
  the one arrival that survives the read-side fix**, and it is the reason I did not take the `rename`
  the contract's §4 offers as an equal alternative.

The temp is removed on **every** path including success, so an operator who crypto-shreds
(`provision.go` removes `wrappedPath` and nothing else) leaves no second copy of wrapped key material.

`provisionDEKWithSE` gains `sealedPath` and **inspects before touching the Enclave**: a refusal here is
about file state, so it needs no key, and reaching it with a key already loaded would leave the
destructive branch one `err != nil` slip from being live. `os.ReadFile`/`os.WriteFile` on the `.dek` path
do not survive.

---

## 2. Gate state — the exact commands, and what they printed

```sh
go test -tags gate -count=1 ./gates/L2.3/ -run 'TestG_L23n_' -v
go test -tags gate -count=1 ./gates/provision-dek/ -v
go test -tags gate -count=1 ./gates/L2.3/ ./gates/D0/ ./gates/L2.2/ ./gates/provision-reopen/
go test -tags gate -count=1 ./gates/antipattern/
just gates ; just tripwire ; just mutants ; just test
sh scripts/mutants.sh --apply-all gates/L2.3
sh scripts/mutants.sh --apply-all gates/D0
```

| | |
|---|---|
| `G-L23n` | **2/2 PASS.** `TestG_L23n_NoRouteUnwrapsUnderNonEnclaveKey` in **0.07s** — *"the shipping loader REFUSED a planted non-SE key (l23seal: wrapping key is not Secure-Enclave-resident — REFUSED)"*. Unbundled, no identity, no Enclave, no entitlement, no network. |
| `G-DEK-a..f` | **6/6 PASS.** |
| `gates/D0` | **ok** — `G0.10` green, and `G0.3c` with it. |
| `just gates` | **47 ok, 1 FAIL.** The FAIL is `antipattern`. See H-4 for the one nondeterminism I found in this command. |
| A03 | **14 rows, re-measured by execution and listed.** `core/dekblob` added none. |
| `just tripwire` | **exit 0**, 21 observations `EXECUTED this round`, including `seal-persistent-loader-fails-closed … green (2/2 EXECUTED this round)`. |
| `sh scripts/mutants.sh --apply-all gates/D0` | **35/35 RED — MUTANT PASS.** The three `g10-*` that were INCONCLUSIVE at the reviewer's HEAD are RED again; the `obs` line cleared them exactly as predicted. |
| `sh scripts/mutants.sh --apply-all gates/L2.3` | **5/7 RED, 2 FAILED TO APPLY** — both predicted, both **loud**. Hand-certified below. |
| `just mutants` | RED: `MISSING mutants for:` the six `G-DEK-*`. Correct and expected (the reviewer writes them at acceptance). It says **nothing** about `TestG_L23n_`, which also has no mutant — `F-vc-1` reproduced again, same shape as §4 of the review. |
| `just test` | RED, `gates/L2.3 [build failed]` — `H-l23e`, the reviewer's untagged file, acknowledged in `REVIEW-24SEAL-P5` §4. Unchanged by this round. |

### The two rotted mutants — hand-certified, since the mutants cannot certify themselves

Neither rot is silent. Both abort with `FAILED TO APPLY`, which is the failure mode that gets noticed.

| mutant | what rotted it | its gate, hand-certified |
|---|---|---|
| `g-l23m-persistent-wrap-accepts-software-key.sh:43` | over-application guard counts `l23_is_se_resident(k)` file-wide == 1; the loader fix makes it 2. **Pre-declared by the reviewer**, §6.1. | Applied the mutant's own `perl` (guards skipped): `TestG_L23m_PersistentWrapRefusesNonSEKey` **RED** — *"SealDEKPersistent accepted a NON-SE-RESIDENT wrapping key"*. Restored. |
| `g-l23j-se-custody-falls-back-to-pbkdf2.sh:27` | anchors on `provisionDEKWithSE(missionID, wrappedPath)` verbatim; the contract's own §3 caller obligation requires `sealedPath` in that argument list. **NOT predicted** — see H-3. | Applied the same mutation re-anchored on the new call line (mutation confirmed applied): `TestG_L23j_SECustodyNeverSilentlyDowngrades` **RED** — *"SILENT DOWNGRADE: this host CANNOT mint a persistent SE key … but scd accepted it and served"*. Restored. |

### `core/dekblob` hand-certified against 10 defect classes, 10/10 RED

The unit's gates have no mutants yet, so I proved they bite before trusting their green. Each mutation was
checked to **compile** first — a compile-fail red certifies nothing (that trap cost a previous round).

| # | mutation | gate that caught it |
|---|---|---|
| 1 | unreadable blob → `FirstProvision` (the original 24PROV-P4 defect) | `G-DEK-a` |
| 2 | unreadable blob reported as `fs.ErrNotExist` | `G-DEK-a` |
| 3 | absent blob + LIVE store → `FirstProvision` (`H-p3`) | `G-DEK-b` |
| 4 | refuse-everything | `G-DEK-c` |
| 5 | `Reopen` returns a truncated blob | `G-DEK-d` |
| 6 | zero-length blob accepted | `G-DEK-e` |
| 7 | `Create` is `os.WriteFile` (the shape `provision.go:67` had) | `G-DEK-f` |
| 8 | `Create` leaves its temp behind | `G-DEK-f` |
| 9 | `Create` publishes key material at 0644 | `G-DEK-f` |
| 10 | `Create` uses `rename` with the existence check deleted | `G-DEK-f` |

Cases 1 and 3 went red on the first attempt **by compile failure**, which certifies nothing; both were
rewritten to keep the switch arm terminating and re-run. Recorded because the first result looked like a
pass and was not one.

---

## 3. `## HOLES`

### H-1 — `G-L23n`'s printed remediation prescribes a form that `G-L23n` itself rejects

`TestG_L23n_ReopenBranchIsNotDeclaredUnreachable` half (b) requires `"obs "` and `"TestG_L23n_"` in **one
line**, because `l23kTripwireRecipe` reads the justfile with `os.ReadFile` and does **not** join `\`
continuations. Its own failure message prescribes:

```
obs --label "…" --want 2 \
    --run 'TestG_L23n_' --pkg ./gates/L2.3/
```

I applied that verbatim and the gate stayed **RED with the identical message** — the two strings land on
different physical lines. `gates/D0`'s G0.10 scanner *does* join continuations (`parseObsCall` documents
itself as operating on a "joined line"), so the two gates disagree about what a line is, and the two
existing persistent `obs` lines satisfy G0.10 in a shape (b) would reject.

I moved `--run` onto the `obs` line, which satisfies both, and said so in a comment beside it. **This is a
gate defect and I have not touched it.** The fix is one of: join continuations in `l23kTripwireRecipe`
(making it agree with G0.10), or correct the printed remediation. The first is better — a rule about the
recipe's *content* that is sensitive to where the author pressed backslash will rot again.

### H-2 — two of the three permitted 24SEAL-P5 shapes rot the same mutant, in different places

The reviewer flagged the over-application guard at `g-l23m-persistent-wrap-accepts-software-key.sh:43`
(count `l23_is_se_resident(k)` 1→2) as the cost of shape 1. **Shape 2 rots the same file at line 32**,
which is the *did-the-mutation-apply* check:

```sh
if grep -qF 'l23_is_se_resident(p.k)' services/seal/seal_darwin.go; then
    echo "… mutation did not apply — SealDEKPersistent still refuses a non-SE key" >&2
```

Putting the residency check inside `UnsealDEKPersistent` — the shape the row explicitly permits, and the
one the reviewer verified turns `G-L23n` green — adds a second `p.k` occurrence. After the mutation
correctly deletes the wrap check, that `grep -qF` **still matches**, so the mutant reports *"the mutation
did not apply — SealDEKPersistent still refuses a non-SE key"*: an accusation against the code, for a
mutation that did apply. That is a worse shape than line 43's, which at least names over-application.

**When re-anchoring at acceptance, both greps need it, not just the guard.** A `grep -q` for a string that
another permitted implementation may legitimately introduce is the same coupling as the file-wide count,
one line up. Shape 3 (`kSecAttrTokenID`) is the only one of the three that touches neither.

### H-3 — the `provision-dek` contract's own §3 rots `g-l23j-se-custody-falls-back-to-pbkdf2`

`dekblob.Inspect(sealedPath, blobPath)` needs the store path, and `provisionDEKWithSE(missionID,
wrappedPath)` did not have it. Any way of getting it there changes that call line, and the mutant's `perl`
anchors on it verbatim:

```
\Qdek, shred, derr = provisionDEKWithSE(missionID, wrappedPath)\E
```

So the contract mandated an edit that unsatisfies a mutant anchored on the pre-edit text — **the same
shape as the two rots the reviewer diagnosed last round, from a third direction**: not a file-wide count,
but a positional anchor on the exact argument list the contract required changing. The general rule
("guard positionally") does not cover this case, and I do not think it can be made to: an anchor has to
name *something*, and here the mandated edit and the anchor were the same tokens. What is available is
cheaper — **when a contract freezes a caller obligation, grep `gates/*/mutants/` for the call site it
renames**, which takes one command and would have caught this before the round started.

The re-anchor is one token (`sealedPath, ` inside the `\Q…\E`). I have not made it — it is a reviewer
file. I hand-certified the gate still bites (§2).

I considered deriving `sealedPath` inside the function by trimming `".dek"` off `wrappedPath` to keep the
call line byte-identical. **I did not**, because that is routing around a mutant, and it would trade a
loud rot for a silent coupling between two functions' path arithmetic.

### H-4 — `just gates` is nondeterministic on `gates/wire`, so "green except A03" is a claim with a coin-flip in it

`justfile:28` is `go test -tags gate -count=1 ./gates/...` — `-count=1` but **no `-p 1`**. Measured this
round:

| run | `gates/wire` |
|---|---|
| `just gates`, run 1 | **FAIL** — `TestGWireD_ReadShapesDecode` |
| `just gates`, run 2, identical command | **ok** (17.8s) |
| scoped, `-p 1`, and unscoped ×3 | **ok**, 4/4 |

So the exam's verdict on that package depends on scheduling. This is the known parallel-flake class
(recorded for daemon/wire), but the consequence is new and worth stating plainly: **a builder or reviewer
who runs `just gates` once and reports "everything green except A03" may be reporting a scheduler
outcome.** Last round's review listed `wire` as ok; this round it failed once and passed once.

**Not fixed, deliberately.** Adding `-p 1` changes what the exam does and what it costs, and the exam is
the reviewer's instrument even though the justfile is not under `gates/`. Recommendation: `-p 1` on
`gates:` only, or find why `TestGWireD_ReadShapesDecode` is scheduling-sensitive — a gate that reds under
load is either observing something real about concurrency or is itself the defect, and neither is knowable
from the outside.

### H-dek-1 — the truth table has no row for an unreadable STORE

Row 4 is *blob absent, store present*. Nothing covers *blob absent, store **unexaminable*** (`stat`
returns `EACCES`, not `ENOENT`). Contract §3 says `FirstProvision` requires positive evidence that there
is no mission, and an unreadable store is not evidence of absence — **so I refuse**, with a message that
says why. No gate observes it. Recorded because a reader will look for the row and there isn't one, and
because the opposite choice is exactly 24PROV-P4 displaced from the blob onto the store.

### H-dek-2 — `Create` fsyncs; the contract does not ask it to, and §4's residual is only half the story

§4 bounds atomicity-under-a-crash as "a construction the review prescribes and the gates bound rather than
prove", reasoning about the **process** dying between two syscalls. I fsync the file before linking and
the directory after, so the bytes are durable before the name that publishes them exists — reversed, a
power loss between them yields a *named blob with no content*, which is precisely the zero-length file
this unit exists to keep out of the reopen path. That is the **machine** dying, which §4 does not mention.
Cost is two syscalls on a 113-byte write. Flagging it as an addition beyond the frozen text, not asking
for anything.

### H-dek-3 — `Create` refuses a zero-length blob; that is not in the contract either

Nothing in §3 forbids `Create(path, nil)`, and no gate calls it that way. I refuse, because otherwise
`Create` is the one thing in the repo that can manufacture exactly the state `Inspect` and `G-DEK-e`
refuse to read — a box that provisions "successfully" and then cannot reopen. Fail-closed, but it is my
judgement and not the contract's, so it is here rather than buried.

### H-dek-4 — the dangling-symlink refusal is right but its message is wrong

`Inspect` reads a dangling symlink at `blobPath` as `ENOENT` → absent; with an absent store that is
`FirstProvision`; `Create` then refuses because `os.Lstat` sees the link and `os.Link` will not follow it.
The **behaviour is correct and fail-closed**. The **message** is not: it says *"a wrapped-DEK blob already
exists at …"* when what exists is a link to nothing, which sends an operator looking for a mission that
was never there. No gate observes it. I have not invented a third error string for a case the contract
does not enumerate; flagging it so the reviewer can decide whether the truth table wants a sixth row.

### H-a03-vars — A03 cannot see exported vars, consts or types, only functions

Measured this round: `gates/antipattern/antipattern_test.go` walks declarations and takes only
`*ast.FuncDecl`. I introduced `ErrBlobUnreadable`, `ErrMissionLost` and `ErrBlobEmpty` — three exported
symbols with **no production consumer** (`provisionDEKWithSE` wraps with `%w` and never discriminates;
the gates assert on `fs.ErrNotExist`/`fs.ErrExist` and never on these) — and **A03 stayed at 14**. Same
class as the recorded blind spot on exported methods, one declaration kind over.

I unexported them (`0cfb4b3`) rather than leave three symbols on a ledger that cannot see them; messages
and behaviour are unchanged. But the blind spot is the finding, and it is bigger than my three vars: an
exported `var`, `const` or `type` with no caller is `docs/04` #11/#12 and A03 is structurally unable to
report it. Worth a row — `State`, `Reopen` and `FirstProvision` in this very package are exported and
used only by gates today, and A03 is silent about them too.

---

## 4. What I think is wrong in `GATES.md` / `CONTRACT.md`

**Nothing in `gates/provision-dek/CONTRACT.md`'s substance.** §2's design call — a package rather than a
three-line branch fix — is right, and building it changed my mind about my own `H-p3` write-up: the
reason `Inspect` takes `storePath` really is that atomic creation makes a *vanished* blob possible, and
that is not visible from the `cmd/scd` side at all.

Two things I would put differently, neither blocking:

1. **§4 offers "temp + `rename`/`link`" as equivalent. They are not.** `rename` replaces its destination
   and follows nothing; `link` refuses in the kernel and will not follow a dangling symlink. Since §1
   names the dangling symlink as one of the defect's arrivals, and it is the arrival that survives the
   read-side fix, `link` is the only one of the two that closes it. I would have the contract say `link`,
   or say why either is acceptable.
2. **§3's caller obligation should have carried a note about the mutant it renames** — see H-3.

---

## 5. Status

Three items landed, every gate the reviewer gated green, `D0` 35/35, `L2.3` 5/7 with both misses
diagnosed and hand-certified, `core/dekblob` 10/10 hand-certified against defect classes.

**I cannot declare any of this done.** `G-L23n` and `G-DEK-a..f` have no recorded mutants — the `g-l23n`
mutant is owed at acceptance, and the six `G-DEK-*` mutants are owed with the unit. Two reviewer mutants
need re-anchoring (H-2 tells you both greps in one of them, not just the guard). The reviewer's mutant
pass is what makes any of this sufficient.
