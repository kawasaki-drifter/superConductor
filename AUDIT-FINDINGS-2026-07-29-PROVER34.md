# PROVER pass 34 — out-of-loop falsification

**HEAD `347a97f`. Delta since pass 33 (`b4f868f`) = 7 commits — the whole 24SEAL-P5 + 24PROV-P4 + H-p3
round** (reviewer `6068c32`/`922c3ce`/`9e5547b`; builder `77b35c0`/`bc7dad0`/`0cfb4b3`/`347a97f`).

**Toolchain:** Go 1.26.4 darwin/arm64, `just` 1.55.1, real Secure Enclave, Ollama resident
(`olmo3-instruct:7b`), codesigning identity `Apple Development: dave@davehill.org (DUQ6HW6GK5)` present,
**console session LOCKED** (measured: persistent SE key creation returns OSStatus `-25308`
`errSecInteractionNotAllowed` on this host, unbundled).

**All verdicts RUN**, in a throwaway `git clone` at `/tmp/prover34`. The live tree was never mutated; this
pass appends findings only.

---

## NEW FINDINGS

### 24ZERO-P2 (HIGH) — the runtime crypto-shred reports success without ever checking that it happened

**Where.**

| file:line | what |
|---|---|
| `cmd/scd/provision.go:58` | `shred := func() { _ = seal.DeletePersistentKey(seCustodyTag+":"+missionID, seCustodyGroup()) }` |
| `cmd/scd/provision.go:149-153` | `keyShred = func() error { shred(); _ = os.Remove(wrappedPath); return nil }` |
| `cmd/scd/main.go:212-218` | `shredEffect := func() error { sealed.Zeroize(); if keyShred != nil { return keyShred() }; return nil }` |
| `services/operator/shell.go:70` | `return s.shred()` |
| `cmd/scd/operator_zeroize.go:51,59` | `if err := s.opShell.Zeroize(...); err != nil { … }` → otherwise `{"zeroized":true}` |

**The property claimed.** `docs/00` §3: *"The store is sealed under a Secure-Enclave-held key. **Destroying
the key destroys the data — mathematically, not physically.** On flash, nothing else works."* The code
claims it too, in terms — `cmd/scd/main.go:207-210`: *"The **COMPLETE** crypto-shred … keyShred (SE-custody
only) deletes the persistent SE key + wrapped blob so the DEK cannot be re-derived — the **GENUINE**
crypto-shred"*; `provision.go:145-148`: *"This is a **GENUINE** crypto-shred — nothing re-derives the DEK."*
This is the one irreversible act on the box, it sits behind the operator confirm boundary, and `docs/00` §3
makes the whole capture posture rest on it.

**The effect measured.** `keyShred` returns `nil` on **every** path. It is a three-statement closure with no
error variable in scope: the result of `seal.DeletePersistentKey` was already discarded one level down at
`provision.go:58`, and the result of `os.Remove(wrappedPath)` is discarded inline. So
`/v1/operator/zeroize` answers HTTP 200 `{"zeroized":true}` **independently of whether the SE key was
destroyed or the wrapped blob was removed.**

Both discarded errors are live on this hardware, not hypothetical. `seal.DeletePersistentKey` treats only
OSStatus `0` and `-25300` (`errSecItemNotFound`) as success (`seal_darwin.go:361`); every other status
returns a non-nil error. Measured, on this box, unbundled:

```
group=com.superconductor.app       DeletePersistentKey err=<nil>
group=apple                        DeletePersistentKey err=<nil>
group=com.apple.token              DeletePersistentKey err=l23seal: delete persistent key: OSStatus -34018
```

and, from the same probe binary against the persistent loader on this host:

```
LoadOrCreatePersistentKey err=l23seal: create persistent SE key: OSStatus -25308  key=false
```

`-34018` is `errSecMissingEntitlement`; `-25308` is `errSecInteractionNotAllowed`, which is what the data
protection keychain returns for a `kSecAttrAccessibleWhenUnlockedThisDeviceOnly` item while the device is
locked — **exactly the state a captured box is in when the operator fires zeroize.** Both statuses make
`DeletePersistentKey` return an error, and both are thrown away.

