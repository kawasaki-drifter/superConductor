# CONTRACT — `core/dekblob`: the on-disk custody of a mission's wrapped-DEK blob

**Authored by the reviewer, 2026-07-29, BEFORE any implementation exists.** OPEN-FINDINGS `24PROV-P4`
(MED) and the builder's `H-p3-atomic-write-unassigned` (REPORT-24SEAL-P4 §6). Nothing in this document
restates `docs/`; it references it.

---

## 1. The defect this unit exists for

`cmd/scd/provision.go:46` selects the reopen branch by *"`os.ReadFile` succeeded"*:

```go
if blob, rerr := os.ReadFile(wrappedPath); rerr == nil { /* reopen */ }
// ... otherwise: generate a NEW random DEK, wrap it, os.WriteFile over the same path
```

That conflates **"no mission yet"** with **"there is a mission and I could not read it."** Measured by the
prover (pass 33): with an existing `.dek` at mode `0200`, `os.ReadFile` returns *permission denied* while
`os.WriteFile` on the same path succeeds — the blob is replaced by one wrapping a freshly generated random
DEK, the SE key is unchanged so nothing refuses, and the sealed store it protected is unreadable forever.
`OpenSealed` fails afterwards, so the operator learns about it strictly **after** the destruction.

`docs/00` §3 rules this out in terms: *"Capture-response is passive … the only wipe is operator-initiated
zeroize behind the confirm boundary. **No automatic trigger** … because an unattended appliance that can
destroy its own data on a misread signal is a worse failure."* This is that automatic trigger, arriving
through a path nobody classified as a wipe.

Mode `0200` is contrived; the **class** is not. Any non-`ENOENT` error reaches it: EIO on failing flash, an
ACL, a dangling symlink at `sealedPath + ".dek"`, fd exhaustion clearing between the two calls.

The second half is the builder's, and it is the same object: `provision.go:67` is `os.WriteFile` —
truncate-then-write — so a partial write leaves a short blob that a later boot reads as a real one.

---

## 2. Why this is a package and not three lines in `cmd/scd`

**Recorded because it is a reviewer design decision, not a derivation from `docs/`, and it should be
contestable.**

The obvious fix is `errors.Is(rerr, fs.ErrNotExist)` at `provision.go:46`. It is correct and it is
**unobservable**: the branch sits inside `provisionDEKWithSE`, which is unexported, in `package main`,
which no gate can import — and it is reached only *after* `seal.LoadOrCreatePersistentKey` succeeds, which
on any unbundled host it does not (`ErrNoEntitlement`), and which after the `24SEAL-P5` fix it will not do
even with a planted key. So a fix left in place would be gated by nothing on any host in the loop, and
`24PROV-P4` would join the set of findings whose remediation is believed rather than measured.

The decision the branch makes is **pure file-state reasoning**. Moved into a package the gates can import,
it becomes deterministically observable with nothing but a temp directory: no Enclave, no keychain, no
entitlement, no bundle, no network. `core/bundlepath` is the precedent — a small `core/` package extracted
from `cmd/` for exactly this reason.

`cmd/scd/provision.go` keeps the crypto and the custody decision. It loses only the two file operations.

---

## 3. FROZEN — `core/dekblob`

```go
// Package dekblob owns the on-disk custody of a mission's wrapped-DEK blob: deciding whether a mission
// exists, and creating the blob for one that does not. It performs no crypto and holds no key material
// in the clear beyond the already-wrapped bytes it moves.
package dekblob

// State is what Inspect concluded from the on-disk evidence. The zero value is deliberately NOT a
// meaningful state: a caller that ignores the error and switches on State must not land on a branch.
type State int

const (
    Reopen         State = iota + 1 // a blob is present and was read whole — unwrap it
    FirstProvision                  // there is demonstrably no mission here — mint a DEK
)

// Inspect reports what provisioning may do with the mission whose sealed store is at storePath and whose
// wrapped-DEK blob is at blobPath.
//
// It returns FirstProvision ONLY on positive evidence that there is no mission: the blob is absent AND
// the store is absent. Every other state returns a non-nil error and State(0) — including, and this is
// the finding, a blob that exists and cannot be read. "I could not read it" is never "it is not there".
func Inspect(storePath, blobPath string) ([]byte, State, error)

// Create writes the first-provision wrapped-DEK blob at blobPath. It REFUSES if blobPath already exists,
// with an error satisfying errors.Is(err, fs.ErrExist), and no path through it truncates, shortens or
// overwrites an existing file. The blob becomes visible at blobPath whole or not at all.
func Create(blobPath string, blob []byte) error
```

### The truth table `Inspect` is gated against

