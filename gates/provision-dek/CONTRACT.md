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
| present, readable, `n > 0` | anything             | `(bytes, Reopen, nil)`          | `G-DEK-d` |
| absent                     | absent               | `(nil, FirstProvision, nil)`    | `G-DEK-c` |
| present, unreadable        | anything             | `(nil, 0, err)`                 | `G-DEK-a` |
| absent                     | present              | `(nil, 0, err)`                 | `G-DEK-b` |
| present, zero-length       | anything             | `(nil, 0, err)`                 | `G-DEK-e` |

Row 4 is the builder's `H-p3` observation, and it is the reason `Inspect` takes the store path at all: with
an atomic create, a *vanished* blob is a state that can occur, and it must be as loud as a truncated one —
never "this looks like a first provision" against a store already sealed under the old DEK.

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
  "temp + `rename`/`link` in the same directory" is a construction the review prescribes and the gates
  bound rather than prove. The consequence of the residual is bounded, which is why it is acceptable: a
  partial blob is a short blob, and a short blob fails closed loudly at `UnsealDEKPersistent`.
- **The wiring into `cmd/scd`.** See §3. Bundle-bound.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-07-29 | Contract authored; `core/dekblob` frozen before implementation. | OPEN-FINDINGS `24PROV-P4` + `H-p3-atomic-write-unassigned`. The reviewer's design call is §2 (a package rather than a branch fix), recorded so it can be contested: the branch fix is correct and unobservable, and this build has learned what an unobserved fix is worth. |
