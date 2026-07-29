# REPORT — 24ZERO-P3 (the crypto-shred's THIRD half) + the owed `obs` line

**HEAD at start** `a9017c9` · **at end** `<this commit>`. Builder round following
`REVIEW-24ZERO-P2-24PROV-P5-accept.md`.

Both things the review gated to this builder are landed.

| | |
|---|---|
| `go test -tags gate -count=1 -p 1 ./gates/zeroize-plaintext/` | **7/7 GREEN, 2.95 s** (`G-PT-g` 2.62 s against a REAL sealed mission on a REAL `/Volumes/sc-*`) |
| `just gates` | RED in **exactly ONE** place — `gates/antipattern` A03 = **14, unchanged**. The review's other three intended REDs are cleared |
| `go test -tags gate -count=1 -p 1 ./gates/D0/` | **ok, 113 s** — G0.10 and G0.3c green |
| `go test -tags gate -count=1 -p 1 ./gates/L2.3/` | **ok, 9.8 s** — G-L23k green |
| `sh scripts/mutants.sh --apply-all` × `L2.3`, `operator`, `provision-dek`, `zeroize-shred`, `wire`, `verbs`, `worthalook`, `L5` | **PASS, all RED, all GREEN-before** — no rot from this round's reshape |
| `sh scripts/mutants.sh --apply-all gates/provision-reopen` | **FAILS** — one mutant rotted. Reviewer's, §4 below |
| `just mutants` | RED for the **7 newly-owed** `zeroize-plaintext` gates only |
| `go test -count=1 ./cmd/... ./services/... ./core/... ./api/...` | ok |
| `golangci-lint run ./cmd/... ./services/... ./core/... ./api/...` | 10 issues — **byte-identical to the pre-change baseline** (verified by `git stash`) |

---

## 1. The `obs` line — `declaredIndex` #22, and the block from last round discharged

One line, and it cleared three of the four intended REDs (`gates/D0` **G0.10**, `gates/D0` **G0.3c**
downstream of it, `gates/L2.3` **G-L23k**). Written to the review's §9 spec exactly: label
`zeroize-observes-the-key-is-GONE (§3 #1): PersistentKeyPresent`, `--want 2`,
`--run 'TestG_L23p_'` **on the same physical line as the `obs` call**, `--pkg ./gates/L2.3/`,
`--teeth 'g-l23p-present-key-reads-absent'`, unconditional, no `--skip`.

Committed alone (`d2e4f4e`) so it is not entangled with the 24ZERO-P3 diff.

## 2. What was built

To `gates/zeroize-plaintext/CONTRACT.md` §3, frozen before any of it existed.

**`services/knowledge/seal_db.go`**

- `shredFile` returns `error`. **The oracle inside it is `os.Lstat` AFTER the attempt, never the attempt's
  own return** — a `Remove` that reports EACCES having actually removed the entry is a failure report about
  a file that is gone, and the caller's question is about the file. The overwrite's, the sync's, the
  close's and the unlink's causes are collected and carried into the refusal *when the file survives*.
- `shredDBFiles` returns `error` and **attempts every path including the ones after a failure**, then
  assembles the report — the same rule `core/cryptoshred` applies to halves one layer up, for the same
  reason: a WAL that cannot be unlinked is not a reason to leave the `-shm` beside it.
- `ShredCorpusFile` → `error`, `SealedDB.Scrub` → `error`, `SealedDB.Seal` reports a shred that failed
  after the ciphertext was written.
- **`WorkingPlaintextGone`** — the independent observation. One `dbSidecars` list feeds both the
  destruction and the observation, so a sidecar can never be shredded but not looked for, or looked for
  but not shredded.

**`services/knowledge/sealed_open.go`**

- `SealedStore.Zeroize() error` — scrub, detach, key destroy; every failure joined and **named**.
- `SealedStore.ShredHalf()` — `"working plaintext"` verbatim, `Destroy: s.Zeroize`,
  `Gone`: nothing at the working path or its sidecars **AND** the scratch volume no longer mounted.