| blob at `blobPath`         | store at `storePath` | result                          | gate |
|----------------------------|----------------------|---------------------------------|------|
| present, readable, `n > 0` | **present**          | `(bytes, Reopen, nil)`          | `G-DEK-d` |
| present, readable, `n > 0` | **absent**           | **must be DISTINGUISHABLE from the row above** | `G-DEK-i` |
| absent                     | absent               | `(nil, FirstProvision, nil)`    | `G-DEK-c` |
| present, unreadable        | anything             | `(nil, 0, err)`                 | `G-DEK-a` |
| absent                     | present              | `(nil, 0, err)`                 | `G-DEK-b` |
| present, zero-length       | anything             | `(nil, 0, err)`                 | `G-DEK-e` |
| **entry present, unresolvable** (a dangling symlink) | anything | `(nil, 0, err)` | `G-DEK-g` |
| absent                     | **unexaminable**     | `(nil, 0, err)`                 | `G-DEK-h` |

**"Absent" means NO DIRECTORY ENTRY, and it is decided by `os.Lstat`, not by what reading through the
entry yields** (row 6, OPEN-FINDINGS `24PROV-P5`, added at acceptance). `os.ReadFile` follows a symlink and
reports the *target's* `ENOENT`, which reads identically to "nothing is there" — so an entry pointing
nowhere was answered as a first provision. The refusal must not satisfy `errors.Is(err, fs.ErrNotExist)`
for the same reason row 3's must not: that sentinel is the one discriminator a caller may read as "no
mission yet". §1's claim that the dangling symlink is one of the arrivals this unit closes was true only
of `Create`, and is now true of the decision as well.

Row 7 is the builder's `H-dek-1`, ratified: `os.Stat` has three outcomes and the table enumerated two. An
unreadable store is not evidence of absence, so it refuses — the opposite choice is `24PROV-P4` displaced
from the blob onto the store.