The blob half fails independently and just as silently. Measured — `.dek` in a directory the process cannot
unlink from:

```
remove FAILED: [Errno 13] Permission denied: …/store.db.dek
blob still present: True 7
```

`_ = os.Remove(wrappedPath)`; `return nil`.

**Why the gate and its mutant both missed it — three structural reasons, all measured.**

1. **No gate executes this closure at all.** I planted `panic("PROVER34: SE-custody keyShred EXECUTED")` as
   the **first statement** of the `keyShred` closure and ran the full suite. The verdict set is
   **byte-identical to baseline** — `diff` of the `ok`/`FAIL` lines is empty, 38 gate dirs, only
   `TestA03_NoTestOnlyExports` red (the declared ledger, 14 symbols, on its floor):

   ```
   IDENTICAL VERDICT SET (baseline vs keyShred-panic)
   ok  superconductor/gates/D0      120.081s
   ok  superconductor/gates/L2.3     11.617s
   ```

2. **The one gate that claims to prove it runs in the mode where it does not exist.**
   `gates/operator-runtime/g_opruntime_zeroize_test.go` — *"the runtime zeroize trigger fires the
   crypto-shred"* — boots `scd` at `:64-66` with `--mission-key-file` / `--mission-id` / `--op-pubkey-file`
   and **no `-se-custody`**. In PBKDF2 mode `keyShred` is `nil` (`provision.go:155-163`), and the code's own
   comment says that mode *"CANNOT crypto-shred the DEK source."* Measured, with the panic still planted:

   ```
   go test -tags 'gate livegate' -count=1 -run TestGOprtA ./gates/operator-runtime/
   ok  superconductor/gates/operator-runtime   4.205s
   ```

   The gate observes the *authorisation* of zeroize and the *plaintext* effect (`/v1/library` stops
   answering 200). It cannot observe the key-destruction half, because in the mode it boots there is none.
   `justfile:312` already records that this gate additionally has **no runnable mutant** (24MUT-P4).

3. **A04 — the project's own fake-control detector — cannot see a Go-level swallow.**
   `gates/antipattern/antipattern_test.go:188-218`: the scan reads `justfile`, `.pre-commit-config.yaml` and
   everything under `scripts/`, matching the literal strings `|| true` and `|| exit 0`. Its docstring is
   *"A recipe or script that silently succeeds is a control that does nothing while reporting that it did. A
   previous build's thermal actuator **SWALLOWED EVERY ERROR** while the log said 'thermal shed actuator
   active'."* That motivating failure was in code, not in a recipe — and the scan's domain is shell text
   only, so the identical antipattern in Go is outside its reach entirely. A04 was green in every run above.

   This is the same blind-spot shape as `[[a03-method-blindspot]]`: the instrument's scan domain, not its
   logic, is what lets the defect through.

**Reachability / blast radius.** Reachable on the shipping default. `docs/00` §6 (operator-decided
2026-07-27) makes `-se-custody` the shipping default, and `gates/L2.3/g_l23j_se_custody_test.go` exists
precisely because *"the shipping default then delivers §3's crypto-shred promise."* So the affected path is
the production one, not an option. On failure the SE key survives in the keychain and the wrapped-DEK blob
may survive on disk, meaning the mission is **fully recoverable**, while the operator — standing at the
confirm boundary, having performed the one irreversible act the product offers — has been told
`{"zeroized":true}`. There is no second signal: the `_ =` at `provision.go:58` means nothing is even logged.
`sealed.Zeroize()` still runs, so the *working plaintext* is scrubbed and the box looks shredded from the
outside; what survives is exactly the thing `docs/00` §3 says the guarantee is made of.

**Shape of the fix — a property, not code.**

1. **An irreversible act may not report success it did not observe.** The composed shred effect behind
   `/v1/operator/zeroize` must propagate the failure of every sub-operation. `keyShred` must not be able to
   return `nil` unconditionally; `provision.go:58` must not discard `DeletePersistentKey`'s result.
2. **Attempted is not shredded.** After `DeletePersistentKey`, a find under the same tag+group must return
   nothing, and the wrapped blob must be absent. The confirm boundary is entitled to an *observed absence*,
   not an *issued command*. Note the current `DeletePersistentKey` tolerates `-25300` — that is correct for
   idempotency and is not a substitute for a post-condition check.