- `ReopenCorpus`'s `shredDBFiles(oldWork)` is no longer a call with no value to ignore.

**`services/knowledge/ramscratch_{darwin,other}.go`** — `newRAMScratch`'s cleanup is `func() error`.
`_ = exec.Command("hdiutil", "detach", "-force", node).Run()` is gone: *"the volume is still mounted"* is
*"the plaintext is still there"* (fix property 3).

**`cmd/scd`** — `shredEffect` is **ONE `cryptoshred.Shred` over three halves**. `provisionSealedStore`
returns `[]cryptoshred.Half` rather than a pre-composed `keyShred func() error`, because two `Shred` calls
would produce two refusals and an operator at the confirm boundary needs one report naming every surviving
part of the mission, in one order, with one count. The `:216` comment — *"it is the plaintext scrub and it
cannot fail"* — is deleted and replaced by what was measured. PBKDF2 mode is now the plaintext half alone
instead of `return nil`.

### One design decision the contract did not make, stated out loud

`ReopenCorpus` and the ingest handler now distinguish **a swap that did not happen** from **a swap that
committed and left plaintext behind**. A non-nil store with a non-nil error is the second. The handler
publishes the store first (the reopen has already closed the store that was serving, so dropping the
pointer would leave `/v1/library` on a closed handle) and *then* refuses with a message that says which
of the two it is. Saying "reopen failed" would be false; saying nothing would be 24ZERO-P3 wearing a
different hat. `G-REOPEN-c`/`f`'s fail-closed property is untouched: those return a **nil** store.

## 3. Proving it bites — measured against THIS implementation, in a throwaway clone

`docs/03` §3's preflight, and my own standing rule. Clone of `3d73946`, one defect at a time, gate re-run.

| probe | verdict |
|---|---|
| `shredFile` returns nil unconditionally (the void behaviour restored) | **RED — `G-PT-a` alone** |
| `WorkingPlaintextGone` looks at the main path only | **RED — `G-PT-d` alone**, all three sidecar subtests |
| cannot-tell reported as `(true, err)` | **RED — `G-PT-e` alone** |
| `ShredCorpusFile` refuses every call | **RED — `G-PT-b`** (anti-vacuity bites) |
| `WorkingPlaintextGone` hard-wired to `false` | **RED — `G-PT-f` + `G-PT-g`** (anti-vacuity bites) |

Five classes, five right-reason REDs. And then four that **do not**, which is the more useful half:

### `H-pt-7` — FOUR defect classes leave all 7 gates GREEN, and one of them is this unit's own signature change

| probe | verdict |
|---|---|
| **`SealedStore.Zeroize` returns `nil` unconditionally** (`_ = problems; return nil`) | **GREEN, 7/7** |
| **`SealedDB.Scrub` swallows the shred's error** (`_ = shredDBFiles(...)`) | **GREEN, 7/7** |
| **`shredDBFiles` short-circuits on the first failure** (`return err` in the loop) | **GREEN, 7/7** |
| **`ShredHalf().Gone` drops the scratch-volume check** (`return true, nil` after the file check) | **GREEN, 7/7** |

The first is the one that matters. **24ZERO-P3's whole fix property (2) is that a destroy step on the
irreversible path may not have a `void` signature — and a `Zeroize` that has the signature and answers
`nil` regardless passes every gate in the unit.** `G-PT-g` asks `Zeroize` for a nil on a HEALTHY mission
(anti-vacuity, correctly), and nothing constructs a mission whose `Zeroize` FAILS: `G-PT-a` drives
`ShredCorpusFile` directly, so the propagation `shredFile → shredDBFiles → Scrub → Zeroize` is never
exercised in the failing direction. Rows 2 and 3 are the same hole at two other links of that chain, and
row 3 is exactly the class `G-SHRED-f` gates one layer up (*"a failing half does not skip the rest"*)
with no counterpart one layer down.