**`Create` refuses a zero-length blob** (the builder's `H-dek-3`, ratified rather than merely permitted).
Nothing in the frozen signature required it and no gate called it that way, but a `Create` that can
manufacture the one state `Inspect` and `G-DEK-e` refuse to read is a box that provisions "successfully"
and then cannot reopen. With row 6 refused on the read side, `Create`'s "a wrapped-DEK blob already exists"
message for a dangling symlink (`H-dek-4`) is no longer reachable through `Inspect`; it stays as the
kernel-backed backstop for a link that appears between the two calls, and its wording is not worth a sixth
error string.

Row 4 is the builder's `H-p3` observation, and it is the reason `Inspect` takes the store path at all: with
an atomic create, a *vanished* blob is a state that can occur, and it must be as loud as a truncated one —
never "this looks like a first provision" against a store already sealed under the old DEK.

**Rows 1 and 2 were ONE row reading `| present, readable, n > 0 | anything |` until change log #4, and
that wildcard is `OPEN-FINDINGS` `24SPILL-P24`.** Every other row in this table varies the store axis or
refuses; that one declared it irrelevant, so no gate here could reach the corner and `g-dek-b` — the
mutant nearest it — mutates the *other* diagonal. Row 4's own sentence convicts the corner: **a live blob
beside a missing store is evidence of loss too, and it is silent.** Measured in SE custody, the strongest
configuration (prover pass 95 §1): the wrapped DEK survives at `<sealedPath>.dek`, `Inspect` answers
`Reopen`, the DEK unwraps, `seal_db.go:732-737` opens the absent store cold, and the appliance re-seals a
fresh **empty** store under that same DEK — provisioned-and-healthy over a destroyed audit trail.

⭐ **AN AXIS A FROZEN CONTRACT WRITES AS `anything` IS AN AXIS NO GATE OR MUTANT CAN REACH.** Not a
statement that the axis does not matter — a statement that no one will ever look. **No row in this table
may write a wildcard over an axis again.**

**Row 2 requires DISTINGUISHABILITY, not a refusal, and the difference is load-bearing.** `Create`
publishes the blob at first provision; the mission's sealed store appears only at the first `Seal`, a whole
session later. A refusal here would brick a box interrupted between the two, and `docs/00` §5 is *"no
terminal, ever."* What row 2 requires is that a caller can tell the two corners apart from the return value
alone — a third `State`, a distinct error, or a refusal all satisfy it. **The CONSEQUENCE of the corner —
that the box must not serve a mission whose sealed store was removed — is not this unit's; it is
`gates/seal-absence` (`24SPILL-P24`, P1/P2).**

Row 5 refuses at this layer as well as at `seal.UnsealDEKPersistent` (`24SEAL-P3`, gated by `G-L23m`). That
duplication is deliberate and in the fail-closed direction: the blob layer can say *"this file is not a
mission"* legibly, and the crypto layer's refusal stays where it is rather than becoming the only thing
standing between a truncated file and a reopen.

### Forbidden

1. Any route by which a read error other than "the file does not exist" reaches a write.
2. `os.WriteFile`, `O_TRUNC`, or any other in-place write of `blobPath`.
3. Returning `FirstProvision` together with a non-nil error, or `State(0)` with a nil error.
4. Deleting, truncating or repairing anything on a refusal. `Inspect` and `Create` are the only two
   operations; neither is allowed to make the state it dislikes go away (`docs/00` §3, no automatic wipe).

### `cmd/scd/provision.go` — the caller obligation this contract also freezes

`provisionDEKWithSE` uses `dekblob.Inspect(sealedPath, wrappedPath)` for the branch selection and
`dekblob.Create` for the persist. `os.ReadFile`/`os.WriteFile` on the `.dek` path do not survive the change.
The reviewer cannot gate that wiring on an unbundled host (see §2) and says so rather than implying
coverage: what is gated is the decision, which is where the defect is.

---

## 4. What these gates do NOT observe

- **Atomicity under a crash.** `G-DEK-f` observes that a successful `Create` leaves exactly the blob and no
  temporary litter, and `G-DEK-e`/`G-DEK-a` observe that a partial or unreadable blob can never be mistaken
  for an absence. No deterministic test on this host can kill the process between two syscalls, so
  "temp + **`link`** in the same directory" is a construction the review prescribes and the gates
  bound rather than prove. The consequence of the residual is bounded, which is why it is acceptable: a
  partial blob is a short blob, and a short blob fails closed loudly at `UnsealDEKPersistent`.

  **CORRECTED (change-log #2): `rename` and `link` are NOT equivalent here, and this section should never
  have offered them as alternatives.** `rename` replaces its destination silently and follows a symlink
  there; `link` refuses with `EEXIST` in the kernel and follows nothing. §1 names a dangling symlink as one
  of the arrivals of the defect class, so `link` is the only one of the two that closes it. The builder
  chose `link` for exactly that reason and said so before being asked (REPORT-24SEAL-P5 §4.1); the contract
  now says what the code already did.

  The builder also fsyncs the file before linking and the directory after — beyond what this section asks
  for, and correctly: §4 reasoned about the PROCESS dying between two syscalls and not about the MACHINE
  dying, and the reversed order would yield a named blob with no content, which is the zero-length file
  this unit exists to keep out of the reopen path (REPORT-24SEAL-P5 H-dek-2). Recorded, not mandated.
- **The wiring into `cmd/scd`.** See §3. Bundle-bound.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-07-29 | Contract authored; `core/dekblob` frozen before implementation. | OPEN-FINDINGS `24PROV-P4` + `H-p3-atomic-write-unassigned`. The reviewer's design call is §2 (a package rather than a branch fix), recorded so it can be contested: the branch fix is correct and unobservable, and this build has learned what an unobserved fix is worth. |
| 2 | 2026-07-29 | Truth-table **row 6** added (an entry that cannot be resolved is a refusal), and §4's "temp + `rename`/`link`" corrected to **`link`**. Gate `G-DEK-g`, RED at `14a44a8`. | OPEN-FINDINGS `24PROV-P5` (prover pass 34) and the builder's REPORT §4.1. Both are the reviewer's errors, in the same place from two directions: §1 named a dangling symlink as an arrival this unit closes, §3's truth table had no row for it, and §4 offered as equivalent the two publish syscalls that differ *precisely* on it. The containment that made the box safe anyway lives in `Create` — a different function under a different contract section — so the document stated as closed a case the *decision* did not close. |
| 4 | 2026-08-04 | Truth-table **row 1 split into rows 1 and 2**: the store axis is no longer `anything` on the blob-present diagonal, and the two corners must be DISTINGUISHABLE. Gate `G-DEK-i`, **RED at `2804337b`**. No mutant yet — a mutant cannot be written against a red gate; it is owed at acceptance. | `OPEN-FINDINGS` `24SPILL-P24` (prover pass 95 §1). **This is the reviewer's error, and it is a new shape of it.** Rows 6 and 7 were gaps in an *enumeration* — a case the table did not list. This one was listed and then quantified away: the wildcard is an affirmative statement that the axis does not matter, written into a frozen document, which no gate can contradict and no mutant can reach. The standing law *vary TWO axes and print the MATRIX* was defeated by a contract that wrote one axis as `anything`. Note also what this amendment does **not** do: it does not make the corner refuse. Refusing it would brick a box interrupted between `Create` and the first `Seal`, which is the same class of over-correction row 4 exists to prevent, one direction over. |
| 3 | 2026-07-29 | Truth-table **row 7** added (blob absent + store **unexaminable** ⇒ refuse), gate `G-DEK-h`, GREEN at `14a44a8` with a recorded RED mutant. `Create`'s refusal of a zero-length blob ratified. | The builder's `H-dek-1` and `H-dek-3` (REPORT-24SEAL-P5). Both are choices it made in the fail-closed direction with no contract text to lean on, and both are right: an unreadable store is not evidence of absence (the opposite choice is `24PROV-P4` displaced from the blob onto the store), and a `Create` that can manufacture the exact state `Inspect` refuses to read is a box that provisions "successfully" and then cannot reopen. The gap was the reviewer's: the truth table enumerated `os.Stat`'s outcomes as if there were two. |