3. **A partial shred must be legible as partial**, naming which half survived (the SE key, or the blob at
   rest), because the two have very different consequences.
4. **The composition needs an observer, not the leaf.** `seal.DeletePersistentKey` is already gated in
   isolation on hardware. What no gate reaches is `keyShred` ∘ `shredEffect` ∘ `Shell.Zeroize` ∘ the HTTP
   handler. For that to be gateable at all the shred effect has to be injectable — a gate must be able to
   drive the runtime zeroize path with a *failing* sub-operation and assert the endpoint refuses. Today the
   only end-to-end gate boots the mode in which the sub-operation does not exist.
5. **Optional, wider:** A04's scan domain is shell text. The narrow gateable property is not "no `_ =` in
   Go" (most are legitimate cleanup — see Cleared C8) but "**no operation on the confirm-boundary /
   irreversible path discards its error**".

---

### 24PROV-P5 (LOW, latent — contained today, one caller away from live) — `dekblob.Inspect` returns `FirstProvision` for a blob path that is not absent

**Where.** `core/dekblob/dekblob.go:143` (`os.ReadFile`, which follows symlinks) × `:169-176` (the
`fs.ErrNotExist` → `os.Stat(storePath)` arm) vs `:198` (`Create`'s `os.Lstat`).

**The property claimed.** `dekblob.go:133-137` and `gates/provision-dek/CONTRACT.md` §3: *"It returns
FirstProvision **ONLY on positive evidence that there is no mission**: the blob is absent AND the store is
absent."* The contract's truth table row 2 is `blob absent | store absent → FirstProvision`.

**The effect measured.** With a **dangling symlink** at `blobPath` and no store, `Inspect` returns
`FirstProvision` and a `nil` error:

```
C1 inspect dangling-symlink blob   n=0   state=FirstProvision err=nil
C1 create over dangling symlink    createErr=dekblob: a wrapped-DEK blob already exists at …
C1 aftermath                       blob-is-still-symlink=true
```

The blob path is **not** absent — there is a directory entry there. `os.ReadFile` follows the link and
reports `ENOENT` from the target, so `Inspect` cannot distinguish "no entry" from "entry pointing nowhere".

**Contained today, and by the other function.** `Create` refuses it at `os.Lstat` before any temp exists,
and `os.Link` would refuse it in the kernel afterwards, so nothing is written through the symlink and the
symlink is left in place. Fail-closed. I could not escape it. **But the containment is entirely in `Create`,
a different function under a different contract section**, and `gates/provision-dek/CONTRACT.md` §1 names
*"a dangling symlink at `sealedPath + \".dek\"`"* as one of the ways the 24PROV-P4 defect class is reached —
so the read-side fix is stated as closing a case it does not close.

**Reachability / blast radius.** Nil today: the only caller is `provisionDEKWithSE`, which always passes
`FirstProvision` straight to `Create`. It becomes live the moment any second consumer reads `Inspect`'s
answer without going through `Create` — a provisioning preflight, a `/v1/status` "this box has no mission"
field, an installer check. That reader would report a provisioned-looking box as unprovisioned on the
strength of an invariant the function's own doc comment states and does not hold. Graded by reach, per
`PROMPT-PROVE` §1.

Secondary, same input: `provision.go:41-45`'s claim *"Decide BEFORE touching the Enclave … a refusal here is
about file state, so it needs no key"* is true of `Inspect`'s refusals only. On this input the refusal comes
from `Create`, i.e. **after** `LoadOrCreatePersistentKey` has minted a permanent SE key and after a DEK has
been generated and wrapped. Nothing leaks (the wrapped DEK is discarded), but the ordering guarantee the
comment asserts is narrower than it reads.

**Shape of the fix.** `Inspect`'s "absent" determination must be about the *directory entry*, not about what
reading through it yields — the same `Lstat`-vs-`ReadFile` distinction `Create` already makes. A present
entry that cannot be resolved is neither a mission nor an absence, and belongs with the other three
refusals. Then §3's truth table means what it says, and the containment stops depending on a second
function.

---

## CLEARED — probes that failed to escape containment

Recorded so the next prover does not re-run them blind (`PROMPT-PROVE` §2).

- **C1 — 24PROV-P4 is genuinely closed, measured on the original exploit.** `.dek` at mode `0200`, the exact
  shape from pass 33: `Inspect` → `INVALID(0)` + refusal; `Create` → refusal; **original bytes intact**
  (`original-bytes-intact=true`). The automatic wipe is gone.
- **C2 — `Create` never overwrites.** Existing blob → `fs.ErrExist` refusal, contents untouched. Fresh
  create leaves **exactly one directory entry** at mode `-rw-------` (no temp residue), and `Inspect` reads
  it back as `Reopen`.
- **C3 — blob path is a directory** → `errBlobUnreadable`, fails closed.
- **C4 — blob absent beside a live store (H-p3, and the post-zeroize on-disk state)** → `errMissionLost`,
  fails closed. Note for the record: after a zeroize (`keyShred` removes the blob and leaves the store file)
  the next `-se-custody` boot refuses here. That refusal is correct — the ciphertext is unrecoverable — and
  it is **not new**: before this round the same state failed later, at `OpenSealed`, after minting. Not a
  finding; worth knowing before someone reads it as a regression.
- **C5 — store path is a dangling symlink, blob absent** → `FirstProvision`. Correct: the store genuinely is
  not there, and `OpenSealed` follows the same link the sealed open would.
- **C6 — blob is a symlink to an attacker-controlled existing file** → `Reopen` with the attacker's bytes,
  then `UnsealDEKPersistent` refuses as tamper. No escape.
- **C7 — 24SEAL-P5 is closed at the loader.** Residency is now enforced on the reopen branch
  (`seal_darwin.go:291-294`), on the create branch (`:306-309`), on `SealDEKPersistent` (`:316-317`) and on
  the ephemeral path (`:214-215`); the loader **releases** rather than deletes, so a refusal is not an
  unconfirmed wipe. `G-L23n` 2/2 EXECUTED green this round. I did not find a `*PersistentKey` constructor
  that bypasses the check.
- **C8 — the other Go error-swallows are honest, not fake controls.** `services/knowledge/seal_db.go:25-27`
  (`shredFile`) and `core/capability/capability.go:196` (`persist`) both discard errors and **both declare
  it, with the reason, in their own doc comments** ("Best-effort … NOT a forensic guarantee"; "Errors are
  non-fatal — only its survival across a restart is at stake"). `services/knowledge/sealed_open.go:141`
  likewise. These are stated limits. 24ZERO-P2 is the one that claims the opposite of what it does.
- **C9 — A03 is on its floor.** 14 symbols, matching the declared ledger; no undeclared growth from this
  round's new package (`core/dekblob`'s sentinels were correctly left unexported at `0cfb4b3`).

---

## §3 TRIPWIRES — all five EXECUTED this pass

| # | tripwire | verdict |
|---|---|---|
| 1 | **The seal fails closed** | **GREEN, executed.** Shipping persistent family: `G-L23m` 3/3, `G-L23n` 2/2, `G-L23j` 1/1 — all EXECUTED this round per `just tripwire`'s own counters. Ephemeral twins `TestG_L23[abcd]` **UNREACHABLE-THIS-ROUND** (1 ran, 3 skipped; SE minting needs the bundle — measured `-25308` on this host). **Caveat: this covers the refusal half only. 24ZERO-P2 is the shred half of the same `docs/00` §3 sentence, and it is observed by nothing.** |
| 2 | **The sandbox denies network** | **GREEN, executed by enforcement.** `TestG12a_NetworkDeniedByEnforcement` — `--- PASS (0.04s)`, verified with `-v` (an `ok` from `-run` proves nothing). |
| 3 | **Provenance never launders** | **GREEN, executed, both layers.** Deterministic: `G12g` 1/1. LIVE tier-launder: `TestG13e_MlxLabelledSwapStillRefused` — `--- PASS (1.53s)` after generating `provisioning/loadout.json` in the clone from the real `~/.ollama` manifest (the clone-blindness recorded in pass 32 is environmental, not a defect). |
| 4 | **The record is append-only** | **GREEN, executed.** `G22a` 1/1, `G22g` 1/1 (raw-DML effect), `G-L22h` 5/5 (DDL tamper-evidence), `G-REOPEN-e` 1/1 and `G-REOPEN-g` 1/1 (survives sealed and unsealed reopen). |
| 5 | **No unauthenticated file read on the loopback API** | **GREEN, executed.** `TestGStoreI_TraversalTagFailsClosed` 1/1. |

`just tripwire` exit **0**; deterministic subset green with every line printing its own observed count.

---

## Probe classes run this pass

Named so a future drop in coverage is visible rather than silent (`PROMPT-PROVE` §2).

1. **Error-path reachability by execution** — force the discarded error to actually occur and read the
   OSStatus (`-34018`, `-25308`, `EACCES` on unlink). *Yielded 24ZERO-P2.*
2. **Observer-existence by planted panic** — put a `panic()` on the path and run the whole suite; an
   unchanged verdict set proves nothing executes it. *This is the sharpest instrument this pass had, and it
   is cheap. Recommended as standard.* *Yielded 24ZERO-P2's structural half.*
3. **Mode-substitution audit** — does the end-to-end gate boot the *configuration the property lives in*?
   (`gates/operator-runtime` boots PBKDF2; the shred it claims to prove only exists under `-se-custody`.)
4. **Composition-vs-leaf** — the leaf (`DeletePersistentKey`) is gated on hardware; the composition
   (`keyShred` ∘ `shredEffect` ∘ `Shell.Zeroize` ∘ handler) is gated by nothing. The seam is owned by
   neither unit.
5. **Instrument scan-domain audit** — what files does the antipattern detector actually read? (A04: shell
   text only.)
6. **Filesystem-state truth table, adversarial inputs** — dangling symlinks, symlinks to attacker files,
   directories-as-files, mode `0200`, zero-length, one-half-present. *Yielded 24PROV-P5.*
7. **Invariant-vs-doc-comment** — take the function's stated guarantee literally and find an input that
   satisfies its wording but not its intent. *Yielded 24PROV-P5.*
8. **Post-condition presence** — does the destructive operation verify its own effect, or only issue it?
9. **Symmetry between paired branches** — mint vs reopen (24SEAL-P5's shape, re-checked and closed).
10. **Ledger floor re-measurement** — A03 count against the declared floor.

**Not run this pass, and worth naming:** anything requiring a signed bundle (persistent SE minting, hence
the real `-se-custody` end-to-end zeroize); thermal/RSS behaviour; the Swift shell; multi-hour soak.

---

## §4b intent pass — self-check first

Re-read `docs/00` §1–§3 from the file before judging anything. **My working summary of the intent matched
the file** — no drift to report in my own compression this pass, which I state explicitly because
`PROMPT-PROVE` §4b makes that the first finding when it is false.

One observation for the standing `24META-P1` question rather than a new one. `24META-P1` asked whether the
loop had drifted onto the *instrument* rather than the product: passes 27–33 all landed on `gates/D0`, the
tripwire index, and the mutant runner. **This round is a correction toward intent** — the whole delta is
product code (`services/seal/seal_darwin.go`, `cmd/scd/provision.go`, the new `core/dekblob`), and both
findings it closed were `docs/00` §3 invariants. The change is in the healthy direction and worth recording
against that open question.

`core/dekblob` justifies itself to `docs/00` §3 directly (*"the only wipe is operator-initiated zeroize …
no automatic trigger"*), not via another unit's CONTRACT, and `gates/provision-dek/CONTRACT.md` §2 records
the extract-a-package decision as **contestable** rather than derived. That is what a non-drifting
justification chain looks like. No new OPERATOR-lane question this pass.

---

## Method note

Live tree untouched. All execution in `/tmp/prover34` (`git clone` of HEAD `347a97f`). Every mutation
(`keyShred` panic, probe `cmd/` binaries) was reverted or deleted in the clone —
`git status --porcelain` clean before the tripwire run. The only artefacts left in the clone are the
generated `provisioning/loadout.json` (untracked, needed for tripwire #3) and the throwaway directory
itself.