Row 4 is smaller but it is the contract's own word: §3 mandates *"AND the mission's scratch volume is no
longer mounted"*, and nothing observes whether that conjunct exists. `G-PT-g` step (4) asserts the volume
is really gone, which checks the **detach**, not the **observation** — the same Destroy-vs-Gone distinction
this whole unit is about, one turn in.

**The shape that would close rows 1–3:** a `SealedStore` (or a `SealedDB`) over a working path that cannot
be unlinked — `G-PT-a`'s own `ptLockUnwritable` fixture, one level up — asserting `Zeroize()` returns
non-nil and names the survivor. It needs no RAM disk and no keychain. Row 4 wants a `Gone` asked over a
mission whose files are gone and whose scratch dir still exists. I have not built any of them: they are
gates, they are the reviewer's, and I flag rather than assume (`H-shred-1`'s lesson from last round).

## 4. REVIEWER-OWNED: `g-reopen-d` has ROTTED, and I measured both of its states

`gates/provision-reopen/mutants/g-reopen-d-no-shred-plaintext-staging.sh` substitutes the **expression**
`knowledge.ShredCorpusFile(stagingCorpusPath)` with the **statement** `_ = stagingCorpusPath`. That was
well-formed against a `void` call. The contract makes the call yield a value the caller must consume, so
**every** form of the fixed call site turns that substitution into a syntax error.

**Measured, not asserted** (clone of `3d73946`):

- **As the tree stands:** `sh gates/provision-reopen/mutants/g-reopen-d-…sh` → *"mutant d: shred still
  present after mutation"*, **exit 1**, and `--apply-all gates/provision-reopen` **FAILS the pass** with
  *"the mutant has ROTTED against the source it targets; re-author it"*. That is the mechanism working.
- **But it only fails loudly by ACCIDENT.** `perl -0pi -e 's/…/…/'` replaces the **first** occurrence, and
  the first occurrence in `main.go` is now inside **a comment I wrote** that quotes the old call site. I
  deleted that quotation in a second clone and re-ran: **`mutant d applied: plaintext staging corpus no
  longer shredded`, exit 0, and `go build ./...` fails with `syntax error: unexpected =`.** That is
  `g-l23j`'s class verbatim — a mutant that reports a clean application over a tree that does not
  compile — in a **livegate** mutant, which `--apply-all` defers and `just mutants` only checks the
  existence of.

I left the comment as written (it is honest documentation of what the call site used to be), but it is not
a defence and should not be treated as one: the next reword of that paragraph re-arms the silent shape.
A payload that works against the new call site is `_ = knowledge.ShredCorpusFile` applied to the whole
`if serr := …; serr != nil { … }` statement, or an anchor on `serr := knowledge.ShredCorpusFile`.

Found by the standing practice the last two rounds installed: **grep `gates/*/mutants/` for every call
site a contract renames or re-types, before landing.** Third round running, third rot found.

## 5. `H-runner-1` — the deferred design would have caught §4's silent shape, and would not have caught the loud one

Recorded because it sharpens the review's §7 narrowing. `apply_one` catches a mutation that stops the GATE
PACKAGE compiling; the deferred `go build ./...`-between-apply-and-run design catches a mutation that
stops the PRODUCT compiling. §4's silent variant is the second. What caught §4's *actual* state was
neither — it was the mutant's own did-it-apply grep, which only worked because the substitution landed
somewhere harmless. **The three mechanisms are not redundant and the gap between them is where both
`g-l23j` and this one lived.**

## 6. `## HOLES`

`H-pt-1` … `H-pt-6` are in `TODO-24ZERO-P3-builder.md` in full; `H-pt-7` is §3 above. Condensed:

### `H-pt-1` — the contract's IFF makes an un-overwritten-but-unlinked file report `nil`

*"returns nil IF AND ONLY IF nothing remains at path"*. The state in the gap is a **non-writable file in a
WRITABLE directory**: `OpenFile(O_WRONLY)` fails so the plaintext is never overwritten, `os.Remove`
succeeds (unlink is a *directory* permission), nothing remains, and the IFF requires `nil`. The bytes are
unlinked-but-unoverwritten — fine on a RAM scratch that is detached moments later, and on durable storage
it is the exact residue `shredFile`'s overwrite exists for. **Implemented as written**, because the IFF is
explicit and softening a frozen signature is not mine. Flagged because the two rules genuinely conflict on
that one state.

### `H-pt-2` — nothing in the frozen surface observes the STAGING corpus, only the working one

The sealed reopen shreds a second plaintext (`G-REOPEN-d`'s subject) and there is no `Gone` for it. Its
destruction is error-returning now and `ShredCorpusFile`'s own closing `Lstat` narrows it a long way (it
returns `nil` only over an observed absence), so what is left is that **no HALF names it** — an operator's
500 body cannot say "staging corpus" the way it can say "working plaintext".

### `H-pt-3` — the detach failure is reported and never RETRIED

`SweepOrphanedScratch` sweeps orphans at the next `OpenSealed`, which on a captured box is never. Honest
per the contract (the half is a survivor and the confirm boundary refuses); whether an appliance that
cannot detach should escalate beyond a 500 is a product question I did not answer.

### `H-pt-4` — `Scrub`'s sqlite CLOSE error now reaches the operator, and the contract is silent on it

Joined in: shredding while sqlite holds the handle lets the eventual close flush cached plaintext pages
back over the shredded file, which is why the close is there at all (`seal_db.go`'s own comment). So a
close failure is a plaintext-survival condition. One line to remove if the reviewer disagrees; silence was
not an available option.

### `H-pt-5` / `H-pt-6` — the two reviewer-owned artefacts this contract invalidates

§4 (`g-reopen-d`, runnable, rotted) and `gates/operator-runtime/mutants/g-oprt-a-noop-shred.md` (prose,
names `keyShred`, which no longer exists — documentation of a 2026-07-27 certification, not runnable, so
nothing goes silently green, but its payload no longer describes any code in the tree).

### Idempotency is a REQUIREMENT of `G-PT-g`, not a preference

`G-PT-g` calls `ss.Zeroize()` at step (2) and then `cryptoshred.Shred(ss.ShredHalf())` at the end, so
`Zeroize` runs **twice** on a mission that is already destroyed. A second `hdiutil detach -force` of a
detached device fails, and reporting that as a surviving half would red `G-PT-g` for a reason that is not
the property. So `scratchStop` is cleared **on success only** (a failure stays retryable), and
`sql.DB.Close` was already idempotent. Recorded because it is a real constraint the contract does not
state and a future edit could undo it without any gate noticing.

### `H-l23e` — still open, fourth round, still `gates/`

`gates/L2.3/g_l23e_canary_scan_test.go` has no `//go:build gate`, so `just test` and
`golangci-lint run ./...` are permanently RED with `undefined: scanVolumeForCanary`. One line, inside
`gates/`, not mine.

### Not actioned this round, and named rather than allowed to fade

**`24SBOX-P1` (HIGH)** — the review put it first for next round and it is still un-actioned; its gate is
named in the row (`gates/L1.2`, a job opening a path outside the allowed set is `Denied` **by
enforcement**, with a mounted mission scratch as the probe target) and it is **reviewer-first**, so a
builder cannot open it. **`24SCRATCH-P1` (MED)** likewise. **`24TRIP-P11`** deferred an eighth time
(reviewer lane). The `OPEN-FINDINGS` rows the review asked for — the corpus-wide `--apply-all` that
nothing invokes, and A03's blindness to exported vars/consts/types — are still owed; `OPEN-FINDINGS.md`
is not a file I write.

## 7. What I think is wrong with `GATES.md` / `CONTRACT.md`

Nothing in the frozen signatures. Two things about the exam around them, both in §3 and §4 above: the
unit's own fix property (2) is unobserved in the failing direction (`H-pt-7` rows 1–3), and the contract's
scratch-volume conjunct is unobserved entirely (row 4). Both are gate gaps, not contract errors — the
contract says the right thing and nothing checks that the implementation still says it tomorrow.

Then stop. The mutant pass is what makes 7/7 sufficient.
</content>
